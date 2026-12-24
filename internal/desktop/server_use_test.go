package desktop

import (
	"context"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestStartServerUse: «Usar un usuario que ya tengo» es server add con esa
// llave (nunca server setup), y la frase no sale en ningún evento.
func TestStartServerUse(t *testing.T) {
	const phrase = "una frase bien larga"
	h := newHarness(t)
	var got domain.Server
	h.srv.add = func(_ context.Context, r app.ServerAddRequest) (*app.ServerAddResult, error) {
		got = r.Server
		return &app.ServerAddResult{Server: r.Server, Space: domain.PersonalSpace, Created: true}, nil
	}
	_, err := h.api.StartServerUse(ServerUseReq{Name: " vps ", Target: " mael@vps ", Identity: " /home/mael/.ssh/vps "}, phrase)
	if err != nil {
		t.Fatal(err)
	}
	done := h.ev.next(t, EventDone)
	if got.Name != "vps" || got.Target != "mael@vps" || got.Identity != "/home/mael/.ssh/vps" || got.Default {
		t.Errorf("registro: %+v", got)
	}
	h.assertNoSecrets(t, phrase)
	if js := jsonOf(t, done.payload); strings.Contains(js, phrase) || !strings.Contains(js, "Creado tu workspace «personal»") {
		t.Errorf("resultado: %s", js)
	}
	for name, bad := range map[string]ServerUseReq{
		"llave pública":    {Name: "vps", Target: "mael@vps", Identity: "/home/mael/.ssh/vps.pub"},
		"llave relativa":   {Name: "vps", Target: "mael@vps", Identity: "~/.ssh/vps"},
		"destino inválido": {Name: "vps", Target: "a b"},
	} {
		if _, err := h.api.StartServerUse(bad, phrase); err == nil {
			t.Errorf("%s: se esperaba un rechazo", name)
		}
	}
	h.ev.none(t)
}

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
