package shell

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/domain"
)

// La cuenta activa (copysse account use) se abre con el comando de la
// herramienta a secas; la principal deja de tener función propia.
func TestActiveFunctions(t *testing.T) {
	home := sandbox(t)
	accs := registry(home)
	setDefaultMode(accs, domain.AuthToken)
	accs[0].Active = true // cuenta2
	cx := filepath.Join(home, ".codex-w")
	accs = append(accs, domain.Account{Tool: domain.ToolCodex, Name: "w", Home: cx, Active: true})
	fns, err := newIntegration().Functions(accs)
	if err != nil {
		t.Fatal(err)
	}
	var cmds []string
	for _, f := range fns {
		cmds = append(cmds, f.Command+"="+f.Account.Name)
	}
	if got := strings.Join(cmds, ","); got != "claude2=cuenta2,claude=cuenta2,claude-rara=rara,codex-w=w,codex=w" {
		t.Fatalf("funciones: %s", got)
	}
	out, err := newIntegration().Render(accs, "zsh")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "# cuenta cuenta2 (claude): la activa, `claude` a secas la abre") ||
		strings.Contains(out, "# cuenta default") {
		t.Fatalf("render:\n%s", out)
	}
	ps, err := newIntegration().Render(accs, PowerShell)
	if err != nil || !strings.Contains(ps, "$copysseUseTok = $false") || !strings.Contains(ps, "function codex {") {
		t.Fatalf("pwsh: %v\n%s", err, ps)
	}
}

func TestGenerateAndRunActive(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("funciones zsh/bash")
	}
	home := sandbox(t)
	accs := registry(home)
	accs[0].Active = true // cuenta2
	cx := filepath.Join(home, ".codex-w")
	accs = append(accs, domain.Account{Tool: domain.ToolCodex, Name: "w", Home: cx, Active: true})
	if _, err := newIntegration().Regenerate(context.Background(), accs); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(home, "bin")
	fakeBin(t, bin, "claude", "CLAUDE_CONFIG_DIR", "CLAUDE_CODE_OAUTH_TOKEN")
	fakeBin(t, bin, "codex", "CODEX_HOME")
	tokDir := filepath.Join(home, ".config", "copysse", "tokens")
	os.MkdirAll(tokDir, 0o700)
	os.WriteFile(filepath.Join(tokDir, "claude-cuenta2"), []byte("sk-c2\n"), 0o600)
	c2 := filepath.Join(home, ".claude-cuenta2")
	other := filepath.Join(home, ".claude-otra")
	for _, sh := range shells(t, home) {
		t.Run(sh.name, func(t *testing.T) {
			sh.t = t
			expect(t, sh.run(`claude a`), "CLAUDE_CONFIG_DIR="+c2+"\nCLAUDE_CODE_OAUTH_TOKEN=sk-c2\nARG=a\n")
			expect(t, sh.run(`codex b`), "CODEX_HOME="+cx+"\nARG=b\n")
			// Una carpeta exportada a mano se respeta, sin el token de la activa.
			sh.env = []string{"CLAUDE_CONFIG_DIR=" + other, "CODEX_HOME=" + other}
			sh.inherited = "sk-heredado"
			notice := "copysse: CLAUDE_CONFIG_DIR apunta a otra carpeta; claude se abre con ella, no con la cuenta activa (cuenta2).\n"
			expect(t, sh.run(`claude c`), notice+"CLAUDE_CONFIG_DIR="+other+"\nCLAUDE_CODE_OAUTH_TOKEN=<unset>\nARG=c\n")
			if out := sh.run(`codex d`); !strings.Contains(out, "CODEX_HOME="+other+"\n") || !strings.Contains(out, "copysse:") {
				t.Fatalf("codex con CODEX_HOME ajeno: %s", out)
			}
			// La misma carpeta (con barra final) es la activa.
			sh.env = []string{"CLAUDE_CONFIG_DIR=" + c2 + "/"}
			sh.inherited = ""
			expect(t, sh.run(`claude e`), "CLAUDE_CONFIG_DIR="+c2+"\nCLAUDE_CODE_OAUTH_TOKEN=sk-c2\nARG=e\n")
			sh.env = nil
		})
	}
}
