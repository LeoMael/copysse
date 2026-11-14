package shell

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// install hace PlanRC + ApplyRC (lo que hará la CLI tras confirmar).
func install(t *testing.T, rc string) (*RCPlan, *RCResult) {
	t.Helper()
	p, err := PlanRC(rc)
	if err != nil {
		t.Fatal(err)
	}
	res, err := ApplyRC(p)
	if err != nil {
		t.Fatal(err)
	}
	return p, res
}

func backupsOf(home, name string) []string {
	b, _ := filepath.Glob(filepath.Join(home, ".local", "state", "copysse", "backups", "*", name))
	return b
}

func TestInstall(t *testing.T) {
	home := sandbox(t)
	rc := filepath.Join(home, ".zshrc")

	// Archivo inexistente: se crea, sin respaldo.
	p, res := install(t, rc)
	line, _ := SourceLine(rc)
	if !strings.Contains(line, "shell.zsh") || !strings.Contains(line, Marker) || p.Line != line || p.Present || p.Exists {
		t.Fatalf("plan: %+v", p)
	}
	if b, _ := os.ReadFile(rc); string(b) != line+"\n" || !res.Changed || res.Backup != "" {
		t.Fatalf("rc nuevo: %q %+v", b, res)
	}

	// Existente sin salto final: respaldo y línea añadida, permisos intactos.
	os.WriteFile(rc, []byte("export A=1"), 0o640)
	os.Chmod(rc, 0o640)
	_, res = install(t, rc)
	b, _ := os.ReadFile(rc)
	if string(b) != "export A=1\n"+line+"\n" {
		t.Fatalf("rc: %q", b)
	}
	if fi, _ := os.Stat(rc); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o640 {
		t.Errorf("permisos cambiados: %v", fi.Mode())
	}
	bk := backupsOf(home, ".zshrc")
	if len(bk) != 1 || bk[0] != res.Backup {
		t.Fatalf("respaldos: %v / %s", bk, res.Backup)
	}
	if bb, _ := os.ReadFile(bk[0]); string(bb) != "export A=1" {
		t.Fatalf("respaldo: %q", bb)
	}

	// Idempotente.
	p, res = install(t, rc)
	if b2, _ := os.ReadFile(rc); string(b2) != string(b) || !p.Current || res.Changed {
		t.Fatalf("no es idempotente: %q %+v", b2, p)
	}
	if pr, c, _ := RCStatus(rc); !pr || !c {
		t.Fatal("RCStatus")
	}
	if ok, err := (&Integration{RC: rc}).Installed(context.Background()); !ok || err != nil {
		t.Fatalf("Installed: %v %v", ok, err)
	}

	// Línea antigua (otra ruta): se reemplaza, sin duplicar.
	os.WriteFile(rc, []byte("x\n[ -r '/vieja/shell.zsh' ] && . '/vieja/shell.zsh'  "+Marker+"\ny\n"), 0o644)
	if pr, c, _ := RCStatus(rc); !pr || c {
		t.Fatal("debería verse como antigua")
	}
	if ok, _ := (&Integration{RC: rc}).Installed(context.Background()); ok {
		t.Fatal("una línea antigua no cuenta como instalada")
	}
	p, _ = install(t, rc)
	if b, _ := os.ReadFile(rc); string(b) != "x\n"+line+"\ny\n" || !p.Present {
		t.Fatalf("reemplazo: %q", b)
	}
	if l, _ := SourceLine(filepath.Join(home, ".bashrc")); !strings.Contains(l, "shell.bash") {
		t.Fatal(l)
	}
}

// Sin ApplyRC no se escribe nada; si el archivo cambia entre el plan y la
// escritura, ApplyRC no lo pisa.
func TestPlanRCDoesNotWrite(t *testing.T) {
	home := sandbox(t)
	rc := filepath.Join(home, ".bashrc")
	os.WriteFile(rc, []byte("# mío\n"), 0o644)
	p, err := PlanRC(rc)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(rc); string(b) != "# mío\n" {
		t.Fatal("PlanRC escribió")
	}
	if !strings.HasPrefix(string(p.Content), "# mío\n") || !strings.Contains(string(p.Content), "shell.bash") {
		t.Fatalf("contenido: %q", p.Content)
	}
	os.WriteFile(rc, []byte("# otro\n"), 0o644)
	if _, err := ApplyRC(p); err == nil || !strings.Contains(err.Error(), "cambió") {
		t.Fatalf("archivo cambiado: %v", err)
	}
	if b, _ := os.ReadFile(rc); string(b) != "# otro\n" {
		t.Fatal("ApplyRC pisó un archivo cambiado")
	}
	if len(backupsOf(home, ".bashrc")) != 0 {
		t.Fatal("respaldo sin escribir")
	}
}

// rc que es un enlace: se escribe en el destino y el enlace se conserva.
func TestInstallSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("enlaces simbólicos")
	}
	home := sandbox(t)
	real := filepath.Join(home, "dotfiles", "zshrc")
	os.MkdirAll(filepath.Dir(real), 0o755)
	os.WriteFile(real, []byte("# dotfiles\n"), 0o644)
	link := filepath.Join(home, "link", ".zshrc")
	os.MkdirAll(filepath.Dir(link), 0o755)
	os.Symlink(real, link)
	p, _ := install(t, link)
	if p.Target != real {
		t.Errorf("destino: %s", p.Target)
	}
	if fi, _ := os.Lstat(link); fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("el enlace se sustituyó por un archivo")
	}
	if b, _ := os.ReadFile(real); !strings.Contains(string(b), Marker) {
		t.Fatal("no escribió en el destino del enlace")
	}
	if len(backupsOf(home, ".zshrc")) != 1 {
		t.Fatal("el respaldo lleva el nombre del rc indicado")
	}
}

func TestDefaultRC(t *testing.T) {
	home := sandbox(t)
	t.Setenv("ZDOTDIR", "")
	t.Setenv("SHELL", "/usr/bin/zsh")
	if p, _ := defaultRC("linux", exec.LookPath); p != filepath.Join(home, ".zshrc") {
		t.Fatal(p)
	}
	t.Setenv("ZDOTDIR", filepath.Join(home, "z"))
	if p, _ := defaultRC("linux", exec.LookPath); p != filepath.Join(home, "z", ".zshrc") {
		t.Fatal(p)
	}
	// Un ZDOTDIR relativo no hace escribir en la carpeta actual.
	t.Setenv("ZDOTDIR", "rel")
	if p, _ := defaultRC("linux", exec.LookPath); p != filepath.Join(home, ".zshrc") {
		t.Fatal(p)
	}
	t.Setenv("SHELL", "/bin/bash")
	if p, _ := defaultRC("linux", exec.LookPath); p != filepath.Join(home, ".bashrc") {
		t.Fatal(p)
	}
	if p, _ := defaultRC("darwin", exec.LookPath); p != filepath.Join(home, ".bash_profile") {
		t.Errorf("macOS con bash: %s", p)
	}
	t.Setenv("SHELL", "/usr/bin/fish")
	if _, err := defaultRC("linux", exec.LookPath); err == nil {
		t.Fatal("fish no está soportado")
	}
	t.Setenv("SHELL", "")
	if _, err := defaultRC("linux", exec.LookPath); err == nil {
		t.Fatal("$SHELL vacío")
	}
	// Sin rc conocido, Installed responde false sin error.
	if runtime.GOOS != "windows" {
		if ok, err := (&Integration{}).Installed(context.Background()); ok || err != nil {
			t.Fatalf("Installed sin shell: %v %v", ok, err)
		}
	}
}

// Dos instalaciones en el mismo segundo: cada una deja su propio respaldo y
// ninguno pisa al otro.
func TestInstallBackupsUnique(t *testing.T) {
	home := sandbox(t)
	rc := filepath.Join(home, ".zshrc")
	os.WriteFile(rc, []byte("uno\n"), 0o644)
	install(t, rc)
	os.WriteFile(rc, []byte("dos\n"), 0o644)
	install(t, rc)
	backups := backupsOf(home, ".zshrc")
	if len(backups) != 2 {
		t.Fatalf("respaldos: %v", backups)
	}
	got := map[string]bool{}
	for _, b := range backups {
		bb, _ := os.ReadFile(b)
		got[string(bb)] = true
	}
	if !got["uno\n"] || !got["dos\n"] {
		t.Fatalf("contenido de los respaldos: %v", got)
	}
}

func TestInstalledHint(t *testing.T) {
	sh := strings.Join(InstalledHint("/h/it's/.zshrc"), "\n")
	if sh != "Listo. Abre una terminal nueva o ejecuta: . '/h/it'\\''s/.zshrc'" {
		t.Errorf("zsh: %q", sh)
	}
	ps := strings.Join(InstalledHint(`C:\it's\profile.ps1`), "\n")
	if !strings.Contains(ps, `. 'C:\it''s\profile.ps1'`) || !strings.Contains(ps, "Set-ExecutionPolicy") {
		t.Errorf("pwsh: %q", ps)
	}
}

func TestRCStatusReadError(t *testing.T) {
	home := sandbox(t)
	dir := filepath.Join(home, "es-carpeta.zshrc")
	os.MkdirAll(dir, 0o755)
	if _, _, err := RCStatus(dir); err == nil {
		t.Fatal("leer una carpeta debería fallar")
	}
	if _, err := PlanRC(dir); err == nil || errors.Is(err, os.ErrNotExist) {
		t.Fatalf("PlanRC de una carpeta: %v", err)
	}
}
