package bundle

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestExists(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.copysse")
	if ok, err := (IO{}).Exists(context.Background(), p); ok || err != nil {
		t.Fatalf("inexistente: %v %v", ok, err)
	}
	if err := os.WriteFile(p, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if ok, err := (IO{}).Exists(context.Background(), p); !ok || err != nil {
		t.Fatalf("existente: %v %v", ok, err)
	}
}
