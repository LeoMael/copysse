package accountsrepo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
)

// El email se guarda, se lee y sobrevive a Save sin email; la principal se
// registra al guardarlo; los no válidos no se guardan ni se leen.
func TestRepoEmailRoundTrip(t *testing.T) {
	home := sandbox(t)
	r := newRepo()
	p := filepath.Join(home, ".config", "copysse", "accounts.json")
	if err := r.SetEmail(ctx, domain.ToolClaude, "", "ana@example.com"); err != nil {
		t.Fatal(err)
	}
	if a, ok, err := r.Get(ctx, domain.ToolClaude, domain.DefaultAccount); err != nil || !ok || a.Email != "ana@example.com" ||
		a.Command != "claude" || a.AuthMode != domain.AuthNone {
		t.Fatalf("principal: %+v %v %v", a, ok, err)
	}
	if err := r.Save(ctx, domain.Account{Tool: domain.ToolClaude, Name: "w", Home: "/w"}); err != nil {
		t.Fatal(err)
	}
	if err := r.SetEmail(ctx, domain.ToolClaude, "w", " luis@example.com "); err != nil {
		t.Fatal(err)
	}
	// Save sin email (p. ej. al guardar el modo) conserva el conocido.
	if err := r.Save(ctx, domain.Account{Tool: domain.ToolClaude, Name: "w", Home: "/w", AuthMode: domain.AuthToken}); err != nil {
		t.Fatal(err)
	}
	l, err := r.List(ctx, domain.ToolClaude)
	if err != nil || len(l) != 2 || l[0].Email != "ana@example.com" || l[1].Email != "luis@example.com" || l[1].AuthMode != domain.AuthToken {
		t.Fatalf("List = %+v %v", l, err)
	}
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), `"email": "luis@example.com"`) {
		t.Fatalf("sin email en el archivo:\n%s", b)
	}
	for _, bad := range []string{" ", "sin-arroba", "a@b@c", "a b@c", "a\x1b[31m@c", "@c", strings.Repeat("a", 250) + "@b.cd"} {
		if err := r.SetEmail(ctx, domain.ToolClaude, "w", bad); err == nil {
			t.Errorf("SetEmail(%q) aceptado", bad)
		}
	}
	if err := r.SetEmail(ctx, domain.ToolClaude, "nadie", "x@y.z"); err == nil {
		t.Error("SetEmail de una cuenta sin registrar")
	}
	if a, _, _ := r.Get(ctx, domain.ToolClaude, "w"); a.Email != "luis@example.com" {
		t.Fatalf("el email cambió tras los rechazos: %+v", a)
	} // "" lo borra; en una cuenta sin registrar no hace nada.
	if err := r.SetEmail(ctx, domain.ToolClaude, "w", ""); err != nil {
		t.Fatal(err)
	}
	if a, _, _ := r.Get(ctx, domain.ToolClaude, "w"); a.Email != "" {
		t.Fatalf("no se borró: %+v", a)
	}
	if b, _ := os.ReadFile(p); strings.Contains(string(b), "luis@") {
		t.Fatalf("sigue en el archivo:\n%s", b)
	}
	if err := r.SetEmail(ctx, domain.ToolCodex, "", ""); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := r.Get(ctx, domain.ToolCodex, domain.DefaultAccount); ok {
		t.Fatal("borrar registró la principal de codex")
	}
}

// Un email no válido en el archivo (editado a mano) se ignora con aviso,
// sin perder la cuenta.
func TestRepoEmailInvalidInFile(t *testing.T) {
	home := sandbox(t)
	p := filepath.Join(home, ".config", "copysse", "accounts.json")
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	data := `{"accounts":[{"tool":"claude","name":"w","config_dir":"/w","command":"cw","email":"mal\u001b[2J@x"}]}`
	if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	r := newRepo()
	a, ok, err := r.Get(ctx, domain.ToolClaude, "w")
	if err != nil || !ok || a.Email != "" {
		t.Fatalf("Get = %+v %v %v", a, ok, err)
	}
	if ws, _ := r.Warnings(ctx); len(ws) != 1 || !strings.Contains(ws[0], "email no válido") {
		t.Fatalf("avisos = %q", ws)
	}
}
