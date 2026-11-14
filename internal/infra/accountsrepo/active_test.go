package accountsrepo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
)

func TestRepoActive(t *testing.T) {
	home := sandbox(t)
	r := newRepo()
	w := domain.Account{Tool: domain.ToolClaude, Name: "w", Home: filepath.Join(home, ".claude-w")}
	if err := r.Save(ctx, w); err != nil {
		t.Fatal(err)
	}
	if err := r.SetActive(ctx, domain.ToolClaude, "nada"); err == nil {
		t.Fatal("SetActive de una cuenta sin registrar debería fallar")
	}
	if err := r.SetActive(ctx, domain.ToolClaude, "w"); err != nil {
		t.Fatal(err)
	}
	if a, ok, err := r.Get(ctx, domain.ToolClaude, "w"); err != nil || !ok || !a.Active {
		t.Fatalf("Get tras SetActive: %+v %v %v", a, ok, err)
	}
	l, _ := r.List(ctx, "")
	if len(l) != 1 || !l[0].Active {
		t.Fatalf("List: %+v", l)
	}
	p := filepath.Join(home, ".config", "copysse", "accounts.json")
	if b, _ := os.ReadFile(p); !strings.Contains(string(b), `"active": {`) {
		t.Fatalf("no se guardó la activa:\n%s", b)
	}
	// Volver a la principal la quita; borrar la cuenta también.
	if err := r.SetActive(ctx, domain.ToolClaude, domain.DefaultAccount); err != nil {
		t.Fatal(err)
	}
	if a, _, _ := r.Get(ctx, domain.ToolClaude, "w"); a.Active {
		t.Fatal("sigue activa tras volver a la principal")
	}
	_ = r.SetActive(ctx, domain.ToolClaude, "w")
	if err := r.Delete(ctx, domain.ToolClaude, "w"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); strings.Contains(string(b), `"active"`) {
		t.Fatalf("la activa sobrevivió a Delete:\n%s", b)
	}
}

// Una activa que no está registrada se ignora con aviso.
func TestRepoActiveInvalid(t *testing.T) {
	home := sandbox(t)
	p := filepath.Join(home, ".config", "copysse", "accounts.json")
	write(t, p, `{"accounts":[],"active":{"claude":"fantasma"}}`, 0o600)
	r := newRepo()
	ws, err := r.Warnings(ctx)
	if err != nil || len(ws) != 1 || !strings.Contains(ws[0], "fantasma") {
		t.Fatalf("avisos: %v %v", ws, err)
	}
}
