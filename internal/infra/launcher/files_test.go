package launcher

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// place reemplaza el destino; si no se puede renombrar encima (una carpeta,
// como un .exe en uso en Windows), lo aparta antes.
func TestPlaceAndRemove(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "claude2")
	tmp := filepath.Join(dir, "tmp")
	if err := os.WriteFile(tmp, []byte("nuevo"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Un directorio vacío en el destino: rename(archivo, dir) falla.
	if err := os.Mkdir(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := place(tmp, dst); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dst); string(b) != "nuevo" {
		t.Errorf("destino: %q", b)
	}
	if err := removeFile(dst); err != nil {
		t.Fatal(err)
	}
	if err := removeFile(dst); err != nil {
		t.Errorf("quitar lo que no existe: %v", err)
	}
	// Los apartados se limpian en la siguiente pasada.
	aside, _ := besideName(dst, "old")
	if err := os.WriteFile(aside, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cleanAside(dir)
	if _, err := os.Stat(aside); !os.IsNotExist(err) {
		t.Error("no se limpió el apartado")
	}
	if !strings.HasPrefix(filepath.Base(aside), ".claude2.copysse-old-") {
		t.Errorf("nombre apartado: %s", aside)
	}
}

// launchers.json dañado, de otra versión o enorme no se usa.
func TestReadManifestRejects(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, ManifestName)
	for _, body := range []string{"{", `{"version":9,"launchers":[]}`, `{"version":1,"x":"` + strings.Repeat("a", maxManifest) + `"}`} {
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := readManifest(p); err == nil {
			t.Errorf("aceptó %.20q", body)
		}
	}
	if m, ok, err := readManifest(filepath.Join(dir, "no")); err != nil || ok || m.Version != manifestVersion {
		t.Errorf("sin archivo: %+v %v %v", m, ok, err)
	}
	if got, _ := manifestPath("/x/y.json"); got != "/x/y.json" {
		t.Error(got)
	}
	t.Setenv("XDG_CONFIG_HOME", dir)
	if got, err := manifestPath(""); err != nil || !strings.HasSuffix(got, ManifestName) {
		t.Errorf("manifestPath: %s %v", got, err)
	}
}

// Un copysse inexistente o que no es un archivo no sirve de destino.
func TestTargetRejects(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{filepath.Join(dir, "no-existe"), dir} {
		in := &Installer{Target: func() (string, error) { return p, nil }}
		if _, err := in.target(); err == nil {
			t.Errorf("destino %s aceptado", p)
		}
	}
	e := newEnv(t, "windows")
	if !strings.HasSuffix(fileName(e.in.os(), "claude2"), ".exe") || fileName("linux", "claude2") != "claude2" {
		t.Error("fileName")
	}
	if e.in.IsLauncher(e.target) || e.in.IsLauncher(filepath.Join(dir, "no")) {
		t.Error("IsLauncher sin manifiesto")
	}
}
