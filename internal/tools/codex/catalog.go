package codex

import (
	"context"
	"errors"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/pathmap"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/text"
)

// Claves de domain.Session.Extra.
const (
	ExtraPath    = "path"    // ruta absoluta del rollout
	ExtraRelPath = "rel"     // ruta relativa a sessions/
	ExtraParent  = "parent"  // hilo padre (subagentes)
	ExtraSource  = "source"  // payload.source
	ExtraMetaID  = "meta_id" // payload.id de la cabecera
)

// ListSessions lee el catálogo de la cuenta. Por defecto omite archivadas y
// subagentes; sin All, solo las de q.Cwd. Los rollouts ilegibles se omiten
// con aviso.
func (t *Tool) ListSessions(ctx context.Context, acc domain.Account, q app.SessionQuery) ([]domain.Session, []domain.Warning, error) {
	all, warns, err := scanHome(acc.Home)
	if err != nil {
		return nil, nil, err
	}
	cwd := ""
	if !q.All && q.Cwd != "" {
		if cwd, err = sys.RealPath(q.Cwd); err != nil {
			return nil, nil, err
		}
	}
	var out []domain.Session
	for _, r := range all {
		if !wanted(r, q, cwd) {
			continue
		}
		out = append(out, toSession(r))
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
	}
	return out, warns, ctx.Err()
}

func wanted(r *rollout, q app.SessionQuery, cwd string) bool {
	if (r.Archived && !q.IncludeArchived) || (r.isSubagent() && !q.IncludeSubagents) {
		return false
	}
	return cwd == "" || pathmap.EqualPath(r.Cwd, cwd)
}

// FindSession busca un ID (UUID completo) en sessions/ y archived_sessions/.
// Puede devolver varias si el mismo ID está repetido.
func (t *Tool) FindSession(_ context.Context, acc domain.Account, id string) ([]domain.Session, error) {
	found, err := findRollouts(acc.Home, id)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Session, 0, len(found))
	for _, r := range found {
		out = append(out, toSession(r))
	}
	return out, nil
}

func findRollouts(home, id string) ([]*rollout, error) {
	if !IsSessionID(id) {
		return nil, errors.New("id de sesión de Codex no válido: " + text.Sanitize(id))
	}
	all, _, err := scanHome(home)
	if err != nil {
		return nil, err
	}
	return matchID(all, id), nil
}

func matchID(all []*rollout, id string) []*rollout {
	var out []*rollout
	for _, r := range all {
		if strings.EqualFold(r.ID, id) {
			out = append(out, r)
		}
	}
	return out
}

// toSession convierte un rollout en domain.Session.
func toSession(r *rollout) domain.Session {
	s := domain.Session{
		Tool: domain.ToolCodex, ID: r.ID, Title: r.Title, FirstPrompt: r.FirstPrompt,
		Cwd: r.Cwd, Size: r.Size, ModTime: r.ModTime, Archived: r.Archived,
		Extra: map[string]string{ExtraPath: r.Path, ExtraRelPath: r.RelPath},
	}
	if r.CLIVersion != "" {
		s.Versions = []string{r.CLIVersion}
	}
	for k, v := range map[string]string{ExtraParent: r.ParentID, ExtraSource: r.Source, ExtraMetaID: r.MetaID} {
		if v != "" {
			s.Extra[k] = v
		}
	}
	return s
}
