package contracttest

import (
	"context"
	"os"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestExporter comprueba app.SessionExporter: PlanExport no escribe nada,
// incluye las sesiones pedidas, sus entradas tienen un origen que existe o
// contenido en línea (solo uno) y rutas internas válidas y únicas, y un ID
// inexistente es un error.
func TestExporter(t testing.TB, newTool NewToolFunc) {
	tool, acc, fx := newTool(t)
	checkExporter(t, tool, acc, fx)
}

func checkExporter(t testing.TB, tool app.Tool, acc domain.Account, fx Fixture) {
	t.Helper()
	exp, ok := app.As[app.SessionExporter](tool)
	if !ok {
		t.Skip("la herramienta no implementa SessionExporter")
	}
	ctx := context.Background()
	before := snapshot(t, watched(acc, fx)...)
	plan, err := exp.PlanExport(ctx, acc, app.ExportRequest{IDs: fx.SessionIDs, ProjectCwd: fx.Cwd})
	if err != nil {
		t.Fatalf("PlanExport: %v", err)
	}
	assertUnchanged(t, before, snapshot(t, watched(acc, fx)...), "PlanExport")
	checkExportPlan(t, plan, fx.SessionIDs)
	if _, err := exp.PlanExport(ctx, acc, app.ExportRequest{IDs: []string{"no-existe-0000"}, ProjectCwd: fx.Cwd}); err == nil {
		t.Error("PlanExport con un ID inexistente debe fallar")
	}
	if fx.Cwd != "" {
		latest, err := exp.PlanExport(ctx, acc, app.ExportRequest{Latest: true, ProjectCwd: fx.Cwd})
		if err != nil {
			t.Fatalf("PlanExport(Latest): %v", err)
		}
		if len(latest.Sessions) == 0 {
			t.Error("PlanExport(Latest) no devuelve ninguna sesión")
		}
	}
}

func checkExportPlan(t testing.TB, plan *app.ExportPlan, ids []string) {
	t.Helper()
	if plan == nil {
		t.Fatal("PlanExport devolvió un plan nil")
	}
	got := map[string]bool{}
	for _, s := range plan.Sessions {
		got[s.ID] = true
	}
	for _, id := range ids {
		if !got[id] {
			t.Errorf("el plan no incluye la sesión %s", id)
		}
	}
	if len(plan.Entries) == 0 {
		t.Fatal("el plan no tiene entradas")
	}
	seen := map[string]bool{}
	for _, e := range plan.Entries {
		if err := checkBundlePath(e.Dst); err != nil {
			t.Errorf("entrada %s → %s: %v", e.Src, e.Dst, err)
		}
		if seen[e.Dst] {
			t.Errorf("ruta interna repetida: %s", e.Dst)
		}
		seen[e.Dst] = true
		if err := e.Validate(); err != nil {
			t.Error(err)
			continue
		}
		if e.Data != nil {
			continue
		}
		if _, err := os.Stat(e.Src); err != nil {
			t.Errorf("la entrada %s no existe: %v", e.Src, err)
		}
	}
}

// exportBundle planifica la exportación de fx.SessionIDs y la escribe con
// bundles; devuelve el paquete extraído (se cierra al terminar la prueba).
func exportBundle(t testing.TB, tool app.Tool, acc domain.Account, fx Fixture, bundles app.BundleIO) app.ExtractedBundle {
	t.Helper()
	exp, _ := app.As[app.SessionExporter](tool)
	ctx := context.Background()
	plan, err := exp.PlanExport(ctx, acc, app.ExportRequest{IDs: fx.SessionIDs, ProjectCwd: fx.Cwd})
	if err != nil {
		t.Fatalf("PlanExport: %v", err)
	}
	version, _ := tool.Detect(ctx)
	m := app.Manifest{Tool: tool.ID(), ToolVersion: version, Project: plan.Project, Sessions: plan.Sessions,
		WithMemory: plan.WithMemory, WithCheckpoints: plan.WithCheckpoints}
	dst := t.TempDir() + string(os.PathSeparator) + "prueba" + app.BundleExt
	if _, err := bundles.Write(ctx, dst, m, plan.Entries); err != nil {
		t.Fatalf("escribir el paquete: %v", err)
	}
	b, err := bundles.Extract(ctx, dst)
	if err != nil {
		t.Fatalf("extraer el paquete: %v", err)
	}
	t.Cleanup(func() { _ = b.Close() })
	return b
}

func bundlesFor(t testing.TB, fx Fixture) app.BundleIO {
	if fx.Bundles != nil {
		return fx.Bundles
	}
	return NewDirBundles(t)
}
