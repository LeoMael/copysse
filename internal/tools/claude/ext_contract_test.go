package claude

import (
	"path/filepath"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/contracttest"
	"copysse/internal/domain"
)

// TestExtContract pasa las pruebas de contrato de extensiones con una cuenta
// que tiene skills (con scripts), commands (uno en subcarpeta), agents, la
// regla y lo que no es del usuario (synced, .trash y un plugin).
func TestExtContract(t *testing.T) {
	contracttest.TestExtensions(t, func(t testing.TB) (app.Tool, domain.Account, contracttest.ExtFixture) {
		base := isolate(t)
		acc := extHome(t, base, "origen")
		fx := contracttest.ExtFixture{
			Keys: []string{"skill:alpha", "skill:beta", "command:hola", "command:git/sync", "agent:revisor", "agent:con-mcp", "rule:instructions"},
			NewTarget: func(t testing.TB) domain.Account {
				return domain.Account{Tool: domain.ToolClaude, Name: "destino", Home: filepath.Join(base, "home", ".claude-destino")}
			},
		}
		return newTestTool(t, nil), acc, fx
	})
}
