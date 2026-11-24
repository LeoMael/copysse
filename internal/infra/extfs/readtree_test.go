package extfs

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

func write(t *testing.T, root, rel, data string, mode os.FileMode) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), mode); err != nil {
		t.Fatal(err)
	}
}

func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("sin soporte de enlaces simbólicos: %v", err)
	}
}

func paths(files []domain.PayloadFile) string {
	var ps []string
	for _, f := range files {
		ps = append(ps, f.Path)
	}
	return strings.Join(ps, ",")
}

func TestReadTreeBasic(t *testing.T) {
	root := t.TempDir()
	write(t, root, "SKILL.md", "hola", 0o644)
	write(t, root, "scripts/run.sh", "#!/bin/sh", 0o755)
	write(t, root, "a/b/c.txt", "c", 0o600)
	write(t, root, ".DS_Store", "x", 0o644)
	write(t, root, ".git/HEAD", "x", 0o644)
	files, warns, err := ReadTree(root, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if got := paths(files); got != "SKILL.md,a/b/c.txt,scripts/run.sh" {
		t.Errorf("archivos = %s", got)
	}
	// .DS_Store y .git son basura trivial: se omiten sin aviso.
	if len(warns) != 0 {
		t.Errorf("avisos inesperados: %v", warns)
	}
	if runtime.GOOS != "windows" {
		for _, f := range files {
			if f.Path == "scripts/run.sh" && !f.Executable() {
				t.Error("run.sh debería ser ejecutable")
			}
			if f.Path == "SKILL.md" && f.Executable() {
				t.Error("SKILL.md no debería ser ejecutable")
			}
		}
	}
	if extkit.HashTree(files) == "" {
		t.Error("hash vacío")
	}
}

func TestReadTreeSymlinks(t *testing.T) {
	outside := t.TempDir()
	write(t, outside, "secreto.txt", "secreto", 0o600)
	write(t, outside, "dir/x", "x", 0o600)
	root := t.TempDir()
	write(t, root, "real.txt", "real", 0o644)
	write(t, root, "sub/otro.txt", "otro", 0o644)
	symlink(t, filepath.Join(outside, "secreto.txt"), filepath.Join(root, "escape.txt"))
	symlink(t, "../../../../../../etc/passwd", filepath.Join(root, "relativo.txt"))
	symlink(t, outside, filepath.Join(root, "dirfuera"))
	symlink(t, "real.txt", filepath.Join(root, "alias.txt"))
	symlink(t, "sub", filepath.Join(root, "dirdentro"))
	symlink(t, "no-existe", filepath.Join(root, "roto"))
	symlink(t, "bucle", filepath.Join(root, "bucle"))

	files, warns, err := ReadTree(root, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if got := paths(files); got != "alias.txt,real.txt,sub/otro.txt" {
		t.Errorf("archivos = %s", got)
	}
	for _, f := range files {
		if strings.Contains(string(f.Data), "secreto") || strings.Contains(string(f.Data), "root:") {
			t.Errorf("%s filtró contenido de fuera de la raíz", f.Path)
		}
	}
	if len(warns) != 6 {
		t.Errorf("avisos = %d (%v), se esperaban 6 (escape, relativo, dirfuera, dirdentro, roto, bucle)", len(warns), warns)
	}
	for _, w := range warns {
		if w.Code != domain.WarnNotIncluded || w.Text == "" {
			t.Errorf("aviso mal formado: %+v", w)
		}
	}
}

func TestReadTreeRootSymlinkAllowed(t *testing.T) {
	real := t.TempDir()
	write(t, real, "a.md", "a", 0o644)
	link := filepath.Join(t.TempDir(), "link")
	symlink(t, real, link)
	files, _, err := ReadTree(link, Limits{})
	if err != nil || paths(files) != "a.md" {
		t.Errorf("ReadTree(link) = %s, %v", paths(files), err)
	}
}

func TestReadTreeLimits(t *testing.T) {
	root := t.TempDir()
	write(t, root, "a", "12345", 0o644)
	write(t, root, "b", "12345", 0o644)
	write(t, root, "c", "12345", 0o644)
	cases := []struct {
		name string
		lim  Limits
		want error
	}{
		{"número de archivos", Limits{MaxFiles: 2}, ErrTreeTooMany},
		{"archivo grande", Limits{MaxFileBytes: 4}, ErrTreeTooLarge},
		{"total", Limits{MaxBytes: 12}, ErrTreeTooLarge},
		{"justo en el límite", Limits{MaxFiles: 3, MaxFileBytes: 5, MaxBytes: 15}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files, _, err := ReadTree(root, c.lim)
			if c.want == nil {
				if err != nil || len(files) != 3 {
					t.Errorf("err = %v, archivos = %d", err, len(files))
				}
				return
			}
			if !errors.Is(err, c.want) {
				t.Errorf("err = %v, se esperaba %v", err, c.want)
			}
		})
	}
}

func TestReadTreeErrors(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "f.txt", "x", 0o644)
	if _, _, err := ReadTree(filepath.Join(dir, "f.txt"), Limits{}); !errors.Is(err, ErrNotDir) {
		t.Errorf("archivo como raíz: %v", err)
	}
	if _, _, err := ReadTree(filepath.Join(dir, "no-existe"), Limits{}); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("raíz inexistente: %v", err)
	}
}

func TestReadTreeEmptyAndSpecialFiles(t *testing.T) {
	root := t.TempDir()
	write(t, root, "vacio", "", 0o644)
	files, _, err := ReadTree(root, Limits{})
	if err != nil || len(files) != 1 || files[0].Data == nil || len(files[0].Data) != 0 {
		t.Errorf("archivo vacío: %+v, %v", files, err)
	}
	if err := os.Mkdir(filepath.Join(root, "carpeta-vacia"), 0o755); err != nil {
		t.Fatal(err)
	}
	files, _, _ = ReadTree(root, Limits{})
	if len(files) != 1 {
		t.Errorf("las carpetas vacías no son archivos: %s", paths(files))
	}
}

func TestReadTreeWarnsAboutSkippedTemporaries(t *testing.T) {
	root := t.TempDir()
	write(t, root, "SKILL.md", "hola", 0o644)
	write(t, root, ".DS_Store", "x", 0o644)
	write(t, root, "x.tmp", "x", 0o644)
	write(t, root, "sub/y.tmp", "y", 0o644)
	write(t, root, "sub/.in_use", "z", 0o644)
	files, warns, err := ReadTree(root, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if got := paths(files); got != "SKILL.md" {
		t.Errorf("archivos = %s", got)
	}
	if len(warns) != 1 || warns[0].Code != domain.WarnNotIncluded {
		t.Fatalf("debe haber un único aviso agregado: %v", warns)
	}
	text := warns[0].Text
	for _, want := range []string{"se omitieron 3 archivos temporales", "x.tmp", "sub/y.tmp", "sub/.in_use"} {
		if !strings.Contains(text, want) {
			t.Errorf("el aviso %q no dice %q", text, want)
		}
	}
	if strings.Contains(text, "DS_Store") {
		t.Errorf("el aviso menciona la basura trivial: %q", text)
	}
}

func TestReadTreeWarnsOnlyForTheFirstTemporaries(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < maxListedSkipped+2; i++ {
		write(t, root, "t"+strings.Repeat("x", i)+".tmp", "x", 0o644)
	}
	_, warns, err := ReadTree(root, Limits{})
	if err != nil || len(warns) != 1 || !strings.Contains(warns[0].Text, "y 2 más") {
		t.Errorf("avisos = %v, %v", warns, err)
	}
}

// Un archivo cambiado por un enlace entre el recorrido y la lectura no se
// sigue fuera de la raíz (antes, os.Open lo seguía).
func TestReadTreeAddFileRefusesSwappedSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	write(t, outside, "secreto.txt", "TOKEN", 0o600)
	write(t, root, "a.md", "normal", 0o644)
	resolved, err := resolveRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	rt, err := os.OpenRoot(resolved)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	r := &treeReader{root: resolved, rt: rt, lim: Limits{}.withDefaults()}
	// El Walk vio un archivo normal; antes de leerlo lo cambian por un enlace.
	if err := os.Remove(filepath.Join(root, "a.md")); err != nil {
		t.Fatal(err)
	}
	symlink(t, filepath.Join(outside, "secreto.txt"), filepath.Join(root, "a.md"))
	if err := r.addFile("a.md", "a.md"); err == nil {
		t.Fatalf("leyó a través del enlace: %+v", r.files)
	}
	if len(r.files) != 0 {
		t.Errorf("se coló contenido de fuera: %s", r.files[0].Data)
	}
}

func TestReadTreeAbsoluteSymlinkInsideRootIsRead(t *testing.T) {
	root := t.TempDir()
	write(t, root, "real.md", "dentro", 0o644)
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	symlink(t, filepath.Join(resolved, "real.md"), filepath.Join(root, "alias.md"))
	files, warns, err := ReadTree(root, Limits{})
	if err != nil || len(warns) != 0 || paths(files) != "alias.md,real.md" {
		t.Errorf("archivos = %s, avisos = %v, err = %v", paths(files), warns, err)
	}
}
