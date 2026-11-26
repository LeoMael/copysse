package claude

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// Claves de domain.Session.Extra que rellena este adaptador.
const (
	ExtraProjectDir  = "project_dir"           // nombre de la carpeta en projects/
	ExtraLastPrompt  = "last_prompt"           // último mensaje del usuario
	ExtraAccountUUID = domain.ExtraAccountUUID // cuenta de claude.ai que la escribió
	ExtraBadLines    = "bad_lines"             // líneas ilegibles (si hay)
)

// ListSessions lista las sesiones del proyecto q.Cwd o, con q.All, de todos.
// Lo que no se puede leer se omite con aviso.
func (t *Tool) ListSessions(ctx context.Context, acc domain.Account, q app.SessionQuery) ([]domain.Session, []domain.Warning, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	dir := ""
	if !q.All {
		var err error
		if dir, err = cwdProjectDir(acc.Home, q.Cwd); errors.Is(err, errNoProjectDir) {
			return nil, nil, nil
		} else if err != nil {
			return nil, nil, err
		}
	}
	list, warns, err := listSessions(acc.Home, dir)
	if err != nil {
		return nil, nil, fmt.Errorf("leer las sesiones de %s: %w", acc.Home, err)
	}
	if q.Limit > 0 && len(list) > q.Limit {
		list = list[:q.Limit]
	}
	return toDomainAll(list), warns, nil
}

// FindSession devuelve las sesiones con ese ID (puede haber en varios proyectos).
func (t *Tool) FindSession(ctx context.Context, acc domain.Account, id string) ([]domain.Session, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	list, err := findSessions(acc.Home, id)
	if err != nil {
		return nil, err
	}
	return toDomainAll(list), nil
}

// cwdProjectDir es el nombre de la carpeta de proyecto de cwd (ruta física).
func cwdProjectDir(home, cwd string) (string, error) {
	if cwd == "" {
		return "", errors.New("indica la carpeta del proyecto")
	}
	real, err := sys.RealPath(cwd)
	if err != nil {
		return "", err
	}
	return projectDirName(home, real)
}

func toDomainAll(list []*session) []domain.Session {
	out := make([]domain.Session, 0, len(list))
	for _, s := range list {
		out = append(out, toDomain(s))
	}
	return out
}

// toDomain convierte una sesión leída en domain.Session. Cwd es la carpeta
// de lanzamiento o, si no se dedujo, el primer cwd de la sesión.
func toDomain(s *session) domain.Session {
	cwd := s.LaunchCwd
	if cwd == "" && len(s.Cwds) > 0 {
		cwd = s.Cwds[0]
	}
	extra := map[string]string{ExtraProjectDir: s.ProjectDir}
	setIf(extra, ExtraLastPrompt, s.LastPrompt)
	setIf(extra, ExtraAccountUUID, s.AccountUUID)
	if s.BadLines > 0 {
		extra[ExtraBadLines] = strconv.Itoa(s.BadLines)
	}
	return domain.Session{
		Tool: domain.ToolClaude, ID: s.ID, Title: s.Title, FirstPrompt: s.FirstPrompt, Cwd: cwd,
		Versions: append([]string(nil), s.Versions...), Size: s.Size, ModTime: s.ModTime,
		Running: s.Running, Extra: extra,
	}
}

func setIf(m map[string]string, k, v string) {
	if v != "" {
		m[k] = v
	}
}
