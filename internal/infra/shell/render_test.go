package shell

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/apptest"
	"copysse/internal/domain"
	"copysse/internal/infra/secret"
	"copysse/internal/infra/text"
)

func TestRender(t *testing.T) {
	home := sandbox(t)
	accs := registry(home)
	in := newIntegration()
	s, err := in.Render(accs, "zsh")
	if err != nil {
		t.Fatal(err)
	}
	tok := filepath.Join(home, ".config", "copysse", "tokens", "claude-cuenta2")
	for _, w := range []string{
		"generado por copysse, no editar",
		"function claude2 {",
		"  local _tok='" + tok + "'",
		"    CLAUDE_CONFIG_DIR='" + home + "/.claude-cuenta2' CLAUDE_CODE_OAUTH_TOKEN=\"$(<\"$_tok\")\" command claude \"$@\"",
		"    command env -u CLAUDE_CODE_OAUTH_TOKEN CLAUDE_CONFIG_DIR='" + home + "/.claude-cuenta2' claude \"$@\"",
		"CLAUDE_CONFIG_DIR='" + home + "/con espacio/it'\\''s'",
		"function claude-rara {",
	} {
		if !strings.Contains(s, w) {
			t.Errorf("falta %q en:\n%s", w, s)
		}
	}
	if strings.Contains(s, "function claude {") {
		t.Error("la principal en modo login no debe llevar función")
	}
	setDefaultMode(accs, domain.AuthToken)
	s, _ = in.Render(accs, "bash")
	i := strings.Index(s, "function claude {")
	if i < 0 {
		t.Fatalf("la principal en modo token debe llevar función:\n%s", s)
	}
	if j := strings.Index(s, "function claude2 {"); j < i {
		t.Error("la principal debe ir primero")
	}
	body := s[i : strings.Index(s[i:], "}\n")+i]
	// No fija CLAUDE_CONFIG_DIR (solo la lee para no pasar el token a otra cuenta).
	if strings.Contains(body, "CLAUDE_CONFIG_DIR=") || !strings.Contains(body, "command claude") ||
		!strings.Contains(body, "command env -u CLAUDE_CODE_OAUTH_TOKEN claude \"$@\"") {
		t.Errorf("función claude:\n%s", body)
	}
}

func TestRenderRejects(t *testing.T) {
	sandbox(t)
	in := newIntegration()
	cases := map[string][]domain.Account{
		"comando inválido":   {claudeAcc("x", "/x", "x;rm", "")},
		"comandos repetidos": {claudeAcc("a", "/a", "c", ""), claudeAcc("b", "/b", "c", "")},
		// Un nombre inválido nunca llega al archivo (ni al comentario).
		"nombre inválido": {claudeAcc("x\nrm -rf ~", "/x", "cx", "")},
		"sin carpeta":     {claudeAcc("x", "", "", "")},
		"repetido entre herramientas": {claudeAcc("a", "/a", "w", ""),
			{Tool: domain.ToolCodex, Name: "b", Home: "/b", Command: "w"}},
	}
	for name, accs := range cases {
		if s, err := in.Render(accs, "zsh"); err == nil {
			t.Errorf("%s: sin error:\n%s", name, s)
		}
	}
	bad := NewIntegration(apptest.Source[app.Tool]{fakeTool{domain.ToolClaude, apptest.Layout{Env: "X;Y"}, "CLAUDE_CODE_OAUTH_TOKEN"}}, secret.TokenStore{})
	if _, err := bad.Render([]domain.Account{claudeAcc("a", "/a", "", "")}, "zsh"); err == nil {
		t.Error("variable inválida aceptada")
	}
}

func TestFunctionsSkipsAndDefaults(t *testing.T) {
	sandbox(t)
	in := newIntegration()
	accs := []domain.Account{
		{Tool: domain.ToolCodex, Name: "w", Home: "/c/w"},
		{Tool: domain.ToolCodex, Name: domain.DefaultAccount, Home: "/c", AuthMode: domain.AuthToken},
		{Tool: domain.ToolOpenCode, Name: "o", Home: "/o"}, // sin Layout
		{Tool: domain.ToolAgy, Name: "a", Home: "/a"},      // no registrada
		claudeAcc("dos", "/d", "", ""),
	}
	fns, err := in.Functions(accs)
	if err != nil {
		t.Fatal(err)
	}
	if len(fns) != 2 || fns[0].Command != "claude-dos" || fns[1].Command != "codex-w" {
		t.Fatalf("funciones: %+v", fns)
	}
	if f := fns[1]; f.HomeVar != "CODEX_HOME" || f.Bin != "codex" || f.TokenVar != "" || f.TokenFile != "" {
		t.Errorf("codex: %+v", f)
	}
	if f := fns[0]; f.TokenVar != "CLAUDE_CODE_OAUTH_TOKEN" || f.TokenFile == "" {
		t.Errorf("claude: %+v", f)
	}
	if fns, _ := NewIntegration(nil, secret.TokenStore{}).Functions(accs); len(fns) != 0 {
		t.Errorf("sin herramientas: %+v", fns)
	}
	// Sin TokenPather no hay valor por defecto: es un error de construcción.
	if _, err := (&Integration{Tools: tools()}).Functions(accs); !errors.Is(err, ErrNoTokenPather) {
		t.Errorf("sin TokenPather: %v", err)
	}
}

// La salida para cuentas de Claude coincide byte a byte con testdata. Se
// regeneró (y las instalaciones dejan de estar "al día") al añadir la
// comprobación de CLAUDE_CONFIG_DIR ajena en la principal con token y al
// hacer genéricas las cabeceras (la herramienta sale de sus puertos).
// COPYSSE_UPDATE_GOLDEN=1 los reescribe.
func TestRenderMatchesPrevious(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("rutas Unix en los archivos de referencia")
	}
	t.Setenv("HOME", "/h")
	t.Setenv("XDG_CONFIG_HOME", "/h/.config")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	accs := []domain.Account{
		claudeAcc("tipo", "/h/a\u2019b", "claude-tipo", ""),
		claudeAcc("rara", "/h/con espacio/it's", "claude-rara", ""),
		claudeAcc("cuenta2", "/h/.claude-cuenta2", "claude2", domain.AuthLogin),
		claudeAcc(domain.DefaultAccount, "/h/.claude", "", domain.AuthToken),
	}
	for _, sh := range Shells {
		want, err := os.ReadFile(filepath.Join("testdata", "claude."+sh+".golden"))
		if err != nil {
			t.Fatal(err)
		}
		got, err := newIntegration().Render(accs, sh)
		if err != nil {
			t.Fatal(err)
		}
		if os.Getenv("COPYSSE_UPDATE_GOLDEN") == "1" {
			if err := os.WriteFile(filepath.Join("testdata", "claude."+sh+".golden"), []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if got != string(want) {
			t.Errorf("%s distinto:\n%s\nesperaba:\n%s", sh, got, want)
		}
	}
}

// La principal con token comprueba la carpeta heredada en los tres shells;
// las cuentas extra (que fijan la suya) no.
func TestRenderForeignGuard(t *testing.T) {
	home := sandbox(t)
	accs := registry(home)
	setDefaultMode(accs, domain.AuthToken)
	in := newIntegration()
	main := text.QuoteShAlways(filepath.Join(home, ".claude"))
	for _, sh := range []string{"zsh", "bash"} {
		s, _ := in.Render(accs, sh)
		want := `  if [[ -n "${CLAUDE_CONFIG_DIR-}" && "${CLAUDE_CONFIG_DIR%/}" != ` + main + " ]]; then\n"
		if strings.Count(s, "CLAUDE_CONFIG_DIR-}") != 1 || !strings.Contains(s, want) {
			t.Errorf("%s:\n%s", sh, s)
		}
	}
	ps, _ := in.Render(accs, PowerShell)
	if strings.Count(ps, "[Console]::Error.WriteLine") != 1 || !strings.Contains(ps, "-ne "+text.QuotePS(filepath.Join(home, ".claude"))) {
		t.Errorf("pwsh:\n%s", ps)
	}
	// Sin carpeta conocida, cualquier valor no vacío es "otra cuenta".
	f := Function{Account: accs[1], Bin: "claude", HomeVar: "CLAUDE_CONFIG_DIR", TokenVar: "T"}
	var b strings.Builder
	writeShForeignGuard(&b, f)
	if !strings.HasPrefix(b.String(), `  if [[ -n "${CLAUDE_CONFIG_DIR-}" ]]; then`) {
		t.Errorf("sin carpeta: %s", b.String())
	}
}

func TestRenderCodex(t *testing.T) {
	sandbox(t)
	accs := []domain.Account{{Tool: domain.ToolCodex, Name: "w", Home: "/c/it's"}}
	s, _ := newIntegration().Render(accs, "zsh")
	want := "\n# cuenta w (codex)\nfunction codex-w {\n  CODEX_HOME='/c/it'\\''s' command codex \"$@\"\n}\n"
	if !strings.HasSuffix(s, want) {
		t.Errorf("codex zsh:\n%s", s)
	}
	ps, _ := newIntegration().Render(accs, PowerShell)
	for _, w := range []string{
		"function codex-w {\n  $copysseOldDir = $env:CODEX_HOME\n  try {\n    $env:CODEX_HOME = '/c/it''s'\n",
		"Get-Command -Name codex -CommandType Application",
		"throw 'copysse: no encontré codex en el PATH'",
		"  } finally {\n    $env:CODEX_HOME = $copysseOldDir\n  }\n}\n",
	} {
		if !strings.Contains(ps, w) {
			t.Errorf("falta %q en:\n%s", w, ps)
		}
	}
	if strings.Contains(ps[strings.Index(ps, "function codex-w"):], "OAUTH") {
		t.Errorf("codex no usa token:\n%s", ps)
	}
}

func TestShadowWarning(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if w := ShadowWarning("claude", "claude"); w != "" {
		t.Error(w)
	}
	if w := ShadowWarning("cx", "claude"); w != "" {
		t.Error(w)
	}
	name := "cx"
	if runtime.GOOS == "windows" {
		name = "cx.exe"
	}
	os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o755)
	if w := ShadowWarning("cx", "claude"); !strings.Contains(w, "tapará el ejecutable") {
		t.Errorf("aviso: %q", w)
	}
}
