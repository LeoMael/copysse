package app

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"copysse/internal/domain"
)

// SkillsDeps son las dependencias de Skills; todas obligatorias salvo
// Bundles y Clock.
type SkillsDeps struct {
	Ext       *Extensions
	Hub       *Hub
	Admin     HubAdmin // crea el espacio de las extensiones en el servidor
	Trash     ExtTrash
	Favorites ExtFavorites
	Secrets   SecretScanner // tapa y cuenta posibles secretos
	// Bundles abre paquetes extrayéndolos dentro de dir (nil = los de Ext, en
	// la carpeta temporal): lo descifrado queda donde se barre si el proceso
	// muere a medias.
	Bundles func(dir string) BundleIO
	Clock   func() time.Time
}

// Skills gestiona las extensiones de este equipo (ver, papelera, favoritas)
// y las lleva y trae del espacio personal del servidor. Listar, comparar,
// copiar, exportar e importar son de Extensions. Se construye con NewSkills.
type Skills struct{ d SkillsDeps }

// NewSkills valida las dependencias.
func NewSkills(d SkillsDeps) (*Skills, error) {
	err := requireDeps("Skills", has("Ext", d.Ext != nil), has("Hub", d.Hub != nil), has("Admin", d.Admin != nil),
		has("Trash", d.Trash != nil), has("Favorites", d.Favorites != nil), has("Secrets", d.Secrets != nil))
	if err != nil {
		return nil, err
	}
	return &Skills{d: d}, nil
}

func (s *Skills) now() time.Time { return clockNow(s.d.Clock).UTC().Truncate(time.Second) }

func (s *Skills) bundles(dir string) BundleIO {
	if s.d.Bundles == nil {
		return s.d.Ext.d.Bundles
	}
	return s.d.Bundles(dir)
}

// ErrExtChanged: la extensión cambió (aquí o en el servidor) después de la
// vista previa; no se hizo nada con ella.
var ErrExtChanged = errors.New("la extensión cambió mientras tanto")

// ErrExtNotYours: no se puede borrar porque no es solo tuya (de un plugin, de
// la nube, del producto, de un proyecto o unas instrucciones).
var ErrExtNotYours = errors.New("esa extensión no se puede borrar")

// ExtPick elige extensiones de una cuenta: Refs, en la cuenta Target. Scope,
// si no es "", las limita a ese alcance (la misma skill puede estar en la
// cuenta y en el equipo).
type ExtPick struct {
	Target Target
	Refs   []domain.ExtRef
	Scope  domain.ExtScope
	// Project es la carpeta de un proyecto cuyas extensiones también se miran.
	Project string
}

// rows busca las filas de p en el inventario de su cuenta (también las que
// solo se muestran, para poder decir por qué no se hace nada con ellas).
func (s *Skills) rows(ctx context.Context, p ExtPick) (Tool, domain.Account, []domain.Extension, error) {
	e := s.d.Ext
	t, cat, err := port[ExtensionCatalog](e.d.Tools, p.Target.Tool, "listar extensiones")
	if err != nil {
		return nil, domain.Account{}, nil, err
	}
	acc, err := e.resolve(ctx, p.Target)
	if err != nil {
		return nil, acc, nil, err
	}
	acc.Tool = p.Target.Tool
	list, err := listWith(ctx, cat, acc, ExtQuery{Project: p.Project, IncludeInfoOnly: true})
	if err != nil {
		return nil, acc, nil, err
	}
	var rows []domain.Extension
	for _, x := range list.Items {
		if p.Scope == "" || x.Scope == p.Scope {
			rows = append(rows, x)
		}
	}
	var out []domain.Extension
	seen := map[string]bool{}
	for _, r := range p.Refs {
		x, err := matchRow(rows, r)
		if err != nil {
			return nil, acc, nil, err
		}
		if !seen[x.Path+"\x00"+x.Key] {
			seen[x.Path+"\x00"+x.Key] = true
			out = append(out, x)
		}
	}
	return t, acc, out, nil
}

// matchRow es matchRef con el error de una que está en la cuenta y en el
// equipo a la vez.
func matchRow(rows []domain.Extension, r domain.ExtRef) (domain.Extension, error) {
	scopes := map[domain.ExtScope]bool{}
	for _, x := range rows {
		if x.Key == r.Key() && x.Origin == domain.OriginUser {
			scopes[x.Scope] = true
		}
	}
	if scopes[domain.ScopeAccount] && scopes[domain.ScopeMachine] {
		return domain.Extension{}, usageHint(r.Key()+" está en la cuenta y también en el equipo: elige cuál",
			" (--scope account o --scope machine)")
	}
	return matchRef(rows, r)
}

// pathSegments son los segmentos de p bajo dir (nil si no está dentro).
func pathSegments(dir, p string) []string {
	rel, err := filepath.Rel(dir, p)
	if err != nil || !filepath.IsLocal(rel) || rel == "." {
		return nil
	}
	return strings.Split(filepath.ToSlash(rel), "/")
}

// removableAt dice si p está donde la herramienta guarda extensiones de ese
// tipo y alcance: es lo que autoriza a moverla o a devolverla.
func removableAt(roots []ExtRoot, kind domain.ExtKind, scope domain.ExtScope, p string) bool {
	if !filepath.IsAbs(p) || filepath.Clean(p) != p {
		return false
	}
	for _, r := range roots {
		if r.Kind != kind || r.Scope != scope {
			continue
		}
		segs := pathSegments(r.Dir, p)
		if len(segs) == 1 || len(segs) > 1 && r.Deep {
			return !strings.HasPrefix(segs[len(segs)-1], ".")
		}
	}
	return false
}
