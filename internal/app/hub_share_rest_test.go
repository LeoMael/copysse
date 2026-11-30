package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// TestTeamShareTexts: la vista previa de un grupo dice qué se tapa sin
// prometer de más, y cuántas líneas ilegibles se quitan; el título que se
// guarda en el índice del grupo va sin posibles secretos, y en el espacio
// personal, entero.
func TestTeamShareTexts(t *testing.T) {
	f, _ := newTeamFlow(t)
	a := f.machine("A")
	a.add(t)
	a.addTeam(t)
	_, err := a.team(t, false, "mael", domain.ConfirmTeamShare)
	mustDo(t, err)
	log := a.chat(flowID, "mira "+teamSecret)
	fh, err := os.OpenFile(log, os.O_APPEND|os.O_WRONLY, 0)
	mustDo(t, err)
	_, err = fh.WriteString("{cortada\n[1]\n")
	mustDo(t, err, fh.Close())
	r, err := a.teamPush(app.PushRequest{DryRun: true}, true)
	mustDo(t, err)
	text := present.Join(present.Preview(r.Preview))
	for _, want := range []string{"tapa lo que reconoce: las instrucciones", "viaja tal cual", "Se quitan 2 líneas ilegibles"} {
		if !strings.Contains(text, want) {
			t.Errorf("falta %q en\n%s", want, text)
		}
	}
	for _, tg := range []app.HubTarget{{Space: teamName}, {}} {
		_, err := a.graph().Hub.Push(context.Background(), app.PushRequest{Hub: tg, IDs: []string{flowID}}, gate(true))
		mustDo(t, err)
		a.edit(t, tg, func(idx *domain.HubIndex) {
			title := idx.Chats[domain.ChatKey(domain.ToolClaude, flowID)].Title
			if strings.Contains(title, teamSecret) == (tg.Space == teamName) {
				t.Errorf("%v: título %q", tg, title)
			}
		})
	}
}

// TestTeamTitleHealed: el título sin tapar que dejó un copysse anterior se
// tapa al subir la versión siguiente.
func TestTeamTitleHealed(t *testing.T) {
	f, _ := newTeamFlow(t)
	a := f.machine("A")
	a.addTeam(t)
	_, err := a.team(t, false, "mael", domain.ConfirmTeamShare)
	mustDo(t, err)
	a.chat(flowID, "hola")
	tg := app.HubTarget{Space: teamName}
	push := func() {
		_, err := a.graph().Hub.Push(context.Background(), app.PushRequest{Hub: tg, IDs: []string{flowID}}, gate(true))
		mustDo(t, err)
	}
	push()
	key := domain.ChatKey(domain.ToolClaude, flowID)
	a.edit(t, tg, func(idx *domain.HubIndex) { idx.Chats[key].Title = "usa " + teamSecret })
	a.appendTo(flowID, "sigue")
	push()
	a.edit(t, tg, func(idx *domain.HubIndex) {
		if strings.Contains(idx.Chats[key].Title, teamSecret) {
			t.Errorf("título: %q", idx.Chats[key].Title)
		}
	})
}

// TestServerChatRemoveStateNotSaved: si después de borrar no se puede guardar
// el estado de este equipo, se dice que sí se borró.
func TestServerChatRemoveStateNotSaved(t *testing.T) {
	_, a, _ := twoChats(t)
	p := filepath.Join(a.home, ".config", "copysse", "hub", "vps", "personal.state.json")
	saved, err := os.ReadFile(p)
	mustDo(t, err)
	r, err := a.graph().Content.RemoveChats(context.Background(), app.ChatRemoveRequest{IDs: []string{flowID}}, asking(func() {
		mustDo(t, os.Remove(p), os.MkdirAll(filepath.Join(p, "x"), 0o700)) // una carpeta donde va el archivo
	}))
	mustDo(t, os.RemoveAll(p), os.WriteFile(p, saved, 0o600))
	if err != nil || len(r.Removed) != 1 || len(r.Warnings) != 1 || r.Warnings[0].Code != domain.WarnStateNotSaved {
		t.Fatalf("%+v %v", r, err)
	}
	if text := present.Join(present.ChatRemoveResult(r)); !strings.Contains(text, "Borrada del servidor") || !strings.Contains(text, "se borró del servidor, pero") {
		t.Fatal(text)
	}
	if _, ws := jsonv1.ChatRemove(r); len(ws) != 1 {
		t.Fatalf("json: %v", ws)
	}
	if l := a.list(t, app.ListAll); l[flowID].Status != app.SyncLocalOnly {
		t.Fatalf("al volver a mirar: %+v", l[flowID])
	}
}
