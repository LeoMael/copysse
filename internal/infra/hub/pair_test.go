package hub

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestPair(t *testing.T) {
	c, home := newClient(t)
	ctx := context.Background()
	_, rcp := initSpace(t, c)
	mk := func(name string, enc bool) {
		t.Helper()
		w, r, k := domain.WorkspaceInfo{Name: name, Encrypted: enc, CreatedAt: time.Now()}, "", []byte(nil)
		if enc {
			r, k = rcp, []byte("envuelta")
		}
		if err := c.NewWorkspace(ctx, srv, w, r, k); err != nil {
			t.Fatal(err)
		}
	}
	mk("trabajo", true)
	mk("notas", false)
	if _, _, err := c.TakePair(ctx, srv, "trabajo"); !errors.Is(err, app.ErrPairGone) {
		t.Fatalf("sin nada: %v", err)
	}
	for _, v := range []string{"primera", "segunda\ncon\x00bytes\n"} {
		if at, err := c.PutPair(ctx, srv, "trabajo", []byte(v), time.Minute); err != nil || time.Until(at) <= 0 || time.Until(at) > time.Minute+time.Second {
			t.Fatalf("dejar: %v %v", at, err)
		}
	}
	dir := filepath.Join(home, ".copysse-hub", "spaces", "trabajo", "pair")
	if files, _ := os.ReadDir(dir); len(files) != 1 {
		t.Fatalf("solo hay una: %v", files)
	}
	name, data, err := c.TakePair(ctx, srv, "trabajo")
	if err != nil || string(data) != "segunda\ncon\x00bytes\n" {
		t.Fatalf("tomar: %q %v", data, err)
	}
	if _, _, err := c.TakePair(ctx, srv, "trabajo"); !errors.Is(err, app.ErrPairGone) {
		t.Fatalf("dos veces: %v", err)
	}
	if err := c.ReturnPair(ctx, srv, "trabajo", name); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("cambiada"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.TakePair(ctx, srv, "trabajo"); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("cambiada en el servidor: %v", err)
	}
	for _, bad := range []struct {
		space string
		data  []byte
		ttl   time.Duration
	}{{"notas", []byte("x"), time.Minute}, {"nada", []byte("x"), time.Minute}, {domain.ExtSpace, []byte("x"), time.Minute},
		{"trabajo", nil, time.Minute}, {"trabajo", bytes.Repeat([]byte("x"), 65537), time.Minute}, {"trabajo", []byte("x"), 2 * time.Hour}} {
		if _, err := c.PutPair(ctx, srv, bad.space, bad.data, bad.ttl); err == nil {
			t.Errorf("%s, %d bytes, %s: debería fallar", bad.space, len(bad.data), bad.ttl)
		}
	}
	c.SSH = localExec{home: home, env: []string{"COPYSSE_GATE=trabajo"}}
	for op, args := range map[string][]string{"pairput": {"trabajo", "x", "60"}, "pairtake": {"trabajo"}, "pairback": {"trabajo", name}} {
		if err := c.call(ctx, srv, op, args, nil, &bytes.Buffer{}); !errors.Is(err, app.ErrMisconfig) {
			t.Errorf("%s por la puerta de un grupo: %v", op, err)
		}
	}
}
