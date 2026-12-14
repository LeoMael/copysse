package codex

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"copysse/internal/domain"
)

const (
	rateOld = `{"timestamp":"2026-12-02T03:50:00.000Z","type":"event_msg","payload":{"type":"token_count","rate_limits":` +
		`{"primary":{"used_percent":0.0,"window_minutes":300,"resets_at":1796196000},"plan_type":"plus"}}}`
	rateNew = `{"timestamp":"2026-12-02T03:56:23.910Z","type":"event_msg","payload":{"type":"token_count","rate_limits":` +
		`{"primary":{"used_percent":1.0,"window_minutes":300,"resets_at":1796196193},` +
		`"secondary":{"used_percent":36.0,"window_minutes":10080,"resets_at":1796412651},"plan_type":"plus"}}}`
	rateNull = `{"timestamp":"2026-12-03T00:00:00Z","type":"event_msg","payload":{"type":"token_count","rate_limits":null}}`
)

func writeRollout(t *testing.T, home, name string, mtime time.Time, lines ...string) {
	t.Helper()
	dir := filepath.Join(home, SessionsDir, "2026", "12", "02")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, name)
	var body []byte
	for _, l := range lines {
		body = append(append(body, l...), '\n')
	}
	if err := os.WriteFile(p, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, mtime, mtime); err != nil {
		t.Fatal(err)
	}
}

func TestUsageFromRollouts(t *testing.T) {
	home := t.TempDir()
	acc := domain.Account{Tool: domain.ToolCodex, Name: domain.DefaultAccount, Home: home}
	tool := &Tool{}
	if _, ok, err := tool.Usage(context.Background(), acc); ok || err != nil {
		t.Fatalf("sin rollouts: %v %v", ok, err)
	}
	base := time.Now().Add(-time.Hour)
	writeRollout(t, home, "rollout-2026-12-02T03-00-00-019ad000-0000-7000-8000-00000000000a.jsonl", base, `{"type":"session_meta"}`, rateOld, rateNew)
	// El más reciente aún no tiene límites: se mira el anterior.
	writeRollout(t, home, "rollout-2026-12-03T00-00-00-019ad000-0000-7000-8000-00000000000b.jsonl", base.Add(time.Minute), `{"type":"session_meta"}`, rateNull)
	u, ok, err := tool.Usage(context.Background(), acc)
	if err != nil || !ok {
		t.Fatalf("Usage = %+v %v %v", u, ok, err)
	}
	if u.Plan != "plus" || len(u.Windows) != 2 || u.ReadAt.Format(time.RFC3339) != "2026-12-02T03:56:23Z" {
		t.Fatalf("Usage = %+v", u)
	}
	p, s := u.Windows[0], u.Windows[1]
	if p.Kind != domain.UsageFiveHours || p.UsedPercent != 1 || p.ResetsAt.Unix() != 1796196193 {
		t.Errorf("5 h = %+v", p)
	}
	if s.Kind != domain.UsageWeek || s.UsedPercent != 36 || s.Minutes != 10080 {
		t.Errorf("semana = %+v", s)
	}
}

func TestUsageOtherWindow(t *testing.T) {
	w := (&rateWindow{UsedPercent: ptr(5.0), WindowMinutes: 60}).window()
	if w.Kind != domain.UsageOther || w.Minutes != 60 || !w.ResetsAt.IsZero() {
		t.Errorf("ventana de 60 min = %+v", w)
	}
}

func ptr[T any](v T) *T { return &v }
