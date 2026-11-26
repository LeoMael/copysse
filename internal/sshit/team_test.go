//go:build sshit

package sshit

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	teamPass   = "frase-del-grupo-789"
	teamChatID = "3c4d5e6f-7a8b-4c9d-8e0f-1a2b3c4d5e6f"
	// teamSecret tiene la forma de una llave de Anthropic (no es real).
	teamSecret = "sk-ant-api03-PRUEBAxGRUPOxNOxESxREALx0123456789"
	teamHome   = "/home/copysse-acme"
	teamTarget = "copysse-acme@vps"
)

// testTeam es el grupo de punta a punta (fase 2, docs/SERVIDOR.md §4 y §14):
// el administrador (A) prepara copysse-acme con su llave y la de B, cada
// una limitada por la puerta; A crea el grupo y B se une; A sube una
// conversación con un posible secreto (la vista previa lo cuenta sin
// enseñarlo) y B la baja con la orden de rama. B, como miembro, no puede
// salir del almacén; y al quitarlo, se queda fuera aunque tuviera una
// conexión viva.
func testTeam(t *testing.T, w *world, a, b *machine) {
	setupTeam(t, w, a, b)
	expect(t, b.run("", "server", "add", "vps-acme", teamTarget, "--team", "acme", "--json"), 0, "server add --team B")
	r := a.run(teamPass+"\n", "team", "init", "acme", "--name", "leo", "--passphrase-stdin", "-y", "--json")
	if r.code != 3 || !strings.Contains(r.stdout, `"id":"team_share","danger":true`) {
		t.Fatalf("team init sin --accept: %d %s", r.code, r.stdout)
	}
	expect(t, a.run(teamPass+"\n", "team", "init", "acme", "--name", "leo", "--passphrase-stdin", "--accept", "team_share",
		"--json"), 0, "team init")
	if d := expect(t, b.run(teamPass+"\n", "team", "join", "acme", "--name", "ana", "--passphrase-stdin", "--accept",
		"team_share", "--json"), 0, "team join"); d["members"] != float64(2) {
		t.Fatalf("team join: %v", d)
	}
	teamPushPull(t, w, a, b)
	testTeamAttacks(t, w, b)
	testTeamCleanup(t, w, a, b)
	testTeamRemove(t, w, a, b)
}

// setupTeam prepara el usuario del grupo con la llave de A (leo) y la de B
// (ana): solo líneas de la puerta, shell /bin/sh y nada de sudo.
func setupTeam(t *testing.T, w *world, a, b *machine) {
	r := a.run(adminPass+"\n", "server", "setup", "admin@vps", "--team", "acme", "--member", "leo", "--passphrase-stdin",
		"--accept", "server_setup", "--json")
	d := expect(t, r, 0, "setup --team")
	if d["team"] != "acme" || d["target"] != teamTarget || d["server"] != "vps-acme" || d["registered"] != true || d["sudo"] != false {
		t.Fatalf("setup --team: %s", r.stdout)
	}
	r = a.run(adminPass+"\n", "server", "setup", "admin@vps", "--team", "acme", "--member", "ana", "--member-key",
		filepath.Join(b.home, ".ssh", "id_ed25519.pub"), "--passphrase-stdin", "--accept", "server_setup", "--json")
	if d := expect(t, r, 0, "setup --member-key"); d["members"] != float64(2) || d["registered"] != false {
		t.Fatalf("setup --member-key: %s", r.stdout)
	}
	prefix := `restrict,command="/bin/sh .copysse-gate/gate.sh acme .copysse-hub" ssh-ed25519 `
	lines := strings.Split(strings.TrimSpace(w.exec("cat "+teamHome+"/.ssh/authorized_keys")), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], prefix) || !strings.HasSuffix(lines[0], " copysse:leo") ||
		!strings.HasPrefix(lines[1], prefix) || !strings.HasSuffix(lines[1], " copysse:ana") {
		t.Fatalf("authorized_keys del grupo: %q", lines)
	}
	if sh := w.exec("awk -F: '$1==\"copysse-acme\"{print $2, $7}' /etc/shadow /etc/passwd"); !strings.Contains(sh, "*") ||
		!strings.Contains(sh, "/bin/sh") {
		t.Fatalf("usuario del grupo: %q", sh)
	}
	if out := w.exec("stat -c '%U %a' " + teamHome + "/.copysse-gate " + teamHome + "/.copysse-gate/gate.sh"); out !=
		"copysse-acme 700\ncopysse-acme 600\n" {
		t.Fatalf("la puerta: %q", out)
	}
}

// teamPushPull: la subida al grupo enseña los posibles secretos sin su
// valor; B baja la conversación de leo con la orden de rama, y la rama abre.
func teamPushPull(t *testing.T, w *world, a, b *machine) {
	cwdA, err := filepath.EvalSymlinks(a.dir())
	must(t, err)
	a.newChat(cwdA, teamChatID, "lee el .env: ANTHROPIC_API_KEY="+teamSecret)
	r := a.run("", "push", teamChatID, "--team", "acme", "--json")
	// La línea del registro y la del manifiesto (el primer mensaje), que también viaja.
	if r.code != 3 || !strings.Contains(r.stdout, `"kind":"anthropic_key","count":2`) || !strings.Contains(r.stdout, `"team":"acme"`) {
		t.Fatalf("vista previa del grupo: %d %s", r.code, r.stdout)
	}
	if strings.Contains(r.stdout+r.stderr, "PRUEBAxGRUPO") {
		t.Fatalf("el valor del secreto sale en --json: %s", r.stdout)
	}
	if d := expect(t, a.run("", "push", teamChatID, "--team", "acme", "-y", "--json"), 0, "push --team"); len(list(d, "pushed")) != 1 {
		t.Fatalf("push --team: %v", d)
	}
	d := expect(t, b.run("", "pull", "--team", "acme", "-y", "--json"), 0, "pull --team")
	inst := list(d, "installed")
	if len(inst) != 1 {
		t.Fatalf("pull --team: %v", d)
	}
	in := inst[0].(map[string]any)
	argv := in["resume"].([]any)
	if in["fork"] != true || in["by"] == "" || len(argv) != 4 || argv[1] != "--resume" || argv[2] != teamChatID || argv[3] != "--fork-session" {
		t.Fatalf("orden de rama: %v", in)
	}
	cmd := exec.Command(filepath.Join(w.binDir, "claude"), "--resume", teamChatID, "--fork-session")
	cmd.Dir, cmd.Env = in["cwd"].(string), b.env()
	if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), "reanudada "+teamChatID) {
		t.Fatalf("seguir como rama: %v %s", err, out)
	}
	for _, s := range []string{"PRUEBAxGRUPO", chatTitle, "lee el .env"} {
		if out, ok := w.execOK("grep -rl " + shq(s) + " " + teamHome); ok {
			t.Fatalf("%q aparece en el servidor: %s", s, out)
		}
	}
}

// testTeamAttacks: B, que es miembro, intenta salir del almacén: órdenes
// arbitrarias, otra orden del almacén, otro espacio, inyección, sin orden
// con pty, reenvíos de puertos y subsistemas. Nada funciona y nada se
// ejecuta.
func testTeamAttacks(t *testing.T, w *world, b *machine) {
	pwned := teamHome + "/pwned"
	sha := strings.Repeat("a", 64)
	for _, cmd := range []string{"id", "sh -i", "cat /etc/passwd", "/bin/sh -c id", "hub purge", "hub head personal",
		"hub head acme; touch " + pwned, "hub head acme $(touch " + pwned + ")", "hub take acme 1-" + sha + ".age 0",
		"hub commit acme 0 " + sha + " 1 tar", "scp -t /tmp", "rsync --server . /tmp", "sh -c 'touch " + pwned + "'"} {
		out, errOut, code := b.ssh(20*time.Second, "", teamTarget, cmd)
		if code != 10 || strings.Contains(out, "uid=") || strings.Contains(out, "root:") {
			t.Errorf("%q: código %d\n%s\n%s", cmd, code, out, errOut)
		}
	}
	// Sin orden y pidiendo una pty: sshd la rechaza (restrict) y la puerta
	// tampoco abre una shell; con -tt ssh termina (10 o 255) sin nada.
	for _, args := range [][]string{{"-tt", teamTarget}, {"-tt", teamTarget, "sh"}, {"-T", teamTarget}} {
		if out, errOut, code := b.ssh(20*time.Second, "id\nexit\n", args...); code == 0 || strings.Contains(out, "uid=") {
			t.Errorf("pty %v: código %d\n%s\n%s", args, code, out, errOut)
		}
	}
	// Reenvíos: hacia el servidor (-W, como -L) y desde él (-R), y sftp.
	if out, errOut, code := b.ssh(20*time.Second, "", "-W", "127.0.0.1:2223", teamTarget); code == 0 || strings.Contains(out, "SSH-2.0") {
		t.Errorf("-W: código %d %s %s", code, out, errOut)
	}
	if _, errOut, code := b.ssh(20*time.Second, "", "-N", "-o", "ExitOnForwardFailure=yes", "-R", "0:127.0.0.1:22", teamTarget); code == 0 {
		t.Errorf("-N -R: código %d %s", code, errOut)
	}
	if _, errOut, code := b.ssh(20*time.Second, "", "-s", teamTarget, "sftp"); code != 10 {
		t.Errorf("sftp: código %d %s", code, errOut)
	}
	if _, ok := w.execOK("test -e " + pwned); ok {
		t.Fatal("se ejecutó una orden del miembro en el servidor")
	}
	if n := strings.Count(w.exec("cat "+teamHome+"/.ssh/authorized_keys"), "\n"); n != 2 {
		t.Fatalf("authorized_keys cambió: %d líneas", n)
	}
}

// testTeamRemove: quitar a ana quita su línea y corta su conexión viva (su
// ControlMaster): su siguiente orden ya no entra (código 5); leo sigue.
func testTeamRemove(t *testing.T, w *world, a, b *machine) {
	expect(t, b.run("", "pull", "--team", "acme", "--list", "--json"), 0, "ana entra antes de quitarla")
	r := a.run(adminPass+"\n", "server", "setup", "admin@vps", "--team", "acme", "--remove-member", "ana", "--passphrase-stdin",
		"--accept", "server_setup", "--json")
	if d := expect(t, r, 0, "quitar a ana"); d["member_removed"] != true || d["members"] != float64(1) {
		t.Fatalf("--remove-member: %s", r.stdout)
	}
	if ak := w.exec("cat " + teamHome + "/.ssh/authorized_keys"); strings.Contains(ak, "copysse:ana") {
		t.Fatalf("la línea de ana sigue: %s", ak)
	}
	if r := b.run("", "pull", "--team", "acme", "--list", "--json"); r.code != 5 || errCode(r) != "connect" {
		t.Fatalf("ana tenía que quedarse fuera: %d %s", r.code, r.stdout)
	}
	expect(t, a.run("", "pull", "--team", "acme", "--list", "--json"), 0, "leo sigue dentro")
	// Un miembro no borra el almacén del grupo; quitar el servidor de este
	// equipo solo borra su llave y su estado.
	if r := a.run("", "server", "rm", "vps-acme", "--purge", "-y", "--accept", "purge", "--json"); r.code != 2 {
		t.Fatalf("purge del grupo: %d %s", r.code, r.stdout)
	}
	if d := expect(t, a.run("", "server", "rm", "vps-acme", "-y", "--json"), 0, "server rm del grupo"); d["local_keys_removed"] != float64(1) {
		t.Fatalf("server rm del grupo: %v", d)
	}
	if _, ok := w.execOK("test -f " + teamHome + "/.copysse-hub/spaces/acme/HEAD"); !ok {
		t.Fatal("el almacén del grupo tiene que seguir en el servidor")
	}
}

// ssh ejecuta el ssh de la prueba (con la llave de este equipo) sin pasar
// por copysse, como lo haría un miembro que quiere más de lo que le toca.
func (m *machine) ssh(timeout time.Duration, stdin string, args ...string) (string, string, int) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(m.w.binDir, "ssh"), append([]string{"-o", "BatchMode=yes"}, args...)...)
	cmd.Env, cmd.Stdin = m.env(), strings.NewReader(stdin)
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if ctx.Err() != nil {
		m.w.t.Errorf("ssh %v no terminó en %s (¿se abrió una shell o un reenvío?)", args, timeout)
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return out.String(), errb.String(), ee.ExitCode()
	}
	if err != nil {
		m.w.t.Fatal(err)
	}
	return out.String(), errb.String(), 0
}
