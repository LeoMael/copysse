package contracttest

import (
	"context"
	"slices"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// unknownItem es una clave que ninguna herramienta sabe copiar.
const unknownItem = "no-existe-contrato"

// TestProvisioner comprueba app.AccountProvisioner: las claves por defecto
// son parte de todas (sin repetirse); PlanProvision no escribe nada,
// solo instala bajo la carpeta de la cuenta nueva y lee de la de origen (o de
// contenido en línea sin secretos), y rechaza claves desconocidas.
func TestProvisioner(t testing.TB, newTool NewToolFunc) {
	tool, acc, fx := newTool(t)
	checkProvisioner(t, tool, acc, fx)
}

func checkProvisioner(t testing.TB, tool app.Tool, acc domain.Account, fx Fixture) {
	t.Helper()
	pv, ok := app.As[app.AccountProvisioner](tool)
	if !ok || fx.NewTarget == nil {
		t.Skip("hace falta AccountProvisioner y Fixture.NewTarget")
	}
	all, defaults := pv.ProvisionItems()
	checkItemKeys(t, all, defaults)
	to := fx.NewTarget(t)
	roots := watched(acc, fx, to.Home)
	before := snapshot(t, roots...)
	for _, items := range [][]string{defaults, all} {
		plan, err := pv.PlanProvision(context.Background(), acc, to, items)
		if err != nil {
			t.Errorf("PlanProvision(%v): %v", items, err)
			continue
		}
		checkProvisionPlan(t, plan, items, acc, to, fx)
	}
	for _, items := range [][]string{{unknownItem}, append(slices.Clone(defaults), unknownItem)} {
		if _, err := pv.PlanProvision(context.Background(), acc, to, items); err == nil {
			t.Errorf("PlanProvision(%v) aceptó una clave desconocida", items)
		}
	}
	assertUnchanged(t, before, snapshot(t, roots...), "PlanProvision")
}

// checkItemKeys exige claves no vacías y sin repetir, y defaults ⊆ all.
func checkItemKeys(t testing.TB, all, defaults []string) {
	t.Helper()
	if len(all) == 0 {
		t.Error("ProvisionItems no tiene claves")
	}
	seen := map[string]bool{}
	for _, k := range all {
		if k == "" || seen[k] {
			t.Errorf("ProvisionItems: clave vacía o repetida %q", k)
		}
		seen[k] = true
	}
	for _, k := range defaults {
		if !seen[k] {
			t.Errorf("la clave por defecto %q no está entre todas (%v)", k, all)
		}
	}
}

func checkProvisionPlan(t testing.TB, plan *app.ProvisionPlan, items []string, from, to domain.Account, fx Fixture) {
	t.Helper()
	if plan == nil {
		t.Fatalf("PlanProvision(%v) devolvió un plan nil", items)
	}
	var secrets []string
	if fx.Auth != nil {
		secrets = fx.Auth.Secrets
	}
	for i, op := range plan.Install.Ops {
		o, ok := describeOp(op)
		switch {
		case !ok:
			t.Errorf("operación %d de tipo desconocido %T", i, op)
		case !within(o.dst, to.Home):
			t.Errorf("operación %d escribe fuera de la cuenta nueva: %s", i, o.dst)
		case o.reads && !o.inline && !within(o.src, from.Home):
			t.Errorf("operación %d lee fuera de la cuenta de origen: %s", i, o.src)
		case o.inline:
			noSecretIn(t, "el contenido en línea de la operación "+o.dst, string(o.data), secrets)
		}
	}
}
