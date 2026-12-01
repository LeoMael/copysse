package handoff

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestSpaceListUnreadable (B1): un estado que no se puede leer sale como tal,
// con lo que se entienda de él; si no se sabe ni de qué conversación es, además
// es un error.
func TestSpaceListUnreadable(t *testing.T) {
	s := Space{Home: t.TempDir()}
	dir := filepath.Join(s.Home, ".copysse-hub", "handoffs")
	mustAll(t, os.MkdirAll(dir, 0o700))
	const good, newer, bad = "h-20261130-1200-aaaa", "h-20261130-1200-bbbb", "h-20261130-1200-cccc"
	const chat = "33333333-1b2c-4d3e-8f40-5a6b7c8d9e0f"
	state := func(id, extra string) {
		mustAll(t, os.WriteFile(filepath.Join(dir, id+".json"), []byte(`{"spec":{"format":1,"id":"`+id+`","tool":"claude","chat":"`+chat+
			`","account":"default","work":"web-0a1b2c","tmux":"copysse-claude-web-0a1b2c","snapshot":"git",`+
			`"commit":"0123456789012345678901234567890123456789"`+extra+`},"cwd":"/srv/x","started_at":"2026-11-30T12:00:00Z"}`), 0o600))
	}
	state(good, "")
	state(newer, `,"campo_de_v050":1`)
	list, err := s.List("")
	if err != nil || len(list) != 2 || list[0].Unreadable != "" || !strings.Contains(list[1].Unreadable, filepath.Join(dir, newer+".json")) {
		t.Fatalf("%+v %v", list, err)
	}
	if h := list[1]; h.Spec.ID != newer || h.Spec.Tool != domain.ToolClaude || h.Spec.Chat != chat || h.Spec.Work != "web-0a1b2c" || h.StartedAt.IsZero() {
		t.Fatalf("lo que se entiende: %+v", h)
	}
	for _, body := range []string{"{", "", `{"spec":{"id":"x","tool":"../x","chat":7,"work":"../../etc","tmux":"a;b","account":"-x"}}`, `[]`} {
		mustAll(t, os.WriteFile(filepath.Join(dir, bad+".json"), []byte(body), 0o600))
		list, err := s.List("")
		if !errors.Is(err, app.ErrHandoffUnreadable) || !errors.Is(err, app.ErrIntegrity) || !strings.Contains(err.Error(), filepath.Join(dir, bad+".json")) ||
			!strings.Contains(err.Error(), "borra ese archivo") || len(list) != 3 {
			t.Fatalf("%q: %+v %v", body, list, err)
		}
		if h := list[2]; h.Spec.ID != bad || h.Unreadable == "" || h.Spec.Tool != "" || h.Spec.Chat != "" || h.Spec.Work != "" || h.Spec.Tmux != "" ||
			h.Spec.Account != "" {
			t.Errorf("%q: %+v", body, h)
		}
	}
}
