package shell

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

func TestRenderPS(t *testing.T) {
	home := sandbox(t)
	accs := registry(home)
	in := newIntegration()
	s, err := in.Render(accs, PowerShell)
	if err != nil {
		t.Fatal(err)
	}
	tok := filepath.Join(home, ".config", "copysse", "tokens", "claude-cuenta2")
	for _, w := range []string{
		"generado por copysse, no editar",
		"function claude2 {",
		"  $copysseTokFile = '" + tok + "'",
		"    $env:CLAUDE_CONFIG_DIR = '" + filepath.Join(home, ".claude-cuenta2") + "'",
		"    $env:CLAUDE_CONFIG_DIR = '" + filepath.Join(home, "con espacio", "it''s") + "'",
		"Remove-Item -LiteralPath Env:CLAUDE_CODE_OAUTH_TOKEN",
		"Get-Command -Name claude -CommandType Application",
		"& $copysseExe @args",
		"  } finally {",
		"function claude-rara {",
	} {
		if !strings.Contains(s, w) {
			t.Errorf("falta %q en:\n%s", w, s)
		}
	}
	if strings.Contains(s, "function claude {") {
		t.Error("la principal en modo login no debe llevar función")
	}
	// La principal en modo token: sin CLAUDE_CONFIG_DIR (no está en el entorno).
	setDefaultMode(accs, domain.AuthToken)
	body := psFunction(t, in, accs, "claude")
	// (Solo la lee para no pasar el token a otra cuenta.)
	if strings.Contains(body, "$env:CLAUDE_CONFIG_DIR = ") || !strings.Contains(body, "[Console]::Error.WriteLine") ||
		!strings.Contains(body, "CLAUDE_CODE_OAUTH_TOKEN = $copysseOldTok") {
		t.Errorf("función claude:\n%s", body)
	}
	// El archivo generado no depende del entorno de quien lo genera (la app
	// de escritorio y la terminal escriben lo mismo): con CLAUDE_CONFIG_DIR
	// definida, la principal tampoco la fija.
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude"))
	if again := psFunction(t, in, accs, "claude"); again != body {
		t.Errorf("la función depende del entorno al generar:\n%s\n---\n%s", body, again)
	}
	// En Windows solo se ejecutan .exe, .cmd, .bat y .com (no el script sh de npm).
	if !strings.Contains(body, "Where-Object { $env:OS -ne 'Windows_NT' -or @('.exe', '.cmd', '.bat', '.com') -contains $_.Extension }") {
		t.Errorf("falta el filtro de extensiones:\n%s", body)
	}
}

func psFunction(t *testing.T, in *Integration, accs []domain.Account, name string) string {
	t.Helper()
	s, _ := in.Render(accs, PowerShell)
	i := strings.Index(s, "function "+name+" {")
	if i < 0 {
		t.Fatalf("falta la función %s:\n%s", name, s)
	}
	return s[i : strings.Index(s[i:], "\n}\n")+i]
}

func TestGeneratePS(t *testing.T) {
	home := sandbox(t)
	accs := registry(home)
	in := newIntegration()
	if _, err := in.Regenerate(context.Background(), accs); err != nil {
		t.Fatal(err)
	}
	p, _ := ShellFile(PowerShell)
	if filepath.Base(p) != "shell.ps1" {
		t.Fatal(p)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte(utf8BOM+"# shell.ps1")) {
		t.Fatalf("shell.ps1 debe empezar con BOM: %q", b[:20])
	}
	if ok, err := in.UpToDate(context.Background(), accs); !ok || err != nil {
		t.Fatalf("UpToDate: %v %v", ok, err)
	}
	os.WriteFile(p, b[len(utf8BOM):], 0o644)
	if ok, _ := in.UpToDate(context.Background(), accs); ok {
		t.Fatal("sin BOM no está al día")
	}
}

func TestPowerShellProfile(t *testing.T) {
	home := sandbox(t)
	p, err := powerShellProfile("linux", exec.LookPath)
	if err != nil || p != filepath.Join(home, ".config", "powershell", "Microsoft.PowerShell_profile.ps1") {
		t.Fatalf("%s %v", p, err)
	}
	t.Setenv("SHELL", "/usr/bin/pwsh")
	if rc, _ := defaultRC("linux", exec.LookPath); rc != p {
		t.Fatalf("DefaultRC con pwsh: %s", rc)
	}
	if ShellForRC(p) != PowerShell || ShellForRC(`C:\x\PROFILE.PS1`) != PowerShell || ShellForRC("/h/.zshrc") != "zsh" ||
		ShellForRC("/h/.bash_profile") != "bash" {
		t.Fatal("ShellForRC")
	}
	if runtime.GOOS != "windows" {
		if pp, err := PowerShellProfile(); err != nil || pp != p {
			t.Fatalf("PowerShellProfile: %s %v", pp, err)
		}
	}
}

// En Windows: Documentos\PowerShell\profile.ps1 (CurrentUserAllHosts), o
// el de WindowsPowerShell si solo hay 5.1.
func TestPowerShellProfileWindows(t *testing.T) {
	home := sandbox(t)
	if runtime.GOOS == "windows" {
		t.Skip("en Windows la carpeta Documentos real depende del equipo")
	}
	t.Setenv("SHELL", "/usr/bin/bash")
	docs := filepath.Join(home, "Documents")
	all := func(f string) (string, error) { return "/x/" + f, nil }
	if rc, err := defaultRC("windows", all); err != nil || rc != filepath.Join(docs, "PowerShell", "profile.ps1") {
		t.Fatalf("DefaultRC en Windows: %s %v", rc, err)
	}
	if rc, _ := defaultRC("windows", only51); rc != filepath.Join(docs, "WindowsPowerShell", "profile.ps1") {
		t.Fatalf("solo Windows PowerShell 5.1: %s", rc)
	}
}

// only51 es un PATH de Windows con solo Windows PowerShell 5.1.
func only51(f string) (string, error) {
	if f == "powershell" {
		return "/x/powershell", nil
	}
	return "", errors.New("no")
}

func TestInstallPS(t *testing.T) {
	home := sandbox(t)
	// La carpeta del perfil no existe: ApplyRC la crea.
	rc := filepath.Join(home, "Documents", "PowerShell", "Microsoft.PowerShell_profile.ps1")
	install(t, rc)
	line, _ := SourceLine(rc)
	p, _ := ShellFile(PowerShell)
	want := "if (Test-Path -LiteralPath " + text.QuotePS(p) + ") { . " + text.QuotePS(p) + " }  " + Marker
	if line != want {
		t.Fatalf("línea:\n%s\nquiero:\n%s", line, want)
	}
	if b, _ := os.ReadFile(rc); string(b) != line+"\n" {
		t.Fatalf("perfil nuevo: %q", b)
	}

	// Perfil con BOM y CRLF: se conservan; idempotente.
	os.WriteFile(rc, []byte(utf8BOM+"Set-Alias ll ls\r\nImport-Module x"), 0o644)
	install(t, rc)
	b, _ := os.ReadFile(rc)
	if string(b) != utf8BOM+"Set-Alias ll ls\r\nImport-Module x\r\n"+line+"\r\n" {
		t.Fatalf("perfil CRLF: %q", b)
	}
	if pr, cur, _ := RCStatus(rc); !pr || !cur {
		t.Fatal("RCStatus con BOM y CRLF")
	}
	if plan, res := install(t, rc); !plan.Current || res.Changed {
		t.Fatalf("no es idempotente: %+v", plan)
	}
}

// Una línea antigua (primera línea, tras la BOM y con CRLF) se reemplaza; un
// perfil ASCII recibe la BOM si la línea lleva caracteres no ASCII.
func TestInstallPSReplace(t *testing.T) {
	home := sandbox(t)
	rc := filepath.Join(home, "Documents", "PowerShell", "Microsoft.PowerShell_profile.ps1")
	os.MkdirAll(filepath.Dir(rc), 0o755)
	line, _ := SourceLine(rc)
	os.WriteFile(rc, []byte(utf8BOM+". 'C:\\viejo\\shell.ps1'  "+Marker+"\r\nx\r\n"), 0o644)
	install(t, rc)
	if b, _ := os.ReadFile(rc); string(b) != utf8BOM+line+"\r\nx\r\n" {
		t.Fatalf("reemplazo: %q", b)
	}
	if bk := backupsOf(home, filepath.Base(rc)); len(bk) != 1 {
		t.Fatalf("respaldos: %v", bk)
	}

	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "José"))
	os.WriteFile(rc, []byte("# mio\n"), 0o644)
	install(t, rc)
	line, _ = SourceLine(rc)
	if b, _ := os.ReadFile(rc); string(b) != utf8BOM+"# mio\n"+line+"\n" {
		t.Fatalf("BOM añadida: %q", b)
	}
}
