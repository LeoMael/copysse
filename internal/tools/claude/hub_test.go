package claude

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/installer"
)

// TestPlanFork: la rama abre con el id nuevo (también en la carpeta
// hermana) y el original no cambia.
func TestPlanFork(t *testing.T) {
	base := isolate(t)
	home := filepath.Join(base, "claude")
	id := "11111111-2222-4333-8444-555555555555"
	newID := "99999999-2222-4333-8444-555555555555"
	dir := filepath.Join(home, "projects", "-repo")
	mkdir(t, filepath.Join(dir, id, "subagents"))
	line := `{"type":"user","cwd":"/repo","sessionId":"` + id + `","message":{"content":"hola"}}` + "\n"
	p := filepath.Join(dir, id+".jsonl")
	for _, f := range []string{p, filepath.Join(dir, id, "subagents", "a.jsonl")} {
		if err := os.WriteFile(f, []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	acc := domain.Account{Tool: domain.ToolClaude, Name: domain.DefaultAccount, Home: home}
	tool := newTestTool(t, nil)
	ctx := context.Background()
	if log, err := tool.SessionLog(ctx, acc, id); err != nil || log != p {
		t.Fatalf("SessionLog: %s %v", log, err)
	}
	plan, err := tool.PlanFork(ctx, acc, id, newID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (installer.Installer{}).Apply(ctx, plan.Install, fsplan.ApplyOptions{BackupRoot: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != line {
		t.Fatal("el original cambió")
	}
	for _, f := range []string{filepath.Join(dir, newID+".jsonl"), filepath.Join(dir, newID, "subagents", "a.jsonl")} {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), newID) || strings.Contains(string(b), id) {
			t.Fatalf("%s: %s %v", f, b, err)
		}
	}
	if _, err := tool.PlanFork(ctx, acc, id, "x"); err == nil {
		t.Fatal("id no válido")
	}
	if _, err := tool.SessionLog(ctx, acc, "00000000-2222-4333-8444-555555555555"); err == nil {
		t.Fatal("no existe")
	}
}
