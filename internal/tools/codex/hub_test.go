package codex

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/installer"
	"copysse/internal/infra/secretwrite"
)

// TestPlanFork: la rama abre con el id nuevo (nombre, session_meta e
// índice) y el original no cambia.
func TestPlanFork(t *testing.T) {
	base := env(t)
	home := filepath.Join(base, "codex")
	id := "019a0000-0000-7000-8000-000000000001"
	newID := "1b2c3d4e-0000-4000-8000-000000000002"
	p := filepath.Join(home, "sessions", "2026", "11", "07", "rollout-2026-11-07T17-47-02-"+id+".jsonl")
	write(t, p, rolloutNew(id, "/home/leo/web", "hola"))
	write(t, filepath.Join(home, IndexFile), `{"id":"`+id+`","thread_name":"Título","updated_at":"x"}`+"\n")
	acc := domain.Account{Tool: domain.ToolCodex, Name: domain.DefaultAccount, Home: home}
	tool := New(secretwrite.Writer{})
	ctx := context.Background()
	log, err := tool.SessionLog(ctx, acc, id)
	if err != nil || log != p {
		t.Fatalf("SessionLog: %s %v", log, err)
	}
	before := read(t, p)
	plan, err := tool.PlanFork(ctx, acc, id, strings.ToUpper(newID))
	if err != nil || plan.NewID != newID {
		t.Fatalf("PlanFork: %v", err)
	}
	if _, err := (installer.Installer{}).Apply(ctx, plan.Install, fsplan.ApplyOptions{BackupRoot: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	if read(t, p) != before {
		t.Fatal("el original cambió")
	}
	branch, err := tool.SessionLog(ctx, acc, newID)
	if err != nil || !strings.Contains(read(t, branch), `"id":"`+newID+`"`) {
		t.Fatalf("rama: %v", err)
	}
	if idx := read(t, filepath.Join(home, IndexFile)); !strings.Contains(idx, newID) || !strings.Contains(idx, "Título") {
		t.Fatalf("índice: %s", idx)
	}
	if _, err := tool.PlanFork(ctx, acc, id, "no-uuid"); err == nil {
		t.Fatal("id de rama no válido")
	}
	if _, err := tool.SessionLog(ctx, acc, "019a0000-0000-7000-8000-00000000000f"); err == nil {
		t.Fatal("no existe")
	}
}
