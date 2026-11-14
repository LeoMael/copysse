package sys

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/domain"
)

func TestConfigDirXDG(t *testing.T) {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		t.Skip("solo Linux/Unix")
	}
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	d, err := ConfigDir()
	if err != nil || d != filepath.Join(xdg, "copysse") {
		t.Fatalf("ConfigDir = %q, %v", d, err)
	}
	t.Setenv("XDG_CONFIG_HOME", "rel/ativa")
	home := t.TempDir()
	t.Setenv("HOME", home)
	d, err = ConfigDir()
	if err != nil || d != filepath.Join(home, ".config", "copysse") {
		t.Fatalf("ConfigDir con XDG relativa = %q, %v", d, err)
	}
}

func TestConfigDirFor(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData"))
	if d, _ := configDirFor("darwin"); d != filepath.Join(home, "Library", "Application Support", "copysse") {
		t.Errorf("darwin: %q", d)
	}
	if d, _ := configDirFor("windows"); d != filepath.Join(home, "AppData", "copysse") {
		t.Errorf("windows: %q", d)
	}
	t.Setenv("APPDATA", "")
	if _, err := configDirFor("windows"); err == nil {
		t.Errorf("windows sin APPDATA: se esperaba error")
	}
	t.Setenv("APPDATA", "rel")
	if _, err := configDirFor("windows"); err == nil {
		t.Errorf("windows con APPDATA relativa: se esperaba error")
	}
}

func TestStateAndBackupDirs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("LOCALAPPDATA")
	}
	st := t.TempDir()
	t.Setenv("XDG_STATE_HOME", st)
	d, err := StateDir()
	if err != nil || d != filepath.Join(st, "copysse") {
		t.Fatalf("StateDir = %q, %v", d, err)
	}
	a, err := NewBackupDir()
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewBackupDir()
	if err != nil || a == b {
		t.Fatalf("respaldos en el mismo segundo: %s %s %v", a, b, err)
	}
	if filepath.Dir(a) != filepath.Join(st, "copysse", "backups") {
		t.Errorf("carpeta: %s", a)
	}
	if fi, _ := os.Stat(a); fi.Mode().Perm() != 0o700 {
		t.Errorf("permisos: %v", fi.Mode())
	}
	t.Setenv("XDG_STATE_HOME", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	if d, _ := StateDir(); d != filepath.Join(home, ".local", "state", "copysse") {
		t.Errorf("sin XDG: %s", d)
	}
	// Una XDG_STATE_HOME relativa se ignora: los respaldos (con secretos)
	// acabarían dentro de la carpeta actual, p. ej. el proyecto del usuario.
	t.Setenv("XDG_STATE_HOME", "rel/ativa")
	if d, _ := StateDir(); d != filepath.Join(home, ".local", "state", "copysse") {
		t.Errorf("XDG relativa: %s", d)
	}
}

func TestDocumentsDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("carpeta conocida de Windows")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	if d, err := DocumentsDir(); err != nil || d != filepath.Join(home, "Documents") {
		t.Fatalf("%s %v", d, err)
	}
}

func TestProcessAlive(t *testing.T) {
	if !ProcessAlive(os.Getpid()) {
		t.Error("ProcessAlive(os.Getpid()) = false")
	}
	if ProcessAlive(0x7ffffff0) {
		t.Error("ProcessAlive(pid enorme) = true")
	}
	if ProcessAlive(0) || ProcessAlive(-1) {
		t.Error("ProcessAlive con pid <= 0 debe ser false")
	}
}

func TestConfirmFromNoTTY(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	w.WriteString("s\n")
	w.Close()
	var out bytes.Buffer
	if ConfirmFrom(r, &out, "¿Seguro?", false) {
		t.Fatal("sin terminal no debe confirmar")
	}
	if !strings.Contains(out.String(), "usa -y") || strings.Contains(out.String(), "--yes") {
		t.Fatalf("mensaje: %q", out.String())
	}
	if !ConfirmFrom(r, &out, "¿Seguro?", true) {
		t.Fatal("con -y debe confirmar")
	}
	c := TerminalConfirmer{In: r, Out: &out}
	if ok, err := c.Confirm(context.Background(), domain.Confirmation{Text: "¿Sí?"}); ok || err != nil {
		t.Fatalf("sin terminal: %v %v", ok, err)
	}
	c.AssumeYes = true
	if ok, _ := c.Confirm(context.Background(), domain.Confirmation{Text: "¿Sí?", Danger: true}); !ok {
		t.Fatal("con -y debe confirmar")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Confirm(ctx, domain.Confirmation{}); err == nil {
		t.Fatal("contexto cancelado sin error")
	}
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func realPath(t *testing.T, p string) string {
	t.Helper()
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(r)
}

func newRepo(t *testing.T) string {
	t.Helper()
	repo := realPath(t, t.TempDir())
	runGit(t, repo, "init", "-q", "-b", "main")
	runGit(t, repo, "config", "user.name", "Test")
	runGit(t, repo, "config", "user.email", "test@example.com")
	if err := os.WriteFile(filepath.Join(repo, "a.txt"), []byte("hola\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "add", "a.txt")
	runGit(t, repo, "commit", "-q", "-m", "inicial")
	return repo
}

func TestGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está instalado")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	ctx := context.Background()
	if g := Git(ctx, t.TempDir()); g != nil {
		t.Errorf("directorio sin repo: %+v", g)
	}
	repo := newRepo(t)
	sub := filepath.Join(repo, "sub", "dir")
	os.MkdirAll(sub, 0o755)
	g := Git(ctx, sub)
	if g == nil {
		t.Fatalf("no detectó el repo en %s", sub)
	}
	if realPath(t, g.Root) != repo || realPath(t, g.TopLevel) != repo || g.Branch != "main" || g.Dirty ||
		g.Unpushed != -1 || g.Remote != "" || g.Head != runGit(t, repo, "rev-parse", "HEAD") {
		t.Errorf("repo limpio: %+v", g)
	}
	// Fidelidad reducida a propósito: un archivo no seguido no cuenta.
	os.WriteFile(filepath.Join(repo, "nuevo.txt"), []byte("x"), 0o644)
	if g := Git(ctx, repo); g.Dirty {
		t.Error("Dirty = true solo con un archivo no seguido")
	}
	os.Remove(filepath.Join(repo, "nuevo.txt"))
	os.WriteFile(filepath.Join(repo, "a.txt"), []byte("cambiado\n"), 0o644)
	if g := Git(ctx, repo); !g.Dirty {
		t.Error("Dirty = false con un archivo seguido modificado")
	}
	runGit(t, repo, "checkout", "-q", "--", "a.txt")

	bare := filepath.Join(realPath(t, t.TempDir()), "remoto.git")
	runGit(t, repo, "init", "-q", "--bare", bare)
	runGit(t, repo, "remote", "add", "origin", bare)
	runGit(t, repo, "push", "-q", "-u", "origin", "main")
	if g := Git(ctx, repo); g.Unpushed != 0 || g.Remote != bare {
		t.Errorf("tras push: %+v", g)
	}
	runGit(t, repo, "commit", "-q", "--allow-empty", "-m", "local")
	if g := Git(ctx, repo); g.Unpushed != 1 {
		t.Errorf("con un commit local: Unpushed = %d", g.Unpushed)
	}

	wt := filepath.Join(realPath(t, t.TempDir()), "wt")
	runGit(t, repo, "worktree", "add", "-q", "-b", "rama-wt", wt)
	gw := Git(ctx, wt)
	if gw == nil || realPath(t, gw.TopLevel) != wt || realPath(t, gw.Root) != repo || gw.Branch != "rama-wt" {
		t.Errorf("worktree: %+v", gw)
	}
}

func TestConfirmDevNull(t *testing.T) {
	// /dev/null es un dispositivo de caracteres pero no una terminal: no se
	// pregunta, se da la pista de -y y la línea termina (el mensaje de
	// cancelación que venga después empieza en su propia línea).
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out bytes.Buffer
	if ConfirmFrom(f, &out, "¿Seguro?", false) || out.String() != "¿Seguro? [s/N] (sin terminal: no; usa -y)\n" {
		t.Fatalf("/dev/null: %q", out.String())
	}
	if Confirm(&out, "x", true) != true {
		t.Fatal("Confirm con -y")
	}
}
