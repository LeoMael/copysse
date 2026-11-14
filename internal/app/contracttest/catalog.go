package contracttest

import (
	"context"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestCatalog comprueba app.SessionCatalog: orden descendente por fecha,
// sesiones de la herramienta, Find encuentra cada ID y un ID inexistente no
// devuelve nada; listar no escribe nada.
func TestCatalog(t testing.TB, newTool NewToolFunc) {
	tool, acc, fx := newTool(t)
	checkCatalog(t, tool, acc, fx)
}

func checkCatalog(t testing.TB, tool app.Tool, acc domain.Account, fx Fixture) {
	t.Helper()
	cat, ok := app.As[app.SessionCatalog](tool)
	if !ok {
		t.Skip("la herramienta no implementa SessionCatalog")
	}
	ctx := context.Background()
	before := snapshot(t, watched(acc, fx)...)
	list, err := listIDs(ctx, cat, acc, app.SessionQuery{All: true})
	if err != nil {
		t.Fatalf("ListSessions(All): %v", err)
	}
	checkSorted(t, list)
	ids := map[string]bool{}
	for _, s := range list {
		ids[s.ID] = true
		if s.Tool != "" && s.Tool != tool.ID() {
			t.Errorf("sesión %s con Tool %q, se espera %q", s.ID, s.Tool, tool.ID())
		}
	}
	for _, id := range fx.SessionIDs {
		if !ids[id] {
			t.Errorf("ListSessions(All) no devuelve la sesión %s", id)
		}
	}
	checkProjectList(t, cat, acc, fx)
	checkFind(t, cat, acc, fx)
	assertUnchanged(t, before, snapshot(t, watched(acc, fx)...), "listar y buscar sesiones")
}

func checkProjectList(t testing.TB, cat app.SessionCatalog, acc domain.Account, fx Fixture) {
	t.Helper()
	if fx.Cwd == "" {
		return
	}
	list, err := listIDs(context.Background(), cat, acc, app.SessionQuery{Cwd: fx.Cwd})
	if err != nil {
		t.Fatalf("ListSessions(Cwd=%s): %v", fx.Cwd, err)
	}
	checkSorted(t, list)
	got := map[string]bool{}
	for _, s := range list {
		got[s.ID] = true
	}
	for _, id := range fx.SessionIDs {
		if !got[id] {
			t.Errorf("ListSessions(Cwd) no devuelve la sesión %s del proyecto", id)
		}
	}
}

func checkFind(t testing.TB, cat app.SessionCatalog, acc domain.Account, fx Fixture) {
	t.Helper()
	ctx := context.Background()
	for _, id := range fx.SessionIDs {
		found, err := cat.FindSession(ctx, acc, id)
		if err != nil {
			t.Errorf("FindSession(%s): %v", id, err)
			continue
		}
		if len(found) == 0 {
			t.Errorf("FindSession(%s) no encuentra nada", id)
		}
		for _, s := range found {
			if s.ID != id {
				t.Errorf("FindSession(%s) devuelve la sesión %s", id, s.ID)
			}
		}
	}
	found, err := cat.FindSession(ctx, acc, "no-existe-0000")
	if err == nil && len(found) > 0 {
		t.Errorf("FindSession(inexistente) devuelve %d sesiones", len(found))
	}
}

func checkSorted(t testing.TB, list []domain.Session) {
	t.Helper()
	for i := 1; i < len(list); i++ {
		if list[i].ModTime.After(list[i-1].ModTime) {
			t.Errorf("sesiones sin ordenar: %s (%v) va después de %s (%v)",
				list[i].ID, list[i].ModTime, list[i-1].ID, list[i-1].ModTime)
		}
	}
}
