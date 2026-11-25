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

// exportChat exporta lc con el flujo de siempre (Sessions.ExportSessions,
// sin preguntar: el plan ya se aceptó) y cifra el paquete en dir.
func (h *Hub) exportChat(ctx context.Context, v *view, lc localChat, withMemory bool, dir string) (*preparedRev, error) {
	st, err := h.stat(lc)
	if err != nil {
		return nil, err
	}
	out := filepath.Join(dir, string(lc.tool.ID())+"-"+lc.session.ID+BundleExt)
	req := ExportRequest{IDs: []string{lc.session.ID}, ProjectCwd: lc.session.Cwd, WithMemory: withMemory, Output: out}
	res, err := h.d.Sessions.ExportSessions(ctx, Target{Tool: lc.tool.ID(), Account: lc.acc.Name}, req, approved{})
	if err != nil {
		return nil, fmt.Errorf("empaquetar %s: %w", lc.session.ID, err)
	}
	sha, size, err := h.d.Objects.SealFile(v.recipient, out, dir)
	if err != nil {
		return nil, fmt.Errorf("cifrar %s: %w", lc.session.ID, err)
	}
	return &preparedRev{lc: lc, stat: *st, object: sha, size: size, path: filepath.Join(dir, sha+".age"),
		project: hubProject(res.Preview.Plan.Project), title: lc.session.Label(),
		toolVersion: res.Preview.ToolVersion, withMemory: res.Bundle.Manifest.WithMemory}, nil
}

// importChat descifra el objeto (ya bajado y comprobado en dir) e instala
// el paquete con Sessions.ImportSessions.
func (h *Hub) importChat(ctx context.Context, v *view, obj, dir string, tg Target, req ImportRequest, c Confirmer) (*ImportResult, error) {
	plain := filepath.Join(dir, obj+BundleExt)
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
// más su subcarpeta (sin salir de la raíz).
func projectDest(root string, chat domain.HubProject) string {
	sub := path.Clean("/" + chat.Subdir)
	return filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(sub, "/")))
}
