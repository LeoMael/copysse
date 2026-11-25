package serverrepo

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"copysse/internal/domain"
)

func TestRepo(t *testing.T) {
	ctx := context.Background()
	r := Repo{Dir: t.TempDir()}
	if l, err := r.ListServers(ctx); err != nil || len(l) != 0 {
		t.Fatalf("vacío: %v %v", l, err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(r.SaveServer(ctx, domain.Server{Name: "b", Target: "u@b", Default: true}))
	must(r.SaveServer(ctx, domain.Server{Name: "a", Target: "u@a", Default: true, Identity: "/k"}))
	l, err := r.ListServers(ctx)
	if err != nil || len(l) != 2 || l[0].Name != "a" || !l[0].Default || l[1].Default {
		t.Fatalf("lista: %+v %v", l, err)
	}
	must(r.SaveServer(ctx, domain.Server{Name: "a", Target: "otro@a"}))
	must(r.RemoveServer(ctx, "b"))
	l, _ = r.ListServers(ctx)
	if len(l) != 1 || l[0].Target != "otro@a" {
		t.Fatalf("tras reemplazar y quitar: %+v", l)
	}
	if r.SaveServer(ctx, domain.Server{Name: "X", Target: "u@h"}) == nil {
		t.Fatal("nombre no válido")
	}
	p := filepath.Join(r.Dir, FileName)
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos: %v", fi.Mode())
	}
	must(os.WriteFile(p, []byte(`{"format":1,"servers":[{"name":"x","target":"-oProxyCommand=y"}]}`), 0o600))
	if _, err := r.ListServers(ctx); err == nil {
		t.Fatal("destino hostil")
	}
	must(os.WriteFile(p, []byte(`{"format":2}`), 0o600))
	if _, err := r.ListServers(ctx); err == nil {
		t.Fatal("otra versión")
	}
}

func TestDefaultDir(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	if _, err := (Repo{}).ListServers(context.Background()); err != nil {
		t.Fatal(err)
	}
}
