package claude

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

func TestValidToken(t *testing.T) {
	tool := &Tool{}
	ok := []string{fakeTok, "  " + fakeTok + "\n", "sk-ant-oat02-" + strings.Repeat("a", tokenMinBody)}
	for _, s := range ok {
		if err := tool.ValidToken(s); err != nil {
			t.Errorf("ValidToken(%q) = %v", s, err)
		}
	}
	bad := []string{"", "good-token", "sk-ant-oat01-" + strings.Repeat("a", tokenMinBody-1), fakeTok + " x",
		"sk-ant-api03-" + strings.Repeat("a", 100), "x" + fakeTok, fakeTok + "\n" + fakeTok}
	for _, s := range bad {
		if err := tool.ValidToken(s); err == nil {
			t.Errorf("ValidToken(%q) aceptó", s)
		} else if strings.Contains(err.Error(), "sk-ant-oat01-Ab") {
			t.Errorf("el error repite la llave: %v", err)
		}
	}
}

func TestExtractToken(t *testing.T) {
	other := "sk-ant-oat01-" + strings.Repeat("Q", 95)
	junk := strings.Repeat("esto no es una llave ", 16) + "\nsegunda línea de texto"
	tests := []struct {
		name, in, want string
		err            string
	}{
		{"sola", fakeTok, fakeTok, ""},
		{"con texto alrededor", "Your OAuth token:\r\n\r\n" + fakeTok + "\r\n\r\nStore this token securely.", fakeTok, ""},
		{"export", "export CLAUDE_CODE_OAUTH_TOKEN=" + fakeTok, fakeTok, ""},
		{"entre comillas", `export CLAUDE_CODE_OAUTH_TOKEN="` + fakeTok + `"`, fakeTok, ""},
		{"repetida", fakeTok + "\n" + fakeTok, fakeTok, ""},
		{"basura de dos líneas (el caso real)", junk, "", "no encontré ninguna llave"},
		{"vacía", "", "", "no encontré ninguna llave"},
		{"cortada", "sk-ant-oat01-abc", "", "no encontré ninguna llave"},
		{"dos distintas", fakeTok + " " + other, "", "varias llaves"},
		{"dos distintas en líneas seguidas", fakeTok + "\n" + other + "\n", "", "varias llaves"},
		{"dos distintas partidas", wrapAt(fakeTok, 40, "\n") + "\n" + wrapAt(other, 40, "\n"), "", "varias llaves"},
		{"invisibles y espacio duro", "\ufeff\u00a0" + fakeTok[:50] + "\u200b" + fakeTok[50:] + "\u200d\u00a0", fakeTok, ""},
		{"partida en dos líneas", fakeTok[:90] + "\n" + fakeTok[90:] + "\n", fakeTok, ""},
		{"partida tras 80", fakeTok[:93] + "\n" + fakeTok[93:] + "\n", fakeTok, ""},
		{"CRLF", wrapAt(fakeTok, 50, "\r\n") + "\r\n", fakeTok, ""},
		{"sangría en la continuación", "  " + strings.ReplaceAll(wrapAt(fakeTok, 38, "\n"), "\n", "\n  "), fakeTok, ""},
		{"relleno al final de la línea (ANSI ya quitado)", "Token:\n\n" + fakeTok[:60] + "   \r\n" + fakeTok[60:] + "      \r\n\r\nStore this token securely.\r\n", fakeTok, ""},
		{"texto del prompt detrás", wrapAt(fakeTok, 64, "\n") + "\nmael@equipo:~$ ", fakeTok, ""},
		{"prompt de PowerShell detrás", wrapAt(fakeTok, 64, "\r\n") + "\r\nPS C:\\Users\\mael> ", fakeTok, ""},
		{"frase justo debajo", fakeTok + "\nStore this token securely.", fakeTok, ""},
		{"frase en la misma línea", fakeTok + " Store this token securely.", fakeTok, ""},
		{"saltos cambiados por espacios", fakeTok[:70] + " " + fakeTok[70:], fakeTok, ""},
		{"comilla de cierre tras la continuación", `TOKEN="` + fakeTok[:70] + "\n" + fakeTok[70:] + `"`, fakeTok, ""},
		{"línea en blanco en medio (no se une)", fakeTok[:70] + "\n\n" + fakeTok[70:], "", "partida"},
	}
	for _, col := range []int{20, 33, 47, 64, 79, 80, 100, 107} {
		tests = append(tests, struct {
			name, in, want string
			err            string
		}{fmt.Sprintf("partida cada %d", col), "Your OAuth token:\n" + wrapAt(fakeTok, col, "\n") + "\n\nStore this token securely.", fakeTok, ""})
	}
	tool := &Tool{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tool.ExtractToken(tt.in)
			if got != tt.want || (tt.err == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), tt.err)) {
				t.Fatalf("ExtractToken = %q, %v; quiero %q, %q", got, err, tt.want, tt.err)
			}
			if err != nil && strings.Contains(err.Error(), "sk-ant-oat01-") && strings.Contains(err.Error(), "Ab") {
				t.Errorf("el error repite la llave: %v", err)
			}
		})
	}
}

// wrapAt parte s cada col caracteres con sep, como una terminal al copiar.
func wrapAt(s string, col int, sep string) string {
	var parts []string
	for len(s) > col {
		parts = append(parts, s[:col])
		s = s[col:]
	}
	return strings.Join(append(parts, s), sep)
}

// TestSeedAccount: la marca de bienvenida nunca pisa un .claude.json.
func TestSeedAccount(t *testing.T) {
	home := filepath.Join(t.TempDir(), ".claude-2")
	ops, notes := (&Tool{}).SeedAccount(domain.Account{Tool: domain.ToolClaude, Name: "2", Home: home})
	if len(ops) != 1 || len(notes) != 1 || !strings.Contains(notes[0], "EXPERIMENTAL") {
		t.Fatalf("SeedAccount = %+v %q", ops, notes)
	}
	put, ok := ops[0].(fsplan.Put)
	if !ok || put.Dst != filepath.Join(home, ".claude.json") || put.Policy != fsplan.KeepExisting ||
		string(put.Data) != "{\"hasCompletedOnboarding\":true}\n" || put.Perm != 0o600 {
		t.Fatalf("op = %+v", ops[0])
	}
	if ops, _ := (&Tool{}).SeedAccount(domain.Account{Name: "2", Home: "relativa"}); ops != nil {
		t.Errorf("ruta relativa: %+v", ops)
	}
	// La principal: solo en Windows, en ~/.claude.json (sin CLAUDE_CONFIG_DIR).
	t.Setenv(EnvConfigDir, "")
	user := t.TempDir()
	main := domain.Account{Tool: domain.ToolClaude, Name: domain.DefaultAccount, Home: filepath.Join(user, ".claude")}
	tool := &Tool{goos: "linux", homeDir: func() (string, error) { return user, nil }}
	if ops, _ := tool.SeedAccount(main); ops != nil {
		t.Errorf("principal en Linux: %+v", ops)
	}
	tool.goos = "windows"
	ops, _ = tool.SeedAccount(main)
	if len(ops) != 1 || ops[0].(fsplan.Put).Dst != filepath.Join(user, ".claude.json") ||
		ops[0].(fsplan.Put).Policy != fsplan.KeepExisting {
		t.Errorf("principal en Windows: %+v", ops)
	}
}
