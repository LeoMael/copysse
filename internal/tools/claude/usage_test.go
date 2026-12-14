package claude

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"copysse/internal/domain"
)

const usageFixture = `{"numStartups":3,"cachedUsageUtilization":{"fetchedAtMs":1797257546962,"accountUuid":"af2b",
"utilization":{"five_hour":{"utilization":2,"resets_at":"2026-12-14T18:29:59.834788+00:00"},
"seven_day":{"utilization":48,"resets_at":"2026-12-15T21:59:59.834806+00:00"},
"seven_day_opus":null,"seven_day_sonnet":{"utilization":10,"resets_at":null},"tangelo":{"utilization":99}}}}`

func TestUsageReadsCachedUtilization(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".claude.json"), []byte(usageFixture), 0o600); err != nil {
		t.Fatal(err)
	}
	tool := &Tool{goos: "linux", homeDir: func() (string, error) { return t.TempDir(), nil }}
	u, ok, err := tool.Usage(context.Background(), domain.Account{Tool: domain.ToolClaude, Name: "3", Home: dir})
	if err != nil || !ok {
		t.Fatalf("Usage = %+v, %v, %v", u, ok, err)
	}
	if u.Owner != "af2b" || u.ReadAt.UnixMilli() != 1797257546962 || len(u.Windows) != 3 {
		t.Fatalf("Usage = %+v", u)
	}
	w := u.Windows[0]
	want := time.Date(2026, 12, 14, 18, 29, 59, 834788000, time.UTC)
	if w.Kind != domain.UsageFiveHours || w.UsedPercent != 2 || !w.ResetsAt.Equal(want) || w.Minutes != 300 {
		t.Errorf("5 h = %+v", w)
	}
	if s := u.Windows[2]; s.Kind != domain.UsageWeek || s.Scope != "Sonnet" || !s.ResetsAt.IsZero() {
		t.Errorf("Sonnet = %+v", s)
	}
}

func TestUsageWithoutData(t *testing.T) {
	home := t.TempDir()
	tool := &Tool{goos: "linux", homeDir: func() (string, error) { return home, nil }}
	main := domain.Account{Tool: domain.ToolClaude, Name: domain.DefaultAccount, Home: filepath.Join(home, ".claude")}
	t.Setenv(EnvConfigDir, "")
	for name, body := range map[string]string{"sin archivo": "", "no es JSON": "{", "sin dato": `{"a":1}`} {
		if body != "" {
			if err := os.WriteFile(filepath.Join(home, ".claude.json"), []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if u, ok, err := tool.Usage(context.Background(), main); ok || err != nil {
			t.Errorf("%s: %+v %v %v", name, u, ok, err)
		}
	}
	// La principal lee ~/.claude.json aunque CLAUDE_CONFIG_DIR apunte a otra carpeta sin él.
	if err := os.WriteFile(filepath.Join(home, ".claude.json"), []byte(usageFixture), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnvConfigDir, t.TempDir())
	if _, ok, err := tool.Usage(context.Background(), main); !ok || err != nil {
		t.Errorf("principal con CLAUDE_CONFIG_DIR ajeno: %v %v", ok, err)
	}
}
