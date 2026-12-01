package owned

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"copysse/internal/app"
)

func TestFiles(t *testing.T) {
	base := t.TempDir()
	for p, n := range map[string]int{"a/x.json": 3, "a/y.json": 4, "a/sub/z": 5, "a/sub/w": 1, "b": 2} {
		p = filepath.Join(base, filepath.FromSlash(p))
		if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, make([]byte, n), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	in := func(p string) string { return filepath.Join(base, filepath.FromSlash(p)) }
	l := New(base)
	got, err := l.Files(app.SessionPurge{Paths: []string{in("b"), in("a/sub"), in("no/hay"), in("a/x.json"), in("b")},
		Match: []app.PurgeMatch{{Dir: in("a"), Prefix: "x", Suffix: ".json"}, {Dir: in("a"), Prefix: "y", Suffix: ".json"}, {Dir: in("no"), Prefix: "y"}}})
	if err != nil || len(got.Files) != 4 || got.Size() != 2+6+3+4 || len(got.Skipped) != 0 || !got.Files[1].Dir {
		t.Fatalf("%+v %v", got, err)
	}
	for name, p := range map[string]app.SessionPurge{
		"fuera":   {Paths: []string{filepath.Join(base, "..", "x")}},
		"la base": {Paths: []string{base}},
		"prefijo": {Match: []app.PurgeMatch{{Dir: in("a")}}},
		"barra":   {Match: []app.PurgeMatch{{Dir: in("a"), Prefix: "../x"}}},
		"otra":    {Match: []app.PurgeMatch{{Dir: filepath.Join(base, "..", "x"), Prefix: "x"}}},
	} {
		if _, err := New(base).Files(p); err == nil {
			t.Errorf("%s: sin error", name)
		}
	}
	if os.Symlink(in("a"), in("enlace")) != nil {
		t.Skip("sin enlaces simbólicos")
	}
	got, err = New(base).Files(app.SessionPurge{Paths: []string{in("enlace"), in("enlace/x.json")}, Match: []app.PurgeMatch{{Dir: in("enlace"), Prefix: "x"}}})
	if err != nil || len(got.Files) != 0 || len(got.Skipped) != 3 {
		t.Errorf("%+v %v", got, err)
	}
}
