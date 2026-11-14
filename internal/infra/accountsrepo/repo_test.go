package accountsrepo

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"copysse/internal/domain"
)

var ctx = context.Background()

func newRepo() *Repo {
	return &Repo{Tools: tools(), Now: func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 999, time.UTC) }}
}

func TestRepoRoundTrip(t *testing.T) {
	home := sandbox(t)
	r := newRepo()
	if l, err := r.List(ctx, ""); err != nil || len(l) != 0 {
		t.Fatalf("registro inicial: %v %v", l, err)
	}
	accs := []domain.Account{
		{Tool: domain.ToolClaude, Name: "zeta", Home: "/z", Command: "cz", AuthMode: domain.AuthLogin},
		{Tool: domain.ToolClaude, Name: "alfa", Home: "/a"},
		{Tool: domain.ToolClaude, Name: "", Home: "/d", AuthMode: domain.AuthToken},
		{Tool: domain.ToolCodex, Name: "w", Home: "/cw"},
	}
	for _, a := range accs {
		if err := r.Save(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	p := filepath.Join(home, ".config", "copysse", "accounts.json")
	if runtime.GOOS != "windows" {
		fi, err := os.Stat(p)
		if err != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("permisos del registro: %v %v", fi, err)
		}
		if di, _ := os.Stat(filepath.Dir(p)); di.Mode().Perm() != 0o700 {
			t.Fatalf("permisos de la carpeta: %v", di.Mode())
		}
	}
	b, _ := os.ReadFile(p)
	for _, k := range []string{`"accounts"`, `"tool"`, `"name"`, `"config_dir"`, `"command"`, `"auth_mode"`, `"created_at": "2026-01-02T03:04:05Z"`} {
		if !strings.Contains(string(b), k) {
			t.Errorf("falta %s en %s", k, b)
		}
	}
	if strings.Contains(string(b), `"/d"`) || !strings.HasSuffix(string(b), "}\n") {
		t.Fatalf("se guardó la carpeta de la principal o falta el salto final:\n%s", b)
	}

	all, _ := r.List(ctx, "")
	var names []string
	for _, a := range all {
		names = append(names, string(a.Tool)+"/"+a.Name+"/"+a.Command)
	}
	if strings.Join(names, ",") != "claude/default/claude,claude/alfa/claude-alfa,claude/zeta/cz,codex/w/codex-w" {
		t.Fatalf("orden: %v", names)
	}
	if d := all[0]; !d.IsDefault || d.Home != filepath.Join(home, ".claude") || d.AuthMode != domain.AuthToken {
		t.Fatalf("principal: %+v", d)
	}
	if l, _ := r.List(ctx, domain.ToolCodex); len(l) != 1 || l[0].Home != "/cw" {
		t.Fatalf("codex: %+v", l)
	}

	// Reemplazar conserva la fecha; la nueva fecha solo es para las nuevas.
	r.Now = func() time.Time { return time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC) }
	if err := r.Save(ctx, domain.Account{Tool: domain.ToolClaude, Name: "zeta", Home: "/z2", Command: "cz", AuthMode: domain.AuthToken}); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(p)
	if strings.Contains(string(b), "2030") || !strings.Contains(string(b), `"/z2"`) {
		t.Fatalf("fecha no conservada:\n%s", b)
	}
	z, ok, err := r.Get(ctx, domain.ToolClaude, "zeta")
	if err != nil || !ok || z.Home != "/z2" || z.AuthMode != domain.AuthToken || z.IsDefault {
		t.Fatalf("zeta: %+v %v %v", z, ok, err)
	}
	if err := r.Delete(ctx, domain.ToolClaude, "zeta"); err != nil {
		t.Fatal(err)
	}
	if err := r.Delete(ctx, domain.ToolClaude, "zeta"); err == nil {
		t.Fatal("borrar dos veces sin error")
	}
	if _, ok, _ := r.Get(ctx, domain.ToolClaude, "zeta"); ok {
		t.Fatal("sigue registrada")
	}
}

func TestRepoSaveRejects(t *testing.T) {
	sandbox(t)
	r := newRepo()
	for _, a := range []domain.Account{
		{Tool: "vim", Name: "x", Home: "/x"},
		{Tool: domain.ToolClaude, Name: "Mal", Home: "/x"},
		{Tool: domain.ToolClaude, Name: "x", Home: "rel"},
		{Tool: domain.ToolClaude, Name: "x", Home: ""},
		{Tool: domain.ToolClaude, Name: "x", Home: "/x", Command: "a;b"},
	} {
		if err := r.Save(ctx, a); err == nil {
			t.Errorf("Save(%+v) sin error", a)
		}
	}
	if l, _ := r.List(ctx, ""); len(l) != 0 {
		t.Fatalf("se guardó algo inválido: %+v", l)
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	home := sandbox(t)
	write(t, filepath.Join(home, ".config", "copysse", "accounts.json"), "{roto", 0o600)
	if _, err := newRepo().List(ctx, ""); err == nil {
		t.Fatal("esperaba error con JSON inválido")
	}
}

// La carpeta de la principal nunca sale del registro: se calcula al vuelo.
func TestDefaultIgnoresRegistry(t *testing.T) {
	home := sandbox(t)
	p := filepath.Join(home, ".config", "copysse", "accounts.json")
	write(t, p, `{"accounts":[
  {"tool":"claude","name":"default","config_dir":"/otro/equipo/.claude","command":"rm -rf","auth_mode":"token"},
  {"tool":"claude","name":"trabajo","config_dir":"`+filepath.Join(home, ".claude-trabajo")+`","command":"claude-trabajo","auth_mode":"login"}
]}`, 0o600)
	r := newRepo()
	d, ok, err := r.Get(ctx, domain.ToolClaude, "")
	if err != nil || !ok || d.Home != filepath.Join(home, ".claude") || d.Command != "claude" || d.AuthMode != domain.AuthToken {
		t.Fatalf("default: %+v %v %v", d, ok, err)
	}
	if err := r.Save(ctx, domain.Account{Tool: domain.ToolClaude, Name: "otra", Home: "/o"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if strings.Contains(string(b), "/otro/equipo") || strings.Contains(string(b), "rm -rf") {
		t.Fatalf("se guardó la carpeta o el comando de la principal:\n%s", b)
	}

	t.Setenv("CLAUDE_CONFIG_DIR", "/mi/cfg")
	if d, _, err := r.Get(ctx, domain.ToolClaude, "default"); err != nil || d.Home != filepath.Clean("/mi/cfg") {
		t.Fatalf("con CLAUDE_CONFIG_DIR: %+v %v", d, err)
	}

	// Dentro de otra cuenta: error que explica qué hacer (aunque la
	// principal no estuviera registrada) y el listado usa ~/.claude.
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude-trabajo")+"/")
	if _, _, err := r.Get(ctx, domain.ToolClaude, ""); err == nil ||
		!strings.Contains(err.Error(), "estás dentro de la cuenta trabajo; usa --account trabajo") ||
		!strings.Contains(err.Error(), "CLAUDE_CONFIG_DIR") {
		t.Fatalf("dentro de trabajo: %v", err)
	}
	if h, _ := r.DefaultHome(ctx, domain.ToolClaude); h != filepath.Join(home, ".claude") {
		t.Fatalf("DefaultHome dentro de otra cuenta: %s", h)
	}
	l, _ := r.List(ctx, domain.ToolClaude)
	if l[0].Home != filepath.Join(home, ".claude") {
		t.Fatalf("List dentro de otra cuenta: %+v", l[0])
	}
	if err := r.Delete(ctx, domain.ToolClaude, "default"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.Get(ctx, domain.ToolClaude, ""); err == nil {
		t.Fatal("principal sin registrar dentro de otra cuenta: sin error")
	}
	if w, ok, err := r.Get(ctx, domain.ToolClaude, "trabajo"); err != nil || !ok || w.Command != "claude-trabajo" {
		t.Fatalf("trabajo: %+v %v", w, err)
	}
	// Otra herramienta no se ve afectada.
	if _, ok, err := r.Get(ctx, domain.ToolCodex, ""); err != nil || ok {
		t.Fatalf("codex: %v %v", ok, err)
	}
	if h, _ := r.DefaultHome(ctx, domain.ToolCodex); h != filepath.Join(home, ".codex") {
		t.Fatalf("codex: %s", h)
	}
}

// Las entradas inválidas se omiten con aviso (una vez) y se conservan al guardar.
func TestLoadSkipsInvalid(t *testing.T) {
	home := sandbox(t)
	p := filepath.Join(home, ".config", "copysse", "accounts.json")
	write(t, p, `{"accounts":[
  {"tool":"claude","name":"bien","config_dir":"`+filepath.Join(home, ".claude-bien")+`","command":"claude-bien"},
  {"tool":"claude","name":"x\nrm -rf ~","config_dir":"/x","command":"cx"},
  {"tool":"claude","name":"malcmd","config_dir":"/y","command":"a;b"},
  {"tool":"claude","name":"relativa","config_dir":"rel","command":"crel"},
  {"tool":"futura","name":"f","config_dir":"/f","command":"cf"},
  {"tool":"claude","name":"bien","config_dir":"/dup","command":"cdup"},
  {"tool":"claude","name":"sincmd","config_dir":"/z"}
]}`, 0o600)
	r := newRepo()
	l, err := r.List(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, a := range l {
		names = append(names, a.Name)
	}
	if strings.Join(names, ",") != "bien,sincmd" || l[1].Command != "claude-sincmd" {
		t.Fatalf("cuentas cargadas: %v", l)
	}
	ws, _ := r.Warnings(ctx)
	all := strings.Join(ws, "\n")
	if len(ws) != 5 || !strings.Contains(all, "entrada omitida") || !strings.Contains(all, "dos veces") {
		t.Fatalf("avisos: %v", ws)
	}
	if strings.Contains(all, "\nrm") {
		t.Fatalf("el aviso muestra el nombre sin escapar: %s", all)
	}
	if again, _ := r.Warnings(ctx); len(again) != len(ws) {
		t.Fatal("los avisos cambian entre cargas")
	}
	if err := r.Save(ctx, domain.Account{Tool: domain.ToolClaude, Name: "nueva", Home: "/n"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	for _, k := range []string{`"a;b"`, `"futura"`, `"rel"`} {
		if !strings.Contains(string(b), k) {
			t.Fatalf("Save perdió la entrada inválida %s:\n%s", k, b)
		}
	}
	if strings.Contains(string(b), "/dup") {
		t.Fatalf("la entrada repetida se conservó:\n%s", b)
	}
}

func TestRepoWithoutTools(t *testing.T) {
	sandbox(t)
	r := &Repo{Path: filepath.Join(t.TempDir(), "sub", "a.json")}
	if err := r.Save(ctx, domain.Account{Tool: domain.ToolClaude, Name: "default", AuthMode: domain.AuthToken}); err != nil {
		t.Fatal(err)
	}
	d, ok, err := r.Get(ctx, domain.ToolClaude, "")
	if err != nil || !ok || d.Home != "" || !d.IsDefault {
		t.Fatalf("%+v %v %v", d, ok, err)
	}
}
