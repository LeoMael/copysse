package shell

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// psRun ejecuta las funciones generadas con pwsh de verdad (perfil creado
// con PlanRC/ApplyRC) y un claude falso que imprime su entorno y argumentos.
type psRun struct {
	t         *testing.T
	pwsh, rc  string
	env       []string
	inherited string // CLAUDE_CODE_OAUTH_TOKEN exportado antes de llamar
}

// psShow imprime una variable de entorno o <unset>.
const psShow = `function show($n) { $v = [Environment]::GetEnvironmentVariable($n); if ($null -eq $v) { '<unset>' } else { $v } }; `

func newPSRun(t *testing.T, home string, accs []domain.Account) *psRun {
	t.Helper()
	pwsh, err := exec.LookPath("pwsh")
	if err != nil {
		t.Skip("pwsh no está instalado")
	}
	if _, err := newIntegration().Regenerate(context.Background(), accs); err != nil {
		t.Fatal(err)
	}
	file, _ := ShellFile(PowerShell)
	check := "$e = $null; $null = [System.Management.Automation.Language.Parser]::ParseFile(" + text.QuotePS(file) +
		", [ref]$null, [ref]$e); if ($e) { $e | Out-String | Write-Output; exit 1 }"
	if out, err := exec.Command(pwsh, "-NoProfile", "-NonInteractive", "-Command", check).CombinedOutput(); err != nil {
		t.Fatalf("sintaxis: %v\n%s", err, out)
	}
	rc := filepath.Join(home, "perfil", "Microsoft.PowerShell_profile.ps1")
	install(t, rc)
	writeFakeClaude(t, filepath.Join(home, "bin"))
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "CLAUDE_") && !strings.HasPrefix(strings.ToUpper(kv), "PATH=") {
			env = append(env, kv)
		}
	}
	return &psRun{t: t, pwsh: pwsh, rc: rc, env: env}
}

func writeFakeClaude(t *testing.T, bin string) {
	t.Helper()
	os.MkdirAll(bin, 0o755)
	if runtime.GOOS == "windows" {
		fake := "@echo off\r\n" +
			"if defined CLAUDE_CONFIG_DIR (echo DIR=%CLAUDE_CONFIG_DIR%) else (echo DIR=^<unset^>)\r\n" +
			"if defined CLAUDE_CODE_OAUTH_TOKEN (echo TOK=%CLAUDE_CODE_OAUTH_TOKEN%) else (echo TOK=^<unset^>)\r\n" +
			":loop\r\nif \"%~1\"==\"\" goto end\r\necho ARG=%~1\r\nshift\r\ngoto loop\r\n:end\r\n"
		os.WriteFile(filepath.Join(bin, "claude.cmd"), []byte(fake), 0o755)
		return
	}
	fake := "#!/bin/sh\necho \"DIR=${CLAUDE_CONFIG_DIR-<unset>}\"\necho \"TOK=${CLAUDE_CODE_OAUTH_TOKEN-<unset>}\"\nfor a in \"$@\"; do echo \"ARG=$a\"; done\n"
	os.WriteFile(filepath.Join(bin, "claude"), []byte(fake), 0o755)
}

// run ejecuta script tras cargar el perfil, con path como PATH.
func (p *psRun) run(path, script string) (string, error) {
	cmd := exec.Command(p.pwsh, "-NoProfile", "-NonInteractive", "-Command", psShow+". "+text.QuotePS(p.rc)+"; "+script)
	cmd.Env = append(append([]string(nil), p.env...), "PATH="+path)
	if p.inherited != "" {
		cmd.Env = append(cmd.Env, "CLAUDE_CODE_OAUTH_TOKEN="+p.inherited)
	}
	out, err := cmd.CombinedOutput()
	return strings.ReplaceAll(string(out), "\r\n", "\n"), err
}

// expect ejecuta script con el claude falso en el PATH y compara la salida.
func (p *psRun) expect(home, script, want string) {
	p.t.Helper()
	path := filepath.Join(home, "bin") + string(os.PathListSeparator) + os.Getenv("PATH")
	out, err := p.run(path, script)
	if err != nil {
		p.t.Fatalf("pwsh: %v\n%s", err, out)
	}
	if out != want {
		p.t.Fatalf("%s:\n%s\nesperaba:\n%s", script, out, want)
	}
}

func psAccounts(home string) []domain.Account {
	accs := registry(home)
	setDefaultMode(accs, domain.AuthToken)
	// Comilla tipográfica en la ruta: prueba el citado.
	return append(accs, claudeAcc("tipo", filepath.Join(home, "a\u2019b"), "claude-tipo", ""))
}

// TestRunPSNoToken: sin archivo de token no se pasa ni se hereda ninguno, no
// hay recursión y el entorno se restaura. Se omite si pwsh no está instalado.
func TestRunPSNoToken(t *testing.T) {
	home := sandbox(t)
	p := newPSRun(t, home, psAccounts(home))
	dir2 := filepath.Join(home, ".claude-cuenta2")
	p.expect(home, `claude2 uno 'dos tres'; 'DESPUES=' + (show CLAUDE_CONFIG_DIR)`,
		"DIR="+dir2+"\nTOK=<unset>\nARG=uno\nARG=dos tres\nDESPUES=<unset>\n")
	p.inherited = "sk-heredado"
	p.expect(home, `claude2 a; 'DESPUES=' + (show CLAUDE_CODE_OAUTH_TOKEN)`,
		"DIR="+dir2+"\nTOK=<unset>\nARG=a\nDESPUES=sk-heredado\n")
	p.expect(home, `claude z`, "DIR=<unset>\nTOK=<unset>\nARG=z\n")
	p.inherited = ""
	p.expect(home, `claude-rara`, "DIR="+filepath.Join(home, "con espacio", "it's")+"\nTOK=<unset>\n")
}

// TestRunPSToken: el token se lee en cada llamada y no queda en el entorno.
func TestRunPSToken(t *testing.T) {
	home := sandbox(t)
	p := newPSRun(t, home, psAccounts(home))
	tokDir := filepath.Join(home, ".config", "copysse", "tokens")
	os.MkdirAll(tokDir, 0o700)
	os.WriteFile(filepath.Join(tokDir, "claude-cuenta2"), []byte("sk-tok-2\n"), 0o600)
	os.WriteFile(filepath.Join(tokDir, "claude-default"), []byte("sk-tok-d\r\n"), 0o600)
	p.expect(home, `$env:CLAUDE_CONFIG_DIR = 'antes'; claude2 x; 'DESPUES=' + (show CLAUDE_CONFIG_DIR) + ' ' + (show CLAUDE_CODE_OAUTH_TOKEN)`,
		"DIR="+filepath.Join(home, ".claude-cuenta2")+"\nTOK=sk-tok-2\nARG=x\nDESPUES=antes <unset>\n")
	p.expect(home, `claude y`, "DIR=<unset>\nTOK=sk-tok-d\nARG=y\n")
	p.expect(home, `claude-tipo`, "DIR="+filepath.Join(home, "a\u2019b")+"\nTOK=<unset>\n")
	os.WriteFile(filepath.Join(tokDir, "claude-cuenta2"), []byte(" \n"), 0o600)
	p.expect(home, `claude2`, "DIR="+filepath.Join(home, ".claude-cuenta2")+"\nTOK=<unset>\n")
}

// TestRunPSNoClaude: sin claude en el PATH hay un error claro y el entorno
// queda como estaba.
func TestRunPSNoClaude(t *testing.T) {
	home := sandbox(t)
	p := newPSRun(t, home, psAccounts(home))
	out, _ := p.run(filepath.Join(home, "vacio"), `try { claude2 } catch { 'ERR=' + $_ }; 'DESPUES=' + (show CLAUDE_CONFIG_DIR)`)
	if !strings.Contains(out, "ERR=copysse: no encontré claude") || !strings.Contains(out, "DESPUES=<unset>") {
		t.Fatalf("sin claude: %s", out)
	}
}

// TestRunPSForeignConfigDir: la principal no pasa su token si
// CLAUDE_CONFIG_DIR apunta a otra cuenta (avisa por stderr). Se omite si pwsh
// no está instalado.
func TestRunPSForeignConfigDir(t *testing.T) {
	home := sandbox(t)
	p := newPSRun(t, home, psAccounts(home))
	tokDir := filepath.Join(home, ".config", "copysse", "tokens")
	os.MkdirAll(tokDir, 0o700)
	os.WriteFile(filepath.Join(tokDir, "claude-default"), []byte("sk-tok-d\n"), 0o600)
	work := filepath.Join(home, ".claude-work")
	p.inherited = "sk-heredado"
	p.expect(home, `$env:CLAUDE_CONFIG_DIR = `+text.QuotePS(work)+`; claude a; 'DESPUES=' + (show CLAUDE_CODE_OAUTH_TOKEN)`,
		"copysse: CLAUDE_CONFIG_DIR apunta a otra cuenta; claude se abre sin el token de la cuenta principal.\n"+
			"DIR="+work+"\nTOK=<unset>\nARG=a\nDESPUES=sk-heredado\n")
	p.inherited = ""
	main := filepath.Join(home, ".claude")
	p.expect(home, `$env:CLAUDE_CONFIG_DIR = `+text.QuotePS(main+string(os.PathSeparator))+`; claude b`,
		"DIR="+main+string(os.PathSeparator)+"\nTOK=sk-tok-d\nARG=b\n")
}
