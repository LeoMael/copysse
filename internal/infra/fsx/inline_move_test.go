package fsx

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"copysse/internal/fsplan"
)

func TestApplyInlineData(t *testing.T) {
	_, dst, o := env(t)
	p := filepath.Join(dst, "a", "f.json")
	empty := filepath.Join(dst, "vacio")
	m := write(t, filepath.Join(dst, "MEMORY.md"), "uno\n")
	r, err := apply(t, o,
		fsplan.Put{Dst: p, Data: []byte("hola"), Transform: upper},
		fsplan.Put{Dst: empty, Data: []byte{}},
		fsplan.AppendMissingLines{Dst: m, Data: []byte("uno\ndos\n")})
	if err != nil {
		t.Fatal(err)
	}
	if read(t, p) != "HOLA" || read(t, empty) != "" || read(t, m) != "uno\ndos\n" {
		t.Errorf("contenido: %q %q %q", read(t, p), read(t, empty), read(t, m))
	}
	if len(r.Written) != 3 || r.Added[m] != 1 {
		t.Errorf("resultado %+v", r)
	}
	r, err = apply(t, o, fsplan.Put{Dst: p, Data: []byte("HOLA"), Policy: fsplan.SkipIfSame})
	if err != nil || len(r.Skipped) != 1 {
		t.Errorf("SkipIfSame en línea: %+v %v", r, err)
	}
}

func TestApplyInlineValidation(t *testing.T) {
	src, dst, o := env(t)
	s := write(t, filepath.Join(src, "f"), "x")
	bad := []fsplan.Op{
		fsplan.Put{Dst: filepath.Join(dst, "a"), Src: s, Data: []byte("x")},
		fsplan.Put{Dst: filepath.Join(dst, "a")},
		fsplan.Put{Dst: "relativa", Data: []byte("x")},
		fsplan.AppendMissingLines{Dst: filepath.Join(dst, "a"), Src: s, Data: []byte("x")},
		&fsplan.AppendMissingLines{Dst: filepath.Join(dst, "a")},
	}
	for i, op := range bad {
		if _, err := apply(t, o, op); err == nil {
			t.Errorf("caso %d: se esperaba error", i)
		}
	}
}

func TestApplyMoveToBackup(t *testing.T) {
	_, dst, o := env(t)
	dir := filepath.Join(dst, "viejo")
	write(t, filepath.Join(dir, "x"), "x")
	f := write(t, filepath.Join(dst, "f"), "f")
	gone := filepath.Join(dst, "no-existe")
	put := filepath.Join(dst, "nuevo")
	r, err := apply(t, o, fsplan.MoveToBackup{Path: dir}, &fsplan.MoveToBackup{Path: f}, fsplan.MoveToBackup{Path: gone},
		fsplan.Put{Dst: put, Data: []byte("n")})
	if err != nil {
		t.Fatal(err)
	}
	missing(t, dir)
	missing(t, f)
	if read(t, filepath.Join(r.BackupDir, backupRel(dir), "x")) != "x" || read(t, filepath.Join(r.BackupDir, backupRel(f))) != "f" {
		t.Error("el respaldo no tiene lo movido")
	}
	if len(r.MovedToBackup) != 2 || len(r.Skipped) != 1 || r.Skipped[0] != gone || len(r.Written) != 1 {
		t.Errorf("resultado %+v", r)
	}
}

func TestApplyMoveToBackupDryRun(t *testing.T) {
	_, dst, o := env(t)
	f := write(t, filepath.Join(dst, "f"), "f")
	before := snapshot(t, dst)
	o.DryRun = true
	r, err := apply(t, o, fsplan.MoveToBackup{Path: f})
	if err != nil {
		t.Fatal(err)
	}
	sameSnapshot(t, before, snapshot(t, dst))
	if len(r.MovedToBackup) != 1 || len(r.Written) != 0 {
		t.Errorf("resultado %+v", r)
	}
}

func TestApplyMoveToBackupRollback(t *testing.T) {
	_, dst, o := env(t)
	f := write(t, filepath.Join(dst, "f"), "f")
	fail := filepath.Join(dst, "z")
	before := snapshot(t, dst)
	failZ := func(from, to string) error {
		if to == fail {
			return errors.New("disco lleno")
		}
		return os.Rename(from, to)
	}
	r, err := applyWith(t, failZ, o, fsplan.MoveToBackup{Path: f}, fsplan.Put{Dst: fail, Data: []byte("z")})
	if err == nil {
		t.Fatal("se esperaba error")
	}
	sameSnapshot(t, before, snapshot(t, dst))
	if !r.RolledBack || len(r.MovedToBackup) != 0 {
		t.Errorf("resultado %+v", r)
	}
}

func TestApplyMoveToBackupValidation(t *testing.T) {
	_, dst, o := env(t)
	dir := filepath.Join(dst, "d")
	bad := [][]fsplan.Op{
		{fsplan.MoveToBackup{Path: "relativa"}},
		{fsplan.MoveToBackup{}},
		{fsplan.MoveToBackup{Path: dir}, fsplan.Put{Dst: dir, Data: []byte("x")}},
		{fsplan.MoveToBackup{Path: dir}, fsplan.Put{Dst: filepath.Join(dir, "x"), Data: []byte("x")}},
		{fsplan.MoveToBackup{Path: filepath.Join(dir, "x")}, fsplan.PutTree{Dst: dir, Src: dst, Policy: fsplan.Replace}},
	}
	for i, ops := range bad {
		if _, err := apply(t, o, ops...); err == nil {
			t.Errorf("caso %d: se esperaba error", i)
		}
	}
}
