package contracttest

import (
	"context"
	"os"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// unknownSessionID no existe en ninguna cuenta de prueba.
const unknownSessionID = "00000000-0000-4000-8000-000000000000"

// TestHub comprueba lo que el servidor propio (Capabilities.Hub) necesita
// además del catálogo, la exportación y la importación: el registro
// principal de cada sesión (SessionLogger) es un archivo de la cuenta, un id
// que no existe es un error y mirarlo no cambia nada.
func TestHub(t testing.TB, newTool NewToolFunc) {
	tool, acc, fx := newTool(t)
	checkHub(t, tool, acc, fx)
}

func checkHub(t testing.TB, tool app.Tool, acc domain.Account, fx Fixture) {
	t.Helper()
	if !app.Capabilities(tool).Hub {
		t.Skip("la herramienta no admite el servidor propio")
	}
	logger, _ := app.As[app.SessionLogger](tool)
	ctx := context.Background()
	before := snapshot(t, watched(acc, fx)...)
	for _, id := range fx.SessionIDs {
		p, err := logger.SessionLog(ctx, acc, id)
		if err != nil {
			t.Errorf("SessionLog(%s): %v", id, err)
			continue
		}
		if fi, err := os.Lstat(p); err != nil || !fi.Mode().IsRegular() || !within(p, acc.Home) {
			t.Errorf("SessionLog(%s) = %q: no es un archivo de la cuenta", id, p)
		}
	}
	if p, err := logger.SessionLog(ctx, acc, unknownSessionID); err == nil {
		t.Errorf("SessionLog de una sesión que no existe = %q, sin error", p)
	}
	assertUnchanged(t, before, snapshot(t, watched(acc, fx)...), "mirar el registro principal")
}
