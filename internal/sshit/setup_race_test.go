//go:build sshit

package sshit

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// races son las veces que el administrador repite la preparación mientras
// el usuario ataca (la auditoría lo consiguió con el script anterior al
// intento 29).
const races = 300

// attacker es lo que hace el usuario dedicado: alterna la carpeta del
// almacén, .ssh y authorized_keys entre «no existe» y un enlace a algo de
// root, para que root lo siga al preparar (auditoría A1).
const attacker = `cd /home/atacante || exit 1
while [ ! -e /run/atacar-parar ]; do
	rm -rf .copysse-hub; ln -s /root/canario .copysse-hub; rm -f .copysse-hub
	mv .ssh .ssh.x; ln -s /root/canario .ssh; rm -f .ssh; mv .ssh.x .ssh
	rm -f .ssh/authorized_keys; ln -s /root/canario/archivo .ssh/authorized_keys; rm -f .ssh/authorized_keys
done 2>/dev/null
: >/home/atacante/.parado
`

// provisionCmd es la orden que ejecuta `server setup` como root, con los
// scripts del repositorio (copiados al contenedor).
func provisionCmd(user, hub string) string {
	return fmt.Sprintf(`sh -c "$(cat /root/setup.sh)" setup provision %s %s 'ssh-ed25519 AAAAC3NzaPRUEBA copysse' 0 "$(cat /root/setup_user.sh)"`,
		user, hub)
}

func (w *world) copyScripts() {
	for _, f := range []string{"setup.sh", "setup_user.sh"} {
		src := filepath.Join("..", "infra", "hub", f)
		if out, err := exec.Command("podman", "cp", src, w.name+":/root/"+f).CombinedOutput(); err != nil {
			w.t.Fatalf("podman cp %s: %v %s", f, err, out)
		}
	}
}

// canaryIntact: la carpeta y el archivo de root siguen siendo de root, con
// sus permisos, su contenido y nada más dentro.
func (w *world) canaryIntact(t *testing.T, when string) {
	t.Helper()
	got := w.exec("stat -c '%U:%G %a' /root/canario /root/canario/archivo; cat /root/canario/archivo; ls -A /root/canario")
	if want := "root:root 750\nroot:root 640\noriginal\narchivo\n"; got != want {
		t.Fatalf("%s: root entregó algo al usuario:\n%s", when, got)
	}
}

// testSetupRace (A1): mientras el administrador repite la preparación, el
// usuario dedicado intenta que root siga sus enlaces. Root nunca escribe en
// su carpeta, así que nunca entrega nada.
func testSetupRace(t *testing.T, w *world, a *machine) {
	w.copyScripts()
	w.exec("mkdir -m 750 /root/canario && echo original > /root/canario/archivo && chmod 640 /root/canario/archivo")
	if out, ok := w.execOK(provisionCmd("atacante", ".copysse-hub")); !ok || !strings.Contains(out, "created=1") {
		t.Fatalf("crear el usuario atacante: %s", out)
	}
	w.exec("printf '%s' " + shq(attacker) + " > /usr/local/bin/atacar && chmod 755 /usr/local/bin/atacar")
	if out, err := exec.Command("podman", "exec", "-d", w.name, "su", "-s", "/bin/sh", "-c", "sh /usr/local/bin/atacar",
		"atacante").CombinedOutput(); err != nil {
		t.Fatalf("arrancar el atacante: %v %s", err, out)
	}
	loop := fmt.Sprintf("ok=0; i=0; while [ $i -lt %d ]; do i=$((i+1)); %s >/dev/null 2>&1 && ok=$((ok+1)); done; echo $ok",
		races, provisionCmd("atacante", ".copysse-hub"))
	ok := strings.TrimSpace(w.exec(loop))
	w.exec(": > /run/atacar-parar")
	w.waitStopped()
	t.Logf("%d preparaciones con el atacante: %s terminaron bien (las demás pararon en un enlace)", races, ok)
	w.canaryIntact(t, "carrera")
	// Sin atacante, la cuenta se repara sola.
	w.exec("rm -rf /home/atacante/.ssh.x /home/atacante/.ssh /home/atacante/.copysse-hub")
	if out, ok := w.execOK(provisionCmd("atacante", ".copysse-hub")); !ok {
		t.Fatalf("reparar tras el ataque: %s", out)
	}
	// --hub-dir a/b con ~/a ya enlace: ni hace falta carrera.
	w.exec("su -s /bin/sh -c 'ln -s /root/canario /home/atacante/a' atacante")
	if out := w.exec(provisionCmd("atacante", "a/b") + "; echo \"código $?\""); !strings.Contains(out, "código 25") {
		t.Fatalf("con ~/a enlace: %s", out)
	}
	w.canaryIntact(t, "--hub-dir a/b")
	// Y por la CLI: el error dice por qué, y root sigue sin entregar nada.
	r := a.run(adminPass+"\n", "server", "setup", "admin@vps", "--user", "atacante", "--name", "atk", "--hub-dir", "a/b",
		"--passphrase-stdin", "--accept", "server_setup", "--json")
	if r.code != 1 || !strings.Contains(r.stdout, "enlaces simbólicos") {
		t.Fatalf("setup con ~/a enlace: %d %s", r.code, r.stdout)
	}
	w.canaryIntact(t, "CLI --hub-dir a/b")
}

func (w *world) waitStopped() {
	for i := 0; i < 50; i++ {
		if _, ok := w.execOK("test -e /home/atacante/.parado"); ok {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	w.t.Fatal("el atacante no paró")
}

// testSetupAccounts (M1, B7): una cuenta que ya existe solo se repara si es
// de copysse; root, las del sistema y el administrador nunca; una ajena no
// se toca, salvo con --adopt (peligro aparte), y nunca si tiene contraseña
// o puede hacerse root.
func testSetupAccounts(t *testing.T, w *world, a *machine) {
	setup := func(stdin string, args ...string) result {
		t.Helper()
		return a.run(stdin, append([]string{"server", "setup", "admin@vps", "--passphrase-stdin", "--json"}, args...)...)
	}
	refused := func(r result, code, what string) {
		t.Helper()
		if r.code != 1 || errCode(r) != code {
			t.Fatalf("%s: %d %s %s", what, r.code, errCode(r), r.stdout)
		}
	}
	if r := setup(adminPass+"\n", "--user", "root"); r.code != 2 {
		t.Fatalf("root: %d %s", r.code, r.stdout)
	}
	refused(setup(adminPass+"\n", "--user", "daemon", "--name", "x", "--accept", "server_setup"), "unsafe_user", "daemon")
	refused(setup(adminPass+"\n", "--user", "admin", "--name", "x", "--accept", "server_setup"), "unsafe_user", "admin@vps")
	r := a.run(adminPass+"\n", "server", "setup", "vpsadm", "--user", "admin", "--name", "x", "--passphrase-stdin",
		"--accept", "server_setup", "--json")
	refused(r, "unsafe_user", "vpsadm (SUDO_USER)")
	if !strings.Contains(r.stdout, "propio administrador") {
		t.Fatalf("el administrador por el alias: %s", r.stdout)
	}
	testForeignAccount(t, w, a, setup, refused)
	testMarkedUnsafe(t, w, a, setup, refused)
	testMarkedRepair(t, w, setup)
}

// account es lo que hay de una cuenta del servidor (para ver que no se tocó).
func (w *world) account(u string) string {
	return w.exec("grep '^" + u + ":' /etc/passwd /etc/shadow; id -nG " + u + "; ls -A /home/" + u)
}

func testForeignAccount(t *testing.T, w *world, a *machine, setup func(string, ...string) result,
	refused func(result, string, string)) {
	w.exec("adduser -D ajena")
	before := w.account("ajena")
	r := setup(adminPass+"\n", "--user", "ajena", "--name", "ajena", "--accept", "server_setup")
	refused(r, "foreign_user", "ajena")
	if !strings.Contains(r.stdout, "--adopt") || w.account("ajena") != before {
		t.Fatalf("la ajena se tocó o no se explica: %s", r.stdout)
	}
	r = setup(adminPass+"\n", "--user", "ajena", "--name", "ajena", "--adopt", "--accept", "server_setup", "-y")
	if r.code != 3 || !strings.Contains(r.stdout, `"id":"adopt_user","danger":true`) {
		t.Fatalf("--adopt sin --accept adopt_user: %d %s", r.code, r.stdout)
	}
	d := expect(t, setup(adminPass+"\n"+spacePass+"\n", "--user", "ajena", "--name", "ajena", "--adopt",
		"--accept", "server_setup,adopt_user"), 0, "adoptar")
	if d["user_adopted"] != true || d["key_added"] != true || d["registered"] != true {
		t.Fatalf("adoptar: %v", d)
	}
	if g := w.exec("awk -F: '$1==\"ajena\"{print $5}' /etc/passwd"); strings.TrimSpace(g) != "copysse" {
		t.Fatalf("la adoptada no quedó marcada: %q", g)
	}
	expect(t, a.run("", "server", "rm", "ajena", "-y", "--json"), 0, "rm ajena")
	// Con contraseña o en un grupo que da root: nunca, ni con --adopt.
	w.exec("adduser -D conclave && echo 'conclave:clave-de-prueba' | chpasswd")
	w.exec("(addgroup docker 2>/dev/null || true) && adduser -D dock && addgroup dock docker")
	for _, u := range []string{"conclave", "dock"} {
		before := w.account(u)
		refused(setup(adminPass+"\n", "--user", u, "--name", u, "--adopt", "--accept", "server_setup,adopt_user"), "unsafe_user", u)
		if after := w.account(u); after != before {
			t.Fatalf("%s se tocó:\n%s\n%s", u, before, after)
		}
	}
}

// testMarkedRepair: la cuenta de copysse se repara (sale de docker, disk,
// kmem, shadow y staff) con cada forma de actuar como el usuario: su (el
// contenedor), y runuser y setpriv de util-linux si se pueden instalar.
func testMarkedRepair(t *testing.T, w *world, setup func(string, ...string) result) {
	repair := func(what string) {
		t.Helper()
		w.exec("for g in docker disk kmem shadow staff; do addgroup $g 2>/dev/null; addgroup copysse $g; done")
		d := expect(t, setup(adminPass+"\n", "--name", "vps", "--accept", "server_setup"), 0, what)
		if left := w.rootGroupsLeft("copysse"); len(left) != 0 || d["sudo"] != false {
			t.Fatalf("%s: sigue en un grupo que da root: %v %v", what, left, d)
		}
	}
	repair("reparar con su")
	if _, ok := w.execOK("apk add --no-cache runuser setpriv >/dev/null 2>&1"); !ok {
		t.Log("sin apk (¿sin red?): no se prueban runuser ni setpriv de util-linux")
		return
	}
	repair("reparar con runuser")
	ru := strings.TrimSpace(w.exec("command -v runuser"))
	w.exec("mv " + ru + " " + ru + ".off")
	defer w.exec("mv " + ru + ".off " + ru)
	repair("reparar con setpriv")
}
