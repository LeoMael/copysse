package handoff

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/ids"
)

// List son los traspasos que hay en el servidor, por id. El que no se puede
// leer (dañado, o de otra versión de copysse) va también, con Unreadable y lo
// que se entienda de él. Si de alguno no se sabe ni qué conversación es,
// además de la lista devuelve app.ErrHandoffUnreadable: quien vaya a borrar o
// a parar algo no puede saber que no es suyo.
func (s Space) List(hubDir string) ([]domain.HandoffHere, error) {
	dir, err := s.statesIn(hubDir)
	if err != nil || dir == "" {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []domain.HandoffHere
	var blind []string
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || domain.ValidHandoffID(id) != nil {
			continue
		}
		h, err := s.Load(hubDir, id)
		switch {
		case errors.Is(err, app.ErrHubMissing): // se borró mientras tanto
			continue
		case err != nil:
			h = loadLoose(filepath.Join(dir, e.Name()), id, err)
		}
		if h.Spec.Chat == "" || h.Spec.Tool == "" {
			blind = append(blind, filepath.Join(dir, e.Name()))
		}
		out = append(out, *h)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Spec.ID < out[j].Spec.ID })
	if len(blind) > 0 {
		return out, fmt.Errorf("%w ni se sabe de qué conversación es: %s (%s)", app.ErrHandoffUnreadable,
			strings.Join(blind, ", "), app.UnreadableFix)
	}
	return out, nil
}

// loadLoose es lo que se entiende de un estado que Load rechazó con why: solo
// lo que vale, campo a campo.
func loadLoose(p, id string, why error) *domain.HandoffHere {
	h := domain.HandoffHere{}
	if data, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(data, &h) // lo que no se entienda queda vacío
	}
	t := domain.HandoffThere{Tool: h.Spec.Tool, Work: h.Spec.Work, Tmux: h.Spec.Tmux, From: h.Spec.From, Unreadable: true}.Known()
	out := &domain.HandoffHere{Unreadable: fmt.Sprintf("%v (%s)", why, p), StartedAt: h.StartedAt, Cwd: h.Cwd, WorkDir: h.WorkDir}
	out.Spec = domain.HandoffSpec{ID: id, Tool: t.Tool, Work: t.Work, Tmux: t.Tmux, From: t.From}
	if ids.ValidUUID(h.Spec.Chat) {
		out.Spec.Chat = h.Spec.Chat
	}
	if domain.ValidAccountName(h.Spec.Account) == nil {
		out.Spec.Account = h.Spec.Account
	}
	return out
}
