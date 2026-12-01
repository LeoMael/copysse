package trash

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/fsx"
)

const id1 = "t-20261130-000000-00000001"

// account es una cuenta con una conversación y sus restos.
type account struct {
	t     *testing.T
	base  string
	store Store
	put   app.TrashPut
	check int // cuántas veces se llamó a Check
	fail  func(n int) error
}

func newAccount(t *testing.T) *account {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := &account{t: t, base: filepath.Join(dir, "cuenta"), store: Store{Dir: filepath.Join(dir, "config", "trash")}}
	for p, data := range map[string]string{"projects/p/c.jsonl": "registro", "projects/p/c/sub/a.jsonl": "sub", "projects/p/memory/M.md": "memoria",
		"todos/c-1.json": "1", "todos/c-2.json": "2", "todos/otra-1.json": "x", "index.jsonl": `{"id":"a"}` + "\n" + `{"id":"c","n":1}` + "\nrota {\n" +
			`{"id":"c","n":2}` + "\n" + `{"id":"b"}`} {
		a.write(p, data)
	}
	a.put = app.TrashPut{Files: app.ChatFiles{Log: a.path("projects/p/c.jsonl"), IDs: []string{"c"}, Owned: app.SessionPurge{
		Paths: []string{a.path("projects/p/c.jsonl"), a.path("projects/p/c"), a.path("file-history/c")},
		Match: []app.PurgeMatch{{Dir: a.path("todos"), Prefix: "c-", Suffix: ".json"}},
		Lines: []app.PurgeLines{{Path: a.path("index.jsonl"), Key: []string{"id"}, Values: []string{"c"}}, {Path: a.path("no-existe.jsonl"),
			Key: []string{"id"}, Values: []string{"c"}}}}},
		Entry: domain.TrashEntry{ID: id1, Tool: "claude", Account: "default", Base: a.base, Chat: "c", At: time.Now()},
		Check: func(context.Context) error {
			a.check++
			if a.fail != nil {
				return a.fail(a.check)
			}
			return nil
		}}
	return a
}

func (a *account) path(rel string) string { return filepath.Join(a.base, filepath.FromSlash(rel)) }

func (a *account) write(rel, data string) {
	a.t.Helper()
	p := a.path(rel)
	if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, []byte(data), 0o640)); err != nil {
		a.t.Fatal(err)
	}
}

// tree es el contenido de la cuenta.
func (a *account) tree() map[string]string {
	a.t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(a.base, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(p)
		rel, _ := filepath.Rel(a.base, p)
		out[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil {
		a.t.Fatal(err)
	}
	return out
}

func (a *account) same(want map[string]string, what string) {
	a.t.Helper()
	got := a.tree()
	for k, v := range want {
		if got[k] != v {
			a.t.Errorf("%s: %s = %q, quiero %q", what, k, got[k], v)
		}
	}
	if len(got) != len(want) {
		a.t.Errorf("%s: %d archivos, quiero %d: %v", what, len(got), len(want), got)
	}
}

func (a *account) entries() []domain.TrashEntry {
	a.t.Helper()
	list, ws, err := a.store.List(context.Background())
	if err != nil || len(ws) != 0 {
		a.t.Fatal(ws, err)
	}
	return list
}

func TestPutAndRestore(t *testing.T) {
	a := newAccount(t)
	before := a.tree()
	es, err := a.store.Put(context.Background(), a.put)
	if err != nil {
		t.Fatal(err)
	}
	e := es[0]
	if a.check != 2 || len(e.Files) != 4 || e.Files[0].Path != "projects/p/c.jsonl" || e.Size != 8+3+1+1 {
		t.Errorf("%d comprobaciones, %+v", a.check, e)
	}
	a.same(map[string]string{"projects/p/memory/M.md": "memoria", "todos/otra-1.json": "x",
		"index.jsonl": `{"id":"a"}` + "\nrota {\n" + `{"id":"b"}`}, "en la papelera")
	for p, mode := range map[string]fs.FileMode{a.store.Dir: 0o700, filepath.Join(a.store.Dir, id1): 0o700,
		filepath.Join(a.store.Dir, id1, manifestName): 0o600, a.path("index.jsonl"): 0o640} {
		if fi, err := os.Stat(p); err != nil || runtime.GOOS != "windows" && fi.Mode().Perm() != mode {
			t.Errorf("%s: %v %v", p, fi, err)
		}
	}
	list := a.entries()
	if len(list) != 1 || list[0].ID != id1 || len(list[0].Lines) != 1 || len(list[0].Lines[0].Lines) != 2 {
		t.Fatalf("%+v", list)
	}
	if _, err := a.store.Restore(context.Background(), id1, filepath.Join(a.base, "otra"), false); err == nil {
		t.Error("restauró en otra carpeta")
	}
	if _, err := a.store.Restore(context.Background(), id1, a.base, false); err != nil {
		t.Fatal(err)
	}
	before["index.jsonl"] = `{"id":"a"}` + "\nrota {\n" + `{"id":"b"}` + "\n" + `{"id":"c","n":1}` + "\n" + `{"id":"c","n":2}` + "\n"
	a.same(before, "restaurada")
	if fi, _ := os.Stat(a.path("projects/p/c.jsonl")); time.Since(fi.ModTime()).Abs() > time.Minute {
		t.Error("al restaurar, la fecha tiene que ser la de ahora")
	}
	if len(a.entries()) != 0 {
		t.Error("la entrada sigue en la papelera")
	}
	if _, err := a.store.Restore(context.Background(), id1, a.base, false); !errors.Is(err, app.ErrTrashMissing) {
		t.Error(err)
	}
}

// Un fallo en cualquier punto lo deja todo como estaba, sin entrada.
func TestPutRollsBack(t *testing.T) {
	boom := errors.New("boom")
	for n := 1; n <= 4; n++ {
		a := newAccount(t)
		before, moves := a.tree(), 0
		a.store.Mover = fsx.Mover{Rename: func(src, dst string) error {
			if strings.HasPrefix(dst, a.store.Dir) {
				if moves++; moves == n {
					return boom
				}
			}
			return os.Rename(src, dst)
		}}
		if _, err := a.store.Put(context.Background(), a.put); !errors.Is(err, boom) {
			t.Fatalf("%d: %v", n, err)
		}
		a.same(before, "deshecho")
		if len(a.entries()) != 0 {
			t.Error("quedó una entrada")
		}
	}
	for n := 1; n <= 2; n++ { // abierta justo antes, o con todo ya movido
		a := newAccount(t)
		before := a.tree()
		a.fail = func(i int) error {
			if i == n {
				return boom
			}
			return nil
		}
		if _, err := a.store.Put(context.Background(), a.put); !errors.Is(err, boom) {
			t.Fatalf("%d: %v", n, err)
		}
		a.same(before, "deshecho tras comprobar")
		if len(a.entries()) != 0 {
			t.Error("quedó una entrada")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := newAccount(t).store.Put(ctx, newAccount(t).put); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
}

// Otro sistema de archivos: se copia y se borra.
func TestPutCrossDevice(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("EXDEV es de Unix")
	}
	a := newAccount(t)
	a.write("projects/p/c/mas.txt", "más")
	if err := os.Symlink("/etc/passwd", a.path("projects/p/c/enlace")); err != nil {
		t.Fatal(err)
	}
	a.store.Mover = fsx.Mover{Rename: func(src, dst string) error {
		return &os.LinkError{Op: "rename", Old: src, New: dst, Err: syscall.EXDEV}
	}}
	if _, err := a.store.Put(context.Background(), a.put); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(a.path("projects/p/c")); !errors.Is(err, fs.ErrNotExist) {
		t.Error(err)
	}
	if _, err := a.store.Restore(context.Background(), id1, a.base, false); err != nil {
		t.Fatal(err)
	}
	if got, err := os.Readlink(a.path("projects/p/c/enlace")); err != nil || got != "/etc/passwd" {
		t.Errorf("el enlace se siguió: %q %v", got, err)
	}
	if a.tree()["projects/p/c/mas.txt"] != "más" {
		t.Error("se perdió un archivo")
	}
}

// Si la copia entre discos queda sin poder borrar el original, no se pierde
// nada: la entrada se queda.
func TestRollbackKeepsLeftovers(t *testing.T) {
	a := newAccount(t)
	m := newMover(a.store, filepath.Join(a.store.Dir, moving+id1), domain.TrashEntry{ID: id1, Base: a.base})
	f := domain.TrashFile{Path: "projects/p/c.jsonl"}
	if err := os.MkdirAll(filepath.Dir(m.stored(f)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(m.stored(f), []byte("copia"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.rollback(); err == nil {
		t.Error("sin error")
	}
	if _, err := os.Stat(m.stored(f)); err != nil {
		t.Errorf("se borró la copia: %v", err)
	}
}

func TestRestoreNeverOverwrites(t *testing.T) {
	for _, rel := range []string{"projects/p/c.jsonl", "projects/p/c/nuevo", "todos/c-2.json"} {
		a := newAccount(t)
		if _, err := a.store.Put(context.Background(), a.put); err != nil {
			t.Fatal(err)
		}
		a.write(rel, "NUEVO")
		before := a.tree()
		if _, err := a.store.Restore(context.Background(), id1, a.base, false); !errors.Is(err, app.ErrTrashConflict) {
			t.Errorf("%s: %v", rel, err)
		}
		a.same(before, "conflicto")
		if len(a.entries()) != 1 {
			t.Error("la entrada desapareció")
		}
		if err := os.RemoveAll(a.path(strings.TrimSuffix(rel, "/nuevo"))); err != nil {
			t.Fatal(err)
		}
		if _, err := a.store.Restore(context.Background(), id1, a.base, false); err != nil {
			t.Errorf("sin conflicto: %v", err)
		}
	}
}

// Un fallo al devolver algo deja lo demás otra vez en la papelera.
func TestRestoreRollsBack(t *testing.T) {
	a := newAccount(t)
	if _, err := a.store.Put(context.Background(), a.put); err != nil {
		t.Fatal(err)
	}
	before := a.tree()
	boom := errors.New("boom")
	bad := a.store
	bad.Mover = fsx.Mover{Rename: func(src, dst string) error {
		if dst == a.path("projects/p/c") {
			return boom
		}
		return os.Rename(src, dst)
	}}
	if _, err := bad.Restore(context.Background(), id1, a.base, false); !errors.Is(err, boom) {
		t.Fatal(err)
	}
	a.same(before, "deshecho")
	if _, err := a.store.Restore(context.Background(), id1, a.base, false); err != nil {
		t.Fatalf("después se puede: %v", err)
	}
}

// copysse murió a mitad de mover: la entrada se restaura con lo que tenga.
func TestRestoreHalfMoved(t *testing.T) {
	a := newAccount(t)
	before := a.tree()
	e, err := a.store.describe(context.Background(), a.put)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := a.store.create(*e)
	if err != nil {
		t.Fatal(err)
	}
	m := newMover(a.store, dir, *e)
	if err := m.out(e.Files[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := a.store.Restore(context.Background(), id1, a.base, false); err != nil {
		t.Fatal(err)
	}
	a.same(before, "a medias")
}

func TestLinksAreNotFollowed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("enlaces simbólicos")
	}
	ctx := context.Background()
	a := newAccount(t)
	outside := filepath.Join(filepath.Dir(a.base), "fuera")
	if err := errors.Join(os.MkdirAll(outside, 0o700), os.WriteFile(filepath.Join(outside, "c-9.json"), []byte("no"), 0o600),
		os.Rename(a.path("todos"), a.path("todos-real")), os.Symlink(outside, a.path("todos")),
		os.MkdirAll(a.path("file-history"), 0o700), os.Symlink(outside, a.path("file-history/c"))); err != nil {
		t.Fatal(err)
	}
	found, err := a.store.Measure(ctx, a.base, a.put.Files.Owned)
	if err != nil || len(found.Files) != 2 || len(found.Skipped) != 2 {
		t.Fatalf("%+v %v", found, err)
	}
	if _, err := a.store.Put(ctx, a.put); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(outside, "c-9.json")); err != nil {
		t.Errorf("se tocó lo de fuera: %v", err)
	}
	// Al restaurar, una carpeta que ahora es un enlace: nada.
	if err := errors.Join(os.RemoveAll(a.path("projects")), os.Symlink(outside, a.path("projects"))); err != nil {
		t.Fatal(err)
	}
	if _, err := a.store.Restore(ctx, id1, a.base, false); err == nil {
		t.Error("restauró a través de un enlace")
	}
	if ents, _ := os.ReadDir(outside); len(ents) != 1 {
		t.Errorf("escribió fuera: %v", ents)
	}
	// El registro es un enlace, está fuera o la papelera es un enlace: error.
	b := newAccount(t)
	log := b.put.Files.Log
	if err := errors.Join(os.Rename(log, log+".x"), os.Symlink(log+".x", log)); err != nil {
		t.Fatal(err)
	}
	if _, err := b.store.Put(ctx, b.put); err == nil {
		t.Error("movió un enlace")
	}
	c := newAccount(t)
	c.put.Files.Owned.Paths = append(c.put.Files.Owned.Paths, filepath.Join(c.base, "..", "fuera"))
	if _, err := c.store.Put(ctx, c.put); err == nil {
		t.Error("movió algo de fuera de la cuenta")
	}
	d := newAccount(t)
	if err := errors.Join(os.MkdirAll(filepath.Dir(d.store.Dir), 0o700), os.Symlink(outside, d.store.Dir)); err != nil {
		t.Fatal(err)
	}
	if _, err := d.store.Put(ctx, d.put); err == nil {
		t.Error("usó una papelera que es un enlace")
	}
}

func TestDelete(t *testing.T) {
	ctx := context.Background()
	a := newAccount(t)
	if _, err := a.store.Put(ctx, a.put); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"..", "t-x", "", "../" + id1} {
		if err := a.store.Delete(ctx, bad); err == nil {
			t.Errorf("Delete(%q)", bad)
		}
	}
	if err := a.store.Delete(ctx, id1); err != nil {
		t.Fatal(err)
	}
	if ents, _ := os.ReadDir(a.store.Dir); len(ents) != 0 {
		t.Errorf("queda %v", ents)
	}
	// Un borrado a medias se termina al listar.
	if err := os.MkdirAll(filepath.Join(a.store.Dir, deleting+id1, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	a.entries()
	if ents, _ := os.ReadDir(a.store.Dir); len(ents) != 0 {
		t.Errorf("queda %v", ents)
	}
}

// Un manifiesto dañado o con rutas que se salen es un aviso, nunca se usa.
func TestDamagedManifest(t *testing.T) {
	ctx := context.Background()
	for name, edit := range map[string]func(string) string{
		"roto":   func(s string) string { return s[:20] },
		"sale":   func(s string) string { return strings.Replace(s, "projects/p/c.jsonl", "../../x", 1) },
		"otro":   func(s string) string { return strings.Replace(s, id1, "t-20261130-000000-00000002", 1) },
		"nuevo":  func(s string) string { return strings.Replace(s, `"format": 1`, `"format": 9`, 1) },
		"nada":   func(string) string { return "{}" },
		"lineas": func(s string) string { return strings.Replace(s, `"path": "index.jsonl"`, `"path": "/etc/x"`, 1) },
	} {
		a := newAccount(t)
		if _, err := a.store.Put(ctx, a.put); err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(a.store.Dir, id1, manifestName)
		data, _ := os.ReadFile(p)
		if err := os.WriteFile(p, []byte(edit(string(data))), 0o600); err != nil {
			t.Fatal(err)
		}
		list, ws, err := a.store.List(ctx)
		if err != nil || len(list) != 0 || len(ws) != 1 {
			t.Errorf("%s: %v %v %v", name, list, ws, err)
		}
		if _, err := a.store.Restore(ctx, id1, a.base, false); err == nil {
			t.Errorf("%s: restauró", name)
		}
	}
}

// Si otro proceso escribe en el registro compartido mientras se lee, se deja
// como está.
func TestSharedLogChanges(t *testing.T) {
	a := newAccount(t)
	data, fi, err := readShared(a.base, a.path("index.jsonl"))
	if err != nil || len(data) == 0 {
		t.Fatal(err)
	}
	a.write("index.jsonl", string(data)+"\n{\"id\":\"nuevo\"}\n")
	if err := replaceShared(a.path("index.jsonl"), fi, []byte("x")); !errors.Is(err, errChanged) {
		t.Error(err)
	}
	if !strings.Contains(a.tree()["index.jsonl"], "nuevo") {
		t.Error("se pisó lo nuevo")
	}
}
