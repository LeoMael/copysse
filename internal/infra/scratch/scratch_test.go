package scratch

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

// Con helperEnv, este binario crea una carpeta ahí, dice cuál y espera a morir.
const helperEnv = "COPYSSE_SCRATCH_HELPER"

func TestMain(m *testing.M) {
	if p := os.Getenv(helperEnv); p != "" {
		dir, _, err := New(p, "copysse-hub-")
		if err != nil {
			os.Exit(3)
		}
		_ = os.WriteFile(filepath.Join(dir, "x.copysse"), []byte("en claro"), 0o600)
		_, _ = os.Stdout.WriteString(dir + "\n")
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

var hubRule = Rule{Prefix: "copysse-hub-", MaxAge: 24 * time.Hour, Unmarked: time.Hour, Mine: func(string) bool { return true }}

// La de un proceso muerto por SIGKILL se barre enseguida; la de uno vivo, no,
// por antigua que sea.
func TestSweepDeadProcess(t *testing.T) {
	root := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), helperEnv+"="+root)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	line, _, err := bufio.NewReader(out).ReadLine()
	if err != nil {
		t.Fatal(err)
	}
	outer := Outer(string(line))
	old := time.Now().Add(-48 * time.Hour)
	for _, p := range []string{outer, string(line)} {
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	if n := Sweep(root, time.Now(), hubRule); n != 0 || !exists(string(line)) {
		t.Fatalf("barrió la de un proceso vivo (%d)", n)
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	if n := Sweep(root, time.Now(), hubRule); n != 1 || exists(outer) {
		t.Fatalf("no barrió la de un proceso muerto (%d)", n)
	}
}

func TestNewAndDone(t *testing.T) {
	root := t.TempDir()
	dir, done, err := New(root, "copysse-hub-")
	if err != nil {
		t.Fatal(err)
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 0 {
		t.Errorf("no está vacía: %v", ents)
	}
	if fi, err := os.Stat(dir); err != nil || runtime.GOOS != "windows" && fi.Mode().Perm() != 0o700 {
		t.Errorf("permisos: %v %v", fi, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := done(); err != nil {
			t.Fatal(err)
		}
	}
	if ents, _ := os.ReadDir(root); len(ents) != 0 {
		t.Errorf("queda: %v", ents)
	}
	if _, _, err := New(filepath.Join(root, "no-existe"), "x"); err == nil {
		t.Error("sin carpeta no hay error")
	}
}

// Crear, usar y barrer a la vez: ninguna en uso se pierde y no queda nada.
func TestSweepRace(t *testing.T) {
	root := t.TempDir()
	stop := make(chan struct{})
	var sweeps, users sync.WaitGroup
	for range 2 {
		sweeps.Add(1)
		go func() {
			defer sweeps.Done()
			for {
				select {
				case <-stop:
					return
				default:
					Sweep(root, time.Now(), hubRule)
				}
			}
		}()
	}
	for range 4 {
		users.Add(1)
		go func() {
			defer users.Done()
			for range 200 {
				dir, done, err := New(root, "copysse-hub-")
				if err != nil {
					t.Error(err)
					return
				}
				f := filepath.Join(dir, "x")
				if err := os.WriteFile(f, nil, 0o600); err != nil {
					t.Error(err)
				}
				if !exists(f) {
					t.Error("se perdió una en uso")
				}
				if err := done(); err != nil && runtime.GOOS != "windows" {
					t.Error(err)
				}
			}
		}()
	}
	users.Wait()
	close(stop)
	sweeps.Wait()
	Sweep(root, time.Now(), hubRule)
	if ents, _ := os.ReadDir(root); len(ents) != 0 {
		t.Errorf("queda: %v", ents)
	}
}

// mkOld crea en dir una carpeta privada con un archivo, todo de hace dos días.
func mkOld(t *testing.T, dir, name, file string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	fp := filepath.Join(p, file)
	old := time.Now().Add(-48 * time.Hour)
	for _, err := range []error{os.MkdirAll(filepath.Dir(fp), 0o700), os.WriteFile(fp, []byte("en claro"), 0o600),
		os.Chtimes(fp, old, old), os.Chtimes(filepath.Dir(fp), old, old), os.Chtimes(p, old, old)} {
		if err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func sweepKeeps(t *testing.T, dir string, n int, gone, kept []string, rules ...Rule) {
	t.Helper()
	if got := Sweep(dir, time.Now(), rules...); got != n {
		t.Errorf("borradas: %d, se esperaban %d", got, n)
	}
	for _, p := range gone {
		if exists(p) {
			t.Errorf("sigue %s", p)
		}
	}
	for _, p := range kept {
		if !exists(p) {
			t.Errorf("se borró %s", p)
		}
	}
}

// Sin marca (de una versión anterior) se mira la forma, los permisos y la
// antigüedad, y nunca se toca un enlace, otra cosa, otro prefijo ni lo de otro
// usuario (R8, F1).
func TestSweepUnmarked(t *testing.T) {
	dir := t.TempDir()
	gone := []string{mkOld(t, dir, "copysse-hub-1", "a/x.copysse"), mkOld(t, dir, "copysse-hub-4294967295", "x")}
	busy, theirs := mkOld(t, dir, "copysse-hub-2", "x.part"), mkOld(t, dir, "copysse-hub-3", "x")
	victim := mkOld(t, dir, "fuera", "importante")
	kept := []string{busy, theirs, filepath.Join(victim, "importante"), mkOld(t, dir, "copysse-otra-1", "x"),
		mkOld(t, dir, "copysse-import-1", "x"), mkOld(t, dir, "copysse-hub-", "x"), mkOld(t, dir, "copysse-hub-01", "x"),
		mkOld(t, dir, "copysse-hub-notas", "x"), mkOld(t, dir, "copysse-hub-1-2", "x"), mkOld(t, dir, "copysse-hub-4294967296", "x"),
		mkOld(t, dir, "copysse-hub-5", lockName)} // con candado y sin marca: no se sabe de quién es
	if err := os.Chtimes(filepath.Join(busy, "x.part"), time.Now(), time.Now()); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		open, linked := mkOld(t, dir, "copysse-hub-6", "x"), mkOld(t, dir, "copysse-hub-7", "x")
		if err := os.Chmod(open, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(victim, filepath.Join(linked, "enlace")); err != nil {
			t.Fatal(err)
		}
		old := time.Now().Add(-48 * time.Hour)
		if err := os.Chtimes(linked, old, old); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(victim, filepath.Join(dir, "copysse-hub-8")); err != nil {
			t.Fatal(err)
		}
		// El enlace de dentro es reciente: que no sea eso lo que la salva.
		if ok, _ := hubRule.Reap(linked, time.Now().Add(48*time.Hour)); ok {
			t.Error("se borró una con enlaces")
		}
		kept = append(kept, open, linked, filepath.Join(dir, "copysse-hub-8"))
	}
	file := filepath.Join(dir, "copysse-hub-9")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	r := hubRule
	r.Mine = func(p string) bool { return p != theirs }
	sweepKeeps(t, dir, len(gone), gone, append(kept, file), r, Rule{Prefix: "copysse-import-", MaxAge: time.Hour})
	if Sweep(filepath.Join(dir, "no-existe"), time.Now(), r) != 0 {
		t.Error("sin carpeta no hay nada que borrar")
	}
}

// Con marca: solo la que se hizo para esa carpeta y si no hay nada más dentro;
// sin candado (un disco sin ellos), tras MaxAge.
func TestSweepMarked(t *testing.T) {
	dir := t.TempDir()
	mark := func(p, name string) string {
		if err := os.WriteFile(filepath.Join(p, markName), []byte(markText(name)), 0o600); err != nil {
			t.Fatal(err)
		}
		old := time.Now().Add(-48 * time.Hour)
		for _, q := range []string{filepath.Join(p, markName), p} {
			if err := os.Chtimes(q, old, old); err != nil {
				t.Fatal(err)
			}
		}
		return p
	}
	locked := func(p string) string {
		if err := os.WriteFile(filepath.Join(p, lockName), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	mk := func(name string) string { return mark(mkOld(t, dir, name, "d/x"), name) }
	recent := mk("copysse-ext-4")
	if err := os.WriteFile(filepath.Join(recent, "d", "x"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	more := locked(mk("copysse-ext-5"))
	if err := os.WriteFile(filepath.Join(more, "mio.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	gone := []string{locked(mk("copysse-ext-1")), mk("copysse-ext-2"), mark(mkOld(t, dir, "copysse-ext-3", "d/x"), "copysse-ext-3")}
	kept := []string{recent, filepath.Join(more, "d", "x"), locked(mark(mkOld(t, dir, "copysse-ext-6", "d/x"), "copysse-ext-1")), // una copia
		locked(mk("copysse-ext-mi-copia")), locked(mk("copysse-ext-import-1")), locked(mkOld(t, dir, "copysse-ext-7", "d/x")),
		mkOld(t, dir, "copysse-ext-8", "d/x")}
	sweepKeeps(t, dir, len(gone), gone, kept, Rule{Prefix: "copysse-ext-", MaxAge: 24 * time.Hour})
}

// Si algo de dentro no se deja borrar, la carpeta sigue siendo de copysse: el
// siguiente barrido lo vuelve a intentar.
func TestReapFailKeepsMark(t *testing.T) {
	dir := t.TempDir()
	p := mkOld(t, dir, "copysse-ext-1", "d/x")
	for name, text := range map[string]string{markName: markText("copysse-ext-1"), lockName: ""} {
		if err := os.WriteFile(filepath.Join(p, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r := Rule{Prefix: "copysse-ext-", MaxAge: time.Hour, Remove: func(string) error { return os.ErrPermission }}
	if ok, err := r.Reap(p, time.Now()); ok || err == nil {
		t.Fatal(ok, err)
	}
	if r.Remove = nil; !exists(filepath.Join(p, markName)) {
		t.Fatal("se perdió la marca")
	}
	if ok, err := r.Reap(p, time.Now()); !ok || err != nil || exists(p) {
		t.Fatal(ok, err)
	}
}
