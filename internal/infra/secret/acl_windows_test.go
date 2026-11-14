//go:build windows

package secret

import (
	"context"
	"path/filepath"
	"testing"

	"copysse/internal/domain"
)

func onlyCurrentUser(t *testing.T, path string) {
	t.Helper()
	ok, err := OnlyCurrentUser(path)
	if err != nil || !ok {
		t.Errorf("%s: la ACL no es solo del usuario actual (%v)", path, err)
	}
}

func TestTokenACLWindows(t *testing.T) {
	isolate(t)
	s := TokenStore{}
	if err := s.SetToken(context.Background(), domain.ToolClaude, "x", "sk-prueba"); err != nil {
		t.Fatal(err)
	}
	p, _ := s.Path(domain.ToolClaude, "x")
	onlyCurrentUser(t, p)
	onlyCurrentUser(t, filepath.Dir(p))

	bk := filepath.Join(t.TempDir(), "respaldo")
	if err := WriteNew(bk, []byte("secreto")); err != nil {
		t.Fatal(err)
	}
	onlyCurrentUser(t, bk)
}
