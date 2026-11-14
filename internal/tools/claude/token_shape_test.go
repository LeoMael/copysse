package claude

import (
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
		{"repetida", fakeTok + "\n" + fakeTok, fakeTok, ""},
		{"basura de dos líneas (el caso real)", junk, "", "no encontré ninguna llave"},
		{"vacía", "", "", "no encontré ninguna llave"},
		{"cortada", "sk-ant-oat01-abc", "", "no encontré ninguna llave"},
		{"dos distintas", fakeTok + " " + other, "", "varias llaves"},
		{"partida en dos líneas", fakeTok[:90] + "\n" + fakeTok[90:] + "\n", "", "dos líneas"},
		{"partida tras 80", fakeTok[:93] + "\n" + fakeTok[93:] + "\n", "", "dos líneas"},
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
