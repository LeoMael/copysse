package contracttest

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestImportDeclined comprueba cualquier importador (app.SessionImporter con
// fsplan o app.NativeImporter con la CLI de la herramienta): si se contesta que
// sí a todo salvo a la confirmación final (domain.ConfirmApply), la
// importación se cancela, no escribe nada y, después de negar, no ejecuta
// ningún programa (un git y un <herramienta> en el PATH lo anotarían).
func TestImportDeclined(t testing.TB, newTool NewToolFunc) {
	tool, acc, fx := newTool(t)
	checkImportDeclined(t, tool, acc, fx)
}

func checkImportDeclined(t testing.TB, tool app.Tool, acc domain.Account, fx Fixture) {
	t.Helper()
	caps := app.Capabilities(tool)
	if !caps.Import || !caps.Export || fx.NewTarget == nil {
		t.Skip("hace falta un importador, un exportador y Fixture.NewTarget")
	}
	target := fx.NewTarget(t)
	svc := newSessions(t, tool, fixedAccounts{"origen": acc, "destino": target}, fx)
	bundle := exportWith(t, svc, tool, fx)
	c := &applyDecliner{}
	if runtime.GOOS != "windows" {
		c.log = logCommands(t, "git", string(tool.ID()))
	}
	roots := watched(target, fx, fx.Cwd, fx.destCwd())
	before := snapshot(t, roots...)
	_, err := svc.ImportSessions(context.Background(), bundle, app.Target{Account: "destino"},
		app.ImportRequest{DestCwd: fx.destCwd()}, c)
	if !errors.Is(err, app.ErrCanceled) {
		t.Errorf("negar la confirmación final debe cancelar: %v", err)
	}
	if !c.declined {
		t.Fatalf("no se preguntó %q; preguntas: %v", domain.ConfirmApply, c.asked)
	}
	if calls := loggedCalls(t, c.log); len(calls) > c.callsAtDecline {
		t.Errorf("tras negar la confirmación final se ejecutó:\n%s", strings.Join(calls[c.callsAtDecline:], "\n"))
	}
	assertUnchanged(t, before, snapshot(t, roots...), "ImportSessions tras negar la confirmación final")
}

// applyDecliner contesta que sí a todo salvo a domain.ConfirmApply y anota
// cuántos programas se habían ejecutado al negarla.
type applyDecliner struct {
	log            string
	asked          []string
	declined       bool
	callsAtDecline int
}

func (c *applyDecliner) Confirm(_ context.Context, q domain.Confirmation) (bool, error) {
	c.asked = append(c.asked, q.ID)
	if q.ID != domain.ConfirmApply {
		return true, nil
	}
	calls, _ := readCalls(c.log)
	c.declined, c.callsAtDecline = true, len(calls)
	return false, nil
}
