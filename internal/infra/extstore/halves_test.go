package extstore

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/fsx"
)

func put1(t *testing.T, it domain.ExtTrashed) (Trash, string, domain.ExtTrashed) {
	t.Helper()
	tr := Trash{Dir: filepath.Join(t.TempDir(), "ext-trash")}
	out, err := tr.PutExt(ctx, []domain.ExtTrashed{it})
	mustOK(t, err)
	return tr, filepath.Join(tr.Dir, out[0].ID), out[0]
}

func twoFiles(t *testing.T, home string) domain.ExtTrashed {
	t.Helper()
	it := skillAt(t, home, "a")
	mustOK(t, os.MkdirAll(filepath.Join(it.Path, "sub"), 0o755), os.WriteFile(filepath.Join(it.Path, "sub", "x.md"), []byte("x"), 0o644))
	return hashed(t, home, "a")
}

func only(t *testing.T, dir, name string) {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil || len(ents) != 1 || ents[0].Name() != name {
		t.Errorf("%s: %v %v", dir, ents, err)
	}
}

// N6: entre discos, copysse murió borrando el original.
func TestHalves(t *testing.T) {
	// Al volver: la skill está entera y en la papelera quedó parte.
	home := t.TempDir()
	tr, dir, it := put1(t, twoFiles(t, home))
	mustOK(t, os.CopyFS(it.Path, os.DirFS(filepath.Join(dir, dataName))), os.Remove(filepath.Join(dir, dataName, "SKILL.md")))
	if err := tr.RestoreExt(ctx, it.ID, it.Path, false); err != nil || there(dir) {
		t.Errorf("a medio volver: %v", err)
	}
	only(t, home, "a")
	// Al irse: en la papelera está entera y en su sitio quedó parte.
	home = t.TempDir()
	tr, dir, it = put1(t, twoFiles(t, home))
	mustOK(t, os.CopyFS(it.Path, os.DirFS(filepath.Join(dir, dataName))), os.Remove(filepath.Join(it.Path, "SKILL.md")))
	if err := tr.RestoreExt(ctx, it.ID, it.Path, false); err != nil || there(dir) {
		t.Errorf("a medio irse: %v", err)
	}
	only(t, home, "a")
	if b, err := os.ReadFile(filepath.Join(it.Path, "SKILL.md")); err != nil || string(b) != "a" {
		t.Errorf("%q %v", b, err)
	}
	// Lo que hay es otra cosa: nada se toca.
	for _, edit := range []func(p string) error{
		func(p string) error { return os.WriteFile(filepath.Join(p, "SKILL.md"), []byte("b"), 0o644) },
		func(p string) error { return os.WriteFile(filepath.Join(p, "mia.md"), nil, 0o644) },
	} {
		home = t.TempDir()
		tr, dir, it = put1(t, twoFiles(t, home))
		mustOK(t, os.MkdirAll(it.Path, 0o755), edit(it.Path))
		if err := tr.RestoreExt(ctx, it.ID, it.Path, false); !errors.Is(err, fsplan.ErrExists) || !there(filepath.Join(dir, dataName, "SKILL.md")) {
			t.Errorf("otra cosa: %v", err)
		}
		only(t, home, "a")
	}
	// Un archivo suelto que ya volvió.
	home = t.TempDir()
	p := filepath.Join(home, "c.md")
	mustOK(t, os.WriteFile(p, []byte("orden"), 0o644))
	cmd := domain.ExtTrashed{Tool: domain.ToolClaude, Kind: domain.ExtCommand, Name: "c", Scope: domain.ScopeAccount, Path: p, DeletedAt: it.DeletedAt}
	tr, dir, it = put1(t, cmd)
	mustOK(t, os.WriteFile(p, []byte("orden"), 0o644))
	if err := tr.RestoreExt(ctx, it.ID, p, false); err != nil || there(dir) {
		t.Errorf("archivo: %v", err)
	}
}

// N6: las copias a medias de una vuelta (también las que marcaban las
// versiones anteriores) se recogen al restaurar y al borrar.
func TestPartsAtDest(t *testing.T) {
	for _, del := range []bool{false, true} {
		home := t.TempDir()
		tr, _, it := put1(t, hashed(t, home, "a"))
		mustOK(t, os.Mkdir(filepath.Join(home, fsx.DefaultPart+it.ID+"-1"), 0o700), os.Mkdir(filepath.Join(home, fsx.DefaultPart+moving+it.ID+"-2"), 0o700),
			os.Mkdir(filepath.Join(home, fsx.DefaultPart+"x-20261130-100000-00000099-1"), 0o700), os.Mkdir(filepath.Join(home, asidePart+it.ID+"-3"), 0o700))
		want := 2 // la de otra entrada y la skill
		if del {
			want = 1
			mustOK(t, tr.DeleteExt(ctx, []string{it.ID}))
		} else {
			mustOK(t, tr.RestoreExt(ctx, it.ID, it.Path, false))
		}
		if n := entries(t, home); n != want {
			t.Errorf("borrar %v: quedan %d", del, n)
		}
	}
}

// N6: deshacer marca sus copias con el id de la entrada, sin «.new-».
func TestUndoMark(t *testing.T) {
	home := t.TempDir()
	good, calls := hashed(t, home, "a"), 0
	tr := Trash{Dir: filepath.Join(t.TempDir(), "ext-trash")}
	tr.Mover = fsx.Mover{Rename: func(src, dst string) error {
		if calls++; calls == 1 {
			return os.Rename(src, dst) // la primera entra; volver es «entre discos»
		}
		return &os.LinkError{Op: "rename", Old: src, New: dst, Err: errCrossDevice}
	}}
	bad := good
	bad.Path = filepath.Join(home, "no-existe")
	if _, err := tr.PutExt(ctx, []domain.ExtTrashed{good, bad}); err == nil {
		t.Fatal("se esperaba un error")
	}
	if _, err := os.Stat(filepath.Join(good.Path, "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	if got, want := partPrefix(filepath.Join(tr.Dir, moving+"x-20261130-100000-00000001")), fsx.DefaultPart+"x-20261130-100000-00000001-"; got != want {
		t.Errorf("%s", got)
	}
	only(t, home, "a")
}

// N5: lo ilegible se ve y se puede borrar; una entrada vacía se recoge sola.
func TestBroken(t *testing.T) {
	home := t.TempDir()
	tr, dir, it := put1(t, hashed(t, home, "a"))
	mustOK(t, os.WriteFile(filepath.Join(dir, metaName), []byte("{"), 0o600), os.Mkdir(filepath.Join(tr.Dir, "x-20261130-100000-0000000a"), 0o700))
	l, ws, err := tr.ListExt(ctx)
	if err != nil || len(l) != 0 || len(ws) != 1 || entries(t, tr.Dir) != 1 {
		t.Fatalf("%v %v %v", l, ws, err)
	}
	b, err := tr.BrokenExt(ctx)
	if err != nil || len(b) != 1 || b[0].ID != it.ID || b[0].Path != dir || b[0].Why == "" {
		t.Fatalf("%+v %v", b, err)
	}
	mustOK(t, tr.DeleteExt(ctx, []string{it.ID}))
	if b, err := tr.BrokenExt(ctx); err != nil || len(b) != 0 || entries(t, tr.Dir) != 0 {
		t.Fatalf("%+v %v", b, err)
	}
}
