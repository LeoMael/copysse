package hub

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestWorkspaces(t *testing.T) {
	c, home := newClient(t)
	ctx := context.Background()
	hub := filepath.Join(home, ".copysse-hub")
	if ws, loose, err := c.Workspaces(ctx, srv); err != nil || ws != nil || loose != nil {
		t.Fatalf("sin almacén: %v %v %v", ws, loose, err)
	}
	if _, err := os.Stat(hub); err == nil {
		t.Fatal("mirar no crea nada")
	}
	_, rcp := initSpace(t, c)
	ext := domain.SpaceInfo{Name: domain.ExtSpace, Kind: domain.SpacePersonal, Recipient: rcp, CreatedAt: time.Now()}
	if err := c.InitSpace(ctx, srv, ext, []byte("x")); err != nil {
		t.Fatal(err)
	}
	at := time.Unix(1766300000, 0).UTC()
	if err := c.NewWorkspace(ctx, srv, domain.WorkspaceInfo{Name: "notas", CreatedAt: at}, "", nil); err != nil {
		t.Fatal(err)
	}
	enc := domain.WorkspaceInfo{Name: "trabajo", Encrypted: true, CreatedAt: at}
	if err := c.NewWorkspace(ctx, srv, enc, rcp, []byte("envuelta")); err != nil {
		t.Fatal(err)
	}
	if err := c.NewWorkspace(ctx, srv, enc, rcp, []byte("otra")); !errors.Is(err, app.ErrHubExists) {
		t.Fatalf("dos veces: %v", err)
	}
	if k, err := c.SpaceKey(ctx, srv, "trabajo"); err != nil || string(k) != "envuelta" {
		t.Fatalf("llave: %q %v", k, err)
	}
	if _, err := c.SpaceKey(ctx, srv, "notas"); !errors.Is(err, app.ErrHubMissing) {
		t.Fatalf("sin cifrar no hay llave: %v", err)
	}
	for _, bad := range []struct {
		w   domain.WorkspaceInfo
		rcp string
		key []byte
	}{{domain.WorkspaceInfo{Name: domain.ExtSpace}, "", nil}, {domain.WorkspaceInfo{Name: "copysse-x"}, "", nil},
		{domain.WorkspaceInfo{Name: "@loose"}, "", nil}, {domain.WorkspaceInfo{Name: "a", Encrypted: true}, "", nil},
		{domain.WorkspaceInfo{Name: "a"}, rcp, nil}} {
		if c.NewWorkspace(ctx, srv, bad.w, bad.rcp, bad.key) == nil {
			t.Errorf("%+v debería fallar", bad)
		}
	}
	ws, loose, err := c.Workspaces(ctx, srv)
	if err != nil || len(ws) != 3 || loose != nil {
		t.Fatalf("lista: %+v %v %v", ws, loose, err)
	}
	if w := ws[0]; w.Name != "notas" || w.Encrypted || w.Kind != domain.SpaceWorkspace || !w.CreatedAt.Equal(at) {
		t.Errorf("notas: %+v", w)
	}
	if w := ws[1]; w.Name != "personal" || !w.Encrypted || w.Kind != domain.SpacePersonal || w.Size == 0 {
		t.Errorf("personal: %+v", w)
	}
	if err := c.RemoveWorkspace(ctx, srv, domain.ExtSpace); err == nil {
		t.Error("las skills de personal no se borran solas")
	}
	for _, n := range []string{"notas", "personal"} {
		if err := c.RemoveWorkspace(ctx, srv, n); err != nil {
			t.Fatalf("borrar %s: %v", n, err)
		}
	}
	if err := c.RemoveWorkspace(ctx, srv, "notas"); !errors.Is(err, app.ErrHubMissing) {
		t.Fatalf("otra vez: %v", err)
	}
	if left, _ := os.ReadDir(filepath.Join(hub, "spaces")); len(left) != 1 || left[0].Name() != "trabajo" {
		t.Fatalf("queda: %v", left)
	}
}

// commitTo sube a un sitio sin cifrar.
func commitTo(c Client, space string, base int, index string, cm app.HubCommit) (int, error) {
	cm.BaseRev, cm.Index, cm.IndexSHA, cm.PlainIndex = base, []byte(index), sum([]byte(index)), true
	return c.Commit(context.Background(), srv, space, cm)
}

func TestPlainWorkspace(t *testing.T) {
	c, home := newClient(t)
	ctx := context.Background()
	if err := c.NewWorkspace(ctx, srv, domain.WorkspaceInfo{Name: "notas", CreatedAt: time.Now()}, "", nil); err != nil {
		t.Fatal(err)
	}
	local, obj := t.TempDir(), []byte("un paquete")
	name := sum(obj)
	up := []app.HubUpload{{Name: name + ".copysse", Path: writeTemp(t, local, "o", obj)}}
	if rev, err := commitTo(c, "notas", 0, "{}", app.HubCommit{Objects: up}); err != nil || rev != 1 {
		t.Fatalf("subir: %d %v", rev, err)
	}
	if h, idx, err := c.Head(ctx, srv, "notas"); err != nil || h.Rev != 1 || string(idx) != "{}" {
		t.Fatalf("head: %+v %q %v", h, idx, err)
	}
	if err := c.FetchObjects(ctx, srv, "notas", []app.HubObject{{Name: name, Size: int64(len(obj)), Plain: true}}, local); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(local, name+".copysse")); !bytes.Equal(got, obj) {
		t.Fatalf("bajado: %q", got)
	}
	if l, err := c.ListObjects(ctx, srv, "notas"); err != nil || len(l) != 1 || !l[0].Plain || l[0].Name != name {
		t.Fatalf("objetos: %+v %v", l, err)
	}
	// Ni un índice cifrado en uno sin cifrar, ni objetos del otro tipo.
	enc := app.HubCommit{BaseRev: 1, Index: []byte("x"), IndexSHA: sum([]byte("x"))}
	if _, err := c.Commit(ctx, srv, "notas", enc); err == nil {
		t.Error("índice cifrado en uno sin cifrar")
	}
	up[0].Name = name + ".age"
	if _, err := commitTo(c, "notas", 1, "{}", app.HubCommit{Objects: up}); err == nil {
		t.Error("objeto cifrado en uno sin cifrar")
	}
	if _, err := commitTo(c, "notas", 1, "{}", app.HubCommit{Drop: []string{"objects/" + name + ".copysse"}}); err != nil {
		t.Fatal(err)
	}
	if l, _ := c.ListObjects(ctx, srv, "notas"); len(l) != 0 {
		t.Fatalf("sigue: %v", l)
	}
	if left, _ := os.ReadDir(filepath.Join(home, ".copysse-hub/spaces/notas/tmp")); len(left) != 0 {
		t.Fatalf("tmp: %v", left)
	}
}

func TestLooseStore(t *testing.T) {
	c, _ := newClient(t)
	ctx := context.Background()
	if _, _, err := c.Head(ctx, srv, domain.LooseSpace); !errors.Is(err, app.ErrHubMissing) {
		t.Fatalf("sin nada suelto: %v", err)
	}
	local := t.TempDir()
	a, b := []byte("cifrado"), []byte("libre")
	cred := domain.CredObjectName(time.Now().Add(time.Hour), sum(a))
	cm := app.HubCommit{Objects: []app.HubUpload{{Name: sum(a) + ".age", Path: writeTemp(t, local, "a", a)},
		{Name: sum(b) + ".copysse", Path: writeTemp(t, local, "b", b)}},
		Creds: []app.HubUpload{{Name: cred, Path: filepath.Join(local, "a")}}}
	if rev, err := commitTo(c, domain.LooseSpace, 0, "{}", cm); err != nil || rev != 1 {
		t.Fatalf("subir: %d %v", rev, err)
	}
	objs := []app.HubObject{{Name: sum(a), Size: int64(len(a))}, {Name: sum(b), Size: int64(len(b)), Plain: true}}
	if err := c.FetchObjects(ctx, srv, domain.LooseSpace, objs, local); err != nil {
		t.Fatal(err)
	}
	if _, l, err := c.Workspaces(ctx, srv); err != nil || l == nil || l.Objects != 2 || l.Creds != 1 || l.Rev != 1 {
		t.Fatalf("lista: %+v %v", l, err)
	}
	var got bytes.Buffer
	if err := c.TakeCred(ctx, srv, domain.LooseSpace, cred, false, &got); err != nil || got.String() != "cifrado" {
		t.Fatalf("tomar: %q %v", got.String(), err)
	}
	if err := c.TakeCred(ctx, srv, domain.LooseSpace, cred, false, &got); !errors.Is(err, app.ErrDeliveryGone) {
		t.Fatalf("solo una vez: %v", err)
	}
	if err := c.ReturnCred(ctx, srv, domain.LooseSpace, cred); err != nil {
		t.Fatal(err)
	}
}

// TestCleanWorkspaces: cada orden barre lo caducado de lo suelto y los
// workspaces a medio borrar, sin tocar lo demás.
func TestCleanWorkspaces(t *testing.T) {
	c, home := newClient(t)
	initSpace(t, c)
	hub := filepath.Join(home, ".copysse-hub")
	old, now := "1000000000", time.Now()
	recent := filepath.Join(hub, "spaces", ".rm."+itoa(now.Unix())+".1.notas")
	gone := []string{filepath.Join(hub, "spaces", ".rm."+old+".1.notas"), filepath.Join(hub, "loose/tmp", old+".1"),
		filepath.Join(hub, "loose/credenciales", old+"-"+strings.Repeat("a", 64)+".age")}
	for _, d := range []string{recent, gone[0], gone[1]} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(gone[2]), 0o700); err != nil {
		t.Fatal(err)
	}
	writeTemp(t, filepath.Dir(gone[2]), filepath.Base(gone[2]), []byte("x"))
	if ws, _, err := c.Workspaces(context.Background(), srv); err != nil || len(ws) != 1 {
		t.Fatalf("%v %v", ws, err)
	}
	for _, p := range gone {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("no se barrió %s", p)
		}
	}
	if _, err := os.Stat(recent); err != nil {
		t.Error("se barrió uno que se está borrando")
	}
}

// TestGateRefusesWorkspaces: por la puerta de un grupo no hay workspaces, ni
// nada suelto, ni espacios sin cifrar.
func TestGateRefusesWorkspaces(t *testing.T) {
	c, home := newClient(t)
	ctx := context.Background()
	if err := c.NewWorkspace(ctx, srv, domain.WorkspaceInfo{Name: "acme", CreatedAt: time.Now()}, "", nil); err != nil {
		t.Fatal(err)
	}
	c.SSH = localExec{home: home, env: []string{"COPYSSE_GATE=acme"}}
	for op, args := range map[string][]string{"wsls": nil, "wsrm": {"acme"}, "wsnew": {"b", "0", "-", "1"}, "head": {"@loose"}, "key": {"@loose"},
		"objects": {"acme"}} {
		if err := c.call(ctx, srv, op, args, nil, &bytes.Buffer{}); !errors.Is(err, app.ErrMisconfig) {
			t.Errorf("%s: %v", op, err)
		}
	}
}

func TestParseWorkspacesRejects(t *testing.T) {
	for _, bad := range []string{"ws notas workspace 0 1 2 3 4", "ws ../x workspace 0 1 2 3 4 5", "ws a workspace 2 1 2 3 4 5",
		"ws a workspace 0 1 -2 3 4 5", "loose 1 2 3", "loose a 1 1 1", "otra cosa"} {
		if _, _, err := parseWorkspaces(bad); !errors.Is(err, app.ErrIntegrity) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}
