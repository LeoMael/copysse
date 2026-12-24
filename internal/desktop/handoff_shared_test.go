package desktop

import (
	"context"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestHandoffSharedUser: el plan dice que el usuario no es dedicado, con el
// aviso entre los suyos, y sin nombrar la CLI; el peligro del sudo sigue
// siendo un error (arriba, en rojo).
func TestHandoffSharedUser(t *testing.T) {
	h := newHarness(t)
	pv := handoffPreview()
	h.hand.start = func(context.Context, app.HandoffRequest, app.Confirmer) (*app.HandoffResult, error) {
		return &app.HandoffResult{DryRun: true, Preview: pv}, nil
	}
	plan, err := h.api.HandoffPreview(HandoffReq{Project: "/p"})
	if err != nil || plan.SharedUser || len(plan.Warnings) != 0 {
		t.Fatalf("dedicado: %+v %v", plan, err)
	}
	pv.SharedUser = true
	pv.Warnings = []domain.Warning{{Code: domain.HandoffSharedUser, Text: "El agente podrá leer todo lo de este usuario"}}
	plan, err = h.api.HandoffPreview(HandoffReq{Project: "/p"})
	if err != nil || !plan.SharedUser || len(plan.Warnings) != 1 || !strings.Contains(jsonOf(t, plan.Lines), "El agente podrá leer") ||
		plan.Warnings[0].Kind != "warn" || plan.Checks[2].Level != "error" {
		t.Fatalf("no dedicado: %+v %v", plan, err)
	}
}
