//go:build sshit

package sshit

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// testSetupLimits (R1, R3, R5): lo que hace el usuario no puede llenar ni
// colgar a root; un sudo que no responde claro cuenta como sudo; y dos
// preparaciones a la vez no pierden ninguna llave. Usa la cuenta atacante
// de setup_race, con los scripts directamente como root.
func testSetupLimits(t *testing.T, w *world) {
	w.copyScripts()
	// El tope de tiempo (60 s) baja a 3 s en una copia del script.
	w.exec("sed 's/^USER_TIMEOUT=.*/USER_TIMEOUT=3/' /root/setup.sh > /root/setup-rapido.sh")
	run := func(what, userScript, want string) {
		t.Helper()
		start := time.Now()
		out := w.exec(fmt.Sprintf(`sh -c "$(cat /root/setup-rapido.sh)" setup provision atacante .copysse-hub `+
			`'ssh-ed25519 AAAAC3NzaPRUEBA copysse' 0 %s 2>/dev/null; echo "código $?"`, shq(userScript)))
		if took := time.Since(start); !strings.Contains(out, want) || took > 15*time.Second {
			t.Fatalf("%s: %s en %v:\n%s", what, want, took, out)
		}
	}
	run("salida sin fin", "yes key_added=1", "código 35")
	run("salida abierta por otro proceso", `sleep 30 & cat >/dev/null; printf 'key_added=1\n'`, "código 0")
	run("no termina", "sleep 30", "código 35")
	// R3: con sudoers roto (como con LDAP o SSSD caídos) sudo no responde
	// claro: cuenta como sudo, y la cuenta no recibe la llave.
	w.exec("echo 'esto no es sudoers' > /etc/sudoers.d/roto && chmod 440 /etc/sudoers.d/roto")
	out := w.exec(provisionCmd("atacante", ".copysse-hub") + ` 2>/dev/null; echo "código $?"`)
	w.exec("rm -f /etc/sudoers.d/roto")
	if !strings.Contains(out, "código 34") {
		t.Fatalf("sudo sin respuesta clara: %s", out)
	}
	// R5: dos preparaciones a la vez, con dos llaves nuevas cada vez.
	race := `P() { sh -c "$(cat /root/setup.sh)" setup provision atacante .copysse-hub "ssh-ed25519 AAAAC3NzaR$1 copysse" 0 ` +
		`"$(cat /root/setup_user.sh)" >/dev/null 2>&1 || echo "falló $1: $?"; }
for i in 1 2 3 4 5 6 7 8 9 10; do P A$i & P B$i & wait; done
for i in 1 2 3 4 5 6 7 8 9 10; do for k in A B; do
	grep -q "AAAAC3NzaR$k$i " /home/atacante/.ssh/authorized_keys || echo "perdida $k$i"
done; done`
	if out := strings.TrimSpace(w.exec(race)); out != "" {
		t.Fatalf("dos preparaciones a la vez:\n%s", out)
	}
	if left := w.exec("ls -A /home/atacante /home/atacante/.ssh"); strings.Contains(left, "lock") || strings.Contains(left, ".tmp") {
		t.Fatalf("quedó el candado o un temporal: %s", left)
	}
}

// testMarkedUnsafe (R2, R4): la marca no sustituye a las comprobaciones
// (el usuario puede ponérsela con chfn). Una cuenta marcada con contraseña
// no se toca; una que, sin los grupos, sigue pudiendo hacerse root (una
// regla de sudo que la nombra, su grupo principal) no recibe la llave ni se
// registra; y una ajena que falla al adoptarla queda sin marcar.
func testMarkedUnsafe(t *testing.T, w *world, a *machine, setup func(string, ...string) result,
	refused func(result, string, string)) {
	w.exec("adduser -D marcada && usermod -c copysse marcada && echo 'marcada:clave-de-prueba' | chpasswd")
	before := w.account("marcada")
	refused(setup(adminPass+"\n", "--user", "marcada", "--name", "marcada", "--accept", "server_setup"), "unsafe_user", "marcada")
	if w.account("marcada") != before {
		t.Fatal("la marcada con contraseña se tocó")
	}
	w.exec("adduser -D consudo && usermod -c copysse consudo && " +
		"echo 'consudo ALL=(ALL) NOPASSWD: ALL' > /etc/sudoers.d/consudo && chmod 440 /etc/sudoers.d/consudo")
	w.exec("adduser -D prim && usermod -g docker -c copysse prim")
	for _, u := range []string{"consudo", "prim"} {
		r := setup(adminPass+"\n", "--user", u, "--name", u, "--accept", "server_setup")
		refused(r, "unsafe_user", u)
		if !strings.Contains(r.stdout, "sigue pudiendo hacerse root") || !strings.Contains(r.stdout, "no se ha registrado") {
			t.Fatalf("%s: %s", u, r.stdout)
		}
		if _, ok := w.execOK("test -e /home/" + u + "/.ssh/authorized_keys"); ok {
			t.Fatalf("%s recibió la llave", u)
		}
	}
	w.exec("rm -f /etc/sudoers.d/consudo")
	if r := a.run("", "server", "ls", "--json"); strings.Contains(r.stdout, "consudo") || strings.Contains(r.stdout, `"prim"`) {
		t.Fatalf("se registró: %s", r.stdout)
	}
	w.exec("adduser -D rota && ln -s /root /home/rota/.ssh")
	r := setup(adminPass+"\n", "--user", "rota", "--name", "rota", "--adopt", "--accept", "server_setup,adopt_user")
	if r.code != 1 || !strings.Contains(r.stdout, "enlaces simbólicos") {
		t.Fatalf("adoptar rota: %d %s", r.code, r.stdout)
	}
	if g := strings.TrimSpace(w.exec("awk -F: '$1==\"rota\"{print $5}' /etc/passwd")); g == "copysse" {
		t.Fatal("la adopción falló y la cuenta quedó marcada")
	}
}

// rootGroupsLeft son los grupos de setup.sh que le quedan a u.
func (w *world) rootGroupsLeft(u string) []string {
	var left []string
	for _, g := range strings.Fields(w.exec("id -nG " + u)) {
		if slices.Contains([]string{"docker", "disk", "kmem", "shadow", "staff", "wheel", "sudo"}, g) {
			left = append(left, g)
		}
	}
	return left
}
