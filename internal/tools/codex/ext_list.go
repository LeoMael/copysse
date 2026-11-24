package codex

import (
	"context"
	"sort"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// ListExtensions lista las skills, prompts y reglas de la cuenta (app.ExtensionCatalog).
//
// Lee solo las rutas de Codex, nunca busca SKILL.md por todo el disco:
// skills de la cuenta ($CODEX_HOME/skills, sin .system), skills compartidas
// (~/.agents/skills), skills del proyecto (<proy>/.agents/skills si q.Project
// no está vacío), prompts ($CODEX_HOME/prompts, primer nivel) y las reglas
// AGENTS.md y AGENTS.override.md. Codex no tiene agents. No hay filas
// informativas: IncludeInfoOnly no añade nada (los plugins llegan en la
// fase 3). Una carpeta ilegible no falla el listado: sale como aviso.
func (t *Tool) ListExtensions(ctx context.Context, acc domain.Account, q app.ExtQuery) (app.ExtList, error) {
	if err := checkAccountHome(acc); err != nil {
		return app.ExtList{}, err
	}
	var out app.ExtList
	if kindWanted(q, domain.ExtSkill) {
		if err := t.listSkills(ctx, acc, q, &out); err != nil {
			return app.ExtList{}, err
		}
	}
	if kindWanted(q, domain.ExtCommand) && originWanted(q, domain.OriginUser) {
		rows, warns, err := scanPrompts(acc)
		addRows(&out, rows, warns, err)
	}
	if kindWanted(q, domain.ExtRule) && originWanted(q, domain.OriginUser) {
		rows, warns := scanRules(acc)
		addRows(&out, rows, warns, nil)
	}
	sortExtensions(out.Items)
	return out, ctx.Err()
}

// listSkills añade las skills de cada carpeta que la consulta pide.
func (t *Tool) listSkills(ctx context.Context, acc domain.Account, q app.ExtQuery, out *app.ExtList) error {
	roots, err := t.skillRoots(acc, q.Project)
	if err != nil {
		return err
	}
	for _, r := range roots {
		if !originWanted(q, r.origin) {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		rows, warns, err := r.listSkills(ctx)
		addRows(out, rows, warns, err)
	}
	return nil
}

// skillRoots son las carpetas de skills que ve la cuenta, y las del
// proyecto si se indica.
func (t *Tool) skillRoots(acc domain.Account, project string) ([]skillRoot, error) {
	roots := []skillRoot{accountSkills(acc)}
	if m, err := t.machineSkills(); err == nil {
		roots = append(roots, m)
	}
	if project != "" {
		p, err := projectSkills(project)
		if err != nil {
			return nil, err
		}
		roots = append(roots, p)
	}
	return roots, nil
}

// listSkills lee todas las skills de la carpeta. Una skill ilegible se omite
// con aviso.
func (r skillRoot) listSkills(ctx context.Context) ([]loadedExt, []domain.Warning, error) {
	heads, warns, err := skillHeads(r.dir)
	if err != nil {
		return nil, nil, err
	}
	var out []loadedExt
	for _, h := range heads {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		l, err := r.loadSkill(h)
		if err != nil {
			warns = append(warns, warning(domain.WarnPartial, "%v", err))
			continue
		}
		warns = append(warns, l.warns...)
		out = append(out, l)
	}
	return out, warns, nil
}

// addRows suma filas y avisos; un error de leer una carpeta pasa a aviso.
func addRows(list *app.ExtList, rows []loadedExt, warns []domain.Warning, err error) {
	if err != nil {
		warns = append(warns, warning(domain.WarnPartial, "%v", err))
	}
	for _, r := range rows {
		list.Items = append(list.Items, r.ext)
	}
	list.Warnings = append(list.Warnings, warns...)
}

func kindWanted(q app.ExtQuery, k domain.ExtKind) bool { return extkit.Wanted(q.Kinds, k) }

func originWanted(q app.ExtQuery, o domain.ExtOrigin) bool { return extkit.Wanted(q.Origins, o) }

// sortExtensions ordena por clave, alcance y proyecto, para un resultado estable.
func sortExtensions(items []domain.Extension) {
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.Key != b.Key {
			return a.Key < b.Key
		}
		if a.Scope != b.Scope {
			return a.Scope < b.Scope
		}
		return a.Project < b.Project
	})
}
