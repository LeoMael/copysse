package serverrepo

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"copysse/internal/domain"
)

func TestLastUsed(t *testing.T) {
	ctx, r := context.Background(), Repo{Dir: t.TempDir()}
	last := func() string {
		n, err := r.LastUsed(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if last() != "" {
		t.Fatal("sin archivo, ninguno")
	}
	if err := r.SaveServer(ctx, domain.Server{Name: "vps", Target: "leo@vps", Port: 2200}); err != nil {
		t.Fatal(err)
	}
	if err := r.SetLastUsed(ctx, "vps"); err != nil || last() != "vps" {
		t.Fatalf("vps: %v %q", err, last())
	}
	if list, err := r.ListServers(ctx); err != nil || list[0].Port != 2200 {
		t.Fatalf("puerto: %+v %v", list, err)
	}
	if err := r.RemoveServer(ctx, "vps"); err != nil || last() != "" {
		t.Fatal("uno que ya no está no cuenta")
	}
	if err := os.WriteFile(filepath.Join(r.Dir, LastFileName), []byte("{roto"), 0o600); err != nil || last() != "" {
		t.Fatal("dañado: como si no hubiera")
	}
}
