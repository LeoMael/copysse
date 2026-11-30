package present

import (
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// El archivo para otra persona dice lo que se tapa y los posibles secretos;
// el propio, que lleva lo suyo, sin nombrar la opción en la app.
func TestExportPlanShare(t *testing.T) {
	app2 := PlanOptions{NoCLIHints: true}
	pv := &app.ExportPreview{Account: domain.Account{IsDefault: true}, Output: "s.copysse", OutputExists: true, Plan: &app.ExportPlan{}}
	cli, desk := hubText(ExportPlan(pv)), hubText(ExportPlanWith(pv, app2))
	if !strings.Contains(cli, "El archivo lleva tu email y tus instrucciones; si es para otra persona, usa --share") ||
		!strings.Contains(desk, "marca «Es para otra persona»") || strings.Contains(desk, "--") || strings.Contains(desk, " -o") {
		t.Errorf("propio:\n%s\n---\n%s", cli, desk)
	}
	pv.ForOther, pv.Share = true, &app.ShareStats{Memory: 2, Identity: 1}
	pv.Secrets = []domain.SecretCount{{Kind: domain.SecretAWS, Count: 1}}
	s := hubText(ExportPlan(pv))
	if !strings.Contains(s, "se taparon: 2 registros con tus instrucciones o la memoria, 1 dato de tu cuenta") ||
		!strings.Contains(s, "posibles secretos: 1 llave de AWS") || strings.Contains(s, "--share") {
		t.Errorf("para otra persona:\n%s", s)
	}
	pv.Share, pv.Secrets = &app.ShareStats{}, nil
	if s := hubText(ExportPlan(pv)); !strings.Contains(s, "no había nada tuyo que tapar") || strings.Contains(s, "secretos:") {
		t.Errorf("nada que tapar:\n%s", s)
	}
	pv.Share = &app.ShareStats{Unchecked: true}
	if s := hubText(ExportPlan(pv)); !strings.Contains(s, "viaja tal cual") {
		t.Errorf("sin revisar:\n%s", s)
	}
}
