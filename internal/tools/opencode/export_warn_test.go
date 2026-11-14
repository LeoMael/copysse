package opencode

import (
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Con IDs explícitos, un listado que falla no aborta la exportación pero ya
// no se pierde en silencio: llega como aviso del plan.
func TestPlanExportWarnsWhenListFails(t *testing.T) {
	setupFake(t)
	t.Setenv("FAKE_LIST_FAIL", "1")
	plan, err := newTool(t).PlanExport(bg, defaultAcc, app.ExportRequest{IDs: []string{"ses_AAA111"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Warnings) != 2 || plan.Warnings[1].Code != domain.WarnPartial ||
		!strings.Contains(plan.Warnings[1].Text, "database is locked") {
		t.Fatalf("avisos = %+v", plan.Warnings)
	}
	if len(plan.Sessions) != 1 || plan.Sessions[0].Title != "Info ses_AAA111" {
		t.Fatalf("metadatos de la cabecera: %+v", plan.Sessions)
	}
	if _, err := newTool(t).PlanExport(bg, defaultAcc, app.ExportRequest{Latest: true}); err == nil ||
		!strings.Contains(err.Error(), "database is locked") {
		t.Fatalf("con Latest el fallo del listado es un error: %v", err)
	}
}
