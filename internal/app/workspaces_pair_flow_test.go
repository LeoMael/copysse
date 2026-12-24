package app_test

import (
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

func (m *flowMachine) spacePair(t *testing.T, name string) string {
	t.Helper()
	r, err := m.graph().Workspaces.Pair(context.Background(), app.WorkspacePairRequest{Name: name})
	if err != nil {
		t.Fatal(err)
	}
	if left := time.Until(r.ExpiresAt); left <= 8*time.Minute || left > domain.PairTTL {
		t.Fatalf("caduca en %s", left)
	}
	return r.Code
}

func (m *flowMachine) openCode(name, code string) (*app.WorkspaceResult, error) {
	return m.graph(code).Workspaces.Open(context.Background(), app.WorkspaceOpenRequest{Name: name, Code: true})
}

// TestSpacePair: el código abre en otro equipo sin la frase, una sola vez; uno
// que no es no lo gasta, y el nuevo sustituye al anterior.
func TestSpacePair(t *testing.T) {
	f := newFlow(t)
	a, b, c := f.machine("A"), f.machine("B"), f.machine("C")
	for _, m := range []*flowMachine{a, b, c} {
		m.connect(t)
	}
	a.spaceNew(t, "trabajo", wsPass)
	a.chat(flowID, "hola")
	a.push(t, app.PushRequest{})

	ctx := context.Background()
	if _, err := b.graph().Workspaces.Pair(ctx, app.WorkspacePairRequest{Name: "trabajo"}); !errors.Is(err, app.ErrNotConnected) {
		t.Fatalf("sin abrirlo no se puede dar un código: %v", err)
	}
	if _, err := b.openCode("trabajo", "7K3Q-9VXM-2TAB"); !errors.Is(err, app.ErrPairGone) {
		t.Fatalf("sin nada pendiente: %v", err)
	}
	old := a.spacePair(t, "trabajo")
	code := a.spacePair(t, "trabajo")
	if dirHas(t, f.server, code) || dirHas(t, f.server, "AGE-SECRET-KEY") {
		t.Fatal("el código o la llave están en claro en el servidor")
	}
	if _, err := b.openCode("trabajo", "no es un código"); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("mal escrito: %v", err)
	}
	for range 2 { // el de antes ya no vale, y equivocarse no gasta el bueno
		if _, err := b.openCode("trabajo", old); !errors.Is(err, app.ErrWrongPassphrase) {
			t.Fatalf("el anterior: %v", err)
		}
	}
	if r, err := b.openCode("trabajo", strings.ToLower(strings.ReplaceAll(code, "-", " "))); err != nil || !r.Opened {
		t.Fatalf("abrir: %+v %v", r, err)
	}
	if r := b.pull(t, app.PullRequest{}); len(r.Installed) != 1 {
		t.Fatalf("bajar: %+v", r)
	}
	if _, err := c.openCode("trabajo", code); !errors.Is(err, app.ErrPairGone) {
		t.Fatalf("segunda vez: %v", err)
	}
	if _, err := c.spaceOpen("trabajo", wsPass); err != nil {
		t.Fatalf("la frase sigue valiendo: %v", err)
	}
}

// TestSpacePairExpired: caducado, el servidor lo borra; y uno sin cifrar no lo
// necesita.
func TestSpacePairExpired(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.connect(t)
	b.connect(t)
	a.spaceNew(t, "trabajo", wsPass)
	code := a.spacePair(t, "trabajo")
	files, _ := filepath.Glob(f.hub("spaces", "trabajo", "pair", "*.age"))
	if len(files) != 1 {
		t.Fatalf("pendientes: %v", files)
	}
	_, sha, _ := strings.Cut(filepath.Base(files[0]), "-")
	mustDo(t, os.Rename(files[0], f.hub("spaces", "trabajo", "pair", "1000-"+sha)))
	if _, err := b.openCode("trabajo", code); !errors.Is(err, app.ErrPairGone) {
		t.Fatalf("caducado: %v", err)
	}
	if left, _ := os.ReadDir(f.hub("spaces", "trabajo", "pair")); len(left) != 0 {
		t.Fatal("el caducado sigue en el servidor")
	}
	a.spaceNew(t, "notas", "")
	if _, err := a.graph().Workspaces.Pair(context.Background(), app.WorkspacePairRequest{Name: "notas"}); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("sin cifrar: %v", err)
	}
}

// TestSpaceRecovery: el código generado hace de frase, también copiado a mano;
// si no se puede guardar, no se crea nada.
func TestSpaceRecovery(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.connect(t)
	b.connect(t)
	ctx, code := context.Background(), ""
	fail := app.WorkspaceNewRequest{Name: "trabajo", Encrypted: true, Recovery: func(string) error { return os.ErrExist }}
	if _, err := a.graph().Workspaces.New(ctx, fail, gate(false)); !errors.Is(err, os.ErrExist) {
		t.Fatalf("no se pudo guardar: %v", err)
	}
	if _, err := os.Stat(f.hub("spaces", "trabajo")); err == nil {
		t.Fatal("se creó sin código guardado")
	}
	ok := app.WorkspaceNewRequest{Name: "trabajo", Encrypted: true, Recovery: func(c string) error { code = c; return nil }}
	if r, err := a.graph().Workspaces.New(ctx, ok, gate(false)); err != nil || !r.Created || len(code) != domain.RecoveryCodeLen {
		t.Fatalf("crear: %+v %v", r, err)
	}
	if _, err := a.graph().Workspaces.New(ctx, app.WorkspaceNewRequest{Name: "notas", Recovery: ok.Recovery}, gate(false)); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("sin cifrar: %v", err)
	}
	if _, err := b.spaceOpen("trabajo", "0"+code[1:len(code)-1]+"%"); !errors.Is(err, app.ErrWrongPassphrase) {
		t.Fatalf("otro código: %v", err)
	}
	if r, err := b.spaceOpen("trabajo", strings.ToLower(code[:13])+" - "+code[13:]); err != nil || !r.Opened {
		t.Fatalf("abrir: %+v %v", r, err)
	}
}
