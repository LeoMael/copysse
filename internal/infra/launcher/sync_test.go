package launcher

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/infra/shell"
)

// fakeFns da funciones fijas (las de infra/shell, ya validadas).
type fakeFns struct{ fns []shell.Function }

func (f *fakeFns) Functions([]domain.Account) ([]shell.Function, error) { return f.fns, nil }

func fn(cmd, name, home string) shell.Function {
	return shell.Function{Account: domain.Account{Tool: domain.ToolClaude, Name: name, Home: home, Command: cmd},
		Command: cmd, Bin: "claude", HomeVar: "CLAUDE_CONFIG_DIR", Home: home, TokenVar: "CLAUDE_CODE_OAUTH_TOKEN",
		TokenFile: "/tokens/claude-" + name}
}

// env es una carpeta de comandos, un copysse falso y un launchers.json, todo
// en temporales.
type env struct {
	dir, bin, target, manifest string
	fns                        *fakeFns
	in                         *Installer
}

func newEnv(t *testing.T, goos string) *env {
	t.Helper()
	dir := t.TempDir()
	e := &env{dir: dir, bin: filepath.Join(dir, "bin"), target: filepath.Join(dir, "app", "copysse"),
		manifest: filepath.Join(dir, "cfg", ManifestName), fns: &fakeFns{}}
	if err := os.MkdirAll(filepath.Dir(e.target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(e.target, []byte("copysse binario v1"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.in = &Installer{Functions: e.fns, BinDir: func() (string, error) { return e.bin, nil },
		Target: func() (string, error) { return e.target, nil }, Manifest: e.manifest, goos: goos}
	return e
}

func (e *env) sync(t *testing.T) (written, removed, missing []string, warns int) {
	t.Helper()
	rep, err := e.in.SyncLaunchers(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	return rep.Written, rep.Removed, rep.Missing, len(rep.Warnings)
}

func (e *env) manifestEntries(t *testing.T) []Entry {
	t.Helper()
	b, err := os.ReadFile(e.manifest)
	if err != nil {
		t.Fatal(err)
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "tok-") {
		t.Error("launchers.json lleva un secreto")
	}
	return m.Launchers
}

// Unix: un script 0755 con la marca por cuenta extra; nunca para la
// principal ni para el comando de la herramienta a secas (cuenta activa).
func TestSyncUnixScripts(t *testing.T) {
	e := newEnv(t, "linux")
	main := fn("claude", domain.DefaultAccount, "/h/.claude")
	main.Account.IsDefault = true
	active := fn("claude", "2", "/h/.claude-2")
	active.Active = true
	e.fns.fns = []shell.Function{main, fn("claude2", "2", "/h/.claude-2"), active, fn("claude-w", "w", "/h/w")}
	written, _, missing, warns := e.sync(t)
	if len(written) != 2 || len(missing) != 0 || warns != 0 {
		t.Fatalf("escritos=%v faltan=%v avisos=%d", written, missing, warns)
	}
	p := filepath.Join(e.bin, "claude2")
	b, _ := os.ReadFile(p)
	fi, _ := os.Stat(p)
	if !strings.HasPrefix(string(b), "#!/bin/sh\n"+Marker) || !strings.Contains(string(b), "exec '"+e.target+"' launch 'claude2' -- \"$@\"") ||
		fi.Mode().Perm() != 0o755 {
		t.Errorf("script %o:\n%s", fi.Mode().Perm(), b)
	}
	if _, err := os.Stat(filepath.Join(e.bin, "claude")); !os.IsNotExist(err) {
		t.Error("se creó un lanzador con el nombre de la herramienta")
	}
	ents := e.manifestEntries(t)
	if len(ents) != 2 || ents[0].Command != "claude-w" || ents[1].Command != "claude2" || ents[1].Home != "/h/.claude-2" ||
		ents[1].TokenFile != "/tokens/claude-2" || ents[1].EnvVar != "CLAUDE_CONFIG_DIR" {
		t.Errorf("manifiesto: %+v", ents)
	}
	// Idempotente.
	if written, _, _, _ := e.sync(t); len(written) != 0 {
		t.Errorf("segunda pasada escribió %v", written)
	}
	rep, _ := e.in.LauncherStatus(context.Background(), nil)
	if !rep.Ready() || len(rep.Commands) != 2 {
		t.Errorf("estado: %+v", rep)
	}
	if !e.in.IsLauncher(p) || e.in.IsLauncher(e.target) {
		t.Error("IsLauncher")
	}
}

// Quitar una cuenta quita su lanzador (si sigue siendo nuestro); un archivo
// ajeno con el mismo nombre nunca se toca.
func TestSyncRemovesOnlyOurs(t *testing.T) {
	e := newEnv(t, "linux")
	e.fns.fns = []shell.Function{fn("claude2", "2", "/h/2"), fn("claude3", "3", "/h/3")}
	e.sync(t)
	// claude3 lo reemplaza el usuario por otro programa: ya no es nuestro.
	if err := os.WriteFile(filepath.Join(e.bin, "claude3"), []byte("#!/bin/sh\necho mío\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.fns.fns = nil
	_, removed, _, _ := e.sync(t)
	if len(removed) != 1 || removed[0] != filepath.Join(e.bin, "claude2") {
		t.Fatalf("quitados: %v", removed)
	}
	if b, _ := os.ReadFile(filepath.Join(e.bin, "claude3")); string(b) != "#!/bin/sh\necho mío\n" {
		t.Error("se tocó un archivo ajeno")
	}
	if ents := e.manifestEntries(t); len(ents) != 0 {
		t.Errorf("manifiesto: %+v", ents)
	}
	// Un archivo ajeno donde iría un lanzador: aviso, falta, y no se pisa.
	e.fns.fns = []shell.Function{fn("claude3", "3", "/h/3")}
	_, _, missing, warns := e.sync(t)
	if len(missing) != 1 || warns != 1 {
		t.Errorf("ajeno: faltan=%v avisos=%d", missing, warns)
	}
	if rep, _ := e.in.LauncherStatus(context.Background(), nil); rep.Ready() {
		t.Error("estado listo con un archivo ajeno")
	}
}

// Un lanzador nuestro desactualizado (otro copysse, otra carpeta) se
// reemplaza; uno sin marca no.
func TestSyncReplacesStale(t *testing.T) {
	e := newEnv(t, "linux")
	e.fns.fns = []shell.Function{fn("claude2", "2", "/h/2")}
	e.sync(t)
	e.target = filepath.Join(e.dir, "app", "copysse-nuevo")
	if err := os.WriteFile(e.target, []byte("v2"), 0o755); err != nil {
		t.Fatal(err)
	}
	if rep, _ := e.in.LauncherStatus(context.Background(), nil); rep.Ready() {
		t.Error("desactualizado y listo")
	}
	if written, _, _, _ := e.sync(t); len(written) != 1 {
		t.Fatalf("no se reemplazó: %v", written)
	}
	if b, _ := os.ReadFile(filepath.Join(e.bin, "claude2")); !strings.Contains(string(b), "copysse-nuevo") {
		t.Errorf("script: %s", b)
	}
	// Cambia la carpeta de la cuenta: el archivo es igual, pero el manifiesto no.
	e.fns.fns = []shell.Function{fn("claude2", "2", "/h/otra")}
	if rep, _ := e.in.LauncherStatus(context.Background(), nil); rep.Ready() {
		t.Error("manifiesto desactualizado y listo")
	}
	e.sync(t)
	if ents := e.manifestEntries(t); ents[0].Home != "/h/otra" {
		t.Errorf("manifiesto: %+v", ents)
	}
}

// Windows (simulado): claude2.exe es un enlace duro a copysse.exe; su sha256
// lo reconoce como nuestro aunque copysse.exe se reemplace; uno ajeno no se
// toca.
func TestSyncWindowsHardLink(t *testing.T) {
	e := newEnv(t, "windows")
	e.fns.fns = []shell.Function{fn("claude2", "2", `C:\h\2`)}
	written, _, missing, _ := e.sync(t)
	exe := filepath.Join(e.bin, "claude2.exe")
	if len(written) != 1 || written[0] != exe || len(missing) != 0 || !sameFile(exe, e.target) {
		t.Fatalf("escritos=%v faltan=%v mismo=%v", written, missing, sameFile(exe, e.target))
	}
	if ents := e.manifestEntries(t); len(ents) != 1 || ents[0].SHA256 == "" {
		t.Fatalf("manifiesto: %+v", ents)
	}
	// Se instala otra versión de copysse (archivo nuevo): el lanzador viejo
	// sigue siendo nuestro y se reemplaza por un enlace al nuevo.
	if err := os.Remove(e.target); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(e.target, []byte("copysse binario v2"), 0o755); err != nil {
		t.Fatal(err)
	}
	if written, _, _, _ := e.sync(t); len(written) != 1 || !sameFile(exe, e.target) {
		t.Fatalf("no se actualizó: %v", written)
	}
	// Quitar la cuenta lo quita.
	e.fns.fns = nil
	if _, removed, _, _ := e.sync(t); len(removed) != 1 {
		t.Fatalf("quitados: %v", removed)
	}
	// Un claude2.exe ajeno no se toca.
	if err := os.WriteFile(exe, []byte("otro programa"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.fns.fns = []shell.Function{fn("claude2", "2", `C:\h\2`)}
	if _, _, missing, warns := e.sync(t); len(missing) != 1 || warns != 1 {
		t.Errorf("ajeno: %v %d", missing, warns)
	}
	if b, _ := os.ReadFile(exe); string(b) != "otro programa" {
		t.Error("se pisó un ejecutable ajeno")
	}
}

// Si no se puede enlazar, se copia (y la copia cuenta como al día).
func TestLinkOrCopyFallback(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "copysse.exe")
	if err := os.WriteFile(src, []byte("binario"), 0o755); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "no-existe", "x.exe")
	if _, err := linkOrCopy(src, dst); err == nil {
		t.Error("carpeta inexistente")
	}
	dst = filepath.Join(dir, "claude2.exe")
	if err := copyFile(src, dst); err != nil || !sameContent(src, dst) || sameFile(src, dst) {
		t.Errorf("copia: %v", err)
	}
}

// Sin copysse al que apuntar, faltan todos y se avisa (no se escribe nada).
func TestSyncWithoutTarget(t *testing.T) {
	e := newEnv(t, "linux")
	e.in.Target = func() (string, error) { return "", nil }
	e.fns.fns = []shell.Function{fn("claude2", "2", "/h/2")}
	written, _, missing, warns := e.sync(t)
	if len(written) != 0 || len(missing) != 1 || warns != 1 {
		t.Errorf("escritos=%v faltan=%v avisos=%d", written, missing, warns)
	}
	// Sin cuentas extra ni manifiesto previo, no se crea nada.
	e2 := newEnv(t, "linux")
	e2.sync(t)
	if _, err := os.Stat(e2.manifest); !os.IsNotExist(err) {
		t.Error("se creó launchers.json sin lanzadores")
	}
	if _, err := os.Stat(e2.bin); !os.IsNotExist(err) {
		t.Error("se creó la carpeta de comandos sin lanzadores")
	}
}
