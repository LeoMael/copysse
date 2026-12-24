package desktop

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Gestión → Skills (docs/DISENO_v0.4.0.md §4): consultas. Las operaciones
// están en bindings_ext_ops.go.

// ExtList son las extensiones de todas las herramientas y cuentas (y las del
// proyecto, si se da). Lo que comparten todas las cuentas sale una vez. Una
// cuenta que no se puede leer es un aviso y las demás salen igual.
func (a *API) ExtList(project string) (ExtInventory, error) {
	q := app.ExtQuery{IncludeInfoOnly: true}
	if project != "" {
		real, err := a.d.RealPath(project)
		if err != nil {
			return ExtInventory{}, userError(err)
		}
		q.Project = real
	}
	targets, err := a.extTargets("")
	if err != nil {
		return ExtInventory{}, userError(err)
	}
	fav := a.favorites()
	out := ExtInventory{Items: []ExtItem{}, Accounts: []ExtAccount{}, Warnings: []Line{}}
	seen := map[string]bool{}
	for _, tg := range targets {
		list, err := a.d.Manage.Extensions.List(a.base, tg, q)
		if err != nil {
			out.Warnings = append(out.Warnings, warnLine(fmt.Sprintf("no se pudo leer %s (%s): %s", tg.Tool, tg.Account, userMessage(err))))
			continue
		}
		out.Accounts = append(out.Accounts, ExtAccount{Tool: string(tg.Tool), Account: san(tg.Account)})
		out.Warnings = append(out.Warnings, lines(present.ExtWarnings(list.Warnings))...)
		out.Items = append(out.Items, newItems(list, tg, fav, seen)...)
	}
	return out, nil
}

// newItems son las de list que aún no salieron por otra cuenta.
func newItems(list app.ExtList, tg app.Target, fav favorites, seen map[string]bool) []ExtItem {
	var out []ExtItem
	for _, x := range list.Items {
		if x.Scope == domain.ScopeAccount && x.Account == "" {
			x.Account = tg.Account
		}
		it := extItemOf(x, fav)
		if it.Scope != string(domain.ScopeAccount) {
			id := strings.Join([]string{it.Tool, it.Scope, it.Origin, it.Project, it.Key, it.Path}, "\x00")
			if seen[id] {
				continue
			}
			seen[id], it.Account = true, ""
		}
		out = append(out, it)
	}
	return out
}

func warnLine(s string) Line { return Line{Kind: kindName(present.KindWarn), Text: san(s)} }

// extTargets son todas las cuentas de las herramientas con extensiones (o
// solo las de tool).
func (a *API) extTargets(tool string) ([]app.Target, error) {
	var out []app.Target
	for _, t := range a.d.Tools.All() {
		if _, ok := app.As[app.ExtensionCatalog](t); !ok || tool != "" && string(t.ID()) != tool {
			continue
		}
		accs, err := a.d.Resolver.ListAccounts(a.base, t.ID())
		if err != nil {
			return nil, err
		}
		for _, acc := range accs {
			out = append(out, target(string(t.ID()), acc.Name))
		}
	}
	return out, nil
}

// favorites son las claves de las favoritas; si no se pueden leer, ninguna
// (lo dice ExtFavorites).
func (a *API) favorites() favorites {
	refs, err := a.d.Manage.Skills.FavoriteList(a.base)
	if err != nil {
		return nil
	}
	out := favorites{}
	for _, r := range refs {
		out[r.Key()] = true
	}
	return out
}

// ExtMatrix compara las cuentas de tool ("" = de todas las herramientas).
func (a *API) ExtMatrix(tool string) (ExtMatrix, error) {
	targets, err := a.extTargets(tool)
	if err != nil {
		return ExtMatrix{}, userError(err)
	}
	if len(targets) == 0 {
		return ExtMatrix{Columns: []ExtColumn{}, Rows: []ExtMatrixRow{}, Warnings: []Line{}}, nil
	}
	m, err := a.d.Manage.Extensions.Matrix(a.base, targets, app.ExtQuery{})
	if err != nil {
		return ExtMatrix{}, userError(err)
	}
	return extMatrixOf(m, a.favorites()), nil
}

// ExtShow son los datos, los archivos y el contenido de una extensión (file
// "" = el principal).
func (a *API) ExtShow(ref ExtRef, file string) (ExtDetail, error) {
	d, err := a.d.Manage.Skills.Show(a.base, app.ExtShowRequest{Pick: extPick(ref), File: file})
	if err != nil {
		return ExtDetail{}, userError(err)
	}
	return extDetailOf(d), nil
}

// ExtTrash es la papelera de extensiones (mirarla no borra nada).
func (a *API) ExtTrash() (ExtTrash, error) {
	l, err := a.d.Manage.Skills.TrashList(a.base)
	if err != nil {
		return ExtTrash{}, userError(err)
	}
	return extTrashOf(l), nil
}

// ExtFavorites son las favoritas de este equipo.
func (a *API) ExtFavorites() ([]ExtFavorite, error) {
	refs, err := a.d.Manage.Skills.FavoriteList(a.base)
	if err != nil {
		return nil, userError(err)
	}
	return favoritesOf(refs), nil
}

// ExtFavoriteSet marca o desmarca una favorita y devuelve las que hay.
// Repetirlo no es un error.
func (a *API) ExtFavoriteSet(kind, name string, on bool) ([]ExtFavorite, error) {
	ref := domain.ExtRef{Kind: domain.ExtKind(kind), Name: name}
	if !on && !a.favorites()[ref.Key()] {
		return a.ExtFavorites()
	}
	set := a.d.Manage.Skills.FavoriteRemove
	if on {
		set = a.d.Manage.Skills.FavoriteAdd
	}
	refs, err := set(a.base, []domain.ExtRef{ref})
	if err != nil {
		return nil, userError(err)
	}
	return favoritesOf(refs), nil
}

// ExtRemoteList son las extensiones de un workspace del servidor
// ("" = el de por defecto).
func (a *API) ExtRemoteList(server, space string) (RemoteExtList, error) {
	l, err := a.d.Manage.Skills.RemoteList(a.base, extHub(server, space))
	if err != nil {
		return RemoteExtList{}, userError(err)
	}
	return RemoteExtList{Server: san(l.Server), Size: l.Size, Exts: remoteExtsOf(l.Exts, a.favorites())}, nil
}

// ExtRemoteShow enseña una extensión del servidor (RemoteExt.Ref): se baja y
// se descifra en una carpeta temporal que se borra.
func (a *API) ExtRemoteShow(server, space, ref, file string) (ExtDetail, error) {
	if ref == "" {
		return ExtDetail{}, errors.New("elige la extensión")
	}
	d, err := a.d.Manage.Skills.RemoteShow(a.base, extHub(server, space), ref, file)
	if err != nil {
		return ExtDetail{}, userError(err)
	}
	return extDetailOf(d), nil
}

// ExtInspect enseña qué trae un archivo de extensiones y qué ejecuta, sin
// instalar nada; index es la que se ve entera (0 = ninguna, salvo que solo
// traiga una) y file, uno de sus archivos ("" = el principal).
func (a *API) ExtInspect(path string, index int, file string) (ExtBundle, error) {
	if path == "" {
		return ExtBundle{}, errors.New("elige un archivo .copysse de extensiones")
	}
	req := app.ExtInspectRequest{Path: path, File: file}
	if index > 0 {
		req.Ref = strconv.Itoa(index)
	}
	b, err := a.d.Manage.Skills.Inspect(a.base, req)
	if err != nil {
		return ExtBundle{}, userError(err)
	}
	return extBundleOf(b), nil
}

// DefaultExtExportPath es el archivo que se propone al guardar extensiones.
func (a *API) DefaultExtExportPath(tool string) (string, error) {
	home, err := a.d.HomeDir()
	if err != nil {
		return "", userError(err)
	}
	return filepath.Join(home, app.DefaultExtBundleName(domain.ToolID(tool), a.d.Clock())), nil
}

func extHub(server, space string) app.HubTarget {
	return app.HubTarget{Server: strings.TrimSpace(server), Workspace: space}
}

func extRef(r ExtRef) domain.ExtRef {
	return domain.ExtRef{Kind: domain.ExtKind(r.Kind), Name: r.Name, Origin: domain.ExtOrigin(r.Origin), Project: r.Project,
		Scope: domain.ExtScope(r.Scope)}
}

func extPick(refs ...ExtRef) app.ExtPick {
	first := refs[0]
	p := app.ExtPick{Target: target(first.Tool, first.Account), Scope: domain.ExtScope(first.Scope), Project: first.Project}
	for _, r := range refs {
		p.Refs = append(p.Refs, extRef(r))
	}
	return p
}
