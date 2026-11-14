package opencode

// app.SessionCatalog sobre `opencode session list` (solo lectura).

import (
	"context"
	"sort"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// ListSessions lista las sesiones con `opencode session list`, ejecutado en
// q.Cwd. opencode no tiene un listado global: con q.All (o sin Cwd) se
// listan las del proyecto de la carpeta actual del proceso. acc no se usa:
// opencode no tiene carpetas por cuenta (Layout nil).
// No hay avisos: opencode da el listado entero o falla.
func (t *Tool) ListSessions(ctx context.Context, _ domain.Account, q app.SessionQuery) ([]domain.Session, []domain.Warning, error) {
	dir := q.Cwd
	if q.All {
		dir = ""
	}
	list, err := t.Client.ListSessions(ctx, dir, q.Limit)
	if err != nil {
		return nil, nil, err
	}
	out := make([]domain.Session, 0, len(list))
	for _, s := range list {
		out = append(out, toDomain(s))
	}
	sortSessions(out)
	return out, nil, nil
}

// FindSession busca id entre las sesiones del proyecto de la carpeta actual
// (la única vista que da opencode). PlanExport no depende de esto: exporta
// cualquier ID que opencode conozca.
func (t *Tool) FindSession(ctx context.Context, acc domain.Account, id string) ([]domain.Session, error) {
	if !ValidSessionID(id) {
		return nil, nil
	}
	all, _, err := t.ListSessions(ctx, acc, app.SessionQuery{All: true})
	if err != nil {
		return nil, err
	}
	var out []domain.Session
	for _, s := range all {
		if s.ID == id {
			out = append(out, s)
		}
	}
	return out, nil
}

// toDomain convierte una sesión de opencode en domain.Session.
func toDomain(s Session) domain.Session {
	d := domain.Session{Tool: domain.ToolOpenCode, ID: s.ID, Title: s.Title, Cwd: s.Directory, ModTime: s.Updated}
	if d.ModTime.IsZero() {
		d.ModTime = s.Created
	}
	if s.ProjectID != "" {
		d.Extra = map[string]string{"project_id": s.ProjectID}
	}
	return d
}

// sortSessions ordena de la más reciente a la más antigua (el ID desempata).
func sortSessions(ss []domain.Session) {
	sort.SliceStable(ss, func(i, j int) bool {
		if !ss[i].ModTime.Equal(ss[j].ModTime) {
			return ss[i].ModTime.After(ss[j].ModTime)
		}
		return ss[i].ID < ss[j].ID
	})
}
