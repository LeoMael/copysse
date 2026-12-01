package device

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"copysse/internal/domain"
)

var ctx = context.Background()

func TestDeviceFirstTime(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "copysse")
	s := Store{Dir: dir, Initial: func() string { return "mi portátil" }, Known: func() []string { return []string{"fedora", "DA-B6-C7-8E-B2-08", "ma@l", ""} }}
	d, err := s.Device(ctx)
	if err != nil || d.Name != "mi portátil" || !d.Known("fedora") || !d.Known("DA-B6-C7-8E-B2-08") || d.Known("ma@l") || d.Known("") {
		t.Fatalf("%+v %v", d, err)
	}
	if h, _ := os.Hostname(); domain.ValidDeviceName(h) == nil && !d.Known(h) {
		t.Fatalf("el nombre de red de ahora es un alias: %+v", d)
	}
	if fi, err := os.Stat(filepath.Join(dir, fileName)); err != nil || (runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600) {
		t.Fatalf("permisos: %v %v", fi, err)
	}
	again, err := Store{Dir: dir, Initial: func() string { return "otro" }}.Device(ctx)
	if err != nil || again.ID != d.ID || again.Name != d.Name {
		t.Fatalf("segunda vez: %+v %v", again, err)
	}
	left, _ := os.ReadDir(dir)
	if len(left) != 1 {
		t.Fatalf("quedan temporales: %v", left)
	}
}

// TestDeviceRace: dos procesos a la vez se quedan con la misma identidad.
func TestDeviceRace(t *testing.T) {
	s := Store{Dir: t.TempDir(), Initial: func() string { return "pc" }}
	var wg sync.WaitGroup
	got := make([]domain.Device, 16)
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d, err := s.Device(ctx)
			if err != nil {
				t.Error(err)
			}
			got[i] = d
		}()
	}
	wg.Wait()
	for _, d := range got {
		if d.ID != got[0].ID {
			t.Fatalf("dos identidades: %+v", got)
		}
	}
}

func TestDeviceRename(t *testing.T) {
	s := Store{Dir: t.TempDir(), Initial: func() string { return "uno" }}
	var wg sync.WaitGroup
	for _, n := range []string{"dos", "tres", "cuatro"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Rename(ctx, n); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	d, err := s.Device(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"uno", "dos", "tres", "cuatro"} {
		if !d.Known(n) {
			t.Errorf("se perdió %s: %+v", n, d)
		}
	}
	for _, bad := range []string{"", " x", "a@b", "x\ny", "\x1b[0m"} {
		if _, err := s.Rename(ctx, bad); err == nil {
			t.Errorf("%q debería fallar", bad)
		}
	}
}

// TestDeviceDamaged: uno dañado o que no es un archivo nunca se pisa.
func TestDeviceDamaged(t *testing.T) {
	for _, body := range []string{"{", `{"id":"x","name":"pc"}`, `{"id":"0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d","name":"a@b"}`} {
		s := Store{Dir: t.TempDir(), Initial: func() string { return "pc" }}
		p := filepath.Join(s.Dir, fileName)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Device(ctx); err == nil {
			t.Errorf("%s: se esperaba error", body)
		}
		if got, _ := os.ReadFile(p); string(got) != body {
			t.Errorf("se pisó: %s", got)
		}
	}
	s := Store{Dir: t.TempDir()}
	if err := os.Mkdir(filepath.Join(s.Dir, fileName), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Device(ctx); err == nil {
		t.Fatal("una carpeta")
	}
}

func TestInitialName(t *testing.T) {
	cases := []struct{ static, host, osDef, want string }{
		{"mi-pc", "DA-B6-C7-8E-B2-08", "fedora", "mi-pc"},
		{"", "fedora", "", "fedora"},
		{"", "DA-B6-C7-8E-B2-08", "fedora", "fedora"},
		{"localhost.localdomain", "da:b6:c7:8e:b2:08", "", ""},
		{"# comentario", "dab6c78eb208", "x", "x"},
	}
	for _, c := range cases {
		if got := firstName(staticName(c.static+"\n"), c.host, osDefault("ID=a\nDEFAULT_HOSTNAME=\""+c.osDef+"\"\n")); got != c.want {
			t.Errorf("%+v: %q", c, got)
		}
	}
	// Sin ningún nombre, uno hecho con el id.
	d, err := Store{Dir: t.TempDir(), Initial: func() string { return "" }}.Device(ctx)
	if err != nil || d.Name != "equipo-"+d.ID[:4] {
		t.Fatalf("%+v %v", d, err)
	}
}
