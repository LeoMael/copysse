package jsonv1

import (
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestHandoffBackStopJSON: la vista previa de back con --stop lleva
// stop:true (el agente se cerrará al confirmar).
func TestHandoffBackStopJSON(t *testing.T) {
	bp := PreviewOf(&app.HandoffBackPreview{Record: domain.HandoffRecord{ID: "h-1"}, Server: domain.Server{Name: "vps"},
		Live: domain.HandoffLive{State: domain.HandoffRunning}, Stop: true})
	if bp.Handoff == nil || !bp.Handoff.Stop || bp.Handoff.State != domain.HandoffRunning {
		t.Fatalf("vista previa: %+v", bp.Handoff)
	}
}
