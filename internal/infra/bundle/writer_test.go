package bundle

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	src := t.TempDir()
	writeFile(t, filepath.Join(src, "sesion.jsonl"), "{\"a\":1}\n{\"b\":2}\n{\"c\":")
	tree := filepath.Join(src, "mem")
	writeFile(t, filepath.Join(tree, "MEMORY.md"), "# memoria\n")
	writeFile(t, filepath.Join(tree, "sub", "otra.jsonl"), "l1\nparcial")
	writeFile(t, filepath.Join(tree, "sub", "nota.txt"), "sin salto final")
	if runtime.GOOS != "windows" {
		// Los enlaces simbólicos se ignoran en addTree.
		if err := os.Symlink("/etc/passwd", filepath.Join(tree, "enlace")); err != nil {
			t.Fatal(err)
		}
	}
	pkg := filepath.Join(t.TempDir(), "x.copysse")
	m := newDisk()
	w, err := createWriter(pkg)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.addBytes("datos/bin", []byte{0, 1, 2, 255}, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := w.addFile("sesiones/abc.jsonl", filepath.Join(src, "sesion.jsonl"), true, nil); err != nil {
		t.Fatal(err)
	}
	if err := w.addTree("memoria", tree, nil); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && (len(w.skipped) != 1 || !strings.Contains(w.skipped[0].Text, "enlace")) {
		t.Errorf("omitidos = %+v", w.skipped)
	}
	if err := w.close(m); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(pkg); fi.Mode().Perm() != 0o600 {
			t.Errorf("permisos del paquete = %o, se esperaba 600", fi.Mode().Perm())
		}
	}
	dst := t.TempDir()
	got, err := extractAll(pkg, dst)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"datos/bin":              "\x00\x01\x02\xff",
		"sesiones/abc.jsonl":     "{\"a\":1}\n{\"b\":2}\n", // sin la línea a medias
		"memoria/MEMORY.md":      "# memoria\n",
		"memoria/sub/otra.jsonl": "l1\n",            // .jsonl en addTree también se corta
		"memoria/sub/nota.txt":   "sin salto final", // otros archivos quedan intactos
	}
	for name, data := range want {
		if c := readFile(t, filepath.Join(dst, filepath.FromSlash(name))); c != data {
			t.Errorf("%s = %q, se esperaba %q", name, c, data)
		}
	}
	if _, err := os.Lstat(filepath.Join(dst, "memoria", "enlace")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("el enlace simbólico no debía incluirse: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst, ManifestName)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("manifest.json no debía extraerse como archivo: %v", err)
	}
	if len(got.Files) != len(want) {
		t.Fatalf("Files tiene %d entradas, se esperaban %d: %+v", len(got.Files), len(want), got.Files)
	}
	for _, fe := range got.Files {
		data, ok := want[fe.Path]
		if !ok || fe.SHA256 != sha([]byte(data)) || fe.Size != int64(len(data)) {
			t.Errorf("%s: entrada incorrecta: %+v", fe.Path, fe)
		}
	}
	if fe := got.Files[0]; fe.Path != "datos/bin" || fe.Mode != 0o640 {
		t.Errorf("primera entrada = %+v", fe)
	}
	if !got.CreatedAt.Equal(m.CreatedAt) || got.Tool != m.Tool || got.CopysseVer != m.CopysseVer ||
		got.Source != m.Source || got.Project.Root != m.Project.Root || got.Project.Encoded != m.Project.Encoded ||
		got.Project.Git == nil || got.Project.Git.Branch != "main" || got.Project.Git.Unpushed != -1 ||
		len(got.Sessions) != 1 || got.Sessions[0].Title != "título" || !got.WithMemory || got.WithCheckpts {
		t.Errorf("manifiesto no preservado:\n%+v", got)
	}
}

func TestAddFileCut(t *testing.T) {
	src := t.TempDir()
	casos := []struct{ in, cut, nocut string }{
		{"a\nb\nparcial", "a\nb\n", "a\nb\nparcial"},
		{"a\nb\n", "a\nb\n", "a\nb\n"},
		{"", "", ""},
		// Última línea completa sin salto final: es JSON válido y se conserva.
		{"{\"a\":1}\n{\"b\":2}", "{\"a\":1}\n{\"b\":2}", "{\"a\":1}\n{\"b\":2}"},
		// Última línea a medio escribir: JSON inválido, se descarta.
		{"{\"a\":1}\n{\"b\":", "{\"a\":1}\n", "{\"a\":1}\n{\"b\":"},
		// Sin ningún salto: se mira el archivo entero.
		{"{\"a\":1}", "{\"a\":1}", "{\"a\":1}"},
		{"{\"a\":", "", "{\"a\":"},
		// Un tramo final solo con espacios no es JSON válido.
		{"{\"a\":1}\n  ", "{\"a\":1}\n", "{\"a\":1}\n  "},
	}
	for i, c := range casos {
		p := filepath.Join(src, "f.jsonl")
		writeFile(t, p, c.in)
		pkg := filepath.Join(t.TempDir(), "p.copysse")
		w, err := createWriter(pkg)
		if err != nil {
			t.Fatal(err)
		}
		if err := w.addFile("cortado", p, true, nil); err != nil {
			t.Fatal(err)
		}
		if err := w.addFile("entero", p, false, nil); err != nil {
			t.Fatal(err)
		}
		if err := w.close(newDisk()); err != nil {
			t.Fatal(err)
		}
		dst := t.TempDir()
		if _, err := extractAll(pkg, dst); err != nil {
			t.Fatalf("caso %d: %v", i, err)
		}
		if got := readFile(t, filepath.Join(dst, "cortado")); got != c.cut {
			t.Errorf("caso %d cortado = %q, se esperaba %q", i, got, c.cut)
		}
		if got := readFile(t, filepath.Join(dst, "entero")); got != c.nocut {
			t.Errorf("caso %d entero = %q, se esperaba %q", i, got, c.nocut)
		}
	}
}

func TestCreateRefusesExisting(t *testing.T) {
	pkg := filepath.Join(t.TempDir(), "ya.copysse")
	writeFile(t, pkg, "previo")
	if _, err := createWriter(pkg); !errors.Is(err, os.ErrExist) {
		t.Fatalf("createWriter sobre archivo existente: err = %v, se esperaba ErrExist", err)
	}
	if readFile(t, pkg) != "previo" {
		t.Error("createWriter modificó el archivo existente")
	}
}

func TestAbortRemoves(t *testing.T) {
	pkg := filepath.Join(t.TempDir(), "a.copysse")
	w, err := createWriter(pkg)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.addBytes("x", []byte("hola"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := w.abort(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(pkg); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("abort no borró el paquete: %v", err)
	}
}

// Un fallo al cerrar (gzip o el archivo no pueden volcar lo que queda) se
// devuelve y el paquete a medias se borra.
func TestCloseErrorRemoves(t *testing.T) {
	pkg := filepath.Join(t.TempDir(), "c.copysse")
	w, err := createWriter(pkg)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.addBytes("x", []byte("hola"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := w.f.Close(); err != nil { // el volcado final fallará
		t.Fatal(err)
	}
	if err := w.close(newDisk()); err == nil {
		t.Fatal("se esperaba el error de cierre")
	}
	if _, err := os.Stat(pkg); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("close con error no borró el paquete: %v", err)
	}
}

func TestAddBytesRejects(t *testing.T) {
	w, err := createWriter(filepath.Join(t.TempDir(), "d.copysse"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = w.abort() }()
	if err := w.addBytes("a/b", []byte("1"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := w.addBytes("a/b", []byte("2"), 0o600); err == nil {
		t.Error("ruta duplicada aceptada")
	}
	for _, name := range []string{"", ".", "..", "../x", "a/../../x", "/abs", "./a", "a//b", "a/", `a\b`, ManifestName} {
		if err := w.addBytes(name, []byte("x"), 0o600); err == nil {
			t.Errorf("addBytes(%q) aceptado", name)
		}
	}
}

func TestCheckNamePortable(t *testing.T) {
	malos := []string{
		"c:x", "a/b:c", "C:/x", "a\x00b", "a\nb", "a\tb", "a\x1fb", "a\x7fb",
		"CON", "con", "Prn", "aux", "NUL", "nul.txt", "NUL.tar.gz", "d/CON", "COM1", "com9.log",
		"LPT1", "lpt9", "COM¹", "lpt³.x", "CONIN$", "conout$", "nul .txt", "CON /x",
		"a.", "d./x", "a ", "d /x", "x/..a.",
	}
	for _, name := range malos {
		if err := checkName(name); err == nil {
			t.Errorf("checkName(%q) aceptado", name)
		}
	}
	buenos := []string{
		"a", "a/b.txt", "CONFIG", "console.log", "nulo", "AUXILIAR/x", "COM0", "COM10", "LPT0",
		"lpt10.txt", "COMx", ".hidden", "d/.gitignore", "a b", "título/ñ.jsonl", "x..y",
	}
	for _, name := range buenos {
		if err := checkName(name); err != nil {
			t.Errorf("checkName(%q) = %v", name, err)
		}
	}
}

// TestFilterLines: el filtro de un grupo se aplica a cada línea y conserva
// los saltos ("\n" y "\r\n") y la ausencia del salto final.
func TestFilterLines(t *testing.T) {
	up := func(l []byte) []byte { return bytes.ToUpper(l) }
	for in, want := range map[string]string{
		"a\nb\r\nc": "A\nB\r\nC",
		"a\n":       "A\n",
		"":          "",
		"\n\n":      "\n\n",
	} {
		if got := string(filterLines([]byte(in), up)); got != want {
			t.Errorf("filterLines(%q) = %q, quiero %q", in, got, want)
		}
	}
	if got := string(filterLines([]byte("x\n"), nil)); got != "x\n" {
		t.Errorf("sin filtro: %q", got)
	}
}
