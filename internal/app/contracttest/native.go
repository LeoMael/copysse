package contracttest

import (
	"context"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestNativeImporter comprueba app.NativeImporter: PlanNativeImport devuelve
// un plan y no escribe nada (RunNativeImport no se ejecuta: usa la CLI real).
func TestNativeImporter(t testing.TB, newTool NewToolFunc) {
	tool, acc, fx := newTool(t)
	checkNativeImporter(t, tool, acc, fx)
}

func checkNativeImporter(t testing.TB, tool app.Tool, acc domain.Account, fx Fixture) {
	t.Helper()
	imp, ok := app.As[app.NativeImporter](tool)
	if !ok {
		t.Skip("la herramienta no implementa NativeImporter")
	}
	if fx.NewTarget == nil {
		t.Skip("Fixture.NewTarget es nil")
	}
	b := exportBundle(t, tool, acc, fx, bundlesFor(t, fx))
	target := fx.NewTarget(t)
	roots := watched(target, fx, fx.destCwd(), b.Root())
	before := snapshot(t, roots...)
	plan, err := imp.PlanNativeImport(context.Background(), target, b, app.ImportRequest{DestCwd: fx.destCwd()})
	if err != nil {
		t.Fatalf("PlanNativeImport: %v", err)
	}
	assertUnchanged(t, before, snapshot(t, roots...), "PlanNativeImport")
	if plan == nil {
		t.Fatal("PlanNativeImport devolvió un plan nil")
	}
}

// TestCredentials comprueba la lectura de app.CredentialSwitcher: listar no
// escribe nada y cada credencial tiene proveedor e ID, sin repetirse.
func TestCredentials(t testing.TB, newTool NewToolFunc) {
	tool, acc, fx := newTool(t)
	checkCredentials(t, tool, acc, fx)
}

func checkCredentials(t testing.TB, tool app.Tool, acc domain.Account, fx Fixture) {
	t.Helper()
	sw, ok := app.As[app.CredentialSwitcher](tool)
	if !ok {
		t.Skip("la herramienta no implementa CredentialSwitcher")
	}
	before := snapshot(t, watched(acc, fx)...)
	cs, err := sw.Credentials(context.Background(), acc)
	if err != nil {
		t.Fatalf("Credentials: %v", err)
	}
	assertUnchanged(t, before, snapshot(t, watched(acc, fx)...), "Credentials")
	seen := map[string]bool{}
	for _, c := range cs {
		if c.Provider == "" || c.ID == "" {
			t.Errorf("credencial sin proveedor o ID: %+v", c)
		}
		k := c.Provider + "\x00" + c.ID
		if seen[k] {
			t.Errorf("credencial repetida: %s/%s", c.Provider, c.ID)
		}
		seen[k] = true
	}
}
