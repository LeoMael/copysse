package bundle

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestManifestKindRoundTrip: Kind viaja en el manifiesto de un paquete de
// extensiones y no aparece en el de conversaciones (que no cambia).
func TestManifestKindRoundTrip(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	entries := []app.ExportEntry{{Data: []byte("{}"), Dst: "extensions.json"}}
	b := IO{Version: "test", TempDir: dir}
	for _, kind := range []string{app.BundleKindExtensions, ""} {
		path := filepath.Join(dir, "k-"+kind+".copysse")
		if _, err := b.Write(ctx, path, app.Manifest{Kind: kind, Tool: domain.ToolClaude}, entries); err != nil {
			t.Fatal(err)
		}
		x, err := b.Extract(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		if got := x.Manifest().Kind; got != kind {
			t.Errorf("Kind = %q, quiero %q", got, kind)
		}
		_ = x.Close()
		raw, _ := os.Open(path)
		m, err := ProbeManifest(ctx, raw)
		_ = raw.Close()
		if err != nil || m.Kind != kind || m.IsExtensions() != (kind != "") {
			t.Errorf("ProbeManifest: %+v %v", m, err)
		}
	}
	data := diskJSON(t, filepath.Join(dir, "k-.copysse"))
	if bytes.Contains(data, []byte(`"kind"`)) {
		t.Errorf("el manifiesto de conversaciones no debe llevar kind:\n%s", data)
	}
	if data = diskJSON(t, filepath.Join(dir, "k-extensions.copysse")); !strings.Contains(string(data), `"kind": "extensions"`) {
		t.Errorf("el de extensiones sí:\n%s", data)
	}
}

// diskJSON devuelve el manifest.json de un paquete, tal como está en disco.
func diskJSON(t *testing.T, path string) []byte {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err != nil {
			t.Fatalf("no hay %s: %v", ManifestName, err)
		}
		if hdr.Name == ManifestName {
			data, err := io.ReadAll(tr)
			if err != nil {
				t.Fatal(err)
			}
			return data
		}
	}
}
