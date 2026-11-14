package codex

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestPlanExport(t *testing.T) {
	base := env(t)
	home, cwd := fakeHome(t, base)
	tool, acc, ctx := &Tool{}, account("default", home), context.Background()
	p, err := tool.PlanExport(ctx, acc, app.ExportRequest{IDs: []string{strings.ToUpper(idMain), idMain}})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(sessionIDs(p.Sessions), ","); got != idMain+","+idSub {
		t.Errorf("sesiones (con subagente, sin repetir): %s", got)
	}
	var dsts []string
	for _, e := range p.Entries {
		dsts = append(dsts, e.Dst)
		if e.Data == nil && !e.CutPartialLine {
			t.Errorf("%s debe recortar una línea a medias", e.Dst)
		}
	}
	if strings.Join(dsts, ",") != "codex/sessions/"+relMain+",codex/sessions/"+relSub+","+bundleIndex {
		t.Errorf("entradas: %v", dsts)
	}
	// Solo la última línea de las sesiones del paquete (el subagente no tiene).
	if idx := string(p.Entries[2].Data); idx != js(indexEntry{idMain, "Arreglar tests", "2026-11-08T00:00:00Z"})+"\n" {
		t.Errorf("índice exportado: %q", idx)
	}
	if p.Project.Cwd != cwd || p.Project.Root != cwd || p.Project.Git != nil {
		t.Errorf("proyecto: %+v", p.Project)
	}
	if p.Sessions[0].Title != "Arreglar tests" {
		t.Errorf("el título del índice debe viajar en el manifiesto: %q", p.Sessions[0].Title)
	}
	if !hasWarning(p.Warnings, domain.WarnSessionRunning) {
		t.Errorf("falta el aviso de sesión abierta: %v", p.Warnings)
	}
}

func TestPlanExportLatestAndErrors(t *testing.T) {
	base := env(t)
	home, cwd := fakeHome(t, base)
	tool, acc, ctx := &Tool{}, account("default", home), context.Background()
	p, err := tool.PlanExport(ctx, acc, app.ExportRequest{Latest: true, ProjectCwd: cwd, NoSubagents: true})
	if err != nil || len(p.Sessions) != 1 || p.Sessions[0].ID != idMain {
		t.Fatalf("--latest: %+v %v", p, err)
	}
	bad := map[string]app.ExportRequest{
		"carpetas distintas": {IDs: []string{idMain, idOld}},
		"inexistente":        {IDs: []string{"01a1b71e-0000-7393-8d25-33bb7f3fe966"}},
		"id no válido":       {IDs: []string{"../x"}},
		"sin IDs":            {},
		"latest sin carpeta": {Latest: true},
		"latest sin nada":    {Latest: true, ProjectCwd: filepath.Join(base, "vacia")},
	}
	for name, req := range bad {
		if _, err := tool.PlanExport(ctx, acc, req); err == nil {
			t.Errorf("%s: debería fallar", name)
		}
	}
	if _, err := tool.PlanExport(ctx, account("x", filepath.Join(base, "nada")), app.ExportRequest{IDs: []string{idMain}}); err == nil {
		t.Error("un CODEX_HOME inexistente debería fallar")
	}
	// Archivada: viaja con ruta YYYY/MM/DD y con aviso.
	p, err = tool.PlanExport(ctx, acc, app.ExportRequest{IDs: []string{idArch}})
	if err != nil {
		t.Fatal(err)
	}
	if d := p.Entries[0].Dst; d != "codex/sessions/2026/02/26/"+nameArch {
		t.Errorf("ruta de la archivada: %s", d)
	}
	if !hasWarning(p.Warnings, domain.WarnGeneric) {
		t.Errorf("falta el aviso de archivada: %v", p.Warnings)
	}
}

func hasWarning(ws []domain.Warning, code string) bool {
	for _, w := range ws {
		if w.Code == code {
			return true
		}
	}
	return false
}
