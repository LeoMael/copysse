package main

import (
	"strings"
	"testing"
)

// TestServerShowCommands: server show, server chat rm y los filtros de pull
// --list por la CLI, con su código y su JSON.
func TestServerShowCommands(t *testing.T) {
	_, proj := hubCLI(t)
	if code, _, out := jsonRun(t, "frase-larga-de-prueba\n", "server", "add", "vps", "leo@vps", "--passphrase-stdin", "--json"); code != 0 {
		t.Fatalf("add: %d %s", code, out)
	}
	chats := func(args ...string) int {
		t.Helper()
		code, obj, out := jsonRun(t, "", append([]string{"pull", "--list", "--project", proj, "--json"}, args...)...)
		if code != 0 {
			t.Fatalf("%v: %d %s", args, code, out)
		}
		return len(obj["data"].(map[string]any)["chats"].([]any))
	}
	if chats("--remote") != 0 || chats("--local") != 1 {
		t.Fatal("antes de subir")
	}
	if code, _, out := jsonRun(t, "", "push", "--project", proj, "-y", "--json"); code != 0 {
		t.Fatalf("push: %d %s", code, out)
	}
	if chats("--remote") != 1 || chats("--local") != 0 {
		t.Fatal("después de subir")
	}
	for _, args := range [][]string{{"pull", "--remote"}, {"pull", "--local"}, {"pull", "--list", "--remote", "--local"},
		{"server", "chat", "rm"}, {"server", "chat", "rm", "no-existe-ese-id"}, {"server", "chat", "show"},
		{"server", "chat", "show", "no-existe-ese-id"}, {"server", "chat", "show", sessID + "@999"}} {
		code, obj, out := jsonRun(t, "", append(args, "--json")...)
		if code != 2 || obj["error"].(map[string]any)["code"] != "usage" {
			t.Errorf("%v: %d %s", args, code, out)
		}
	}
	for _, args := range [][]string{{"server", "show", "sobra"}, {"server", "chat", "nada"}} {
		if code, _, out := jsonRun(t, "", args...); code != 2 {
			t.Errorf("%v: %d %s", args, code, out)
		}
	}
	if code, _, out := jsonRun(t, "", "server", "chat"); code != 0 || !strings.Contains(out, "server chat rm") {
		t.Fatalf("ayuda: %d %s", code, out)
	}
	code, obj, _ := jsonRun(t, "", "server", "show", "--json")
	stored := obj["data"].(map[string]any)["stored"].([]any)
	if code != 0 || len(stored) != 1 || len(stored[0].(map[string]any)["chats"].([]any)) != 1 {
		t.Fatalf("show: %d %v", code, obj)
	}
	if code, obj, _ := jsonRun(t, "", "server", "show", "--versions", sessID[:8], "--json"); code != 0 ||
		len(obj["data"].(map[string]any)["versions"].([]any)) != 1 {
		t.Fatalf("versiones: %d %v", code, obj)
	}
	code, obj, out := jsonRun(t, "", "server", "chat", "show", sessID[:8], "--from", "-1", "--json")
	if d, _ := obj["data"].(map[string]any); code != 0 || len(d["messages"].([]any)) != 1 || d["version"].(map[string]any)["n"] == nil {
		t.Fatalf("chat show: %d %s", code, out)
	}
	if code, _, out := jsonRun(t, "", "server", "chat", "show", sessID); code != 0 || !strings.Contains(out, "[1] ") {
		t.Fatalf("chat show: %d %s", code, out)
	}
	if code, _, out := jsonRun(t, "", "server", "show"); code != 0 || !strings.Contains(out, "Guardado allí") {
		t.Fatalf("show: %d %s", code, out)
	}
	code, obj, _ = jsonRun(t, "", "server", "chat", "rm", sessID, "-y", "--json")
	if c, _ := obj["confirm"].([]any); code != 3 || len(c) != 1 || c[0].(map[string]any)["id"] != "server_chat_rm" ||
		c[0].(map[string]any)["danger"] != true || obj["preview"].(map[string]any)["kind"] != "server_chat_rm" {
		t.Fatalf("rm sin --accept: %d %v", code, obj)
	}
	ref, _ := obj["preview"].(map[string]any)["stored"].([]any)[0].(map[string]any)["ref"].(string)
	if ref != "claude:"+sessID+"@1" {
		t.Fatalf("referencia: %q", ref)
	}
	if code, _, out := jsonRun(t, "", "server", "chat", "rm", sessID); code != 3 || !strings.Contains(out, "y estas referencias: "+ref) {
		t.Fatalf("en la terminal: %d %s", code, out)
	}
	code, obj, out = jsonRun(t, "", "server", "chat", "rm", sessID, "--accept", "server_chat_rm", "--json")
	if e, _ := obj["error"].(map[string]any); code != 2 || e["code"] != "usage" || !strings.Contains(e["text"].(string), ref) {
		t.Fatalf("rm sin versión: %d %s", code, out)
	}
	code, obj, out = jsonRun(t, "", "server", "chat", "rm", "claude:"+sessID+"@9", "--accept", "server_chat_rm", "--json")
	if e, _ := obj["error"].(map[string]any); code != 1 || e["code"] != "chat_changed" {
		t.Fatalf("rm de otra versión: %d %s", code, out)
	}
	if chats("--remote") != 1 {
		t.Fatal("se borró")
	}
	if code, _, out := jsonRun(t, "", "server", "chat", "rm", ref, "--accept", "server_chat_rm"); code != 0 || !strings.Contains(out, "Solo aquí") {
		t.Fatalf("rm: %d %s", code, out)
	}
	if chats("--remote") != 0 || chats("--local") != 1 {
		t.Fatal("después de borrar")
	}
}
