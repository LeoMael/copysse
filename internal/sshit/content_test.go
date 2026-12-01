//go:build sshit

package sshit

import (
	"os"
	"strings"
	"testing"
)

const rmChatID = "9d8c7b6a-5f4e-4d3c-8b2a-1f0e9d8c7b6a"

// testContent: lo que hay en el servidor (server show) y borrar de él una
// conversación, con el almacén de un servidor de verdad: se va su objeto,
// la de este equipo sigue y el otro equipo deja de verla.
func testContent(t *testing.T, w *world, a, b *machine) {
	count := func() string { return strings.TrimSpace(w.exec("ls " + hubDir + "/spaces/personal/objects | wc -l")) }
	before := count()
	a.newChat(a.dir(), rmChatID, "para borrar del servidor")
	defer func() {
		_ = os.Remove(a.sessionFile(rmChatID))
		_ = os.Remove(b.sessionFile(rmChatID))
	}()
	expect(t, a.run("", "push", rmChatID, "-y", "--json"), 0, "push")
	if n := count(); n == before {
		t.Fatalf("objetos tras subir: %s", n)
	}
	r := a.run("", "server", "show", "--server", "vps", "--json")
	expect(t, r, 0, "server show")
	if !strings.Contains(r.stdout, `"id":"`+rmChatID+`"`) || !strings.Contains(r.stdout, `"pushed_at":"20`) ||
		!strings.Contains(r.stdout, `"working":{"handoffs":[]}`) {
		t.Fatalf("server show: %s", r.stdout)
	}
	if d := expect(t, b.run("", "server", "show", "--versions", rmChatID[:8], "--json"), 0, "versiones"); len(list(d, "versions")) != 1 {
		t.Fatalf("versiones: %v", d)
	}
	// B la lee sin bajarla.
	d := expect(t, b.run("", "server", "chat", "show", rmChatID[:8], "--from", "-1", "--json"), 0, "chat show")
	if ms := list(d, "messages"); len(ms) != 1 || ms[0].(map[string]any)["text"] != "para borrar del servidor" || b.sessionFile(rmChatID) != "" {
		t.Fatalf("chat show: %v", d)
	}
	expect(t, a.run("", "server", "chat", "rm", rmChatID, "-y", "--json"), 3, "rm sin --accept")
	r = a.run("", "server", "chat", "rm", rmChatID, "--dry-run", "--json")
	pv, _ := expect(t, r, 0, "rm --dry-run")["preview"].(map[string]any)
	if len(list(pv, "stored")) != 1 {
		t.Fatalf("vista previa: %s", r.stdout)
	}
	ref, _ := list(pv, "stored")[0].(map[string]any)["ref"].(string)
	r = a.run("", "server", "chat", "rm", rmChatID, "--accept", "server_chat_rm", "--json")
	if r.code != 2 || errCode(r) != "usage" || !strings.Contains(r.stdout, ref) {
		t.Fatalf("rm sin la versión (%s): %s", ref, r.stdout)
	}
	// B la sube en medio: lo que se vio ya no es lo que hay.
	expect(t, b.run("", "pull", rmChatID, "--cwd", b.dir(), "-y", "--json"), 0, "pull B")
	b.appendLine(rmChatID, "de B")
	expect(t, b.run("", "push", rmChatID, "-y", "--json"), 0, "push B")
	r = a.run("", "server", "chat", "rm", ref, "--accept", "server_chat_rm", "--json")
	if r.code != 1 || errCode(r) != "chat_changed" {
		t.Fatalf("rm de la versión vieja: %s", r.stdout)
	}
	expect(t, a.run("", "pull", rmChatID, "-y", "--json"), 0, "pull A")
	r = a.run("", "server", "chat", "rm", rmChatID, "--dry-run", "--json")
	pv, _ = expect(t, r, 0, "rm --dry-run")["preview"].(map[string]any)
	ref, _ = list(pv, "stored")[0].(map[string]any)["ref"].(string)
	d = expect(t, a.run("", "server", "chat", "rm", ref, "--accept", "server_chat_rm", "--json"), 0, "rm")
	if len(list(d, "removed")) != 1 || d["freed"] == float64(0) || count() != before {
		t.Fatalf("rm: %v (objetos %s, antes %s)", d, count(), before)
	}
	if a.sessionFile(rmChatID) == "" {
		t.Fatal("se borró la de este equipo")
	}
	r = b.run("", "pull", "--list", "--all", "--remote", "--json")
	if expect(t, r, 0, "pull --list en B"); strings.Contains(r.stdout, rmChatID) {
		t.Fatalf("B la sigue viendo: %s", r.stdout)
	}
}
