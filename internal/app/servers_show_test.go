package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/compose"
	"copysse/internal/domain"
	"copysse/internal/infra/handoff"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

const (
	flowOther = "1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d"
	flowThird = "2c3d4e5f-6071-4b8c-9d0e-1f2a3b4c5d6e"
)

// asking es un Confirmer que hace algo entre la vista previa y la respuesta
// (lo que haría otro equipo a la vez) y dice que sí.
type asking func()

func (a asking) Confirm(context.Context, domain.Confirmation) (bool, error) {
	a()
	return true, nil
}

func (m *flowMachine) show(t *testing.T, req app.ServerShowRequest) *app.ServerShowResult {
	t.Helper()
	r, err := m.graph().Content.Show(context.Background(), req)
	if err != nil {
		t.Fatalf("show: %v", err)
	}
	return r
}

func (m *flowMachine) list(t *testing.T, only app.ListOnly) map[string]app.HubChatLine {
	t.Helper()
	r, err := m.graph().Hub.List(context.Background(), app.PullRequest{ProjectDir: m.proj, Only: only})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	out := map[string]app.HubChatLine{}
	for _, l := range r.Chats {
		out[l.ID] = l
	}
	return out
}

// remove borra del espacio personal en los dos pasos de siempre: la vista
// previa y lo que enseñó, con --accept.
func (m *flowMachine) remove(ids ...string) (*app.ChatRemoveResult, error) {
	return m.removeFrom(app.HubTarget{}, ids...)
}

func (m *flowMachine) removeFrom(tg app.HubTarget, ids ...string) (*app.ChatRemoveResult, error) {
	ctx := context.Background()
	dry, err := m.graph().Content.RemoveChats(ctx, app.ChatRemoveRequest{Hub: tg, IDs: ids, DryRun: true}, gate(false))
	if err != nil {
		return nil, err
	}
	return m.graph().Content.RemoveChats(ctx, app.ChatRemoveRequest{Hub: tg, IDs: dry.Preview.Refs()},
		gate(false, domain.ConfirmServerChatRm))
}

func (m *flowMachine) mustRemove(t *testing.T, ids ...string) *app.ChatRemoveResult {
	t.Helper()
	r, err := m.remove(ids...)
	if err != nil {
		t.Fatalf("server chat rm: %v", err)
	}
	return r
}

func (f *flow) objects() int {
	l, _ := filepath.Glob(filepath.Join(f.server, ".copysse-hub", "spaces", "personal", "objects", "*.age"))
	return len(l)
}

// record guarda un traspaso de este equipo.
func (m *flowMachine) record(t *testing.T, r domain.HandoffRecord) {
	t.Helper()
	m.use()
	r.StartedAt = time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	mustDo(t, handoff.Records{}.Save(context.Background(), r))
}

// twoChats: A sube dos conversaciones (la primera, con dos versiones) y
// tiene otra solo aquí; B está conectado.
func twoChats(t *testing.T) (*flow, *flowMachine, *flowMachine) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.add(t)
	b.add(t)
	a.chat(flowID, "la primera")
	a.push(t, app.PushRequest{})
	a.appendTo(flowID, "sigue")
	a.chat(flowOther, "la segunda")
	a.push(t, app.PushRequest{})
	return f, a, b
}

// TestServerShow: los dos bloques, el estado respecto a cada equipo, las
// versiones y los filtros de pull --list, sin cambiar nada en el servidor.
func TestServerShow(t *testing.T) {
	f, a, b := twoChats(t)
	a.chat(flowThird, "solo en A")
	before := f.objects()
	a.record(t, domain.HandoffRecord{ID: "h-20261129-1000-9f2e", Server: "vps", Project: "web", Tool: domain.ToolClaude,
		Chat: hoID, Kept: true, Tmux: "copysse-claude-web-abcdef"})
	a.record(t, domain.HandoffRecord{ID: "h-20261129-1100-9f2e", Server: "otro", Project: "ajeno", Tool: domain.ToolClaude, Chat: hoID})
	r := a.show(t, app.ServerShowRequest{})
	if r.Server.Name != "vps" || r.Working.Err != nil || len(r.Working.Handoffs) != 1 || !r.Working.Handoffs[0].Record.Kept {
		t.Fatalf("trabajando allí: %+v", r.Working)
	}
	if len(r.Spaces) != 1 || len(r.Spaces[0].Chats) != 2 || r.Spaces[0].Err != nil || r.Spaces[0].Rev != 2 {
		t.Fatalf("guardado allí: %+v", r.Spaces)
	}
	var first app.HubStoredChat
	for _, c := range r.Spaces[0].Chats {
		if c.Status != app.SyncUpToDate || c.LocalAccount != domain.DefaultAccount || c.PushedAt.IsZero() || c.Project.Name != "web" {
			t.Fatalf("estado en A: %+v", c)
		}
		if c.ID == flowID {
			first = c
		}
	}
	if first.Versions != 2 || first.Rev != 2 || first.StoredSize <= first.Size || first.By != first.Author {
		t.Fatalf("la primera: %+v", first)
	}
	for _, c := range b.show(t, app.ServerShowRequest{Server: "vps"}).Spaces[0].Chats {
		if c.Status != app.SyncServerOnly || c.LocalAccount != "" {
			t.Fatalf("estado en B: %+v", c)
		}
	}
	vs, err := a.graph().Content.Versions(context.Background(), app.ServerShowRequest{}, flowID[:8])
	if err != nil || len(vs.Versions) != 2 || vs.Versions[0].N != 2 || vs.Versions[1].N != 1 || vs.Chat.ID != flowID {
		t.Fatalf("versiones: %+v %v", vs, err)
	}
	for _, ref := range []string{"no-existe-ese", flowID[:4]} {
		if _, err := a.graph().Content.Versions(context.Background(), app.ServerShowRequest{}, ref); !errors.Is(err, app.ErrUsage) {
			t.Fatalf("versiones de %q: %v", ref, err)
		}
	}
	testListFilters(t, a)
	if f.objects() != before {
		t.Fatal("show cambió el servidor")
	}
	text := present.Join(present.ServerShow(r, time.Now(), present.PlanOptions{}))
	for _, want := range []string{"Trabajando allí", "Ya lo trajiste", "Guardado allí", "la primera", "2 versiones", "subida el"} {
		if !strings.Contains(text, want) {
			t.Fatalf("falta %q en\n%s", want, text)
		}
	}
}

// testListFilters: --remote nunca enseña lo que solo está aquí, y --local
// solo lo que falta subir.
func testListFilters(t *testing.T, a *flowMachine) {
	t.Helper()
	a.appendTo(flowOther, "más aquí")
	all, remote, local := a.list(t, app.ListAll), a.list(t, app.ListRemote), a.list(t, app.ListLocal)
	if len(all) != 3 || len(remote) != 2 || len(local) != 2 {
		t.Fatalf("todo %d, servidor %d, local %d", len(all), len(remote), len(local))
	}
	if l := remote[flowID]; l.PushedAt.IsZero() || l.Author == "" || l.By == "" || l.Versions != 2 || l.StoredSize <= l.Size || l.Rev != 2 {
		t.Fatalf("línea del servidor: %+v", l)
	}
	if local[flowThird].Status != app.SyncLocalOnly || local[flowOther].Status != app.SyncLocalNewer || remote[flowThird].ID != "" {
		t.Fatalf("local: %+v", local)
	}
	r, err := a.graph().Hub.List(context.Background(), app.PullRequest{IDs: []string{flowThird}, Only: app.ListLocal})
	if err != nil || len(r.Chats) != 1 {
		t.Fatalf("--local con id: %+v %v", r, err)
	}
}

// TestServerShowPartial: lo que falla (sin unirse al grupo, el espacio que
// no está) sale en su bloque, sin nombrar la CLI en la app, y lo demás se
// enseña igual. Nombrar el servidor del grupo, o el grupo, lo limita a él.
func TestServerShowPartial(t *testing.T) {
	f, _ := newTeamFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.add(t)
	a.addTeam(t)
	r := a.show(t, app.ServerShowRequest{})
	if len(r.Spaces) != 2 || r.Spaces[0].Err != nil || r.Spaces[1].Space != teamName || !errors.Is(r.Spaces[1].Err, app.ErrNotConnected) {
		t.Fatalf("sin unirse: %+v", r.Spaces)
	}
	desk := present.ErrorText(r.Spaces[1].Err, present.HintDesktop)
	if strings.Contains(desk, "copysse ") || !strings.Contains(desk, "no se ha unido al grupo acme") {
		t.Fatalf("texto de la app: %q", desk)
	}
	d := jsonv1.ServerShow(r)
	if d.Stored[1].Error == nil || d.Stored[1].Error.Code != "not_connected" || d.Stored[1].Chats == nil || d.Stored[0].Error != nil {
		t.Fatalf("json: %+v", d.Stored)
	}
	mustDo(t, os.RemoveAll(filepath.Join(f.server, ".copysse-hub")))
	if _, err := a.team(t, false, "mael", domain.ConfirmTeamShare); err != nil {
		t.Fatal(err)
	}
	r = a.show(t, app.ServerShowRequest{})
	if !errors.Is(r.Spaces[0].Err, app.ErrHubMissing) || r.Spaces[1].Err != nil || r.Working.Err != nil {
		t.Fatalf("sin el almacén personal: %+v", r)
	}
	for _, req := range []app.ServerShowRequest{{Server: teamServer.Name}, {Team: teamName}} {
		if r := a.show(t, req); len(r.Spaces) != 1 || !r.Spaces[0].Team || r.Server.Name != "" {
			t.Fatalf("%+v: %+v", req, r)
		}
	}
	// Los errores de un espacio no tapan que el chat no está en otro.
	if _, err := a.graph().Content.Versions(context.Background(), app.ServerShowRequest{}, flowID); !errors.Is(err, app.ErrHubMissing) {
		t.Fatalf("versiones con un espacio caído: %v", err)
	}
	if _, err := b.graph().Content.Show(context.Background(), app.ServerShowRequest{}); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("sin servidores: %v", err)
	}
	b.addTeam(t)
	if r := b.show(t, app.ServerShowRequest{}); len(r.Spaces) != 1 || r.Spaces[0].Err == nil {
		t.Fatalf("solo grupos: %+v", r)
	}
	if _, err := a.graph().Content.Show(context.Background(), app.ServerShowRequest{Team: "MAL"}); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("grupo no válido: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := a.graph().Content.Show(ctx, app.ServerShowRequest{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelado: %v", err)
	}
}

// TestChatVersionsPlace: la misma conversación en tu espacio y en un grupo
// se pide sin servidor (ambigua) o nombrando el de cada sitio.
func TestChatVersionsPlace(t *testing.T) {
	f, _ := newTeamFlow(t)
	a := f.machine("A")
	a.add(t)
	a.addTeam(t)
	if _, err := a.team(t, false, "mael", domain.ConfirmTeamShare); err != nil {
		t.Fatal(err)
	}
	a.chat(flowID, "en los dos sitios")
	a.push(t, app.PushRequest{})
	if _, err := a.teamPush(app.PushRequest{}, true, domain.ConfirmTeamNew); err != nil {
		t.Fatal(err)
	}
	ctx, ref := context.Background(), domain.ChatKey(domain.ToolClaude, flowID)
	if _, err := a.graph().Content.Versions(ctx, app.ServerShowRequest{}, ref); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("en varios sitios: %v", err)
	}
	for _, req := range []app.ServerShowRequest{{Server: "vps"}, {Server: teamServer.Name}, {Server: teamServer.Name, Team: teamName}} {
		vs, err := a.graph().Content.Versions(ctx, req, ref)
		if err != nil || vs.Server != req.Server || vs.Team != (req.Server == teamServer.Name) || len(vs.Versions) != 1 {
			t.Fatalf("%+v: %+v %v", req, vs, err)
		}
	}
}

// TestServerShowHandedOff: Show dice que la traspasada no se puede borrar.
func TestServerShowHandedOff(t *testing.T) {
	_, a, _ := twoChats(t)
	a.record(t, domain.HandoffRecord{ID: "h-20261129-1000-9f2e", Server: "vps", Project: "web", Tool: domain.ToolClaude, Chat: flowID,
		Tmux: "copysse-claude-web-abcdef"})
	for _, c := range a.show(t, app.ServerShowRequest{}).Spaces[0].Chats {
		if (c.Keep != nil) != (c.ID == flowID) || c.Keep != nil && !errors.Is(c.Keep, app.ErrChatHandedOff) {
			t.Errorf("%s: %v", c.ID, c.Keep)
		}
	}
}

// TestSeenRevision (B12): la revisión vista se anota siempre, también si lo
// que se pidió falla (hay varias, no hay ninguna o el objeto está mal), y
// después se nota si el servidor retrocede.
func TestSeenRevision(t *testing.T) {
	ctx := context.Background()
	for name, read := range map[string]func(g *compose.Graph) error{
		"entrega que no hay": func(g *compose.Graph) error {
			_, err := g.Hub.RemoveDelivery(ctx, app.AccountRemoveRequest{ID: "d-00000000"}, gate(true))
			return err
		},
		"otra revision": func(g *compose.Graph) error {
			_, err := g.Content.ShowChat(ctx, app.ServerChatShowRequest{Ref: flowID + "@99"})
			return err
		},
		"otro chat": func(g *compose.Graph) error {
			_, err := g.Content.RemoveChats(ctx, app.ChatRemoveRequest{IDs: []string{flowThird}}, gate(true))
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			f, a, b := twoChats(t)
			sp := filepath.Join(f.server, ".copysse-hub", "spaces", "personal")
			old, err := os.ReadFile(filepath.Join(sp, "HEAD"))
			mustDo(t, err)
			a.appendTo(flowID, "y más")
			a.push(t, app.PushRequest{})
			if err := read(b.graph()); err == nil {
				t.Fatal("se esperaba un fallo")
			}
			mustDo(t, os.WriteFile(filepath.Join(sp, "HEAD"), old, 0o600))
			if _, err := b.graph().Hub.List(ctx, app.PullRequest{ProjectDir: b.proj}); !errors.Is(err, app.ErrIntegrity) {
				t.Fatalf("el servidor retrocedió y no se nota: %v", err)
			}
		})
	}
}
