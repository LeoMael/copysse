package present

import (
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestHandoffBackStopPreview: con --stop y el agente en marcha, la vista
// previa dice que se cerrará al confirmar (y que hasta entonces sigue).
func TestHandoffBackStopPreview(t *testing.T) {
	bp := &app.HandoffBackPreview{Record: domain.HandoffRecord{ID: "h-1"}, Server: domain.Server{Name: "vps"}, Clean: true,
		Live: domain.HandoffLive{State: domain.HandoffRunning}, Stop: true}
	if s := handoffText(HandoffBackPreview(bp)); !strings.Contains(s, "El agente sigue trabajando en vps: se cerrará") {
		t.Fatalf("sin el aviso de --stop:\n%s", s)
	}
	bp.Stop = false
	if s := handoffText(HandoffBackPreview(bp)); strings.Contains(s, "se cerrará") {
		t.Fatalf("aviso de --stop sin --stop:\n%s", s)
	}
}
