//go:build sshit

package sshit

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestConnect (v0.5.0, bloque A): conectar con contraseña contra un sshd de
// verdad, la huella de un servidor nuevo, «no volver a pedir la contraseña»,
// el último usado, desconectar y olvidar.
func TestConnect(t *testing.T) {
	w := newWorld(t)
	known := filepath.Join(w.root, "known_nuevo")
	// ssh sin llaves y con la comprobación de huella normal (preguntar).
	cfg := fmt.Sprintf("Host nuevo\n  HostName 127.0.0.1\n  User admin\n  Port %d\n  UserKnownHostsFile %s\n  GlobalKnownHostsFile /dev/null\n"+
		"  IdentityFile none\n  IdentityAgent none\n", w.port, known)
	must(t, os.WriteFile(filepath.Join(w.root, "ssh_config"), []byte(cfg), 0o600))
	script := fmt.Sprintf("#!/bin/sh\nprintf 'ARGV %%s\\n' \"$*\" >> %q\nenv | sed 's/^/ENV /' >> %q\nexec /usr/bin/ssh -F %q \"$@\"\n",
		w.sshLog, w.sshLog, filepath.Join(w.root, "ssh_config"))
	must(t, os.WriteFile(filepath.Join(w.binDir, "ssh"), []byte(script), 0o700))
	m := &machine{w: w, name: "nuevo", home: filepath.Join(w.root, "nuevo")}
	must(t, os.MkdirAll(m.dir(), 0o755))
	must(t, os.MkdirAll(filepath.Join(m.home, "r"), 0o700))
	t.Cleanup(func() { m.run("", "server", "disconnect", "--json") })

	r := m.run(adminPass+"\n", "server", "add", "vps", "nuevo", "--password-stdin", "--json")
	expect(t, r, 5, "huella nueva")
	hk, _ := r.obj["data"].(map[string]any)["host_key"].(map[string]any)
	print, _ := hk["fingerprint"].(string)
	real, err := exec.Command("sh", "-c", "ssh-keyscan -t ed25519 -p "+fmt.Sprint(w.port)+" 127.0.0.1 2>/dev/null | ssh-keygen -lf - | cut -d' ' -f2").Output()
	must(t, err)
	if r.obj["error"].(map[string]any)["code"] != "host_key_unknown" || print == "" || print != strings.TrimSpace(string(real)) {
		t.Fatalf("huella: %s (de verdad %s)", r.stdout, real)
	}
	if _, err := os.Stat(known); err == nil {
		t.Fatal("la huella se guardó sin aceptarla")
	}
	r = m.run("mala\n", "server", "add", "vps", "nuevo", "--password-stdin", "--host-key", print, "--json")
	expect(t, r, 5, "contraseña mala")
	if r.obj["error"].(map[string]any)["code"] != "wrong_password" {
		t.Fatalf("contraseña mala: %s", r.stdout)
	}
	r = m.run("", "server", "add", "vps", "nuevo", "--json")
	expect(t, r, 5, "sin contraseña")
	if r.obj["error"].(map[string]any)["code"] != "needs_password" {
		t.Fatalf("sin contraseña: %s", r.stdout)
	}
	d := expect(t, m.run(adminPass+"\n", "server", "add", "vps", "nuevo", "--password-stdin", "--json"), 0, "conectar")
	if d["auth"] != "password" || d["connection"] != "connected" || d["last_used"] != true || d["space"] != "" {
		t.Fatalf("conectar: %v", d)
	}
	if out, ok := w.execOK("ls -d /config/.copysse-hub"); ok {
		t.Fatalf("conectar creó algo en el servidor: %s", out)
	}
	// Con la conexión abierta, la orden siguiente no pide nada.
	expect(t, m.run("", "server", "check", "--json"), 0, "check por la misma conexión")
	d = expect(t, m.run("", "server", "disconnect", "--json"), 0, "desconectar")
	if d["was_connected"] != true {
		t.Fatalf("desconectar: %v", d)
	}
	r = m.run("", "server", "use", "vps", "--json")
	expect(t, r, 5, "tras desconectar pide la contraseña")

	d = expect(t, m.run(adminPass+"\n", "server", "install-key", "vps", "--password-stdin", "-y", "--json"), 0, "install-key")
	if d["key_created"] != true || d["key_added"] != true || d["restricted"] != true || d["verified"] != true {
		t.Fatalf("install-key: %v", d)
	}
	ak := w.exec("cat /config/.ssh/authorized_keys")
	if lines := strings.Split(strings.TrimSpace(ak), "\n"); len(lines) != 2 || !strings.HasPrefix(lines[1], "restrict,pty ssh-ed25519 ") {
		t.Fatalf("authorized_keys: %s", ak)
	}
	expect(t, m.run("", "server", "disconnect", "vps", "--json"), 0, "desconectar otra vez")
	d = expect(t, m.run("", "server", "use", "vps", "--json"), 0, "ya entra con la llave")
	if d["connection"] != "connected" {
		t.Fatalf("use: %v", d)
	}
	d = expect(t, m.run("", "server", "install-key", "vps", "-y", "--json"), 0, "install-key otra vez")
	if d["key_added"] != false || d["key_created"] != false {
		t.Fatalf("idempotente: %v", d)
	}
	log, err := os.ReadFile(w.sshLog)
	must(t, err)
	if strings.Contains(string(log), adminPass) {
		t.Fatal("la contraseña aparece en argv o en el entorno de ssh")
	}
	d = expect(t, m.run("", "server", "forget", "vps", "-y", "--json"), 0, "forget")
	if d["disconnected"] != true || d["keys"] != "kept" {
		t.Fatalf("forget: %v", d)
	}
	w.noTemp("conectar")
}
