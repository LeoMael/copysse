package secret

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"copysse/internal/domain"
)

func TestTokenRoundTripAndPerms(t *testing.T) {
	home := isolate(t)
	ctx := context.Background()
	s := TokenStore{}
	if _, err := s.Token(ctx, domain.ToolClaude, "x"); !errors.Is(err, ErrNoToken) {
		t.Fatalf("sin token: %v", err)
	}
	if ok, err := s.HasToken(ctx, domain.ToolClaude, ""); ok || err != nil {
		t.Fatalf("HasToken sin token: %v %v", ok, err)
	}
	if err := s.SetToken(ctx, domain.ToolClaude, "", "  sk-ant-oat01-prueba \n"); err != nil {
		t.Fatal(err)
	}
	got, err := s.Token(ctx, domain.ToolClaude, "default")
	if err != nil || got != "sk-ant-oat01-prueba" {
		t.Fatalf("Token = %q, %v", got, err)
	}
	if ok, _ := s.HasToken(ctx, domain.ToolClaude, "default"); !ok {
		t.Fatal("HasToken = false")
	}
	p, _ := s.Path(domain.ToolClaude, "")
	if runtime.GOOS != "windows" {
		if p != filepath.Join(home, ".config", "copysse", "tokens", "claude-default") {
			t.Errorf("ruta: %s", p)
		}
		if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
			t.Errorf("permisos del archivo: %o", fi.Mode().Perm())
		}
		if di, _ := os.Stat(filepath.Dir(p)); di.Mode().Perm() != 0o700 {
			t.Errorf("permisos de la carpeta: %o", di.Mode().Perm())
		}
	}
	// El mismo token: sin respaldo.
	if bk, err := s.ReplaceToken(ctx, domain.ToolClaude, "", "sk-ant-oat01-prueba"); err != nil || bk != "" {
		t.Fatalf("mismo token: %q %v", bk, err)
	}
	// Otro token: se respalda el anterior y no quedan temporales.
	bk, err := s.ReplaceToken(ctx, domain.ToolClaude, "", "otro")
	if err != nil || bk == "" {
		t.Fatalf("reemplazo: %q %v", bk, err)
	}
	if b, _ := os.ReadFile(bk); string(b) != "sk-ant-oat01-prueba\n" {
		t.Errorf("respaldo: %q", b)
	}
	if ents, _ := os.ReadDir(filepath.Dir(p)); len(ents) != 1 {
		t.Errorf("quedaron temporales: %v", ents)
	}
	if got, _ := s.Token(ctx, domain.ToolClaude, ""); got != "otro" {
		t.Errorf("tras reescribir: %q", got)
	}
	if err := s.DeleteToken(ctx, domain.ToolClaude, ""); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteToken(ctx, domain.ToolClaude, ""); !errors.Is(err, ErrNoToken) {
		t.Errorf("borrar dos veces: %v", err)
	}
}

func TestTokenRejects(t *testing.T) {
	isolate(t)
	ctx := context.Background()
	s := TokenStore{Dir: t.TempDir()}
	for _, bad := range []string{"", "   ", "a\nb", "a\x00b"} {
		if err := s.SetToken(ctx, domain.ToolClaude, "", bad); err == nil {
			t.Errorf("SetToken(%q): se esperaba error", bad)
		}
	}
	for _, acc := range []string{"../x", "a/b", `a\b`, "..", "Mal"} {
		if _, err := s.Path(domain.ToolClaude, acc); err == nil {
			t.Errorf("Path(%q): se esperaba error", acc)
		}
	}
	if _, err := s.Path("../vim", "x"); err == nil {
		t.Error("identificador de herramienta mal formado aceptado")
	}
	if p, err := s.Path(domain.ToolCodex, "trabajo"); err != nil || p != filepath.Join(s.Dir, "codex-trabajo") {
		t.Errorf("codex: %s %v", p, err)
	}
	// Archivo con solo espacios: hay archivo pero no token.
	p, _ := s.Path(domain.ToolClaude, "vacio")
	os.WriteFile(p, []byte(" \n"), 0o600)
	if _, err := s.Token(ctx, domain.ToolClaude, "vacio"); !errors.Is(err, ErrNoToken) {
		t.Errorf("token vacío: %v", err)
	}
}

func TestIcaclsArgs(t *testing.T) {
	got := icaclsArgs(`C:\Users\Ana María\AppData\Roaming\copysse\tokens\claude-x`, "*S-1-5-21-1-2-3-1001", false)
	want := []string{`C:\Users\Ana María\AppData\Roaming\copysse\tokens\claude-x`, "/inheritance:r", "/grant:r", "*S-1-5-21-1-2-3-1001:F"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("archivo: %q", got)
	}
	got = icaclsArgs(`C:\t`, `DOM\ana`, true)
	want = []string{`C:\t`, "/inheritance:r", "/grant:r", `DOM\ana:(OI)(CI)F`}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("carpeta: %q", got)
	}
}

func TestOnlyCurrentUser(t *testing.T) {
	isolate(t)
	s := TokenStore{}
	if err := s.SetToken(context.Background(), domain.ToolClaude, "y", "sk-prueba"); err != nil {
		t.Fatal(err)
	}
	p, _ := s.Path(domain.ToolClaude, "y")
	for _, f := range []string{p, filepath.Dir(p)} {
		if ok, err := OnlyCurrentUser(f); !ok || err != nil {
			t.Errorf("%s: %v %v", f, ok, err)
		}
	}
	if runtime.GOOS != "windows" {
		os.Chmod(p, 0o644)
		if ok, _ := OnlyCurrentUser(p); ok {
			t.Error("0644 no es solo del usuario")
		}
	}
	if _, err := OnlyCurrentUser(filepath.Join(p, "no-existe")); err == nil {
		t.Error("debería fallar si no existe")
	}
}

// ForgetToken respalda el token (0600) y lo borra; sin token, ErrNoToken.
func TestForgetToken(t *testing.T) {
	home := isolate(t)
	ctx := context.Background()
	s := TokenStore{}
	if _, err := s.ForgetToken(ctx, domain.ToolClaude, "w"); !errors.Is(err, ErrNoToken) {
		t.Fatalf("sin token: %v", err)
	}
	if err := s.SetToken(ctx, domain.ToolClaude, "w", "sk-ant-oat01-viejo"); err != nil {
		t.Fatal(err)
	}
	bk, err := s.ForgetToken(ctx, domain.ToolClaude, "w")
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.HasToken(ctx, domain.ToolClaude, "w"); ok {
		t.Error("el token sigue guardado")
	}
	if b, err := os.ReadFile(bk); err != nil || string(b) != "sk-ant-oat01-viejo\n" {
		t.Errorf("respaldo %s: %q %v", bk, b, err)
	}
	if rel, err := filepath.Rel(home, bk); err != nil || filepath.IsAbs(rel) || rel[:2] == ".." {
		t.Errorf("respaldo fuera del sandbox: %s", bk)
	}
	if fi, _ := os.Stat(bk); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Errorf("permisos del respaldo: %o", fi.Mode().Perm())
	}
}
