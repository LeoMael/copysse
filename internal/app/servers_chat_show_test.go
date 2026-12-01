package app_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

func texts(p domain.Transcript) string {
	var out []string
	for _, m := range p.Messages {
		out = append(out, m.Text)
	}
	return strings.Join(out, "|")
}

// TestServerChatShow: B lee lo que subió A sin tenerlo: la última versión u
// otra con «@N», por páginas, sin dejar nada en claro ni instalar nada.
func TestServerChatShow(t *testing.T) {
	f, a, b := twoChats(t)
	ctx := context.Background()
	tmp := filepath.Join(f.root, "tmp")
	mustDo(t, os.MkdirAll(tmp, 0o700))
	t.Setenv("TMPDIR", tmp)
	show := func(req app.ServerChatShowRequest) (*app.ServerChatTranscript, error) {
		return b.graph().Content.ShowChat(ctx, req)
	}
	vs, err := b.graph().Content.Versions(ctx, app.ServerShowRequest{}, flowID)
	if err != nil || len(vs.Versions) != 2 {
		t.Fatalf("versiones: %+v %v", vs, err)
	}
	last, first := vs.Versions[0].N, vs.Versions[1].N
	for _, c := range []struct {
		ref, want string
		page      app.TranscriptPage
		n, next   int
	}{
		{flowID, "la primera|sigue", app.TranscriptPage{}, last, 0},
		{"claude:" + flowID, "la primera|sigue", app.TranscriptPage{From: 1}, last, 0},
		{flowID[:8], "la primera", app.TranscriptPage{From: 1, Limit: 1}, last, 2},
		{flowID, "sigue", app.TranscriptPage{From: 2, Limit: 1}, last, 0},
		{flowID, "sigue", app.TranscriptPage{From: -1}, last, 0},
		{fmt.Sprintf("%s@%d", flowID, first), "la primera", app.TranscriptPage{}, first, 0},
	} {
		r, err := show(app.ServerChatShowRequest{Ref: c.ref, Page: c.page})
		if err != nil || texts(r.Page) != c.want || r.Version.N != c.n || r.Server != "vps" || r.Team || r.Chat.Status != app.SyncServerOnly {
			t.Fatalf("%s %+v: %+v %v", c.ref, c.page, r, err)
		}
		if d := jsonv1.ServerChatShow(r); d.Next != c.next || d.Version.N != c.n || len(d.Messages) != len(r.Page.Messages) {
			t.Errorf("%s: json %+v", c.ref, d)
		}
		if txt := present.Join(present.ServerTranscript(r)); !strings.Contains(txt, "en tu espacio de vps") || !strings.Contains(txt, "Tú") {
			t.Errorf("texto: %s", txt)
		}
		assertEmpty(t, tmp, "tras leer")
	}
	if b.has("la primera") {
		t.Fatal("se instaló en B")
	}
	for _, req := range []app.ServerChatShowRequest{{Ref: "nada-de-nada"}, {Ref: flowID + "@99"}, {Ref: flowID + "@x"}, {Ref: flowID[:5]},
		{Ref: flowID, Page: app.TranscriptPage{Limit: -1}}, {Ref: flowID, Team: "NO VALE"}} {
		if _, err := show(req); !errors.Is(err, app.ErrUsage) {
			t.Errorf("%+v: %v", req, err)
		} else if desk := present.ErrorText(err, present.HintDesktop); strings.Contains(desk, "copysse ") || strings.Contains(desk, " --") {
			t.Errorf("la app nombraría la CLI: %s", desk)
		}
	}
	a.mustRemove(t, flowID)
	if _, err := show(app.ServerChatShowRequest{Ref: flowID}); !errors.Is(err, app.ErrUsage) {
		t.Errorf("borrada: %v", err)
	}
	assertEmpty(t, tmp, "tras los rechazos")
}

// TestServerChatShowFails: un objeto estropeado, uno que no está, cancelar a
// medias y sin la llave del espacio. Nunca queda nada en claro.
func TestServerChatShowFails(t *testing.T) {
	f, a, b := twoChats(t)
	tmp := filepath.Join(f.root, "tmp")
	mustDo(t, os.MkdirAll(tmp, 0o700))
	t.Setenv("TMPDIR", tmp)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := a.graph().Content.ShowChat(ctx, app.ServerChatShowRequest{Ref: flowID}); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelado: %v", err)
	}
	if _, err := f.machine("C").graph().Content.ShowChat(context.Background(), app.ServerChatShowRequest{Ref: flowID}); err == nil {
		t.Error("sin servidor")
	}
	objs, _ := filepath.Glob(filepath.Join(f.server, ".copysse-hub", "spaces", "personal", "objects", "*.age"))
	for _, p := range objs {
		mustDo(t, os.Chmod(p, 0o600), os.WriteFile(p, []byte("basura"), 0o600))
	}
	if _, err := b.graph().Content.ShowChat(context.Background(), app.ServerChatShowRequest{Ref: flowID}); !errors.Is(err, app.ErrIntegrity) {
		t.Errorf("estropeado: %v", err)
	}
	for _, p := range objs {
		mustDo(t, os.Remove(p))
	}
	if _, err := b.graph().Content.ShowChat(context.Background(), app.ServerChatShowRequest{Ref: flowID}); !errors.Is(err, app.ErrIntegrity) {
		t.Errorf("sin objeto: %v", err)
	}
	assertEmpty(t, tmp, "tras los fallos")
}

// TestServerChatShowCodex: el registro de Codex también se encuentra.
func TestServerChatShowCodex(t *testing.T) {
	f := newFlow(t)
	a := f.machine("A")
	a.add(t)
	const id = "01a1b71e-f79a-7393-8d25-33bb7f3fe966"
	dir := filepath.Join(a.home, ".codex", "sessions", "2026", "11", "01")
	meta, _ := json.Marshal(map[string]any{"timestamp": "2026-11-01T10:00:00Z", "type": "session_meta",
		"payload": map[string]any{"id": id, "timestamp": "2026-11-01T10:00:00Z", "cwd": a.proj, "cli_version": "0.98.0", "originator": "codex_cli_rs"}})
	msg := `{"timestamp":"2026-11-01T10:00:01Z","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"hola codex"}]}}`
	mustDo(t, os.MkdirAll(dir, 0o700), os.WriteFile(filepath.Join(dir, "rollout-2026-11-01T10-00-00-"+id+".jsonl"),
		[]byte(string(meta)+"\n"+msg+"\n"), 0o600))
	a.push(t, app.PushRequest{Local: app.Target{Tool: domain.ToolCodex}, IDs: []string{id}, All: true})
	r, err := a.graph().Content.ShowChat(context.Background(), app.ServerChatShowRequest{Ref: "codex:" + id})
	if err != nil || texts(r.Page) != "hola codex" || r.Chat.Tool != domain.ToolCodex {
		t.Fatalf("codex: %+v %v", r, err)
	}
}
