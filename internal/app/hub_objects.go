package app

import (
	"context"
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
)

// preparedRev es una versión de un chat lista para subir: el paquete
// .copysse cifrado con el destinatario del espacio, y lo que dirá el índice.
type preparedRev struct {
	lc          localChat
	stat        LogStat // registro medido antes de exportar (la base)
	object      string
	size        int64
	path        string
	project     domain.HubProject
	title       string
	toolVersion string
	withMemory  bool
}

// exportSpec es lo que se exporta de un chat: con o sin la memoria y, en
// un grupo, los posibles secretos que enseñó la vista previa (el paquete no
// puede llevar más: B2 de la fase 2).
type exportSpec struct {
	lc         localChat
	withMemory bool
	expect     []domain.SecretCount
}

// exportChat exporta el chat con el flujo de siempre (Sessions.ExportSessions,
// sin preguntar: el plan ya se aceptó) y cifra el paquete en dir. En un
// grupo, los registros pasan por el filtro del adaptador y, antes de cifrar,
// se cuentan los posibles secretos del paquete en claro: si hay más que en
// la vista previa (el agente siguió escribiendo), no se sube. El paquete en
// claro vive en una carpeta temporal propia que se borra en cuanto está
// cifrado, también si algo falla o se cancela.
func (h *Hub) exportChat(ctx context.Context, v *view, sp exportSpec, dir string) (_ *preparedRev, err error) {
	lc := sp.lc
	st, err := h.stat(lc)
	if err != nil {
		return nil, err
	}
	plainDir, done, err := h.scratch()
	if err != nil {
		return nil, err
	}
	defer done(&err)
	out := filepath.Join(plainDir, string(lc.tool.ID())+"-"+lc.session.ID+BundleExt)
	req := ExportRequest{IDs: []string{lc.session.ID}, ProjectCwd: lc.session.Cwd, WithMemory: sp.withMemory, Output: out,
		ForTeam: v.team}
	res, err := h.d.Sessions.ExportSessions(ctx, Target{Tool: lc.tool.ID(), Account: lc.acc.Name}, req, approved{})
	if err != nil {
		return nil, fmt.Errorf("empaquetar %s: %w", lc.session.ID, err)
	}
	if v.team {
		if err := h.checkSecrets(ctx, out, lc.session.ID, sp.expect); err != nil {
			return nil, err
		}
	}
	sha, size, err := h.d.Objects.SealFile(v.recipient, out, dir)
	if err != nil {
		return nil, fmt.Errorf("cifrar %s: %w", lc.session.ID, err)
	}
	return &preparedRev{lc: lc, stat: *st, object: sha, size: size, path: filepath.Join(dir, sha+".age"),
		project: hubProject(res.Preview.Plan.Project), title: h.shown(v, lc.session.Label()),
		toolVersion: res.Preview.ToolVersion, withMemory: res.Bundle.Manifest.WithMemory}, nil
}

// checkSecrets cuenta los posibles secretos del paquete en claro que se va a
// cifrar y falla si de algún tipo hay más que en la vista previa.
func (h *Hub) checkSecrets(ctx context.Context, bundle, id string, expect []domain.SecretCount) error {
	var found []domain.SecretCount
	err := h.d.Sessions.ScanBundle(ctx, bundle, func(es []ExportEntry) error {
		var err error
		found, err = h.d.Secrets.ScanSecrets(ctx, es)
		return err
	})
	if err != nil {
		return fmt.Errorf("buscar posibles secretos en %s: %w", id, err)
	}
	if more := domain.SecretsGrew(expect, found); len(more) > 0 {
		return fmt.Errorf("la conversación %s cambió después de la vista previa y ahora tiene más posibles "+
			"secretos (%s): no se subió; revísala y vuelve a subirla", id, strings.Join(more, ", "))
	}
	return nil
}

// importChat descifra el objeto (ya bajado y comprobado en dir) e instala
// el paquete con Sessions.ImportSessions. El paquete en claro vive en una
// carpeta temporal propia que se borra al terminar, también si la
// instalación falla o se cancela.
func (h *Hub) importChat(ctx context.Context, v *view, obj, dir string, tg Target, req ImportRequest, c Confirmer) (_ *ImportResult, err error) {
	plainDir, done, err := h.scratch()
	if err != nil {
		return nil, err
	}
	defer done(&err)
	plain := filepath.Join(plainDir, obj+BundleExt)
	if err := h.d.Objects.OpenFile(v.identity, filepath.Join(dir, obj+".age"), plain); err != nil {
		return nil, err
	}
	return h.d.Sessions.ImportSessions(ctx, plain, tg, req, c)
}

// hubProject identifica el proyecto sin rutas absolutas ni credenciales.
func hubProject(p domain.Project) domain.HubProject {
	root := p.Root
	if root == "" {
		root = p.Cwd
	}
	out := domain.HubProject{Name: baseName(root)}
	if p.Git != nil {
		out.Remote = NormalizeRemote(p.Git.Remote)
	}
	if rel, err := filepath.Rel(root, p.Cwd); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
		out.Subdir = filepath.ToSlash(rel)
	}
	return out
}

func baseName(p string) string {
	p = strings.TrimRight(strings.ReplaceAll(p, `\`, "/"), "/")
	return path.Base(p)
}

// NormalizeRemote deja un remoto git como "host/ruta": sin esquema, sin
// usuario ni contraseña o token (user:token@) y sin ".git".
func NormalizeRemote(remote string) string {
	r := strings.TrimSpace(remote)
	if r == "" {
		return ""
	}
	if u, err := url.Parse(r); err == nil && u.Host != "" {
		r = u.Hostname() + "/" + strings.TrimPrefix(u.Path, "/")
	} else if at := strings.LastIndex(r, "@"); at >= 0 {
		r = r[at+1:] // git@github.com:leo/x → github.com:leo/x
	}
	r = strings.Replace(r, ":", "/", 1)
	r = strings.TrimSuffix(strings.TrimSuffix(r, "/"), ".git")
	return strings.ToLower(r)
}

// sameProject dice si el chat es del proyecto local (por remoto o, si
// alguno no tiene, por nombre).
func sameProject(chat domain.HubProject, local domain.HubProject) bool {
	if chat.Remote != "" && local.Remote != "" {
		return chat.Remote == local.Remote
	}
	return chat.Name != "" && chat.Name == local.Name
}

// projectDest es la carpeta local de un chat del proyecto: la raíz local
// más su subcarpeta. La subcarpeta sale del índice, que escribió otro
// equipo: con «\», «:», «..» o una ruta absoluta se rechaza (en Windows
// saldría de la raíz), y el resultado se comprueba con filepath.Rel.
func projectDest(root string, chat domain.HubProject) (string, error) {
	if chat.Subdir == "" {
		return root, nil
	}
	if !validSubdir(chat.Subdir) {
		return "", badSubdir(chat.Subdir)
	}
	dest := filepath.Join(root, filepath.FromSlash(chat.Subdir))
	if rel, err := filepath.Rel(root, dest); err != nil || !filepath.IsLocal(rel) {
		return "", badSubdir(chat.Subdir)
	}
	return dest, nil
}

func badSubdir(sub string) error {
	base := fmt.Sprintf("la conversación trae una subcarpeta que no es válida (%q): elige la carpeta", sub)
	return WithSteps(integrityError("%s con --cwd", base), fmt.Sprintf("%v: %s", ErrIntegrity, base))
}

// validSubdir: una ruta relativa con «/» y sin «\», «:», NUL ni «..» (ni
// nombres reservados de Windows, por filepath.IsLocal).
func validSubdir(sub string) bool {
	if strings.ContainsAny(sub, "\\:\x00") || path.IsAbs(sub) || !filepath.IsLocal(filepath.FromSlash(sub)) {
		return false
	}
	for _, part := range strings.Split(sub, "/") {
		if part == ".." {
			return false
		}
	}
	return true
}
