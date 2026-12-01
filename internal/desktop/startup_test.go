package desktop

import "testing"

// N8: al abrir la app se barre lo caducado de las dos papeleras, sin bloquear
// (que una esté ocupada no impide la otra); cerrada, no.
func TestSweepTrash(t *testing.T) {
	h := manageHarness(t)
	SweepTrash(h.api)
	h.api.wg.Wait()
	if h.chats.swept != 1 || h.skill.swept != 1 {
		t.Errorf("%d %d", h.chats.swept, h.skill.swept)
	}
	Shutdown(h.api)
	SweepTrash(h.api)
	h.api.wg.Wait()
	if h.chats.swept != 1 || h.skill.swept != 1 {
		t.Errorf("cerrada: %d %d", h.chats.swept, h.skill.swept)
	}
}
