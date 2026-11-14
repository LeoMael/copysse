package fsx

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"copysse/internal/fsplan"
)

var now = time.Date(2026, 11, 13, 10, 0, 0, 0, time.UTC)

// env prepara un origen y un destino vacíos y opciones con respaldo.
func env(t *testing.T) (src, dst string, o fsplan.ApplyOptions) {
	t.Helper()
	base := t.TempDir()
	src, dst = filepath.Join(base, "src"), filepath.Join(base, "dst")
	for _, d := range []string{src, dst} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return src, dst, fsplan.ApplyOptions{BackupRoot: filepath.Join(base, "backup"), Now: now}
}

func upper(dst io.Writer, src io.Reader) (fsplan.Stats, error) {
	b, err := io.ReadAll(src)
	if err != nil {
		return fsplan.Stats{}, err
	}
	_, err = dst.Write(bytes.ToUpper(b))
	return fsplan.Stats{Changed: 1, Invalid: 2}, err
}

func apply(t *testing.T, o fsplan.ApplyOptions, ops ...fsplan.Op) (*fsplan.Result, error) {
	t.Helper()
	return Apply(context.Background(), fsplan.Plan{Ops: ops}, o)
}

func TestApplyPutNew(t *testing.T) {
	src, dst, o := env(t)
	s := write(t, filepath.Join(src, "a.jsonl"), "hola")
	d := filepath.Join(dst, "p", "q", "a.jsonl")
	r, err := apply(t, o, fsplan.Put{Dst: d, Src: s, Perm: 0o640, Transform: upper})
	if err != nil {
		t.Fatal(err)
	}
	if read(t, d) != "HOLA" || len(r.Written) != 1 || r.Stats != (fsplan.Stats{Changed: 1, Invalid: 2}) {
		t.Errorf("resultado %+v", r)
	}
	wantPerm(t, d, 0o640)
	if fi, _ := os.Stat(d); !fi.ModTime().Equal(now) {
		t.Errorf("mtime %v", fi.ModTime())
	}
	if r.BackupDir != "" || len(r.MovedToBackup) != 0 {
		t.Errorf("respaldo innecesario: %+v", r)
	}
	missing(t, o.BackupRoot)
	for k := range snapshot(t, dst) {
		if strings.Contains(k, ".copysse-stage-") {
			t.Errorf("quedó la carpeta temporal %s", k)
		}
	}
}

func TestApplyPolicies(t *testing.T) {
	cases := []struct {
		policy      fsplan.Policy
		existing    string
		wantErr     error
		wantContent string
		written     bool
		skipped     bool
		conflict    bool
		moved       bool
	}{
		{fsplan.FailIfExists, "viejo", fsplan.ErrExists, "viejo", false, false, true, false},
		{fsplan.Replace, "viejo", nil, "nuevo", true, false, false, true},
		{fsplan.SkipIfSame, "nuevo", nil, "nuevo", false, true, false, false},
		{fsplan.SkipIfSame, "viejo", fsplan.ErrConflict, "viejo", false, false, true, false},
		{fsplan.KeepExisting, "nuevo", nil, "nuevo", false, true, false, false},
		{fsplan.KeepExisting, "viejo", nil, "viejo", false, false, true, false},
	}
	for _, c := range cases {
		t.Run(c.policy.String()+"/"+c.existing, func(t *testing.T) {
			src, dst, o := env(t)
			s := write(t, filepath.Join(src, "f"), "nuevo")
			d := write(t, filepath.Join(dst, "f"), c.existing)
			other := filepath.Join(dst, "otro")
			r, err := apply(t, o, fsplan.Put{Dst: d, Src: s, Policy: c.policy}, fsplan.Put{Dst: other, Src: s})
			if !errors.Is(err, c.wantErr) || (c.wantErr == nil) != (err == nil) {
				t.Fatalf("err = %v, want %v", err, c.wantErr)
			}
			if read(t, d) != c.wantContent {
				t.Errorf("contenido %q", read(t, d))
			}
			if c.wantErr != nil {
				missing(t, other) // aborta el plan entero
			} else if read(t, other) != "nuevo" {
				t.Error("no se escribió el resto del plan")
			}
			check := func(name string, list []string, want bool) {
				if has := len(list) > 0 && list[0] == d; has != want {
					t.Errorf("%s = %v, want contiene %v", name, list, want)
				}
			}
			check("Written", r.Written, c.written)
			check("Skipped", r.Skipped, c.skipped)
			check("Conflicts", r.Conflicts, c.conflict)
			check("MovedToBackup", r.MovedToBackup, c.moved)
			if c.moved && read(t, filepath.Join(r.BackupDir, backupRel(d))) != "viejo" {
				t.Error("el respaldo no tiene el contenido viejo")
			}
		})
	}
}

func TestApplyDirectoryAsDst(t *testing.T) {
	src, dst, o := env(t)
	s := write(t, filepath.Join(src, "f"), "nuevo")
	d := filepath.Join(dst, "f")
	write(t, filepath.Join(d, "dentro"), "x")
	r, err := apply(t, o, fsplan.Put{Dst: d, Src: s, Policy: fsplan.KeepExisting})
	if err != nil || len(r.Conflicts) != 1 || read(t, filepath.Join(d, "dentro")) != "x" {
		t.Fatalf("KeepExisting sobre carpeta: %+v %v", r, err)
	}
	if _, err := apply(t, o, fsplan.Put{Dst: d, Src: s, Policy: fsplan.SkipIfSame}); !errors.Is(err, fsplan.ErrConflict) {
		t.Fatalf("SkipIfSame sobre carpeta: %v", err)
	}
	r, err = apply(t, o, fsplan.Put{Dst: d, Src: s, Policy: fsplan.Replace})
	if err != nil || read(t, d) != "nuevo" {
		t.Fatalf("Replace sobre carpeta: %v", err)
	}
	if read(t, filepath.Join(r.BackupDir, backupRel(d), "dentro")) != "x" {
		t.Error("la carpeta no se respaldó")
	}
}

func TestApplyPutTreeReplace(t *testing.T) {
	src, dst, o := env(t)
	write(t, filepath.Join(src, "t", "a.jsonl"), "a")
	write(t, filepath.Join(src, "t", "sub", "b.txt"), "b")
	if err := os.MkdirAll(filepath.Join(src, "t", "vacia"), 0o755); err != nil {
		t.Fatal(err)
	}
	d := filepath.Join(dst, "t")
	write(t, filepath.Join(d, "viejo.txt"), "v")
	var rels []string
	tr := func(rel string) fsplan.Transform {
		rels = append(rels, rel)
		if strings.HasSuffix(rel, ".jsonl") {
			return upper
		}
		return nil
	}
	r, err := apply(t, o, fsplan.PutTree{Dst: d, Src: filepath.Join(src, "t"), Perm: 0o600, DirPerm: 0o750, Policy: fsplan.Replace, Transform: tr})
	if err != nil {
		t.Fatal(err)
	}
	got := snapshot(t, d)
	want := map[string]string{".": "<dir>", "a.jsonl": "A", "sub": "<dir>", "sub/b.txt": "b", "vacia": "<dir>"}
	sameSnapshot(t, normalize(want), got)
	if strings.Join(rels, ",") != "a.jsonl,sub/b.txt" {
		t.Errorf("rutas relativas %v", rels)
	}
	if read(t, filepath.Join(r.BackupDir, backupRel(d), "viejo.txt")) != "v" || r.Stats.Changed != 1 {
		t.Errorf("respaldo o stats: %+v", r)
	}
	wantPerm(t, filepath.Join(d, "sub"), 0o750)
	if fi, _ := os.Stat(filepath.Join(d, "sub", "b.txt")); !fi.ModTime().Equal(now) {
		t.Error("mtime del árbol sin actualizar")
	}
}

func normalize(m map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range m {
		out[filepath.FromSlash(k)] = v
	}
	return out
}

func TestApplyPutTreePerFile(t *testing.T) {
	src, dst, o := env(t)
	write(t, filepath.Join(src, "m", "nuevo.md"), "n")
	write(t, filepath.Join(src, "m", "igual.md"), "i")
	write(t, filepath.Join(src, "m", "distinto.md"), "paquete")
	d := filepath.Join(dst, "m")
	write(t, filepath.Join(d, "igual.md"), "i")
	write(t, filepath.Join(d, "distinto.md"), "local")
	r, err := apply(t, o, fsplan.PutTree{Dst: d, Src: filepath.Join(src, "m"), Policy: fsplan.KeepExisting})
	if err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(d, "nuevo.md")) != "n" || read(t, filepath.Join(d, "distinto.md")) != "local" {
		t.Error("contenido inesperado")
	}
	if len(r.Written) != 1 || len(r.Skipped) != 1 || len(r.Conflicts) != 1 || r.BackupDir != "" {
		t.Errorf("resultado %+v", r)
	}
}

func TestApplyPutTreeSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("crear enlaces simbólicos requiere privilegios en Windows")
	}
	src, dst, o := env(t)
	root := filepath.Join(src, "t")
	write(t, filepath.Join(root, "a"), "A")
	outside := write(t, filepath.Join(src, "secreto"), "S")
	for name, target := range map[string]string{"dentro": "a", "fuera": outside, "roto": "nada"} {
		if err := os.Symlink(target, filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
	d := filepath.Join(dst, "t")
	r, err := apply(t, o, fsplan.PutTree{Dst: d, Src: root, Policy: fsplan.FailIfExists})
	if err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(d, "dentro")) != "A" {
		t.Error("el enlace interno no se copió como archivo")
	}
	missing(t, filepath.Join(d, "fuera"))
	missing(t, filepath.Join(d, "roto"))
	if len(r.Warnings) != 2 || len(r.Skipped) != 2 {
		t.Errorf("avisos %v, omitidos %v", r.Warnings, r.Skipped)
	}
}

func TestApplyAppendMissingLines(t *testing.T) {
	src, dst, o := env(t)
	long := strings.Repeat("x", 100*1024)
	s := write(t, filepath.Join(src, "MEMORY.md"), "- a\n  - b  \n\n- nueva\n- nueva\n"+long+"\r\n")
	d := write(t, filepath.Join(dst, "MEMORY.md"), "- a\n- b")
	r, err := apply(t, o, fsplan.AppendMissingLines{Dst: d, Src: s})
	if err != nil {
		t.Fatal(err)
	}
	if want := "- a\n- b\n- nueva\n" + long + "\n"; read(t, d) != want {
		t.Errorf("contenido %q", read(t, d)[:40])
	}
	if r.Added[d] != 2 || len(r.CopiedToBackup) != 1 || len(r.MovedToBackup) != 0 {
		t.Errorf("resultado %+v", r)
	}
	if read(t, filepath.Join(r.BackupDir, backupRel(d))) != "- a\n- b" {
		t.Error("respaldo incorrecto")
	}
	wantPerm(t, d, 0o644)
	// Segunda vez: nada que añadir.
	r, err = apply(t, o, fsplan.AppendMissingLines{Dst: d, Src: s})
	if err != nil || len(r.Skipped) != 1 || len(r.Written) != 0 {
		t.Errorf("segunda vez: %+v %v", r, err)
	}
	// Destino nuevo: copia literal.
	d2 := filepath.Join(dst, "otro", "index.jsonl")
	if _, err := apply(t, o, fsplan.AppendMissingLines{Dst: d2, Src: s}); err != nil || read(t, d2) != read(t, s) {
		t.Errorf("destino nuevo: %v", err)
	}
}

func TestAppendMissingLinesCRLF(t *testing.T) {
	got, n := appendMissingLines([]byte("a\r\nb"), []byte("b\nc\n"))
	if string(got) != "a\r\nb\r\nc\r\n" || n != 1 {
		t.Errorf("got %q %d", got, n)
	}
	got, n = appendMissingLines([]byte("a"), []byte("a\n"))
	if string(got) != "a" || n != 0 {
		t.Errorf("sin cambios no debe tocar nada: %q %d", got, n)
	}
}

func TestApplyDryRun(t *testing.T) {
	src, dst, o := env(t)
	s := write(t, filepath.Join(src, "f"), "nuevo")
	write(t, filepath.Join(src, "t", "x"), "x")
	d := write(t, filepath.Join(dst, "f"), "viejo")
	m := write(t, filepath.Join(dst, "MEMORY.md"), "a")
	write(t, filepath.Join(dst, "keep"), "local")
	before := snapshot(t, filepath.Dir(dst))
	o.DryRun = true
	r, err := apply(t, o,
		fsplan.Put{Dst: d, Src: s, Policy: fsplan.Replace, Transform: upper},
		fsplan.Put{Dst: filepath.Join(dst, "nuevo", "f"), Src: s},
		fsplan.Put{Dst: filepath.Join(dst, "keep"), Src: s, Policy: fsplan.KeepExisting},
		fsplan.PutTree{Dst: filepath.Join(dst, "t"), Src: filepath.Join(src, "t"), Policy: fsplan.Replace},
		fsplan.AppendMissingLines{Dst: m, Src: s})
	if err != nil {
		t.Fatal(err)
	}
	sameSnapshot(t, before, snapshot(t, filepath.Dir(dst)))
	if len(r.Written) != 4 || len(r.MovedToBackup) != 1 || len(r.CopiedToBackup) != 1 ||
		len(r.Conflicts) != 1 || r.BackupDir != o.BackupRoot || r.Stats.Changed != 1 {
		t.Errorf("resultado %+v", r)
	}
	if _, err := apply(t, o, fsplan.Put{Dst: d, Src: s, Policy: fsplan.FailIfExists}); !errors.Is(err, fsplan.ErrExists) {
		t.Errorf("DryRun también informa del aborto: %v", err)
	}
}

func TestApplyRollbackOnCommitFailure(t *testing.T) {
	src, dst, o := env(t)
	s := write(t, filepath.Join(src, "f"), "nuevo")
	a := write(t, filepath.Join(dst, "a"), "viejo-a")
	m := write(t, filepath.Join(dst, "MEMORY.md"), "m")
	n := filepath.Join(dst, "dir", "sub", "n")
	fail := filepath.Join(dst, "z")
	before := snapshot(t, dst)
	failZ := func(from, to string) error {
		if to == fail {
			return errors.New("disco lleno")
		}
		return os.Rename(from, to)
	}
	r, err := applyWith(t, failZ, o,
		fsplan.Put{Dst: a, Src: s, Policy: fsplan.Replace},
		fsplan.AppendMissingLines{Dst: m, Src: s},
		fsplan.Put{Dst: n, Src: s},
		fsplan.Put{Dst: fail, Src: s})
	if err == nil {
		t.Fatal("se esperaba error")
	}
	sameSnapshot(t, before, snapshot(t, dst))
	if !r.RolledBack || len(r.Written) != 0 || len(r.MovedToBackup) != 0 {
		t.Errorf("resultado tras rollback %+v", r)
	}
}

func TestApplyBackupEXDEV(t *testing.T) {
	src, dst, o := env(t)
	s := write(t, filepath.Join(src, "f"), "nuevo")
	d := write(t, filepath.Join(dst, "f"), "viejo")
	crossDev := func(from, to string) error {
		if strings.HasPrefix(to, o.BackupRoot) {
			return exdev(from, to)
		}
		return os.Rename(from, to)
	}
	r, err := applyWith(t, crossDev, o, fsplan.Put{Dst: d, Src: s, Policy: fsplan.Replace})
	if err != nil || read(t, d) != "nuevo" || read(t, filepath.Join(r.BackupDir, backupRel(d))) != "viejo" {
		t.Fatalf("EXDEV: %+v %v", r, err)
	}
}

func TestApplyCancel(t *testing.T) {
	src, dst, o := env(t)
	s := write(t, filepath.Join(src, "f"), "x")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Apply(ctx, fsplan.Plan{Ops: []fsplan.Op{fsplan.Put{Dst: filepath.Join(dst, "a"), Src: s}}}, o); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	cancelling := func(w io.Writer, r io.Reader) (fsplan.Stats, error) {
		cancel()
		_, err := io.Copy(w, r)
		return fsplan.Stats{}, err
	}
	before := snapshot(t, dst)
	ops := []fsplan.Op{fsplan.Put{Dst: filepath.Join(dst, "a"), Src: s, Transform: cancelling}, fsplan.Put{Dst: filepath.Join(dst, "b"), Src: s}}
	if _, err := Apply(ctx, fsplan.Plan{Ops: ops}, o); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	sameSnapshot(t, before, snapshot(t, dst))
}

func TestApplyValidation(t *testing.T) {
	src, dst, o := env(t)
	s := write(t, filepath.Join(src, "f"), "x")
	d := write(t, filepath.Join(dst, "f"), "y")
	bad := [][]fsplan.Op{
		{fsplan.Put{Dst: "relativa", Src: s}},
		{fsplan.Put{Dst: filepath.Join(dst, "a"), Src: filepath.Join(src, "no-existe")}},
		{fsplan.Put{Dst: filepath.Join(dst, "a"), Src: src}},
		{fsplan.PutTree{Dst: filepath.Join(dst, "t"), Src: s}},
		{fsplan.Put{Dst: filepath.Join(dst, "a"), Src: s}, &fsplan.Put{Dst: filepath.Join(dst, "a"), Src: s}},
		{fsplan.PutTree{Dst: dst, Src: src, Policy: fsplan.Replace}, fsplan.Put{Dst: filepath.Join(dst, "x"), Src: s}},
		{fsplan.Put{Dst: s, Src: s, Policy: fsplan.Replace}},
		{nil},
	}
	for i, ops := range bad {
		if _, err := apply(t, o, ops...); err == nil {
			t.Errorf("caso %d: se esperaba error", i)
		}
	}
	o.BackupRoot = ""
	if _, err := apply(t, o, fsplan.Put{Dst: d, Src: s, Policy: fsplan.Replace}); err == nil || read(t, d) != "y" {
		t.Errorf("sin BackupRoot: %v", err)
	}
}
