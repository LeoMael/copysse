package app

import (
	"context"
	"testing"

	"copysse/internal/domain"
)

// cancelOnApply cancela el contexto al aceptar la última pregunta (Ctrl-C
// justo después de confirmar).
type cancelOnApply struct {
	*fakeConfirmer
	cancel context.CancelFunc
	id     string
}

func (c cancelOnApply) Confirm(ctx context.Context, q domain.Confirmation) (bool, error) {
	ok, err := c.fakeConfirmer.Confirm(ctx, q)
	if q.ID == c.id {
		c.cancel()
	}
	return ok, err
}

// La instalación ya empezada recibe un contexto que no se cancela.
func TestInstallRunsWithoutCancel(t *testing.T) {
	e := importEnv()
	if _, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{DestCwd: "/r"}, e.cf); err != nil {
		t.Fatal(err)
	}
	if len(e.fs.Cancelable) != 1 || e.fs.Cancelable[0] {
		t.Errorf("Apply con contexto cancelable: %v", e.fs.Cancelable)
	}
}

// Si Ctrl-C llega justo al confirmar, la importación no empieza.
func TestImportCanceledAtConfirmDoesNotInstall(t *testing.T) {
	e := importEnv()
	ctx, cancel := context.WithCancel(context.Background())
	c := cancelOnApply{fakeConfirmer: e.conf, cancel: cancel, id: domain.ConfirmApply}
	if _, err := e.svc.ImportSessions(ctx, "x", Target{}, ImportRequest{DestCwd: "/r"}, c); err == nil {
		t.Fatal("se esperaba la cancelación")
	}
	if len(e.fs.Plans) != 0 {
		t.Error("instaló con el contexto cancelado")
	}
}

// Crear una cuenta: Ctrl-C al confirmar no crea nada; la copia ya empezada
// no se cancela.
func TestAddAccountProtectedPhase(t *testing.T) {
	e := newAccountsEnv()
	e.tool.provision = &ProvisionPlan{Items: []string{"a"}}
	ctx, cancel := context.WithCancel(context.Background())
	c := cancelOnApply{fakeConfirmer: e.conf, cancel: cancel, id: domain.ConfirmCreate}
	if _, err := e.svc.Add(ctx, AddAccountRequest{Tool: domain.ToolClaude, Name: "n", Copy: []string{"a"}}, c); err == nil {
		t.Fatal("se esperaba la cancelación")
	}
	if len(e.homes.created) != 0 || len(e.repo.Saved) != 0 {
		t.Errorf("creó algo: carpetas %v, registro %v", e.homes.created, e.repo.Saved)
	}
	if _, err := e.svc.Add(context.Background(), AddAccountRequest{Tool: domain.ToolClaude, Name: "n", Copy: []string{"a"}}, e.cf); err != nil {
		t.Fatal(err)
	}
	if len(e.fs.Cancelable) != 1 || e.fs.Cancelable[0] {
		t.Errorf("la copia recibió un contexto cancelable: %v", e.fs.Cancelable)
	}
}
