package bundle

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func sha(data []byte) string {
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:])
}

func writeFile(t *testing.T, p, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func newDisk() *diskManifest {
	return &diskManifest{
		Format:     FormatVersion,
		CopysseVer: "0.0.0-test",
		CreatedAt:  time.Date(2026, 11, 13, 10, 20, 30, 123456789, time.UTC),
		Source:     diskSource{OS: "linux", Hostname: "pc", Home: "/home/u"},
		Tool:       "claude",
		Project: diskProject{Cwd: "/home/u/repo/sub", Root: "/home/u/repo", Encoded: "-home-u-repo",
			Git: &diskGit{IsRepo: true, Branch: "main", Unpushed: -1}},
		Sessions:   []diskSession{{ID: "abc", Title: "título", Size: 12, Cwds: []string{"/home/u/repo"}}},
		WithMemory: true,
	}
}

// entry es una entrada de un tar construido a mano.
type entry struct {
	name, data string
	typ        byte
	link       string
}

// manifestFor arma un manifiesto que lista exactamente los archivos dados.
func manifestFor(t *testing.T, format int, files map[string]string) string {
	t.Helper()
	m := newDisk()
	m.Format = format
	for name, data := range files {
		m.Files = append(m.Files, diskFile{Path: name, Size: int64(len(data)), SHA256: sha([]byte(data)), Mode: 0o600})
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func writeTar(t *testing.T, entries []entry) string {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		typ := e.typ
		if typ == 0 {
			typ = tar.TypeReg
		}
		hdr := &tar.Header{Name: e.name, Mode: 0o600, Typeflag: typ, Linkname: e.link, ModTime: time.Now()}
		if typ == tar.TypeReg {
			hdr.Size = int64(len(e.data))
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if typ == tar.TypeReg {
			if _, err := tw.Write([]byte(e.data)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "hecho-a-mano.copysse")
	if err := os.WriteFile(p, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func extractAll(src, dir string) (*diskManifest, error) {
	return extractInto(context.Background(), src, dir, DefaultMaxBytes, DefaultMaxEntries)
}
