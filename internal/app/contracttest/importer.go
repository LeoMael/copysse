package contracttest

import (
	"context"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// TestImporter comprueba app.SessionImporter: PlanImport no escribe nada,
// solo instala (o mueve al respaldo) bajo la carpeta de la cuenta o DestCwd
// y solo lee del paquete o de contenido en línea.
func TestImporter(t testing.TB, newTool NewToolFunc) {
	tool, acc, fx := newTool(t)
	checkImporter(t, tool, acc, fx)
}

func checkImporter(t testing.TB, tool app.Tool, acc domain.Account, fx Fixture) {
	t.Helper()
	imp, ok := app.As[app.SessionImporter](tool)
	if !ok {
		t.Skip("la herramienta no implementa SessionImporter")
	}
	if fx.NewTarget == nil {
		t.Skip("Fixture.NewTarget es nil")
	}
	b := exportBundle(t, tool, acc, fx, bundlesFor(t, fx))
	target := fx.NewTarget(t)
	roots := watched(target, fx, fx.destCwd(), b.Root())
	before := snapshot(t, roots...)
	plan, err := imp.PlanImport(context.Background(), target, b, app.ImportRequest{DestCwd: fx.destCwd()})
	if err != nil {
		t.Fatalf("PlanImport: %v", err)
	}
	assertUnchanged(t, before, snapshot(t, roots...), "PlanImport")
	if plan == nil || len(plan.Install.Ops) == 0 {
		t.Fatal("PlanImport no devolvió operaciones")
	}
	for i, op := range plan.Install.Ops {
		checkOp(t, i, op, []string{target.Home, fx.destCwd()}, b.Root())
	}
}

// checkOp comprueba que op escribe bajo alguna de roots y lee de bundle o
// de contenido en línea.
func checkOp(t testing.TB, i int, op fsplan.Op, roots []string, bundle string) {
	t.Helper()
	o, ok := describeOp(op)
	if !ok {
		t.Errorf("operación %d de tipo desconocido %T", i, op)
		return
	}
	if !withinAny(o.dst, roots) {
		t.Errorf("operación %d escribe fuera de la cuenta y del proyecto: %s", i, o.dst)
	}
	if o.reads && !o.inline && !within(o.src, bundle) {
		t.Errorf("operación %d lee fuera del paquete: %s", i, o.src)
	}
}

func withinAny(p string, roots []string) bool {
	for _, r := range roots {
		if within(p, r) {
			return true
		}
	}
	return false
}

// opDesc es lo que comprueba el contrato de una operación de fsplan.
type opDesc struct {
	dst, src      string
	reads, inline bool   // lee un origen; el origen es contenido en línea
	data          []byte // el contenido en línea
}

func describeOp(op fsplan.Op) (opDesc, bool) {
	switch o := derefOp(op).(type) {
	case fsplan.Put:
		return opDesc{dst: o.Dst, src: o.Src, reads: true, inline: o.Data != nil, data: o.Data}, true
	case fsplan.PutTree:
		return opDesc{dst: o.Dst, src: o.Src, reads: true}, true
	case fsplan.AppendMissingLines:
		return opDesc{dst: o.Dst, src: o.Src, reads: true, inline: o.Data != nil, data: o.Data}, true
	case fsplan.MoveToBackup:
		return opDesc{dst: o.Path}, true
	}
	return opDesc{}, false
}

// derefOp convierte las operaciones dadas como puntero en valores.
func derefOp(op fsplan.Op) fsplan.Op {
	switch o := op.(type) {
	case *fsplan.Put:
		return *o
	case *fsplan.PutTree:
		return *o
	case *fsplan.AppendMissingLines:
		return *o
	case *fsplan.MoveToBackup:
		return *o
	}
	return op
}
