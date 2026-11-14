package contracttest

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestImportUnconfirmed comprueba el orden de app.ProjectImporter: sin
// --cwd, app pregunta domain.ConfirmDestCwd antes de planificar. Si se
// contesta que no (también con DryRun), el adaptador no llega a planificar,
// no se ejecuta ningún git (un git falso en el PATH lo registraría) y no se
// escribe nada.
func TestImportUnconfirmed(t testing.TB, newTool NewToolFunc) {
	tool, acc, fx := newTool(t)
	checkImportUnconfirmed(t, tool, acc, fx)
}

func checkImportUnconfirmed(t testing.TB, tool app.Tool, acc domain.Account, fx Fixture) {
	t.Helper()
	if _, ok := app.As[app.ProjectImporter](tool); !ok || fx.NewTarget == nil {
		t.Skip("hace falta ProjectImporter y Fixture.NewTarget")
	}
	if runtime.GOOS == "windows" {
		t.Skip("el git falso es un script sh")
	}
	target := fx.NewTarget(t)
	svc := newSessions(t, tool, fixedAccounts{"origen": acc, "destino": target}, fx)
	ctx := context.Background()
	bundle := exportWith(t, svc, tool, fx)
	gitLog := logCommands(t, "git")
	roots := watched(target, fx, fx.Cwd, fx.destCwd())
	before := snapshot(t, roots...)
	for _, dry := range []bool{false, true} {
		no := &refuser{}
		_, err := svc.ImportSessions(ctx, bundle, app.Target{Account: "destino"}, app.ImportRequest{DryRun: dry}, no)
		if !errors.Is(err, app.ErrCanceled) {
			t.Errorf("dry-run=%v: negar el destino debe cancelar: %v", dry, err)
		}
		if len(no.asked) == 0 || no.asked[0].ID != domain.ConfirmDestCwd || !no.asked[0].Danger {
			t.Errorf("dry-run=%v: la primera pregunta debe ser el destino (peligrosa): %+v", dry, no.asked)
		}
		if no.reviews > 0 {
			t.Errorf("dry-run=%v: se planificó antes de confirmar el destino", dry)
		}
		if calls := loggedCalls(t, gitLog); len(calls) > 0 {
			t.Errorf("dry-run=%v: se ejecutó git en una carpeta sin confirmar:\n%s", dry, strings.Join(calls, "\n"))
		}
	}
	assertUnchanged(t, before, snapshot(t, roots...), "ImportSessions sin confirmar el destino")
}

// exportWith exporta las sesiones del Fixture desde la cuenta "origen" de
// svc y devuelve la ruta del paquete.
func exportWith(t testing.TB, svc *app.Sessions, tool app.Tool, fx Fixture) string {
	t.Helper()
	ex, err := svc.ExportSessions(context.Background(), app.Target{Tool: tool.ID(), Account: "origen"},
		app.ExportRequest{IDs: fx.SessionIDs, ProjectCwd: fx.Cwd, Output: filepath.Join(t.TempDir(), "p"+app.BundleExt)}, yes{})
	if err != nil {
		t.Fatalf("ExportSessions: %v", err)
	}
	return ex.Bundle.Path
}

// refuser contesta que no a todo y cuenta las revisiones del plan.
type refuser struct {
	asked   []domain.Confirmation
	reviews int
}

func (r *refuser) Confirm(_ context.Context, c domain.Confirmation) (bool, error) {
	r.asked = append(r.asked, c)
	return false, nil
}

func (r *refuser) Review(context.Context, app.Preview) error {
	r.reviews++
	return nil
}
