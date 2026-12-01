package device

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/lockfile"
)

var ctx = context.Background()

func TestDeviceFirstTime(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "copysse")
	s := Store{Dir: dir, Initial: func() string { return "mi portátil" }, Known: func() []string { return []string{"fedora", "DA-B6-C7-8E-B2-08", "ma@l", ""} }}
	d, err := s.Device(ctx)
	if err != nil || d.Name != "mi portátil" || !d.Known("fedora") || !d.Known("DA-B6-C7-8E-B2-08") || d.Known("ma@l") || d.Known("") {
		t.Fatalf("%+v %v", d, err)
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

// TestDeviceGenericHost (B13): el nombre de red de ahora entra como alias,
// salvo que sea uno de fábrica; el que consta en el estado de aquí, sí.
func TestDeviceGenericHost(t *testing.T) {
	store := func(host string, known ...string) domain.Device {
		d, err := Store{Dir: t.TempDir(), Initial: func() string { return "mi portátil" }, Known: func() []string { return known },
			Host: func() (string, error) { return host, nil }}.Device(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	for _, h := range []string{"localhost", "localhost.localdomain", "fedora", "Ubuntu", "debian", "raspberrypi", "DESKTOP-1A2B3C4", "LAPTOP-9ZZZ",
		"MacBook-Pro.local", "ip-10-0-0-12", "WIN-ABCDEF"} {
		if d := store(h); d.Known(h) {
			t.Errorf("%s: %+v", h, d)
		}
	}
	for _, h := range []string{"mael-torre", "fedorita", "DA-B6-C7-8E-B2-08", "debian2"} {
		if d := store(h); !d.Known(h) {
			t.Errorf("%s: %+v", h, d)
		}
	}
	if d := store("fedora", "fedora"); !d.Known("fedora") {
		t.Errorf("el que consta aquí: %+v", d)
	}
}

// TestDeviceGenericName (N4): dos equipos con el mismo nombre de fábrica no se
// llaman igual, y uno que ya se llamaba así («fedora», guardado por una versión
// anterior) sigue valiendo y se puede cambiar sin que quede de alias, salvo que
// conste como suyo en el estado de aquí.
func TestDeviceGenericName(t *testing.T) {
	fresh := func(known ...string) domain.Device {
		d, err := Store{Dir: t.TempDir(), Initial: func() string { return "fedora" }, Known: func() []string { return known },
			Host: func() (string, error) { return "fedora", nil }}.Device(ctx)
		if err != nil || d.Name != "fedora-"+d.ID[:4] || domain.ValidDeviceName(d.Name) != nil {
			t.Fatalf("%+v %v", d, err)
		}
		return d
	}
	if a, b := fresh(), fresh(); a.Name == b.Name || a.Known("fedora") || !fresh("fedora").Known("fedora") {
		t.Errorf("%+v %+v", a, b)
	}
	long, err := Store{Dir: t.TempDir(), Initial: func() string { return "desktop-" + strings.Repeat("x", 80) }}.Device(ctx)
	if err != nil || domain.ValidDeviceName(long.Name) != nil || !strings.HasSuffix(long.Name, "-"+long.ID[:4]) {
		t.Errorf("%+v %v", long, err)
	}
	for _, known := range [][]string{nil, {"fedora"}} {
		s := Store{Dir: t.TempDir(), Known: func() []string { return known }}
		body := `{"format":1,"id":"0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d","name":"fedora","created_at":"2026-12-01T00:00:00Z"}`
		if err := os.WriteFile(filepath.Join(s.Dir, fileName), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if d, err := s.Device(ctx); err != nil || d.Name != "fedora" || !d.Known("fedora") {
			t.Fatalf("%+v %v", d, err)
		}
		d, err := s.Rename(ctx, "torre-mael")
		if err != nil || d.Name != "torre-mael" || d.Known("fedora") != (known != nil) {
			t.Errorf("%v: %+v %v", known, d, err)
		}
	}
}

// TestDeviceRenameLock (B14): el candado es el del sistema, entre procesos: el
// que dejó uno que murió no cuenta y uno cogido se respeta aunque sea viejo.
func TestDeviceRenameLock(t *testing.T) {
	s := Store{Dir: t.TempDir(), Initial: func() string { return "uno" }}
	if _, err := s.Device(ctx); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(s.Dir, lockName)
	if err := os.WriteFile(p, []byte("de uno que murió"), 0o600); err != nil {
		t.Fatal(err)
	}
	if d, err := s.Rename(ctx, "dos"); err != nil || d.Name != "dos" {
		t.Fatalf("uno abandonado: %+v %v", d, err)
	}
	l, err := lockfile.Acquire(ctx, p, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Release()
	old := time.Now().Add(-time.Hour)
	_ = os.Chtimes(p, old, old)
	short, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	if _, err := s.Rename(short, "tres"); err == nil {
		t.Fatal("se entró con el candado cogido")
	}
	if d, _ := s.Device(ctx); d.Name != "dos" {
		t.Errorf("%+v", d)
	}
	// Ni cancelado ni con error queda nada abierto ni temporales.
	before := openFDs()
	for i := 0; i < 20; i++ {
		short, cancel := context.WithTimeout(ctx, time.Millisecond)
		_, _ = s.Rename(short, "tres")
		cancel()
	}
	if after := openFDs(); after > before {
		t.Errorf("descriptores: %d → %d", before, after)
	}
	if es, _ := os.ReadDir(s.Dir); len(es) != 2 {
		t.Errorf("quedan %v", es)
	}
}

// openFDs son los descriptores abiertos de este proceso (0 si no se sabe).
func openFDs() int {
	es, _ := os.ReadDir("/proc/self/fd")
	return len(es)
}
