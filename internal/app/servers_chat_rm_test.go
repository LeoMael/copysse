package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// TestServerChatRemove: pide server_chat_rm (-y no basta), borra solo lo
// del servidor y solo sus objetos, la de este equipo pasa a «Solo aquí» y
// se puede volver a subir.
func TestServerChatRemove(t *testing.T) {
	f, a, _ := twoChats(t)
	ctx := context.Background()
	req := app.ChatRemoveRequest{IDs: []string{flowID[:8], "claude:" + flowID}}
	_, err := a.graph().Content.RemoveChats(ctx, req, gate(true))
	var nc *app.NeedsConfirmation
	if !errors.As(err, &nc) || len(nc.Missing) != 1 || nc.Missing[0].ID != domain.ConfirmServerChatRm || !nc.Missing[0].Danger {
		t.Fatalf("con -y: %v", err)
	}
	env := jsonv1.Failure("server chat rm", err)
	pv, ok := env.Preview.(*jsonv1.Preview)
	if !ok || pv.Kind != "server_chat_rm" || len(pv.Stored) != 1 || pv.Freed != pv.Stored[0].StoredSize || pv.Freed == 0 {
		t.Fatalf("vista previa: %+v", env)
	}
	text := present.Join(present.Preview(nc.Preview))
	if !strings.Contains(text, "Se borrarán del servidor") || !strings.Contains(text, "Lo de este equipo no se toca") || strings.Contains(text, "copysse ") {
		t.Fatal(text)
	}
	dry, err := a.graph().Content.RemoveChats(ctx, app.ChatRemoveRequest{IDs: req.IDs, DryRun: true}, gate(false))
	if err != nil || !dry.DryRun || len(dry.Removed) != 0 || dry.Freed != pv.Freed || f.objects() != 3 {
		t.Fatalf("dry-run: %+v %v", dry, err)
	}
	r := a.mustRemove(t, req.IDs...)
	if r.Rev != 3 || len(r.Removed) != 1 || r.Removed[0].Status != app.SyncLocalOnly || r.Freed != pv.Freed {
		t.Fatalf("rm: %+v", r)
	}
	if f.objects() != 1 || !a.has("la primera") {
		t.Fatalf("quedan %d objetos", f.objects())
	}
	if _, err := a.remove(flowID); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("otra vez: %v", err)
	}
	if l := a.list(t, app.ListAll); l[flowID].Status != app.SyncLocalOnly || l[flowOther].Status != app.SyncUpToDate {
		t.Fatalf("estado: %+v", l)
	}
	if p := a.push(t, app.PushRequest{}); len(p.Pushed) != 1 || p.Pushed[0].ID != flowID || p.Pushed[0].Rev != 4 || len(p.Forked) != 0 {
		t.Fatalf("volver a subir: %+v", p)
	}
	if l := a.list(t, app.ListAll); l[flowID].Status != app.SyncUpToDate || l[flowID].Rev != 4 || l[flowID].Versions != 1 {
		t.Fatalf("tras subir: %+v", l)
	}
}

// TestServerChatRemoveRejects: sin ids, ids que no están o cortos, y los que
// tienen un traspaso vivo o que se trajo y se quedó. No se borra nada.
func TestServerChatRemoveRejects(t *testing.T) {
	f, a, b := twoChats(t)
	ctx := context.Background()
	if _, err := a.graph().Content.RemoveChats(ctx, app.ChatRemoveRequest{IDs: []string{flowID}}, nil); !errors.Is(err, app.ErrMisconfig) {
		t.Fatalf("sin Confirmer: %v", err)
	}
	for _, ids := range [][]string{nil, {"nada"}, {flowID, flowThird}, {flowID[:7]}} {
		if _, err := a.remove(ids...); !errors.Is(err, app.ErrUsage) {
			t.Fatalf("%v: %v", ids, err)
		}
	}
	rec := domain.HandoffRecord{ID: "h-20261129-1000-9f2e", Server: "vps", Project: "web", Tool: domain.ToolClaude, Chat: flowID}
	for _, kept := range []bool{false, true} {
		rec.Kept = kept
		a.record(t, rec)
		_, err := a.remove(flowOther, flowID)
		desk := present.ErrorText(err, present.HintDesktop)
		if !errors.Is(err, app.ErrChatHandedOff) || !strings.Contains(err.Error(), "handoff back --id "+rec.ID) || strings.Contains(desk, "copysse ") {
			t.Fatalf("kept=%v: %v / %s", kept, err, desk)
		}
	}
	if f.objects() != 3 || len(a.list(t, app.ListRemote)) != 2 {
		t.Fatal("se borró algo")
	}
	// Sin la copia de aquí avisa de que puede ser la única.
	dry, err := b.graph().Content.RemoveChats(ctx, app.ChatRemoveRequest{IDs: []string{flowOther}, DryRun: true}, gate(false))
	if err != nil || len(dry.Preview.Warnings) != 1 || dry.Preview.Warnings[0].Code != domain.WarnOnlyCopy {
		t.Fatalf("única copia: %+v %v", dry, err)
	}
	if r := b.mustRemove(t, flowOther); r.Removed[0].Status != app.SyncNone {
		t.Fatalf("rm en B: %+v", r)
	}
}

// TestServerChatRemoveOtherDevice: B ya la tenía bajada. Al borrarla A, en B
// sigue entera y sale «Solo aquí»; si A la vuelve a subir (otra línea), lo de B nunca pisa lo del servidor ni al revés: se separa.
func TestServerChatRemoveOtherDevice(t *testing.T) {
	_, a, b := twoChats(t)
	b.pull(t, app.PullRequest{})
	b.appendTo(flowID, "de B")
	a.appendTo(flowOther, "A sigue")
	a.mustRemove(t, flowID, flowOther)
	if r := b.pull(t, app.PullRequest{}); len(r.Installed)+len(r.Forked) != 0 || !b.has("la primera") || !b.has("de B") {
		t.Fatalf("pull en B: %+v", r)
	}
	if l := b.list(t, app.ListAll); l[flowID].Status != app.SyncLocalOnly || l[flowOther].Status != app.SyncLocalOnly {
		t.Fatalf("estado en B: %+v", l)
	}
	// A la vuelve a subir con algo nuevo; B no la pisa: la suya va aparte.
	a.appendTo(flowID, "de A, nueva")
	a.push(t, app.PushRequest{IDs: []string{flowID}})
	r := b.push(t, app.PushRequest{IDs: []string{flowID}})
	if len(r.Forked) != 1 || len(r.Pushed) != 1 || r.Pushed[0].ID != r.Forked[0].NewID {
		t.Fatalf("push en B: %+v", r)
	}
	if !b.has("de B") || !b.has("de A, nueva") {
		t.Fatal("B perdió algo")
	}
	a.pull(t, app.PullRequest{})
	if !a.has("de A, nueva") || !a.has("de B") {
		t.Fatal("A perdió algo")
	}
}

// TestServerChatRemoveUnseen: A la borra y la vuelve a subir entre dos
// miradas de B: B no cree que está al día ni sube encima.
func TestServerChatRemoveUnseen(t *testing.T) {
	_, a, b := twoChats(t)
	b.pull(t, app.PullRequest{})
	a.mustRemove(t, flowID)
	for _, s := range []string{"a1", "a2"} {
		a.appendTo(flowID, s)
		a.push(t, app.PushRequest{IDs: []string{flowID}})
	}
	b.appendTo(flowID, "de B")
	if l := b.list(t, app.ListRemote); l[flowID].Rev != 5 || l[flowID].Status != app.SyncDiverged {
		t.Fatalf("B: %+v", l[flowID])
	}
	if r := b.push(t, app.PushRequest{IDs: []string{flowID}}); len(r.Forked) != 1 {
		t.Fatalf("push en B: %+v", r)
	}
	if !b.has("a2") || !b.has("de B") {
		t.Fatal("B perdió algo")
	}
}

// TestServerChatRemoveRaces: dos equipos a la vez. Otra subida que no toca
// lo elegido se reintenta; si cambia lo elegido, no se borra nada; y quien
// sube o baja lo que se borra en ese momento no pierde nada ni lo resucita.
func TestServerChatRemoveRaces(t *testing.T) {
	f, a, b := twoChats(t)
	b.pull(t, app.PullRequest{})
	ctx := context.Background()
	b.chat(flowThird, "otra de B")
	ga := a.graph()
	rm := func(id string, other func()) error {
		_, err := ga.Content.RemoveChats(ctx, app.ChatRemoveRequest{IDs: []string{id}}, asking(func() {
			other()
			a.use()
		}))
		return err
	}
	a.use()
	if err := rm(flowOther, func() { b.push(t, app.PushRequest{IDs: []string{flowThird}}) }); err != nil {
		t.Fatalf("otra subida a la vez: %v", err)
	}
	if l := a.list(t, app.ListRemote); len(l) != 2 || l[flowThird].ID == "" || l[flowID].ID == "" {
		t.Fatalf("quedan: %+v", l)
	}
	b.appendTo(flowID, "de B")
	a.use()
	if err := rm(flowID, func() { b.push(t, app.PushRequest{IDs: []string{flowID}}) }); !errors.Is(err, app.ErrChatChanged) {
		t.Fatalf("lo elegido cambió: %v", err)
	}
	if l := a.list(t, app.ListRemote); l[flowID].Rev != 3 {
		t.Fatalf("se borró: %+v", l)
	}
	testRemoveWhilePushing(t, a, b)
	testRemoveWhilePulling(t, f, a)
}

func testRemoveWhilePushing(t *testing.T, a, b *flowMachine) {
	b.appendTo(flowID, "más de B")
	gb := b.graph()
	_, err := gb.Hub.Push(context.Background(), app.PushRequest{IDs: []string{flowID}}, asking(func() {
		a.mustRemove(t, flowID)
		b.use()
	}))
	if !errors.Is(err, app.ErrChatChanged) || errors.Is(err, app.ErrIntegrity) || !b.has("más de B") {
		t.Fatalf("subir lo que se borra: %v", err)
	}
	if l := b.list(t, app.ListAll); l[flowID].Status != app.SyncLocalOnly {
		t.Fatalf("B: %+v", l[flowID])
	}
	if r := b.push(t, app.PushRequest{IDs: []string{flowID}}); len(r.Pushed) != 1 || r.Pushed[0].Rev != r.Rev {
		t.Fatalf("volver a subir: %+v", r)
	}
}

func testRemoveWhilePulling(t *testing.T, f *flow, a *flowMachine) {
	c := f.machine("C")
	c.add(t)
	gc := c.graph()
	_, err := gc.Hub.Pull(context.Background(), app.PullRequest{IDs: []string{flowThird}, All: true}, asking(func() {
		a.mustRemove(t, flowThird)
		c.use()
	}))
	if !errors.Is(err, app.ErrChatChanged) || errors.Is(err, app.ErrIntegrity) || jsonv1.ErrorCode(err) != "chat_changed" {
		t.Fatalf("bajar lo que se borra: %v", err)
	}
	if c.has("otra de B") {
		t.Fatal("se instaló a medias")
	}
}

// TestServerChatRemoveTeam: en un grupo solo se borra lo que subió este
// miembro desde este equipo; volver a compartirlo se pregunta (team_new).
func TestServerChatRemoveTeam(t *testing.T) {
	f, _ := newTeamFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.addTeam(t)
	if _, err := a.team(t, false, "mael", domain.ConfirmTeamShare); err != nil {
		t.Fatal(err)
	}
	b.addTeam(t)
	rm := func(m *flowMachine) error {
		_, err := m.removeFrom(app.HubTarget{Space: teamName}, flowID)
		return err
	}
	if err := rm(b); !errors.Is(err, app.ErrNotConnected) || strings.Contains(present.ErrorText(err, present.HintDesktop), "copysse ") {
		t.Fatalf("sin unirse: %v", err)
	}
	if _, err := b.team(t, true, "ana", domain.ConfirmTeamShare); err != nil {
		t.Fatal(err)
	}
	a.chat(flowID, "para el grupo "+teamSecret)
	if _, err := a.teamPush(app.PushRequest{}, true, domain.ConfirmTeamNew); err != nil {
		t.Fatal(err)
	}
	sp := b.show(t, app.ServerShowRequest{Team: teamName}).Spaces[0]
	if len(sp.Chats) != 1 || strings.Contains(sp.Chats[0].Title, teamSecret) || sp.Chats[0].By.Name != "mael" {
		t.Fatalf("show del grupo: %+v", sp)
	}
	// Show dice qué se puede borrar desde cada equipo, y por qué no.
	if c := sp.Chats[0]; !errors.Is(c.Keep, app.ErrNotMine) || !c.CanRead {
		t.Fatalf("show de la de otra persona: %+v", c)
	}
	if c := a.show(t, app.ServerShowRequest{Team: teamName}).Spaces[0].Chats[0]; c.Keep != nil {
		t.Fatalf("show de la propia: %v", c.Keep)
	}
	if err := rm(b); !errors.Is(err, app.ErrNotMine) || jsonv1.ErrorCode(err) != "not_mine" || !strings.Contains(err.Error(), "mael@") {
		t.Fatalf("la de otra persona: %v", err)
	}
	if err := rm(a); err != nil {
		t.Fatalf("la propia: %v", err)
	}
	_, err := a.teamPush(app.PushRequest{}, true)
	var nc *app.NeedsConfirmation
	if !errors.As(err, &nc) || nc.Missing[0].ID != domain.ConfirmTeamNew {
		t.Fatalf("volver a compartir se pregunta: %v", err)
	}
	if p, err := a.teamPush(app.PushRequest{}, true, domain.ConfirmTeamNew); err != nil || len(p.Pushed) != 1 {
		t.Fatalf("volver a compartir: %+v %v", p, err)
	}
}
