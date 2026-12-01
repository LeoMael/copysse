package extstore

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extfs"
	"copysse/internal/infra/extkit"
	"copysse/internal/infra/fsx"
	"copysse/internal/infra/lockfile"
)

// hashed es skillAt con su hash.
func hashed(t *testing.T, dir, name string) domain.ExtTrashed {
	t.Helper()
	it := skillAt(t, dir, name)
	files, _, err := extfs.ReadTree(it.Path, extfs.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	it.Hash = extkit.HashTree(files)
	return it
}

// A3: dos restauraciones a la vez no pierden nada.
func TestTwoRestores(t *testing.T) {
	for range 20 {
		home, root := t.TempDir(), filepath.Join(t.TempDir(), "ext-trash")
		tr := Trash{Dir: root}
		out, err := tr.PutExt(ctx, []domain.ExtTrashed{hashed(t, home, "a")})
		if err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		var ok [4]bool
		for i := range ok {
			wg.Go(func() { ok[i] = tr.RestoreExt(ctx, out[0].ID, out[0].Path, false) == nil })
		}
		wg.Wait()
		n := 0
		for _, o := range ok {
			if o {
				n++
			}
		}
		if _, err := os.Stat(filepath.Join(out[0].Path, "SKILL.md")); err != nil || n != 1 || entries(t, root) != 0 {
			t.Fatalf("%v, %d restauraciones, %d entradas", err, n, entries(t, root))
		}
	}
}

// A3: mientras se mueve, la entrada no se ve ni se puede borrar, y el candado
// está cogido.
func TestHiddenUntilDone(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ext-trash")
	a, b := skillAt(t, home, "a"), skillAt(t, home, "b")
	var tr Trash
	tr = Trash{Dir: root, Mover: fsx.Mover{Rename: func(src, dst string) error {
		other := Trash{Dir: root, Wait: time.Millisecond}
		if l, ws, err := other.ListExt(ctx); err != nil || len(l)+len(ws) != 0 {
			t.Errorf("se ve a medias: %v %v %v", l, ws, err)
		}
		if _, err := other.PutExt(ctx, []domain.ExtTrashed{b}); !errors.Is(err, app.ErrTrashBusy) {
			t.Errorf("sin candado: %v", err)
		}
		if _, _, err := other.SweepExt(ctx, time.Now()); !errors.Is(err, app.ErrTrashBusy) {
			t.Errorf("sin candado: %v", err)
		}
		return os.Rename(src, dst)
	}}}
	out, err := tr.PutExt(ctx, []domain.ExtTrashed{a})
	if err != nil || len(out) != 1 {
		t.Fatal(err)
	}
	if l, _, _ := tr.ListExt(ctx); len(l) != 1 {
		t.Fatalf("%v", l)
	}
	l, err := lockfile.Acquire(ctx, root+".lock", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Release()
	tr = Trash{Dir: root, Wait: time.Millisecond}
	if err := tr.DeleteExt(ctx, []string{out[0].ID}); !errors.Is(err, app.ErrTrashBusy) {
		t.Errorf("borrar: %v", err)
	}
	if err := tr.RestoreExt(ctx, out[0].ID, a.Path, false); !errors.Is(err, app.ErrTrashBusy) {
		t.Errorf("restaurar: %v", err)
	}
}

// Morir a medias: lo que tiene contenido se ve; lo que no, desaparece; lo que
// se estaba borrando, se termina de borrar.
func TestSettle(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ext-trash")
	tr := Trash{Dir: root}
	out, err := tr.PutExt(ctx, []domain.ExtTrashed{hashed(t, home, "a"), hashed(t, home, "b"), hashed(t, home, "c")})
	if err != nil {
		t.Fatal(err)
	}
	mustOK(t, os.Rename(filepath.Join(root, out[0].ID), filepath.Join(root, moving+out[0].ID)),
		os.Rename(filepath.Join(root, out[1].ID), filepath.Join(root, moving+out[1].ID)),
		os.RemoveAll(filepath.Join(root, moving+out[1].ID, dataName)),
		os.Mkdir(filepath.Join(root, moving+out[1].ID, fsx.DefaultPart+"1"), 0o700),
		os.Rename(filepath.Join(root, out[2].ID), filepath.Join(root, deleting+out[2].ID)))
	l, ws, err := tr.ListExt(ctx)
	if err != nil || len(l) != 1 || l[0].Name != "a" || len(ws) != 0 || entries(t, root) != 1 {
		t.Fatalf("%v %v %v", l, ws, err)
	}
	if err := tr.RestoreExt(ctx, l[0].ID, l[0].Path, false); err != nil {
		t.Fatal(err)
	}
}

func mustOK(t *testing.T, errs ...error) {
	t.Helper()
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
}

// B6: una a la que le falta algo no se restaura como buena ni caduca sola.
func TestDamaged(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ext-trash")
	tr := Trash{Dir: root}
	a := hashed(t, home, "a")
	out, err := tr.PutExt(ctx, []domain.ExtTrashed{a})
	if err != nil {
		t.Fatal(err)
	}
	mustOK(t, os.WriteFile(filepath.Join(root, out[0].ID, dataName, "SKILL.md"), []byte("otra"), 0o600))
	if err := tr.RestoreExt(ctx, out[0].ID, a.Path, false); !errors.Is(err, app.ErrExtTrashDamaged) {
		t.Fatalf("%v", err)
	}
	far := time.Now().Add(3 * domain.ExtTrashTTL)
	for _, now := range []time.Time{far, far.Add(2 * domain.TrashGrace)} {
		if n, held, err := tr.SweepExt(ctx, now); n != 0 || held != 1 || err != nil {
			t.Fatalf("%d %d %v", n, held, err)
		}
	}
	if err := tr.RestoreExt(ctx, out[0].ID, a.Path, true); err != nil || entries(t, root) != 0 {
		t.Fatalf("%v %d", err, entries(t, root))
	}
}

// M4: la fecha no borra por sorpresa: ni un reloj que salta, ni al listar.
func TestSweepClock(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ext-trash")
	tr := Trash{Dir: root}
	now := time.Now()
	a := hashed(t, home, "a")
	a.DeletedAt = now.Add(-365 * 24 * time.Hour) // el reloj estuvo mal: el archivo dice la verdad
	if _, err := tr.PutExt(ctx, []domain.ExtTrashed{a}); err != nil {
		t.Fatal(err)
	}
	sweep := func(at time.Time, want int) {
		t.Helper()
		if n, _, err := tr.SweepExt(ctx, at); n != want || err != nil {
			t.Fatalf("%d %v", n, err)
		}
	}
	ahead := now.Add(365 * 24 * time.Hour)
	sweep(now, 0)
	sweep(ahead, 0) // salta un año: se ve caducada por primera vez
	sweep(now, 0)   // y vuelve: la cuenta empieza otra vez
	sweep(ahead, 0)
	sweep(ahead.Add(time.Hour), 0)
	if l, _, _ := tr.ListExt(ctx); len(l) != 1 {
		t.Fatal("se borró")
	}
	sweep(ahead.Add(domain.TrashGrace+time.Minute), 1)
}

// B7: un archivo que aparece en su sitio no se pisa.
func TestRestoreFileNeverOverwrites(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ext-trash")
	p := filepath.Join(home, "c.md")
	mustOK(t, os.WriteFile(p, []byte("vieja"), 0o600))
	tr := Trash{Dir: root}
	out, err := tr.PutExt(ctx, []domain.ExtTrashed{{Tool: domain.ToolClaude, Kind: domain.ExtCommand, Name: "c", Scope: domain.ScopeAccount, Path: p,
		DeletedAt: time.Now()}})
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, out[0].ID, dataName)
	fi, err := os.Lstat(src)
	mustOK(t, err, os.WriteFile(p, []byte("nueva"), 0o600))
	if err := fileBack(fsx.Mover{}, src, p, fi); err == nil { // justo después de mirar que no había nada
		t.Fatal("se pisó")
	}
	if b, _ := os.ReadFile(p); string(b) != "nueva" {
		t.Fatalf("%q", b)
	}
	mustOK(t, os.Remove(p), tr.RestoreExt(ctx, out[0].ID, p, false))
	if b, _ := os.ReadFile(p); string(b) != "vieja" {
		t.Fatalf("%q", b)
	}
}

// Ningún camino, tampoco los que fallan, deja abierto el candado ni un
// descriptor.
func TestNoLeakedLocks(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ext-trash")
	tr := Trash{Dir: root, Wait: time.Millisecond}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	out, err := tr.PutExt(ctx, []domain.ExtTrashed{hashed(t, home, "a")})
	mustOK(t, err, os.WriteFile(filepath.Join(root, out[0].ID, dataName, "SKILL.md"), []byte("otra"), 0o600))
	round := func() {
		for _, c := range []context.Context{ctx, canceled} {
			_, _ = tr.PutExt(c, []domain.ExtTrashed{{Path: filepath.Join(home, "no")}})
			_, _, _ = tr.ListExt(c)
			_ = tr.RestoreExt(c, out[0].ID, out[0].Path, false)
			_ = tr.RestoreExt(c, "x-20261130-100000-00000001", out[0].Path, false)
			_ = tr.DeleteExt(c, []string{"x-20261130-100000-00000001"})
			_, _, _ = tr.SweepExt(c, time.Now())
		}
	}
	fds := func() int {
		l, _ := os.ReadDir("/proc/self/fd")
		return len(l)
	}
	round()
	before := fds()
	for range 20 {
		round()
	}
	if n := fds(); n > before {
		t.Errorf("descriptores %d → %d", before, n)
	}
	l, err := lockfile.Acquire(ctx, root+".lock", 0)
	if err != nil {
		t.Fatalf("candado sin soltar: %v", err)
	}
	l.Release()
}
