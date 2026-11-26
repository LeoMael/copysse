package desktop

import (
	"context"
	"slices"
	"strings"
	"testing"

	"copysse/internal/app"
)

// TestTeamMembersOp (fallo 4): «Ver sus llaves» lista las llaves del grupo
// sin confirmación; la contraseña de sudo llega por op:input secreto y no
// sale en ningún evento; op:done trae las líneas y, en memberKeys, los
// nombres con los que se quita a cada uno.
func TestTeamMembersOp(t *testing.T) {
	const sudo = "contraseña-de-sudo"
	h := newHarness(t)
	var got app.ServerSetupRequest
	var gotSudo string
	h.srv.keys = func(ctx context.Context, r app.ServerSetupRequest) (*app.TeamMembersResult, error) {
		got = r
		gotSudo, _ = h.phrases.Passphrase(ctx, app.PassSudo, false)
		return &app.TeamMembersResult{Team: r.Team, Admin: r.Admin, Target: "copysse-acme@vps.example",
			Keys: app.TeamKeys{Members: []string{"ana", "luis"}, MaxStore: 10 << 30}}, nil
	}
	id, err := h.api.StartTeamMembers(ServerSetupReq{Admin: " root@vps.example ", Team: "acme", RemoveMember: "x", MemberKey: "/k"})
	if err != nil {
		t.Fatal(err)
	}
	in := h.ev.next(t, EventInput)
	if !in.payload.(InputEvent).Secret {
		t.Fatalf("la contraseña de sudo se pide como secreto: %+v", in.payload)
	}
	_ = h.api.Input(id, in.payload.(InputEvent).InputID, sudo)
	done := h.ev.next(t, EventDone).payload.(DoneEvent)
	if got.Admin != "root@vps.example" || got.Team != "acme" || got.RemoveMember != "" || got.MemberKey != "" || gotSudo != sudo {
		t.Fatalf("petición %+v, sudo %q", got, gotSudo)
	}
	if !slices.Equal(done.MemberKeys, []string{"ana", "luis"}) {
		t.Fatalf("memberKeys: %+v", done)
	}
	js := jsonOf(t, done)
	if strings.Contains(js, sudo) || !strings.Contains(js, "• ana") || strings.Contains(js, "copysse server") {
		t.Errorf("líneas (sin órdenes de la CLI ni secretos): %s", js)
	}
	h.assertNoSecrets(t, sudo)
	for name, req := range map[string]ServerSetupReq{"sin grupo": {Admin: "root@vps"}, "sin administrador": {Team: "acme"},
		"grupo raro": {Admin: "root@vps", Team: "Acme"}} {
		if _, err := h.api.StartTeamMembers(req); err == nil {
			t.Errorf("%s: debería rechazarse antes de lanzar nada", name)
		}
	}
}

// En las demás operaciones, memberKeys es un array vacío (nunca null).
func TestDoneMemberKeysEmpty(t *testing.T) {
	ev := DoneEvent{MemberKeys: orEmpty(nil)}
	if js := jsonOf(t, ev); !strings.Contains(js, `"memberKeys":[]`) {
		t.Fatal(js)
	}
}
