package filekind

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/bundle"
	"copysse/internal/infra/secret"
)

func probe(t *testing.T, path string) app.FileProbeResult {
	t.Helper()
	r, err := Probe{}.Probe(context.Background(), path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return r
}

func write(t *testing.T, name string, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// Un paquete de verdad (escrito por infra/bundle) es de conversaciones, sea
// cual sea su nombre.
func TestProbeRealBundle(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "sin-extension.dat")
	m := app.Manifest{Tool: domain.ToolClaude, Project: domain.Project{Cwd: "/home/u/repo"},
		Sessions: []domain.Session{{ID: "11111111-1111-1111-1111-111111111111", Size: 3}}}
	entries := []app.ExportEntry{{Data: []byte("{}\n"), Dst: "sessions/s.jsonl"}}
	if _, err := (bundle.IO{Version: "test"}).Write(context.Background(), dst, m, entries); err != nil {
		t.Fatal(err)
	}
	r := probe(t, dst)
	if r.Kind != app.FileConversations || r.Manifest == nil || r.Manifest.Tool != domain.ToolClaude ||
		len(r.Manifest.Sessions) != 1 || r.Manifest.Project.Cwd != "/home/u/repo" {
		t.Fatalf("paquete: %+v", r)
	}
}

// Un archivo cifrado con age (como los .copysse-auth) es de cuenta, sin
// descifrarlo.
func TestProbeAgeFile(t *testing.T) {
	enc, err := secret.Encrypt([]byte(`{"secreto":1}`), "frase-de-paso-larga")
	if err != nil {
		t.Fatal(err)
	}
	if r := probe(t, write(t, "x.copysse", enc)); r.Kind != app.FileAccount {
		t.Fatalf("age con armadura: %+v", r)
	}
	if r := probe(t, write(t, "b", []byte("age-encryption.org/v1\n-> scrypt x 18\n"))); r.Kind != app.FileAccount {
		t.Fatalf("age binario: %+v", r)
	}
}

func TestProbeUnknown(t *testing.T) {
	random := make([]byte, 4096)
	_, _ = rand.Read(random)
	random[0] = 'x' // que no empiece por la firma de gzip por casualidad
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	_, _ = zw.Write([]byte("no es un tar"))
	_ = zw.Close()
	cases := map[string][]byte{
		"aleatorio":          random,
		"vacío":              {},
		"gzip sin tar":       gz.Bytes(),
		"tar sin manifiesto": tarGz(t, map[string]string{"a.txt": "hola"}),
		"otro manifiesto":    tarGz(t, map[string]string{bundle.ManifestName: `{"name":"npm"}`}),
		"gzip roto":          {0x1f, 0x8b, 0, 1, 2},
	}
	for name, data := range cases {
		r := probe(t, write(t, "f.copysse-auth", data))
		if r.Kind != app.FileUnknown || r.Reason == "" || r.Manifest != nil {
			t.Errorf("%s: %+v", name, r)
		}
	}
	if r := probe(t, t.TempDir()); r.Kind != app.FileUnknown || !strings.Contains(r.Reason, "carpeta") {
		t.Errorf("carpeta: %+v", r)
	}
	if _, err := (Probe{}).Probe(context.Background(), filepath.Join(t.TempDir(), "no-existe")); err == nil {
		t.Error("archivo inexistente sin error")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (Probe{}).Probe(ctx, write(t, "a", random)); err == nil {
		t.Error("ctx cancelado sin error")
	}
}

func tarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		_, _ = tw.Write([]byte(body))
	}
	_ = tw.Close()
	_ = zw.Close()
	return buf.Bytes()
}
