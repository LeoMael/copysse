package agy

import (
	"os"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestSmoke lista (solo lectura) las conversaciones reales de agy y muestra
// solo IDs, tamaños, fechas y si se encontró espacio de trabajo/título (nunca
// su contenido). Se activa con COPYSSE_AGY_SMOKE=1.
func TestSmoke(t *testing.T) {
	if os.Getenv("COPYSSE_AGY_SMOKE") == "" {
		t.Skip("COPYSSE_AGY_SMOKE no definido")
	}
	tool := New()
	cs, _, err := tool.ListSessions(bg, domain.Account{Tool: domain.ToolAgy}, app.SessionQuery{All: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cs {
		t.Logf("%s total=%d %s wal=%v ws=%v título=%v", c.ID, c.Size, c.ModTime.Format("2006-01-02 15:04"),
			c.Extra["wal"] != "", c.Cwd != "", c.Title != "")
	}
	t.Logf("%d conversaciones", len(cs))
	if v, ok := tool.Detect(bg); ok {
		t.Logf("agy %s", v)
	}
}
