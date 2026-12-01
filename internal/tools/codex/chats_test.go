package codex

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/trash"
)

func findChat(t *testing.T, acc domain.Account, id string) domain.Chat {
	t.Helper()
	found, err := (&Tool{}).FindChats(context.Background(), acc, id)
	if err != nil || len(found) != 1 {
		t.Fatalf("FindChats(%s) = %d, %v", id, len(found), err)
	}
	return found[0]
}

func TestChatSummary(t *testing.T) {
	home, cwd := fakeHome(t, env(t))
	acc, tool := account("default", home), &Tool{}
	write(t, filepath.Join(home, shellSnapshots, idMain+".1.sh"), "12345")
	p := filepath.Join(home, SessionsDir, relMain)
	write(t, p, read(t, p)+js(obj{"timestamp": "2026-11-09T01:02:03Z", "type": "turn_context", "payload": obj{"model": "gpt-x"}})+"\n"+
		js(obj{"timestamp": "2026-11-09T01:02:04Z", "type": "session_meta", "payload": obj{"git": obj{"branch": "rama"}}})+"\nrota {\n")
	c := findChat(t, acc, strings.ToUpper(idMain[:13]))
	var size int64
	for _, rel := range []string{SessionsDir + "/" + relMain, SessionsDir + "/" + relSub, shellSnapshots + "/" + idMain + ".1.sh"} {
		fi, err := os.Stat(filepath.Join(home, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		size += fi.Size()
	}
	if c.Title != "Arreglar tests" || c.Cwd != cwd || c.Messages != 1 || c.Branch != "rama" || !slices.Contains(c.Models, "gpt-x") ||
		c.Created.Day() != 7 || !c.LastUsed.Equal(time.Date(2026, 11, 9, 1, 2, 4, 0, time.UTC)) || c.Size != size || c.BadLines != 1 {
		t.Errorf("%+v (tamaño %d)", c, size)
	}
	list, ws, err := tool.ListChats(context.Background(), acc, app.SessionQuery{All: true})
	if err != nil || len(list) != 3 || len(ws) != 0 {
		t.Errorf("sin archivadas ni subagentes: %d %v %v", len(list), ws, err)
	}
	if list, _, _ = tool.ListChats(context.Background(), acc, app.SessionQuery{Cwd: cwd}); len(list) != 2 {
		t.Errorf("del proyecto: %d", len(list))
	}
	if found, err := tool.FindChats(context.Background(), acc, idSub); err != nil || len(found) != 0 {
		t.Errorf("un subagente no es una conversación: %v %v", found, err)
	}
	if arch := findChat(t, acc, idArch); !arch.Archived {
		t.Error("archivada")
	}
}

// Borrar se lleva los subagentes, los restos y las líneas de los registros
// compartidos, y restaurar lo devuelve todo.
func TestChatTrash(t *testing.T) {
	home, _ := fakeHome(t, env(t))
	acc, tool, ctx := account("default", home), &Tool{}, context.Background()
	write(t, filepath.Join(home, shellSnapshots, idSub+".1.sh"), "x")
	write(t, filepath.Join(home, historyFile), `{"session_id":"`+idMain+`","text":"a"}`+"\n"+`{"session_id":"`+idOld+`","text":"b"}`+"\n")
	files, err := tool.ChatFiles(ctx, acc, []domain.Chat{findChat(t, acc, idMain)})
	if err != nil || !slices.Equal(files[0].IDs, []string{idMain, idSub}) {
		t.Fatalf("%+v %v", files, err)
	}
	store := trash.Store{Dir: t.TempDir()}
	es, err := store.Put(ctx, app.TrashPut{Files: files[0], Check: func(context.Context) error { return nil },
		Entry: domain.TrashEntry{ID: "t-20261130-000000-00000001", Base: home, Chat: idMain}})
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{SessionsDir + "/" + relMain, SessionsDir + "/" + relSub, shellSnapshots + "/" + idSub + ".1.sh"} {
		if _, err := os.Stat(filepath.Join(home, filepath.FromSlash(rel))); err == nil {
			t.Errorf("sigue %s", rel)
		}
	}
	for _, f := range []string{IndexFile, historyFile} {
		if s := read(t, filepath.Join(home, f)); strings.Contains(s, idMain) || s == "" {
			t.Errorf("%s: %s", f, s)
		}
	}
	if read(t, filepath.Join(home, "state_5.sqlite")) == "" {
		t.Error("se tocó la base de Codex")
	}
	if _, err := store.Restore(ctx, es[0].ID, home, false); err != nil {
		t.Fatal(err)
	}
	if c := findChat(t, acc, idMain); c.Title != "Arreglar tests" || !strings.Contains(read(t, filepath.Join(home, historyFile)), idMain) {
		t.Errorf("restaurada: %+v", c)
	}
}

// El mismo id en otro rollout: sus restos y sus líneas se quedan.
func TestChatFilesSharedID(t *testing.T) {
	home, cwd := fakeHome(t, env(t))
	acc := account("default", home)
	c := findChat(t, acc, idMain)
	write(t, filepath.Join(home, ArchivedDir, "rollout-2026-01-01T00-00-00-"+idMain+".jsonl"), rolloutOld(idMain, cwd, "copia"))
	files, err := (&Tool{}).ChatFiles(context.Background(), acc, []domain.Chat{c})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range files[0].Owned.Paths {
		if strings.Contains(p, "generated_images") && strings.Contains(p, idMain) {
			t.Errorf("no es solo suyo: %s", p)
		}
	}
	for _, l := range files[0].Owned.Lines {
		if slices.Contains(l.Values, idMain) {
			t.Errorf("líneas: %+v", l)
		}
	}
	c.Log = "/etc/passwd"
	if _, err := (&Tool{}).ChatFiles(context.Background(), acc, []domain.Chat{c}); err == nil {
		t.Error("registro de fuera: sin error")
	}
}

func TestOpenChats(t *testing.T) {
	home, _ := fakeHome(t, env(t))
	acc, log := account("default", home), filepath.Join(home, SessionsDir, relMain)
	procs := []domain.Process{{PID: 7, Cwd: "/w", Files: []string{"/dev/null", log}}, {PID: 8, Files: []string{"/otra/.codex/sessions/" + relOld}},
		{PID: 9, Files: []string{filepath.Join("/cfg/trash/t-1/files", log)}}}
	got, err := (&Tool{}).OpenChats(context.Background(), acc, procs)
	if err != nil || len(got) != 2 || got[0] != (domain.OpenChat{ID: idMain, PID: 7, Cwd: "/w"}) || got[1].PID != 9 {
		t.Errorf("%+v %v", got, err)
	}
	if !(&Tool{}).AgentProcess(domain.Process{Argv: []string{"/x/codex", "resume"}}) || (&Tool{}).AgentProcess(domain.Process{Argv: []string{"codexx"}}) ||
		(&Tool{}).AgentProcess(domain.Process{Argv: []string{"node", "/n/@openai/codex/bin/codex.js", "mcp", "list"}}) ||
		(&Tool{}).GenuineAgent(domain.Process{Argv: []string{"codex"}, Exe: "/usr/bin/sleep"}) ||
		!(&Tool{}).AgentProcess(domain.Process{Argv: []string{"codex", "mcp-server"}, Exe: "/n/codex-x86_64-unknown-linux-musl"}) {
		t.Error("AgentProcess")
	}
}

// Un rollout abierto de verdad por este mismo proceso se ve en /proc.
func TestOpenChatsLive(t *testing.T) {
	home, _ := fakeHome(t, env(t))
	f, err := os.Open(filepath.Join(home, SessionsDir, relMain))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := os.Stat("/proc/self/fd"); err != nil {
		t.Skip("sin /proc")
	}
	files := []string{}
	ents, _ := os.ReadDir("/proc/self/fd")
	for _, e := range ents {
		if l, err := os.Readlink("/proc/self/fd/" + e.Name()); err == nil {
			files = append(files, l)
		}
	}
	got, err := (&Tool{}).OpenChats(context.Background(), account("default", home), []domain.Process{{PID: 1, Files: files}})
	if err != nil || len(got) != 1 || got[0].ID != idMain {
		t.Errorf("%+v %v", got, err)
	}
}

func TestTranscript(t *testing.T) {
	home, _ := fakeHome(t, env(t))
	acc := account("default", home)
	item := func(p obj) string {
		return js(obj{"timestamp": "2026-11-07T18:00:00Z", "type": "response_item", "payload": p})
	}
	event := func(p obj) string {
		return js(obj{"timestamp": "2026-11-07T18:00:00Z", "type": "event_msg", "payload": p})
	}
	msg := func(role, kind, text string) obj {
		return obj{"type": "message", "role": role, "content": []any{obj{"type": kind, "text": text}}}
	}
	write(t, filepath.Join(home, SessionsDir, relMain), strings.Join([]string{
		js(obj{"type": "session_meta", "payload": obj{"id": idMain, "cwd": "/p"}}),
		item(msg("developer", "input_text", "reglas")), item(msg("user", "input_text", "# AGENTS.md instructions for /p")),
		item(msg("user", "input_text", "hola")), event(obj{"type": "user_message", "message": "hola"}),
		item(obj{"type": "reasoning", "summary": []any{obj{"type": "summary_text", "text": "pienso"}}, "encrypted_content": "x"}),
		item(obj{"type": "reasoning", "summary": []any{}}), event(obj{"type": "agent_message", "message": "voy"}),
		item(msg("assistant", "output_text", "voy")),
		item(obj{"type": "function_call", "name": "shell", "call_id": "c1", "arguments": `{"cmd":"ls"}`}),
		item(obj{"type": "function_call_output", "call_id": "c1", "output": "salida"}),
		item(obj{"type": "local_shell_call", "call_id": "c2", "action": obj{"command": []string{"ls"}}}),
		item(obj{"type": "custom_tool_call_output", "call_id": "c2", "output": []any{obj{"type": "input_text", "text": "dos"}}}),
		event(obj{"type": "token_count", "info": obj{}}), event(obj{"type": "item_completed", "item": obj{"type": "AgentMessage", "text": "solo evento"}}),
		js(obj{"type": "compacted", "payload": obj{"message": "resumen"}}), "rota {", `{"type":"response_item","payload":7}`,
		item(msg("user", "input_text", "hola")), event(obj{"type": "user_message", "message": "hola"})}, "\n"))
	tr, err := (&Tool{}).ReadTranscript(context.Background(), acc, findChat(t, acc, idMain), app.TranscriptPage{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range tr.Messages {
		got = append(got, m.Role+"/"+m.Kind+"/"+m.ToolName+"/"+m.Text)
	}
	want := []string{"system/system//reglas", "system/system//# AGENTS.md instructions for /p", "user/text//hola", "assistant/thinking//pienso",
		"assistant/text//voy", `assistant/tool_use/shell/{"cmd":"ls"}`, "tool/tool_result/shell/salida",
		`assistant/tool_use/local_shell/{"command":["ls"]}`, "tool/tool_result/local_shell/dos", "assistant/text//solo evento",
		"system/system//resumen", "user/text//hola"}
	if !slices.Equal(got, want) || tr.BadLines != 1 {
		t.Errorf("%d rotas\n%s\nquiero\n%s", tr.BadLines, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
