package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

// hubFullTool es fullTool con registro principal: admite el servidor.
type hubFullTool struct{ *fullTool }

func (hubFullTool) SessionLog(context.Context, domain.Account, string) (string, error) {
	return "", nil
}

// Una herramienta sin todo lo que pide el servidor no tiene la capacidad
// Hub, y pedirla en push/pull dice que no está disponible (código 2) y
// cuáles sí.
func TestHubCapability(t *testing.T) {
	full := hubFullTool{newFullTool()}
	agy := &bareTool{id: domain.ToolAgy}
	if !Capabilities(full).Hub || Capabilities(newFullTool()).Hub || Capabilities(agy).Hub {
		t.Fatal("Hub = catálogo + exportar + importar + registro principal")
	}
	h := &Hub{d: HubDeps{Tools: apptest.Source[Tool]{full, agy}}}
	if got, err := h.hubTools(domain.ToolClaude); err != nil || len(got) != 1 {
		t.Fatalf("claude: %v %v", got, err)
	}
	_, err := h.hubTools(domain.ToolAgy)
	if !errors.Is(err, ErrUnsupported) || !errors.Is(err, ErrUsage) ||
		!strings.Contains(err.Error(), "no están disponibles para") || !strings.Contains(err.Error(), "sí para") {
		t.Fatalf("agy: %v", err)
	}
	if all, err := h.hubTools(""); err != nil || len(all) != 1 {
		t.Fatalf("todas: %v %v", all, err)
	}
}
