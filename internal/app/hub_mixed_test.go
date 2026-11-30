package app_test

import (
	"context"
	"slices"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/hubstate"
)

// Regresión de la revisión de la v0.3.0: equipos con un copysse anterior, que
// quita born al escribir el índice y numera desde 1 (H1), y un índice con un
// born imposible (H2).

func (m *flowMachine) edit(t *testing.T, tg app.HubTarget, edit func(*domain.HubIndex)) {
	t.Helper()
	mustDo(t, app.EditIndex(context.Background(), m.graph().Hub, tg, edit))
}

// dropBorn es lo que hace un copysse anterior al subir cualquier cosa.
func dropBorn(idx *domain.HubIndex) {
	for _, ch := range idx.Chats {
		ch.Born = 0
	}
}

// renumber es dropBorn y además las versiones desde 1, como las sube un
// copysse anterior.
func renumber(idx *domain.HubIndex) {
	dropBorn(idx)
	for _, ch := range idx.Chats {
		for i := range ch.Revs {
			ch.Revs[i].N = i + 1
		}
	}
}

// reborn: A sube, B baja, y A la borra y la vuelve a subir con algo nuevo.
// Después, otro equipo con un copysse anterior escribe el índice (old).
func reborn(t *testing.T, old func(*domain.HubIndex)) (*flowMachine, *flowMachine) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.add(t)
	b.add(t)
	a.chat(flowID, "base")
	a.push(t, app.PushRequest{})
	b.pull(t, app.PullRequest{})
	a.mustRemove(t, flowID)
	a.appendTo(flowID, "A-NUEVO")
	a.push(t, app.PushRequest{})
	a.edit(t, app.HubTarget{}, old)
	return a, b
}

// TestMixedVersions (H1): B nunca pisa lo que A volvió a subir, aunque el
// índice haya perdido born o la línea nueva numere desde 1.
func TestMixedVersions(t *testing.T) {
	for name, old := range map[string]func(*domain.HubIndex){"sin born": dropBorn, "desde 1": renumber} {
		t.Run(name, func(t *testing.T) {
			a, b := reborn(t, old)
			b.appendTo(flowID, "trabajo de B")
			if l := b.list(t, app.ListRemote); l[flowID].Status != app.SyncDiverged {
				t.Fatalf("estado en B: %s", l[flowID].Status)
			}
			if r := b.push(t, app.PushRequest{IDs: []string{flowID}}); len(r.Forked) != 1 || len(r.Pushed) != 1 {
				t.Fatalf("push en B: %+v", r)
			}
			a.pull(t, app.PullRequest{})
			if !a.has("A-NUEVO") || !a.has("trabajo de B") || !b.has("A-NUEVO") || !b.has("trabajo de B") {
				t.Fatal("se perdió algo")
			}
		})
	}
}

// TestMixedRemoveWarns (H1 c): B, que cree estar al día, ve que el servidor
// tiene partes nuevas antes de borrarlas.
func TestMixedRemoveWarns(t *testing.T) {
	for name, old := range map[string]func(*domain.HubIndex){"sin born": dropBorn, "desde 1": renumber} {
		t.Run(name, func(t *testing.T) {
			_, b := reborn(t, old)
			dry, err := b.graph().Content.RemoveChats(context.Background(), app.ChatRemoveRequest{IDs: []string{flowID}, DryRun: true}, gate(false))
			if err != nil || len(dry.Preview.Warnings) != 1 || dry.Preview.Warnings[0].Code != domain.WarnServerNewer {
				t.Fatalf("sin aviso: %+v %v", dry, err)
			}
		})
	}
}

// legacyState deja el estado como lo guardaba un copysse anterior.
func (m *flowMachine) legacyState(t *testing.T) {
	t.Helper()
	m.use()
	ctx := context.Background()
	st, err := hubstate.Store{}.Load(ctx, "vps", domain.PersonalSpace)
	mustDo(t, err)
	for _, b := range st.Chats {
		b.Object = ""
	}
	mustDo(t, hubstate.Store{}.Save(ctx, "vps", domain.PersonalSpace, st))
}

// TestLegacyState: un estado guardado por un copysse anterior (sin Object)
// sigue valiendo, y con un índice sin born no se separa nada que no deba.
func TestLegacyState(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.add(t)
	b.add(t)
	a.chat(flowID, "base")
	a.push(t, app.PushRequest{})
	b.pull(t, app.PullRequest{})
	for _, m := range []*flowMachine{a, b} {
		m.legacyState(t)
	}
	a.edit(t, app.HubTarget{}, renumber)
	if l := b.list(t, app.ListRemote); l[flowID].Status != app.SyncUpToDate {
		t.Fatalf("B: %s", l[flowID].Status)
	}
	a.appendTo(flowID, "sigue A")
	if r := a.push(t, app.PushRequest{}); len(r.Forked) != 0 || len(r.Pushed) != 1 || r.Pushed[0].Rev != 2 {
		t.Fatalf("push en A: %+v", r)
	}
	if r := b.pull(t, app.PullRequest{}); len(r.Forked) != 0 || len(r.Installed) != 1 {
		t.Fatalf("pull en B: %+v", r)
	}
}

// TestHostileBorn (H2): un born imposible no separa la conversación en cada
// lectura, ni en el espacio personal ni en un grupo.
func TestHostileBorn(t *testing.T) {
	f, _ := newTeamFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.add(t)
	b.add(t)
	a.addTeam(t)
	b.addTeam(t)
	_, err := a.team(t, false, "mael", domain.ConfirmTeamShare)
	mustDo(t, err)
	_, err = b.team(t, true, "ana", domain.ConfirmTeamShare)
	mustDo(t, err)
	a.chat(flowID, "base")
	team := app.HubTarget{Space: teamName}
	for _, tg := range []app.HubTarget{{}, team} {
		ids := []string{flowID}
		if _, err := a.graph().Hub.Push(context.Background(), app.PushRequest{Hub: tg, IDs: ids}, gate(true)); err != nil {
			t.Fatal(err)
		}
		for _, born := range []func(rev int) int{func(int) int { return 1 << 40 }, func(int) int { return -1 },
			func(rev int) int { return rev }} {
			b.edit(t, tg, func(idx *domain.HubIndex) {
				for _, ch := range idx.Chats {
					ch.Born = born(idx.Rev + 1)
				}
			})
			r, err := a.graph().Hub.Pull(context.Background(), app.PullRequest{Hub: tg, All: true}, gate(true))
			if err != nil || len(r.Forked)+len(r.Installed) != 0 || r.UpToDate != 1 {
				t.Fatalf("%v: %+v %v", tg, r, err)
			}
		}
		l, err := a.graph().Hub.List(context.Background(), app.PullRequest{Hub: tg, All: true, Only: app.ListLocal})
		if err != nil || len(l.Chats) != 0 {
			t.Fatalf("%v: %+v %v", tg, l, err)
		}
	}
}

// TestPushRepeatedID: un id repetido es una sola versión.
func TestPushRepeatedID(t *testing.T) {
	f := newFlow(t)
	a := f.machine("A")
	a.add(t)
	a.chat(flowID, "base")
	r := a.push(t, app.PushRequest{IDs: slices.Repeat([]string{flowID}, 3)})
	if len(r.Pushed) != 1 || r.Pushed[0].Rev != 1 {
		t.Fatalf("%+v", r)
	}
}
