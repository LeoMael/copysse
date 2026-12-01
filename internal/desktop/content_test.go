package desktop

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

var contentAt = time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)

func storedChat(id string, st app.SyncStatus, local string) app.HubStoredChat {
	return app.HubStoredChat{Tool: domain.ToolClaude, ID: id, Title: "Arreglar\x1b[31m el login", Project: domain.HubProject{Name: "api"},
		Author: domain.Member{Name: "ana", Device: "portatil"}, By: domain.Member{Name: "mael", Device: "fedora"}, Rev: 4, Versions: 3,
		Size: 812, StoredSize: 2400, PushedAt: contentAt, Status: st, LocalAccount: local}
}

// TestServerShow: los dos bloques, cada uno con su error sin tapar los
// demás, y ningún texto nombra la CLI.
func TestServerShow(t *testing.T) {
	h := newHarness(t)
	var got app.ServerShowRequest
	unknown := storedChat("c2", app.SyncUnknown, "")
	unknown.Note = "está en varios proyectos: usa --project"
	h.cont.show = func(r app.ServerShowRequest) (*app.ServerShowResult, error) {
		got = r
		return &app.ServerShowResult{Server: domain.Server{Name: "vps", Target: "u@vps"},
			Working: app.ServerWork{Err: app.WithSteps(errors.New("no hay sesión: usa «copysse server check»"), "no hay sesión", app.StepServers)},
			Spaces: []app.HubSpaceContent{
				{Server: "vps", Space: domain.PersonalSpace, Size: 5000, Chats: []app.HubStoredChat{storedChat("c1", app.SyncServerOnly, ""), unknown}},
				{Server: "vps-acme", Space: "acme", Team: true, Err: app.ErrNotConnected},
			}}, nil
	}
	c, err := h.api.ServerShow(" vps ")
	if err != nil || got.Server != "vps" || c.Server != "vps" || len(c.Spaces) != 2 || c.Working.Handoffs == nil {
		t.Fatalf("ServerShow = %+v, %v (%+v)", c, err, got)
	}
	if c.Working.Error != "no hay sesión. Ve a Servidor." {
		t.Errorf("error de «Trabajando allí»: %q", c.Working.Error)
	}
	own, team := c.Spaces[0], c.Spaces[1]
	if own.Team != "" || own.Error != "" || team.Team != "acme" || team.Chats == nil || !strings.Contains(team.Error, "ve a Servidor → Grupos → Unirme") {
		t.Errorf("espacios: %+v", c.Spaces)
	}
	if s := own.Chats[0]; strings.Contains(s.Title, "\x1b") || !strings.HasPrefix(s.Title, "Arreglar") || s.By != "mael@fedora" || s.Author != "ana@portatil" || s.Rev != 4 || s.Versions != 3 ||
		s.StoredSize != 2400 || s.PushedAt != "2026-11-29T10:00:00Z" || s.StatusLabel != "Solo en el servidor" || s.Project != "api" {
		t.Errorf("conversación: %+v", s)
	}
	if js := jsonOf(t, c); own.Chats[1].Status != "unknown" || strings.Contains(js, "copysse ") || strings.Contains(js, "--") {
		t.Errorf("nombra la CLI: %s", js)
	}
	h.cont.show = func(app.ServerShowRequest) (*app.ServerShowResult, error) {
		return &app.ServerShowResult{Server: domain.Server{Name: "vps"}, Working: app.ServerWork{Handoffs: []app.HandoffLine{{
			Record: domain.HandoffRecord{ID: "h-1", Server: "vps", Project: "web", Kept: true}, Live: domain.HandoffLive{State: domain.HandoffRunning}}}}}, nil
	}
	if c, err = h.api.ServerShow(""); err != nil || len(c.Working.Handoffs) != 1 || !c.Working.Handoffs[0].Kept || c.Working.Error != "" || c.Spaces == nil {
		t.Fatalf("traspasos: %+v %v", c, err)
	}
	h.cont.show = func(app.ServerShowRequest) (*app.ServerShowResult, error) { return nil, app.ErrUsage }
	if _, err := h.api.ServerShow(""); err == nil {
		t.Error("sin servidores se rechaza la promesa")
	}
}

// TestServerChatVersions: se piden con herramienta:id en ese espacio.
func TestServerChatVersions(t *testing.T) {
	h := newHarness(t)
	var req app.ServerShowRequest
	var ref string
	h.cont.versions = func(r app.ServerShowRequest, id string) (*app.HubChatVersions, error) {
		req, ref = r, id
		return &app.HubChatVersions{Chat: storedChat("c1", app.SyncUpToDate, "default"), Versions: []app.HubChatVersion{
			{N: 2, PushedAt: contentAt, By: domain.Member{Name: "mael", Device: "fedora"}, Size: 10, WithMemory: true}, {N: 1}}}, nil
	}
	v, err := h.api.ServerChatVersions(StoredChatRef{Server: "vps-acme", Team: "acme", Tool: "claude", ID: "c1"})
	if err != nil || req.Server != "vps-acme" || req.Team != "acme" || ref != "claude:c1" || len(v.Versions) != 2 || !v.Versions[0].WithMemory ||
		v.Versions[0].By != "mael@fedora" || v.Chat.LocalAccount != "default" {
		t.Fatalf("versiones: %+v %v (%+v %q)", v, err, req, ref)
	}
	if _, err := h.api.ServerChatVersions(StoredChatRef{ID: "c1"}); err == nil {
		t.Error("sin servidor se rechaza")
	}
}

// removing es un RemoveChats que enseña pv, pregunta y borra.
func removing(pv *app.ChatRemovePreview) func(context.Context, app.ChatRemoveRequest, app.Confirmer) (*app.ChatRemoveResult, error) {
	return func(ctx context.Context, _ app.ChatRemoveRequest, c app.Confirmer) (*app.ChatRemoveResult, error) {
		_ = c.(app.Reviewer).Review(ctx, pv)
		if ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmServerChatRm, Danger: true, Text: "¿Borrar?"}); err != nil || !ok {
			return nil, app.ErrCanceled
		}
		return &app.ChatRemoveResult{Server: "vps", Removed: pv.Chats, Freed: pv.Freed, Preview: pv}, nil
	}
}

// TestStartChatRemove: la vista previa, la confirmación de peligro con lo
// que se borra y de qué no hay copia aquí, y el resultado.
func TestStartChatRemove(t *testing.T) {
	h := newHarness(t)
	pv := &app.ChatRemovePreview{Server: domain.Server{Name: "vps", Target: "u@vps"}, Space: domain.PersonalSpace, Freed: 2400,
		Chats:    []app.HubStoredChat{storedChat("c1aaaaaaaa", app.SyncServerOnly, ""), storedChat("c2aaaaaaaa", app.SyncDiverged, "default")},
		Warnings: []domain.Warning{{Code: domain.WarnOnlyCopy, Text: "1 conversación no está en este equipo: se pierde para siempre"}}}
	pv.Chats = append(pv.Chats, storedChat("c3aaaaaaaa", app.SyncUnknown, ""))
	var got app.ChatRemoveRequest
	h.cont.remove = func(ctx context.Context, r app.ChatRemoveRequest, c app.Confirmer) (*app.ChatRemoveResult, error) {
		got = r
		return removing(pv)(ctx, r, c)
	}
	id, err := h.api.StartChatRemove(ChatRemoveReq{Server: "vps", IDs: []string{"claude:c1aaaaaaaa"}})
	if err != nil {
		t.Fatal(err)
	}
	rev := h.ev.next(t, EventReview).payload.(ReviewEvent)
	danger := false
	for _, l := range rev.Lines {
		danger = danger || (l.Kind == "danger" && strings.Contains(l.Text, "se pierde para siempre"))
	}
	if js := jsonOf(t, rev); !danger || !strings.Contains(js, "Lo de este equipo no se toca") || strings.Contains(js, "copysse ") {
		t.Errorf("vista previa: %s", js)
	}
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if !q.Danger || q.Kind != "server_chat_rm" || q.Remove == nil || len(q.Remove.Titles) != 3 || len(q.Remove.OnlyCopy) != 1 ||
		len(q.Remove.Newer) != 1 || q.Remove.Freed != 2400 || q.Memory != nil {
		t.Fatalf("confirmación: %+v", q)
	}
	_ = h.api.Answer(id, q.ConfirmID, true)
	done := h.ev.next(t, EventDone).payload.(DoneEvent)
	if got.Hub.Server != "vps" || got.Hub.Space != "" || got.DryRun || len(got.IDs) != 1 || !strings.Contains(jsonOf(t, done), "Borrada del servidor") {
		t.Fatalf("resultado: %+v %+v", got, done)
	}
}

// TestStartChatRemoveRefused: sin ids se rechaza; «No» cancela; y lo que el
// motor no deja borrar sale como error con las pantallas de la app.
func TestStartChatRemoveRefused(t *testing.T) {
	h := newHarness(t)
	if _, err := h.api.StartChatRemove(ChatRemoveReq{Server: "vps"}); err == nil {
		t.Fatal("sin ids")
	}
	h.cont.remove = removing(&app.ChatRemovePreview{Chats: []app.HubStoredChat{storedChat("c1", app.SyncUpToDate, "default")}})
	id, _ := h.api.StartChatRemove(ChatRemoveReq{Server: "vps", IDs: []string{"c1"}})
	h.ev.next(t, EventReview)
	_ = h.api.Answer(id, h.ev.next(t, EventConfirm).payload.(ConfirmEvent).ConfirmID, false)
	if e := h.ev.next(t, EventError).payload.(ErrorEvent); !e.Canceled {
		t.Errorf("«No» cancela: %+v", e)
	}
	busy := app.WithSteps(errors.New("traspasada (tráelo con «copysse handoff back --id h-1»)"), "está traspasada", app.StepHandoffs)
	for _, c := range []struct {
		team string
		err  error
		want string
	}{{"", busy, "está traspasada. Ve a Servidor → Sesiones."}, {"acme", app.ErrNotConnected, "ve a Servidor → Grupos → Unirme"},
		{"acme", app.ErrNotMine, "no es solo tuya"}} {
		h.cont.remove = func(_ context.Context, r app.ChatRemoveRequest, _ app.Confirmer) (*app.ChatRemoveResult, error) {
			if r.Hub.Space != c.team {
				t.Errorf("espacio: %+v", r.Hub)
			}
			return nil, c.err
		}
		_, _ = h.api.StartChatRemove(ChatRemoveReq{Server: "vps", Team: c.team, IDs: []string{"c1"}})
		e := h.ev.next(t, EventError).payload.(ErrorEvent)
		if js := jsonOf(t, e.Lines); !strings.Contains(js, c.want) || strings.Contains(js, "copysse ") || e.Canceled {
			t.Errorf("%v: %s", c.err, js)
		}
	}
}

// TestStartChatRemoveUnknown (R2): cancelar (o agotar el tiempo) con el
// borrado a medias no es «Cancelado.»: se dice que no se sabe.
func TestStartChatRemoveUnknown(t *testing.T) {
	h := newHarness(t)
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded, app.ErrCanceled} {
		h.cont.remove = func(context.Context, app.ChatRemoveRequest, app.Confirmer) (*app.ChatRemoveResult, error) {
			return nil, fmt.Errorf("%w; %w", app.ErrRemovalUnknown, app.WithSteps(fmt.Errorf("se perdió la respuesta: %w", cause), "vuelve a mirar"))
		}
		_, _ = h.api.StartChatRemove(ChatRemoveReq{Server: "vps", IDs: []string{"c1"}})
		e := h.ev.next(t, EventError).payload.(ErrorEvent)
		if len(e.Lines) != 1 || e.Canceled || e.Lines[0].Kind != "error" || !strings.Contains(e.Lines[0].Text, "no se sabe si se borró; vuelve a mirar") {
			t.Errorf("%v: %+v", cause, e)
		}
	}
}
