package contracttest

import (
	"context"
	"os"
	"slices"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// unknownSessionID no existe en ninguna cuenta de prueba.
const unknownSessionID = "00000000-0000-4000-8000-000000000000"

// TestHub comprueba lo que el servidor propio (Capabilities.Hub) necesita
// además del catálogo, la exportación y la importación: el registro
// principal de cada sesión (SessionLogger) es un archivo de la cuenta, un id
// que no existe es un error y mirarlo no cambia nada.
func TestHub(t testing.TB, newTool NewToolFunc) {
	tool, acc, fx := newTool(t)
	checkHub(t, tool, acc, fx)
}

func checkHub(t testing.TB, tool app.Tool, acc domain.Account, fx Fixture) {
	t.Helper()
	if !app.Capabilities(tool).Hub {
		t.Skip("la herramienta no admite el servidor propio")
	}
	logger, _ := app.As[app.SessionLogger](tool)
	ctx := context.Background()
	before := snapshot(t, watched(acc, fx)...)
	for _, id := range fx.SessionIDs {
		p, err := logger.SessionLog(ctx, acc, id)
		if err != nil {
			t.Errorf("SessionLog(%s): %v", id, err)
			continue
		}
		if fi, err := os.Lstat(p); err != nil || !fi.Mode().IsRegular() || !within(p, acc.Home) {
			t.Errorf("SessionLog(%s) = %q: no es un archivo de la cuenta", id, p)
		}
	}
	if p, err := logger.SessionLog(ctx, acc, unknownSessionID); err == nil {
		t.Errorf("SessionLog de una sesión que no existe = %q, sin error", p)
	}
	assertUnchanged(t, before, snapshot(t, watched(acc, fx)...), "mirar el registro principal")
}

// forkID es el id de las ramas de prueba.
const forkID = "11111111-2222-4333-8444-555555555555"

// TestFork es el contrato de rama (docs/SERVIDOR.md §4.2, aceptación de la
// fase 2): con el plan de SessionForker instalado por el Installer real, la
// rama abre con el id nuevo (está en el catálogo y tiene su registro) y el
// original no cambia ni un byte. Con ForkResumer, la orden de rama nombra
// la conversación original.
func TestFork(t testing.TB, newTool NewToolFunc) {
	tool, acc, fx := newTool(t)
	checkFork(t, tool, acc, fx)
}

func checkFork(t testing.TB, tool app.Tool, acc domain.Account, fx Fixture) {
	t.Helper()
	forker, ok := app.As[app.SessionForker](tool)
	logger, logs := app.As[app.SessionLogger](tool)
	if !ok || !logs || len(fx.SessionIDs) == 0 {
		t.Skip("la herramienta no crea ramas")
	}
	ctx, id := context.Background(), fx.SessionIDs[0]
	orig, err := logger.SessionLog(ctx, acc, id)
	if err != nil {
		t.Fatalf("SessionLog(%s): %v", id, err)
	}
	before := snapshot(t, orig)
	plan, err := forker.PlanFork(ctx, acc, id, forkID)
	if err != nil {
		t.Fatalf("PlanFork: %v", err)
	}
	inst := backupInstaller{backup: t.TempDir()}
	if _, err := inst.Apply(ctx, plan.Install, fsplan.ApplyOptions{Now: time.Now()}); err != nil {
		t.Fatalf("instalar la rama: %v", err)
	}
	assertUnchanged(t, before, snapshot(t, orig), "crear la rama")
	if p, err := logger.SessionLog(ctx, acc, plan.NewID); err != nil || p == orig || !within(p, acc.Home) {
		t.Errorf("la rama %s no abre: %q %v", plan.NewID, p, err)
	}
	if found, err := tool.(app.SessionCatalog).FindSession(ctx, acc, plan.NewID); err != nil || len(found) != 1 {
		t.Errorf("la rama no está en el catálogo: %v %v", found, err)
	}
	checkForkArgs(t, tool, acc, id)
}

// checkForkArgs: con ForkResumer, la orden de rama nombra la conversación.
func checkForkArgs(t testing.TB, tool app.Tool, acc domain.Account, id string) {
	t.Helper()
	if fr, ok := app.As[app.ForkResumer](tool); ok {
		if argv, _ := fr.ForkArgs(acc, id); len(argv) < 2 || !slices.Contains(argv, id) {
			t.Errorf("ForkArgs(%s) = %q", id, argv)
		}
	}
}
