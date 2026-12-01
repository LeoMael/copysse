//go:build sshit

package sshit

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

const looseChat = "44444444-5d6f-4a7b-8c9d-0e1f2a3b4c5d"

// testForeignHandoff: otro equipo ve el traspaso de A, con su origen, sabe que
// solo se trae desde allí y solo lo pararía con la confirmación de peligro.
func testForeignHandoff(t *testing.T, w *world, a, b *machine, id, tmux string) {
	for m, here := range map[*machine]bool{a: true, b: false} {
		d := expect(t, m.run("", "server", "sessions", "--server", "vps", "--json"), 0, "sessions en "+m.name)
		hs := list(d, "handoffs")
		if len(hs) != 1 || d["missing"] != nil {
			t.Fatalf("%s: %v", m.name, d)
		}
		h := hs[0].(map[string]any)
		if h["id"] != id || h["here"] != here || h["state"] != "running" || !strings.Contains(fmt.Sprint(h["from"]), "@") || len(list(h, "attach")) == 0 {
			t.Fatalf("%s: %v", m.name, h)
		}
	}
	d := expect(t, b.run("", "server", "session", "attach", id, "--server", "vps", "--json"), 0, "attach")
	if argv := fmt.Sprint(list(d, "attach")); !strings.Contains(argv, tmux) || !strings.Contains(argv, "ClearAllForwardings=yes") {
		t.Fatalf("attach: %s", argv)
	}
	r := b.run("", "server", "session", "stop", id, "--server", "vps", "-y", "--json")
	if r.code != 3 || !strings.Contains(r.stdout, `"id":"server_stop","danger":true`) {
		t.Fatalf("parar el de otro: %d %s", r.code, r.stdout)
	}
	r = b.run("", "server", "session", "rm", hoChat, "--server", "vps", "-y", "--json")
	if r.code != 1 || (errCode(r) != "chat_handed_off" && errCode(r) != "chat_open") {
		t.Fatalf("borrar la traspasada: %d %s", r.code, r.stdout)
	}
	if _, ok := w.execOK("su copysse -s /bin/sh -c 'tmux -L copysse has-session -t " + tmux + "'"); !ok {
		t.Fatal("mirar no debe cerrar nada")
	}
}

// startAgent arranca como user un proceso que es de verdad claude: una copia de
// bash con ese nombre. Con fake, solo lo parece (bash con otro argv[0]).
func (w *world) startAgent(user, dir, body string, fake bool) {
	w.exec("mkdir -p " + dir + " && printf '%s' " + shq(body) + " > " + dir + "/run.sh && cp /bin/bash " + dir + "/claude && chmod 755 " +
		dir + " " + dir + "/run.sh " + dir + "/claude")
	bin := dir + "/claude"
	if fake {
		bin = "/bin/bash"
	}
	w.exec("su " + user + " -s /bin/bash -c 'cd /tmp && (exec -a claude " + bin + " " + dir + "/run.sh >/dev/null 2>&1 &)'")
}

func (w *world) agentPID(dir string) string {
	out, _ := w.execOK("pgrep -f '^claude " + dir + "/run.sh' || true")
	return strings.TrimSpace(out)
}

// testSessions: los agentes abiertos sin copysse por el usuario ssh se ven y se
// paran solo con la confirmación de peligro atada al proceso; los de otro
// usuario ni se ven; y una conversación va a la papelera de allí.
func testSessions(t *testing.T, w *world, a, b *machine) {
	w.startAgent("copysse", "/opt/suelto", "while :; do sleep 1; done\n", false)
	w.startAgent("copysse", "/opt/terco", "trap '' TERM\nwhile :; do sleep 1; done\n", false)
	w.startAgent("root", "/opt/ajeno", "while :; do sleep 1; done\n", false)
	w.startAgent("copysse", "/opt/falso", "while :; do sleep 1; done\n", true)
	defer w.execOK("pkill -9 -f /opt/ || true")
	time.Sleep(time.Second)
	loose, stubborn, foreign := w.agentPID("/opt/suelto"), w.agentPID("/opt/terco"), w.agentPID("/opt/ajeno")
	if loose == "" || stubborn == "" || foreign == "" {
		t.Fatalf("no arrancaron: %q %q %q", loose, stubborn, foreign)
	}
	refs := func() map[string]string {
		out := map[string]string{}
		d := expect(t, b.run("", "server", "sessions", "--server", "vps", "--json"), 0, "sessions")
		for _, p := range list(d, "processes") {
			m := p.(map[string]any)
			out[fmt.Sprintf("%.0f", m["pid"])] = fmt.Sprint(m["ref"])
		}
		return out
	}
	got := refs()
	if got[loose] == "" || got[stubborn] == "" || got[foreign] != "" {
		t.Fatalf("procesos: %v (suelto %s, terco %s, ajeno %s)", got, loose, stubborn, foreign)
	}
	// Uno que solo lleva el nombre (argv[0]) se ve, pero sin referencia: no se
	// puede parar, ni pidiéndoselo al servidor a mano.
	fake := w.agentPID("/opt/falso")
	if ref, seen := got[fake]; fake == "" || !seen || (ref != "" && ref != "<nil>") {
		t.Fatalf("el que no es claude: %q %v", fake, got)
	}
	stop := func(args ...string) result {
		return b.run("", append([]string{"server", "session", "stop", "--server", "vps", "--json"}, args...)...)
	}
	if r := stop(got[loose], "-y"); r.code != 3 || !strings.Contains(r.stdout, `"kind":"server_stop"`) || !strings.Contains(r.stdout, got[loose]) {
		t.Fatalf("sin --accept: %d %s", r.code, r.stdout)
	}
	for args, want := range map[string]int{"claude:" + loose: 2, "claude:" + loose + "@1000000000": 1, "codex:" + loose + "@1000000000": 1,
		"claude:" + foreign + "@1000000000": 1, "claude:" + fake: 2, "claude:" + fake + "@1000000000": 1, "claude:77;touch /tmp/pwn": 2, "$(touch /tmp/pwn)": 2, "claude:1@1": 2} {
		if r := stop(args, "--accept", "server_stop"); r.code != want {
			t.Errorf("%s: %d %s", args, r.code, r.stdout)
		}
	}
	// La orden del servidor, a mano: también lo comprueba ella.
	for _, pid := range []string{foreign, fake, "1"} {
		out, _ := w.execOK("su copysse -s /bin/sh -c '/home/copysse/.local/bin/copysse handoff stop-proc --tool claude --pid " + pid +
			" --started 1000000000'")
		if strings.Contains(out, `"ok":true`) {
			t.Fatalf("stop-proc %s: %s", pid, out)
		}
	}
	if w.agentPID("/opt/suelto") == "" || w.agentPID("/opt/falso") == "" || w.agentPID("/opt/ajeno") == "" {
		t.Fatal("se paró algo sin confirmar")
	}
	expect(t, stop(got[loose], "--accept", "server_stop"), 0, "parar")
	if w.agentPID("/opt/suelto") != "" {
		t.Fatal("sigue en marcha")
	}
	r := stop(got[stubborn], "--accept", "server_stop")
	if r.code != 7 || errCode(r) != "busy" || w.agentPID("/opt/terco") == "" {
		t.Fatalf("el que no hace caso no se mata: %d %s", r.code, r.stdout)
	}
	if _, ok := w.execOK("test -e /tmp/pwn"); ok {
		t.Fatal("inyección de shell")
	}
	testSessionRm(t, w, b)
}

func testSessionRm(t *testing.T, w *world, b *machine) {
	dir := "/home/copysse/.claude/projects/-srv-demo"
	line := fmt.Sprintf(`{"type":"user","cwd":"/srv/demo","sessionId":%q,"message":{"role":"user","content":"hola"}}`, looseChat)
	w.exec("mkdir -p " + dir + " && printf '%s\\n' " + shq(line) + " > " + dir + "/" + looseChat + ".jsonl && chown -R copysse /home/copysse/.claude")
	d := expect(t, b.run("", "server", "sessions", "--all", "--server", "vps", "--json"), 0, "sessions --all")
	if !strings.Contains(fmt.Sprint(d["sessions"]), looseChat) {
		t.Fatalf("sessions --all: %v", d)
	}
	rm := []string{"server", "session", "rm", looseChat[:8], "--server", "vps", "--json"}
	if r := b.run("", rm...); r.code != 3 || !strings.Contains(r.stdout, `"id":"server_session_rm","danger":false`) {
		t.Fatalf("rm sin -y: %d %s", r.code, r.stdout)
	}
	expect(t, b.run("", append(rm, "-y")...), 0, "rm")
	if _, ok := w.execOK("test -e " + dir + "/" + looseChat + ".jsonl"); ok {
		t.Fatal("la conversación sigue en su sitio")
	}
	if out, _ := w.execOK("su copysse -s /bin/sh -c 'HOME=/home/copysse " + userBin + " session trash list --json'"); !strings.Contains(out, looseChat) {
		t.Fatalf("no está en la papelera de allí: %s", out)
	}
}
