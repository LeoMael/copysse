package app_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// openNow son los descriptores y las gorutinas abiertos ahora (los descriptores,
// solo donde hay /proc).
func openNow() (fds, routines int) {
	l, _ := os.ReadDir("/proc/self/fd")
	return len(l), runtime.NumGoroutine()
}

// Ver un paquete, traerlo, guardarlo y borrar no dejan temporales, descriptores
// ni gorutinas, tampoco si falla, se dice que no o se cancela.
func TestExtNoLeaks(t *testing.T) {
	f := newFlow(t)
	m := f.machine("A")
	m.add(t)
	ctx := context.Background()
	m.plugin("inocente")
	m.skill("revisar", skillBody, "check.sh")
	pkg := filepath.Join(m.home, "p.copysse")
	if _, err := m.graph().Extensions.Export(ctx, app.ExtExportRequest{From: claudeMain, Select: skillRefs("inocente", "revisar"), Output: pkg}, gate(true)); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(pkg)
	mustDo(t, err)
	broken := filepath.Join(m.home, "roto.copysse")
	mustDo(t, os.WriteFile(broken, data[:len(data)/2], 0o600))
	tmp := filepath.Join(f.root, "tmp-fugas")
	mustDo(t, os.MkdirAll(tmp, 0o700))
	t.Setenv("TMPDIR", tmp)
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	codex := app.Target{Tool: domain.ToolCodex}
	g := m.graph()
	round := func() {
		for _, c := range []context.Context{ctx, canceled} {
			for _, p := range []string{pkg, broken, filepath.Join(m.home, "no")} {
				for _, r := range []app.ExtInspectRequest{{Path: p}, {Path: p, Ref: "2"}, {Path: p, Ref: "9"}, {Path: p, Ref: "2", File: "no"}} {
					_, _ = g.Skills.Inspect(c, r)
				}
				_, _ = g.Extensions.Import(c, app.ExtImportRequest{Path: p, To: codex}, gate(true))
				_, _ = g.Extensions.Import(c, app.ExtImportRequest{Path: p, To: codex, DryRun: true}, gate(true))
			}
			_, _ = g.Extensions.Export(c, app.ExtExportRequest{From: claudeMain, Select: skillRefs("revisar"), Output: pkg}, gate(true))
			_, _ = g.Skills.Remove(c, app.ExtRemoveRequest{Pick: pick("skill:revisar")}, gate(false))
			_, _ = g.Skills.TrashList(c)
			_, _ = g.Skills.TrashRestore(c, []string{"x-20261130-100000-00000001"}, false)
		}
	}
	round()
	fds, routines := openNow()
	for range 5 {
		round()
	}
	var f2, r2 int
	for range 50 { // lo que se está cerrando termina
		if f2, r2 = openNow(); f2 <= fds && r2 <= routines {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if f2 > fds || r2 > routines {
		t.Errorf("descriptores %d → %d, gorutinas %d → %d", fds, f2, routines, r2)
	}
	if l, _ := os.ReadDir(tmp); len(l) != 0 {
		t.Errorf("quedan temporales: %v", l)
	}
}
