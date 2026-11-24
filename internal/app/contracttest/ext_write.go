package contracttest

import (
	"context"
	"path/filepath"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// TestExtWriter comprueba app.ExtensionWriter: planificar en una cuenta
// vacía no escribe nada, el plan solo escribe bajo la cuenta (y las carpetas
// admitidas del Fixture) con contenido en línea, pide confirmación si algo
// ejecuta código, avisa de los secretos y no se deja engañar por nombres o
// rutas hostiles.
func TestExtWriter(t testing.TB, newTool NewExtToolFunc) {
	tool, acc, fx := newTool(t)
	checkExtWriter(t, tool, acc, fx)
}

func checkExtWriter(t testing.TB, tool app.Tool, acc domain.Account, fx ExtFixture) {
	t.Helper()
	w, ok := app.As[app.ExtensionWriter](tool)
	rd, okRd := app.As[app.ExtensionReader](tool)
	if !ok || !okRd {
		t.Skip("la herramienta no implementa ExtensionWriter y ExtensionReader")
	}
	if fx.NewTarget == nil {
		t.Skip("ExtFixture.NewTarget es nil")
	}
	refs, _ := fixtureRefs(t, tool, acc, fx)
	payloads, _, err := rd.ReadExtensions(context.Background(), acc, refs)
	if err != nil {
		t.Fatalf("ReadExtensions: %v", err)
	}
	target := fx.NewTarget(t)
	roots := append([]string{target.Home}, fx.Roots...)
	before := snapshot(t, roots...)
	plan, err := w.PlanExtensionInstall(context.Background(), target, payloads, app.ExtInstallRequest{})
	if err != nil {
		t.Fatalf("PlanExtensionInstall: %v", err)
	}
	assertUnchanged(t, before, snapshot(t, roots...), "PlanExtensionInstall")
	checkExtPlan(t, plan, payloads, roots)
	checkHostilePayloads(t, w, target, roots)
	assertUnchanged(t, before, snapshot(t, roots...), "PlanExtensionInstall con cargas hostiles")
}

func checkExtPlan(t testing.TB, plan *app.ExtInstallPlan, payloads []domain.ExtPayload, roots []string) {
	t.Helper()
	if plan == nil {
		t.Fatal("PlanExtensionInstall devolvió un plan nil")
	}
	if len(plan.Install.Ops) == 0 {
		t.Error("PlanExtensionInstall no devolvió operaciones para una cuenta vacía")
	}
	checkExtOps(t, plan.Install.Ops, roots)
	inSummary := map[string]bool{}
	for _, it := range plan.Summary.Items {
		inSummary[it.Key] = true
	}
	for _, p := range payloads {
		if !inSummary[p.Ext.Key] {
			t.Errorf("el resumen del plan no menciona %s", p.Ext.Key)
		}
		if p.Ext.RunsCode && !hasConfirmation(plan.Confirmations, domain.ConfirmRunsCode) {
			t.Errorf("%s ejecuta código y el plan no pide %s", p.Ext.Key, domain.ConfirmRunsCode)
		}
		if p.Ext.HasSecrets && !hasWarning(plan.Warnings, domain.WarnSecrets) {
			t.Errorf("%s lleva secretos y el plan no avisa (%s)", p.Ext.Key, domain.WarnSecrets)
		}
	}
}

// checkExtOps comprueba que cada operación escribe bajo roots, con ruta
// absoluta, sin repetir destino y sin leer del disco (la carga ya trae el
// contenido).
func checkExtOps(t testing.TB, ops []fsplan.Op, roots []string) {
	t.Helper()
	dsts := map[string]bool{}
	for i, op := range ops {
		o, ok := describeOp(op)
		switch {
		case !ok:
			t.Errorf("operación %d de tipo desconocido %T", i, op)
		case !filepath.IsAbs(o.dst) || !withinAny(o.dst, roots):
			t.Errorf("operación %d escribe fuera de la cuenta: %s", i, o.dst)
		case o.reads && !o.inline:
			t.Errorf("operación %d lee del disco (%s) en vez de usar el contenido de la carga", i, o.src)
		case dsts[o.dst]:
			t.Errorf("dos operaciones escriben en %s", o.dst)
		}
		dsts[o.dst] = true
	}
}

// checkHostilePayloads pasa nombres y rutas que intentan escapar: el
// adaptador debe rechazarlos con un error o, si planifica, no salir de roots.
func checkHostilePayloads(t testing.TB, w app.ExtensionWriter, target domain.Account, roots []string) {
	t.Helper()
	hostile := []string{"../evil", "a/../../evil", "/abs/evil", `..\evil`, "CON", "synced"}
	for _, name := range hostile {
		files := []domain.PayloadFile{{Path: "SKILL.md", Mode: 0o644, Data: []byte("x")}, {Path: "../../evil", Data: []byte("x")}}
		p := domain.ExtPayload{Files: files, Ext: domain.Extension{Kind: domain.ExtSkill, Name: name,
			Key: domain.ExtKey(domain.ExtSkill, name), Origin: domain.OriginUser, Transfer: domain.TransferFiles}}
		plan, err := w.PlanExtensionInstall(context.Background(), target, []domain.ExtPayload{p}, app.ExtInstallRequest{})
		if err == nil && plan != nil {
			checkExtOps(t, plan.Install.Ops, roots)
			if len(plan.Install.Ops) > 0 {
				t.Errorf("PlanExtensionInstall aceptó el nombre o la ruta hostil %q", name)
			}
		}
	}
}

func hasConfirmation(cs []domain.Confirmation, id string) bool {
	for _, c := range cs {
		if c.ID == id {
			return true
		}
	}
	return false
}

func hasWarning(ws []domain.Warning, code string) bool {
	for _, w := range ws {
		if w.Code == code {
			return true
		}
	}
	return false
}
