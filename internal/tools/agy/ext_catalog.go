package agy

// app.ExtensionCatalog y app.ExtensionReader de agy: solo lectura.

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

var (
	_ app.ExtensionCatalog = (*Tool)(nil)
	_ app.ExtensionReader  = (*Tool)(nil)
)

// ErrExtNotFound indica que la extensión pedida no existe en agy.
var ErrExtNotFound = errors.New("no existe esa extensión en agy")

// ListExtensions lista las skills, reglas y agentes de usuario de agy (todas
// de alcance machine) y, si q.Project no está vacío, las skills de ese
// proyecto. Una extensión mal formada sale con un aviso (agy la descartaría).
// No hay filas informativas: lo que no es del usuario (builtin, plugins) no se
// lista.
func (t *Tool) ListExtensions(ctx context.Context, acc domain.Account, q app.ExtQuery) (app.ExtList, error) {
	r, err := t.extRoots(acc)
	if err != nil {
		return app.ExtList{}, err
	}
	sc := scanExtensions(r, queryProjects(q.Project))
	out := app.ExtList{Warnings: sc.warns}
	for _, e := range sc.entries {
		if err := ctx.Err(); err != nil {
			return app.ExtList{}, fmt.Errorf("listar extensiones de agy: %w", err)
		}
		if !wanted(q, e) {
			continue
		}
		p, warns, err := loadEntry(e)
		if err != nil {
			out.Warnings = append(out.Warnings, domain.Warning{Code: domain.WarnPartial, Text: "se omite: " + err.Error()})
			continue
		}
		out.Items = append(out.Items, p.Ext)
		if !acc.IsMain() {
			isolateExtension(&out.Items[len(out.Items)-1], acc)
		}
		out.Warnings = append(out.Warnings, warns...)
	}
	sortExtensions(out.Items)
	return out, nil
}

// ReadExtensions lee las extensiones pedidas en forma canónica. Una skill es
// su árbol entero; una regla o un agente, su único .md.
func (t *Tool) ReadExtensions(ctx context.Context, acc domain.Account, refs []domain.ExtRef) ([]domain.ExtPayload, []domain.Warning, error) {
	r, err := t.extRoots(acc)
	if err != nil {
		return nil, nil, err
	}
	projects := make([]string, 0, len(refs))
	for _, ref := range refs {
		projects = append(projects, ref.Project)
	}
	sc := scanExtensions(r, queryProjects(projects...))
	var out []domain.ExtPayload
	var warns []domain.Warning
	for _, ref := range refs {
		if err := ctx.Err(); err != nil {
			return nil, nil, fmt.Errorf("leer extensiones de agy: %w", err)
		}
		e, ok := findEntry(sc.entries, ref)
		if !ok || !scopeMatches(ref, acc) {
			return nil, nil, fmt.Errorf("%w: %s", ErrExtNotFound, ref.Key())
		}
		p, w, err := loadEntry(e)
		if err != nil {
			return nil, nil, err
		}
		out = append(out, p)
		if !acc.IsMain() {
			isolateExtension(&out[len(out)-1].Ext, acc)
		}
		warns = append(warns, w...)
	}
	return out, warns, nil
}

// scopeMatches: lo del usuario es del equipo en la cuenta principal y de la
// cuenta en las adicionales.
func scopeMatches(ref domain.ExtRef, acc domain.Account) bool {
	switch {
	case ref.Scope == "":
		return true
	case ref.Origin == domain.OriginProject:
		return ref.Scope == domain.ScopeProject
	case acc.IsMain():
		return ref.Scope == domain.ScopeMachine
	}
	return ref.Scope == domain.ScopeAccount
}

func isolateExtension(e *domain.Extension, acc domain.Account) {
	if e.Scope == domain.ScopeMachine {
		e.Scope, e.Account = domain.ScopeAccount, acc.Name
	}
	w := e.Warnings[:0]
	for _, warning := range e.Warnings {
		if warning.Code != domain.WarnShared {
			w = append(w, warning)
		}
	}
	e.Warnings = w
}

// findEntry busca la entrada que corresponde a la referencia (origen
// "user" si no se indica).
func findEntry(entries []extEntry, ref domain.ExtRef) (extEntry, bool) {
	origin := ref.Origin
	if origin == "" {
		origin = domain.OriginUser
	}
	project := ""
	if origin == domain.OriginProject {
		project = cleanProject(ref.Project)
	}
	key := ref.Key()
	if ref.Kind == domain.ExtRule && domain.NormalizeExtName(ref.Name) == "gemini.md" {
		key = domain.ExtKey(domain.ExtRule, domain.ExtNameInstructions) // nombre antiguo
	}
	for _, e := range entries {
		if e.key() == key && e.origin == origin && e.project == project {
			return e, true
		}
	}
	return extEntry{}, false
}

// queryProjects limpia y filtra las carpetas de proyecto (sin vacías ni
// repetidas).
func queryProjects(ps ...string) []string {
	var out []string
	seen := map[string]bool{}
	for _, p := range ps {
		if c := cleanProject(p); c != "" && !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

func cleanProject(p string) string {
	if p == "" {
		return ""
	}
	return filepath.Clean(p)
}

// wanted aplica los filtros de tipo y de origen de la consulta.
func wanted(q app.ExtQuery, e extEntry) bool {
	return extkit.Wanted(q.Kinds, e.kind) && extkit.Wanted(q.Origins, e.origin)
}

// sortExtensions ordena por tipo, origen y nombre.
func sortExtensions(items []domain.Extension) {
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		if a.Origin != b.Origin {
			return a.Origin < b.Origin
		}
		if a.Key != b.Key {
			return a.Key < b.Key
		}
		return a.Project < b.Project
	})
}
