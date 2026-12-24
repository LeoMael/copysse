//go:build sshit

package sshit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// testTeamCleanup son las regresiones de la auditoría de la fase 2 contra
// un sshd de verdad: --list-members (fallo 4), authorized_keys2 (B1),
// cambiar la llave corta la conexión viva (B3) y el tope del almacén (M3).
// Al terminar, ana vuelve a tener su llave de siempre.
func testTeamCleanup(t *testing.T, w *world, a, b *machine) {
	testTeamListMembers(t, a)
	testTeamKeys2(t, w, a)
	testTeamKeyChange(t, w, a, b)
	testTeamStoreCap(t, w, a)
}

// setupAs repite `server setup --team acme` como el administrador.
func setupAs(t *testing.T, a *machine, what string, args ...string) map[string]any {
	t.Helper()
	argv := append([]string{"server", "setup", "admin@vps", "--team", "acme", "--passphrase-stdin", "--accept", "server_setup",
		"--json"}, args...)
	return expect(t, a.run(adminPass+"\n", argv...), 0, what)
}

func testTeamListMembers(t *testing.T, a *machine) {
	d := expect(t, a.run(adminPass+"\n", "server", "setup", "admin@vps", "--team", "acme", "--list-members", "--passphrase-stdin",
		"--json"), 0, "--list-members")
	m := list(d, "members")
	if len(m) != 2 || m[0] != "leo" || m[1] != "ana" || d["other_keys"] != float64(0) || d["max_store"] != float64(10<<30) {
		t.Fatalf("--list-members: %v", d)
	}
}

// testTeamKeys2: una llave sin limitar en ~/.ssh/authorized_keys2 (la que
// dejaría una cuenta que tuvo shell) da una shell como copysse-acme;
// después de la preparación ya no entra.
func testTeamKeys2(t *testing.T, w *world, a *machine) {
	c := w.newMachine("C", w.keygen("intruso"))
	pub, err := os.ReadFile(filepath.Join(c.home, ".ssh", "id_ed25519.pub"))
	must(t, err)
	k2 := teamHome + "/.ssh/authorized_keys2"
	w.exec("printf '%s\\n' " + shq(strings.TrimSpace(string(pub))) + " > " + k2 + " && chown copysse-acme " + k2 + " && chmod 600 " + k2)
	if out, _, code := c.ssh(20*time.Second, "", teamTarget, "id"); code != 0 || !strings.Contains(out, "uid=") {
		t.Logf("este sshd no lee authorized_keys2 (código %d): la prueba solo comprueba que se aparta", code)
	}
	if d := setupAs(t, a, "preparar con authorized_keys2", "--member", "leo"); d["keys2_moved"] != true {
		t.Fatalf("authorized_keys2 no se apartó: %v", d)
	}
	if out, _, code := c.ssh(20*time.Second, "", teamTarget, "id"); code == 0 || strings.Contains(out, "uid=") {
		t.Fatalf("authorized_keys2 sigue dando una shell: %d %s", code, out)
	}
	if _, ok := w.execOK("test -e " + k2); ok {
		t.Fatal("authorized_keys2 sigue ahí")
	}
}

// testTeamKeyChange: con una conexión viva de ana (su ControlMaster),
// cambiarle la llave la corta: con la vieja ya no entra. Después se le
// devuelve la de siempre.
func testTeamKeyChange(t *testing.T, w *world, a, b *machine) {
	expect(t, b.run("", "pull", "--team", "acme", "--list", "--json"), 0, "ana entra antes del cambio")
	fresh := w.keygen("ana-nueva")
	d := setupAs(t, a, "cambiar la llave de ana", "--member", "ana", "--member-key", fresh+".pub")
	if d["member_replaced"] != true || d["sessions_uncut"] == true {
		t.Fatalf("cambio de llave: %v", d)
	}
	if r := b.run("", "pull", "--team", "acme", "--list", "--json"); !keptOut(r) {
		t.Fatalf("con la llave vieja ana tenía que quedarse fuera: %d %s", r.code, r.stdout)
	}
	setupAs(t, a, "devolver la llave de ana", "--member", "ana", "--member-key", filepath.Join(b.home, ".ssh", "id_ed25519.pub"))
	expect(t, b.run("", "pull", "--team", "acme", "--list", "--json"), 0, "ana vuelve a entrar")
}

// testTeamStoreCap: con un tope de 64 MiB y el almacén ya lleno hasta él,
// una subida no pasa (y no deja nada); al hacer sitio, sí. Después se deja
// el tope de por defecto.
func testTeamStoreCap(t *testing.T, w *world, a *machine) {
	if d := setupAs(t, a, "poner el tope", "--member", "leo", "--max-store", "64M"); d["max_store"] != float64(64<<20) {
		t.Fatalf("--max-store: %v", d)
	}
	filler := teamHome + "/.copysse-hub/spaces/acme/objects/" + strings.Repeat("e", 64) + ".age"
	w.exec("head -c 67108864 /dev/zero > " + filler + " && chown copysse-acme " + filler)
	cwd, err := filepath.EvalSymlinks(a.dir())
	must(t, err)
	id := "4d5e6f7a-8b9c-4d0e-8f1a-2b3c4d5e6f70"
	a.newChat(cwd, id, "una conversación que ya no cabe")
	r := a.run("", "push", id, "--team", "acme", "-y", "--json")
	if r.code == 0 || !strings.Contains(r.stdout, "tope") {
		t.Fatalf("la subida tenía que pasar del tope: %d %s", r.code, r.stdout)
	}
	if out := w.exec("ls " + teamHome + "/.copysse-hub/spaces/acme/tmp | wc -l"); strings.TrimSpace(out) != "0" {
		t.Fatalf("la subida rechazada dejó algo en tmp/: %s", out)
	}
	w.exec("rm -f " + filler)
	expect(t, a.run("", "push", id, "--team", "acme", "-y", "--json"), 0, "con sitio, la subida pasa")
	if d := setupAs(t, a, "tope por defecto", "--member", "leo", "--max-store", "10G"); d["max_store"] != float64(10<<30) {
		t.Fatalf("--max-store 10G: %v", d)
	}
}

// keptOut dice si el servidor no dejó entrar: con su llave rechazada, un sshd
// que además admite contraseñas la pide.
func keptOut(r result) bool {
	return r.code == 5 && (errCode(r) == "connect" || errCode(r) == "needs_password")
}
