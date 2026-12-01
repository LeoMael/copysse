//go:build sshit

package sshit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	hoChat = "3b1c9e44-5d6f-4a7b-8c9d-0e1f2a3b4c5d"
	hoWork = "/home/copysse/copysse-work"
)

// agentScript es el claude falso del servidor para el traspaso: dice su
// versión y, al reanudar, anota su carpeta, su argv y si recibió la llave
// (sin el valor), sigue la conversación, cambia el proyecto y espera a que
// lo cierren con Ctrl+C.
const agentScript = `#!/bin/sh
if [ "$1" = --version ]; then echo '2.1.332 (Claude Code)'; exit 0; fi
if [ "$1" = --resume ]; then
  printf '%s|%s|%s\n' "$PWD" "$*" "${CLAUDE_CODE_OAUTH_TOKEN:+con-llave}" >> "$HOME/agent.log"
  f=$(ls "${CLAUDE_CONFIG_DIR:-$HOME/.claude}"/projects/*/"$2".jsonl 2>/dev/null | head -n 1)
  [ -n "$f" ] || { echo "no está $2"; exit 1; }
  printf '{"type":"user","sessionId":"%s","message":{"role":"user","content":"desde-el-servidor"}}\n' "$2" >> "$f"
  sed -i '2s/.*/SERVIDOR/' a.txt
  echo 'del servidor' > servidor.txt
  trap 'exit 0' INT
  while :; do sleep 1; done
fi
exit 0
`

// testHandoff recorre la aceptación de la fase 3 (§11) contra el servidor:
// la foto lleva lo que no tiene commit y los archivos sin seguimiento (no
// los ignorados); el índice y la rama de aquí no cambian; la sesión tmux
// tiene el nombre estable y el claude falso recibe --resume en la carpeta
// de trabajo; un chat abierto aquí se rechaza; los --with-file llegan con
// 0600; cambios en los dos lados dan el código 4 con las marcas y el
// respaldo antes-de-volver existe; y la limpieza deja el servidor sin
// carpeta, sin conversación y sin llave.
func testHandoff(t *testing.T, w *world, a, b *machine) {
	w.exec("printf '%s' " + shq(agentScript) + " > /usr/local/bin/claude && chmod 755 /usr/local/bin/claude")
	if r := a.run(token()+"\n", "auth", "token", "install"); r.code != 0 {
		t.Fatalf("auth token install: %s %s", r.stdout, r.stderr)
	}
	p := a.handoffProject()
	before := a.gitState(p)
	r := a.runIn(p, "", "handoff", "vps", "--json", "-y", "--auth", "token")
	if r.code != 6 || !strings.Contains(r.stdout, `"id":"copysse","level":"fail"`) {
		t.Fatalf("sin copysse en el servidor: %d %s", r.code, r.stdout)
	}
	testHandoffOpenChat(t, a, p)
	r = a.runIn(p, "", "handoff", "vps", "--install-copysse", "--auth", "token", "--with-file", ".env", "-y", "--json")
	if r.code != 3 || !strings.Contains(r.stdout, `"id":"with_file","danger":true`) {
		t.Fatalf("--with-file sin --accept: %d %s", r.code, r.stdout)
	}
	r = a.runIn(p, "", "handoff", "vps", "--install-copysse", "--auth", "token", "--with-file", ".env", "-y",
		"--accept", "with_file,handoff_token", "--json")
	d := expect(t, r, 0, "handoff")
	id, tmux := d["id"].(string), d["tmux"].(string)
	sum := sha256.Sum256([]byte(p))
	if want := "copysse-claude-app-" + hex.EncodeToString(sum[:])[:6]; tmux != want || d["auth"] != "token" || len(list(d, "attach")) == 0 {
		t.Fatalf("handoff (sesión estable %s): %v", want, d)
	}
	t.Logf("handoff: %s", r.stdout)
	if a.gitState(p) != before {
		t.Fatal("el traspaso cambió el índice, HEAD o la rama de aquí")
	}
	wd := d["workdir"].(string)
	testHandoffServer(t, w, wd, tmux)
	testHandoffBusy(t, a, p)
	d = expect(t, a.run("", "handoff", "status", "--json"), 0, "handoff status")
	if hs := list(d, "handoffs"); len(hs) != 1 || hs[0].(map[string]any)["state"] != "running" {
		t.Fatalf("status: %v", d)
	}
	testForeignHandoff(t, w, a, b, id, tmux)
	testHandoffBack(t, w, a, p, id, tmux)
	if a.gitState(p) != before {
		t.Fatal("volver movió HEAD, la rama o el índice de aquí")
	}
}

// handoffProject es un repo con un commit, un cambio sin commit, un archivo
// sin seguimiento, un ignorado, un .env y una conversación de Claude.
func (m *machine) handoffProject() string {
	p := filepath.Join(m.home, "proyectos", "app")
	must(m.w.t, os.MkdirAll(filepath.Join(p, "secretos"), 0o755))
	files := map[string]string{"a.txt": "uno\ndos\ntres\n", "b.txt": "be\n", ".gitignore": "secretos/\n"}
	for name, body := range files {
		must(m.w.t, os.WriteFile(filepath.Join(p, name), []byte(body), 0o644))
	}
	m.git(p, "init", "-q")
	m.git(p, "add", "-A")
	m.git(p, "commit", "-qm", "inicio")
	more := map[string]string{"b.txt": "be cambiado\n", "nuevo.txt": "sin seguimiento\n", "secretos/x": "ignorado\n",
		".env": "CLAVE=valor-del-env\n"}
	for name, body := range more {
		must(m.w.t, os.WriteFile(filepath.Join(p, name), []byte(body), 0o600))
	}
	real, err := filepath.EvalSymlinks(p)
	must(m.w.t, err)
	m.newChat(real, hoChat, "trabajo del traspaso")
	return real
}

func (m *machine) git(dir string, args ...string) string {
	cmd := exec.Command("git", append([]string{"-c", "user.name=yo", "-c", "user.email=yo@pc"}, args...)...)
	cmd.Dir, cmd.Env = dir, m.env()
	out, err := cmd.CombinedOutput()
	if err != nil {
		m.w.t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// gitState es HEAD, la rama y el sha del índice del repo.
func (m *machine) gitState(p string) string {
	idx, err := os.ReadFile(filepath.Join(p, ".git", "index"))
	must(m.w.t, err)
	sum := sha256.Sum256(idx)
	return m.git(p, "rev-parse", "HEAD") + " " + m.git(p, "rev-parse", "--abbrev-ref", "HEAD") + " " + hex.EncodeToString(sum[:])
}

// runIn es run desde la carpeta dir.
func (m *machine) runIn(dir, stdin string, args ...string) result {
	cmd := exec.Command(m.w.bin, args...)
	cmd.Dir, cmd.Env, cmd.Stdin = dir, m.env(), strings.NewReader(stdin)
	var r result
	out, err := cmd.Output()
	r.stdout = string(out)
	if ee, ok := err.(*exec.ExitError); ok {
		r.code, r.stderr = ee.ExitCode(), string(ee.Stderr)
	} else if err != nil {
		m.w.t.Fatal(err)
	}
	_ = json.Unmarshal(out, &r.obj)
	return r
}

// testHandoffOpenChat: una conversación abierta aquí se rechaza.
func testHandoffOpenChat(t *testing.T, a *machine, p string) {
	pidFile := filepath.Join(a.home, ".claude", "sessions", fmt.Sprintf("%d.json", os.Getpid()))
	must(t, os.MkdirAll(filepath.Dir(pidFile), 0o700))
	must(t, os.WriteFile(pidFile, []byte(fmt.Sprintf(`{"pid":%d,"sessionId":%q}`, os.Getpid(), hoChat)), 0o600))
	r := a.runIn(p, "", "handoff", "vps", "--install-copysse", "-y", "--json")
	must(t, os.Remove(pidFile))
	if r.code != 1 || errCode(r) != "chat_open" {
		t.Fatalf("conversación abierta: %d %s", r.code, r.stdout)
	}
}

// testHandoffServer mira el servidor con el agente en marcha.
func testHandoffServer(t *testing.T, w *world, wd, tmux string) {
	files := w.exec("cd " + shq(wd) + " && ls -A && cat b.txt && stat -c '%a %n' .env")
	for _, want := range []string{"nuevo.txt", "be cambiado", "600 .env"} {
		if !strings.Contains(files, want) {
			t.Fatalf("la carpeta de trabajo no tiene %q:\n%s", want, files)
		}
	}
	if strings.Contains(files, "secretos") {
		t.Fatalf("viajó un ignorado:\n%s", files)
	}
	var log string
	for i := 0; i < 20 && !strings.Contains(log, "--resume"); i++ {
		time.Sleep(300 * time.Millisecond)
		log, _ = w.execOK("cat /home/copysse/agent.log")
	}
	if want := wd + "|--resume " + hoChat + "|con-llave"; !strings.Contains(log, want) {
		t.Fatalf("el claude falso no se reanudó en la carpeta de trabajo con la llave:\n%s\nquería %s", log, want)
	}
	sessions := w.exec("su copysse -s /bin/sh -c 'tmux -L copysse ls -F \"#{session_name}\"'")
	if strings.TrimSpace(sessions) != tmux {
		t.Fatalf("sesiones tmux: %q", sessions)
	}
	if out, ok := w.execOK("grep -rl " + shq(testToken) + " /home/copysse/.copysse-hub/handoffs/*.json"); ok {
		t.Fatalf("la llave está en el estado del traspaso: %s", out)
	}
	if ps := w.exec("ps -o args"); strings.Contains(ps, testToken) {
		t.Fatal("la llave aparece en la línea de órdenes de algún proceso")
	}
}

// testHandoffBusy: un segundo traspaso del mismo proyecto es el código 7.
func testHandoffBusy(t *testing.T, a *machine, p string) {
	r := a.runIn(p, "", "handoff", "vps", "--auth", "none", "-y", "--json")
	if r.code != 7 || errCode(r) != "busy" {
		t.Fatalf("traspaso ya en marcha: %d %s", r.code, r.stdout)
	}
}

// testHandoffBack trae el trabajo con cambios en los dos lados.
func testHandoffBack(t *testing.T, w *world, a *machine, p, id, tmux string) {
	must(t, os.WriteFile(filepath.Join(p, "a.txt"), []byte("uno\nAQUI\ntres\n"), 0o644))
	r := a.runIn(p, "", "handoff", "back", "-y", "--json")
	if r.code != 7 || errCode(r) != "busy" {
		t.Fatalf("back con el agente en marcha: %d %s", r.code, r.stdout)
	}
	r = a.runIn(p, "", "handoff", "back", "--stop", "-y", "--json")
	if r.code != 4 || errCode(r) != "conflicts" {
		t.Fatalf("back --stop: %d %s\n%s", r.code, r.stdout, r.stderr)
	}
	t.Logf("back: %s", r.stdout)
	d, _ := r.obj["data"].(map[string]any)
	if c := list(d, "conflicts"); len(c) != 1 || c[0] != "a.txt" || d["chat"] != "replaced" || d["cleaned"] != true {
		t.Fatalf("back: %v", d)
	}
	body, err := os.ReadFile(filepath.Join(p, "a.txt"))
	must(t, err)
	if !strings.Contains(string(body), "<<<<<<<") || !strings.Contains(string(body), "SERVIDOR") {
		t.Fatalf("a.txt sin marcas:\n%s", body)
	}
	if b, err := os.ReadFile(filepath.Join(p, "servidor.txt")); err != nil || string(b) != "del servidor\n" {
		t.Fatalf("servidor.txt: %q %v", b, err)
	}
	a.git(p, "rev-parse", "--verify", "refs/copysse/antes-de-volver/"+id+"/1")
	a.git(p, "rev-parse", "--verify", "refs/copysse/escrito/"+id+"/1")
	a.git(p, "rev-parse", "--verify", "copysse/vuelta-"+id)
	if !a.hasText("desde-el-servidor") {
		t.Fatal("la conversación no volvió con lo del servidor")
	}
	if out, ok := w.execOK("ls -A " + hoWork + " 2>&1"); ok {
		t.Fatalf("la carpeta de trabajo (o ~/copysse-work vacía) sigue en el servidor: %s", out)
	}
	if out, ok := w.execOK("su copysse -s /bin/sh -c 'tmux -L copysse ls' 2>&1"); ok && strings.Contains(out, tmux) {
		t.Fatalf("la sesión tmux sigue: %s", out)
	}
	if out, ok := w.execOK("grep -rl " + shq(testToken) + " /home/copysse"); ok {
		t.Fatalf("la llave sigue en el servidor: %s", out)
	}
	if out, ok := w.execOK("ls /home/copysse/.claude/projects/*/" + hoChat + ".jsonl"); ok {
		t.Fatalf("la conversación sigue en el servidor: %s", out)
	}
	if d := expect(t, a.run("", "handoff", "status", "--json"), 0, "status tras volver"); len(list(d, "handoffs")) != 0 {
		t.Fatalf("el traspaso sigue guardado: %v", d)
	}
}
