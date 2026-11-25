//go:build sshit

package sshit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	deliveryPass = "frase-de-entrega-456"
	credDir      = hubDir + "/spaces/personal/credenciales"
)

// testAccounts son las pruebas obligatorias de §13.8.
func testAccounts(t *testing.T, w *world, a, b *machine) {
	r := a.run(token()+"\n", "auth", "token", "install")
	if r.code != 0 {
		t.Fatalf("auth token install: %s %s", r.stdout, r.stderr)
	}
	var outputs []string
	keep := func(r result) result { outputs = append(outputs, r.stdout, r.stderr); return r }

	// --team con cuenta es un error de uso.
	r = keep(a.run("", "push", "--account", "--team", "acme", "--json"))
	if r.code != 2 || errCode(r) != "usage" {
		t.Fatalf("--account --team: %d %s", r.code, r.stdout)
	}
	// Sin --accept: código 3 con la vista previa y la confirmación de peligro.
	r = keep(a.run(deliveryPass+"\n", "push", "--account", "--passphrase-stdin", "--json"))
	if r.code != 3 || !strings.Contains(r.stdout, `"id":"account_share","danger":true`) {
		t.Fatalf("push --account sin --accept: %s", r.stdout)
	}
	d := expect(t, keep(a.run(deliveryPass+"\n", "push", "--account", "--passphrase-stdin", "--accept", "account_share", "--json")), 0, "push --account")
	deliv := d["delivery"].(map[string]any)["id"].(string)
	if n := strings.Count(w.exec("ls "+credDir), ".age"); n != 1 {
		t.Fatalf("entregas en el servidor: %d", n)
	}
	// Una frase de entrega incorrecta no revela nada y la entrega sigue allí.
	r = keep(b.run("frase-incorrecta-000\n", "pull", "--account", "--passphrase-stdin", "--accept", "account_share", "--json"))
	if r.code != 8 || errCode(r) != "wrong_passphrase" {
		t.Fatalf("frase incorrecta: %d %s", r.code, r.stdout)
	}
	if !strings.HasSuffix(strings.TrimSpace(w.exec("ls "+credDir)), ".age") {
		t.Fatal("la entrega debe volver a su sitio tras una frase incorrecta")
	}
	// La buena instala la sesión y la entrega desaparece del servidor.
	d = expect(t, keep(b.run(deliveryPass+"\n", "pull", "--account", "--passphrase-stdin", "--accept", "account_share", "-y", "--json")), 0, "pull --account")
	if d["installed_in"] != "default" {
		t.Fatalf("pull --account: %v", d)
	}
	if out := strings.TrimSpace(w.exec("ls -A " + credDir)); out != "" {
		t.Fatalf("la entrega consumida sigue en el servidor: %q", out)
	}
	if !fileHas(t, b.home, token()) {
		t.Fatal("la llave no se instaló en B")
	}
	r = keep(b.run(deliveryPass+"\n", "pull", "--account", "--passphrase-stdin", "--accept", "account_share", "--json"))
	if r.code != 1 || errCode(r) != "delivery_gone" {
		t.Fatalf("una entrega usada no se baja dos veces: %s", r.stdout)
	}
	testExpired(t, w, a, b, keep)
	testKeep(t, w, a, b, keep)
	// El registro de entregas no lleva secretos.
	r = keep(a.run("", "server", "ls", "--accounts", "--json"))
	if c := list(expect(t, r, 0, "server ls --accounts"), "accounts"); len(c) < 3 || !strings.Contains(r.stdout, deliv) {
		t.Fatalf("registro: %s", r.stdout)
	}
	noSecret(t, w, outputs)
}

// testExpired: una entrega caducada se borra del servidor y no se baja.
func testExpired(t *testing.T, w *world, a, b *machine, keep func(result) result) {
	expect(t, keep(a.run(deliveryPass+"\n", "push", "--account", "--ttl", "1h", "--passphrase-stdin", "--accept", "account_share", "--json")), 0, "push --ttl")
	// El servidor solo sabe la caducidad por el nombre: se adelanta el reloj
	// cambiándole el nombre a una fecha pasada.
	w.exec("cd " + credDir + " && for f in *.age; do mv \"$f\" \"1000-${f#*-}\"; done")
	r := keep(b.run(deliveryPass+"\n", "pull", "--account", "--passphrase-stdin", "--accept", "account_share", "--json"))
	if r.code != 1 || errCode(r) != "delivery_gone" {
		t.Fatalf("entrega caducada: %d %s", r.code, r.stdout)
	}
	if out := strings.TrimSpace(w.exec("ls -A " + credDir)); out != "" {
		t.Fatalf("la caducada debería haberse borrado: %q", out)
	}
}

// testKeep: --keep pide su confirmación de peligro y sirve para varios equipos.
func testKeep(t *testing.T, w *world, a, b *machine, keep func(result) result) {
	r := keep(a.run(deliveryPass+"\n", "push", "--account", "--keep", "--passphrase-stdin", "--accept", "account_share", "--json"))
	if r.code != 3 || !strings.Contains(r.stdout, "keep_delivery") {
		t.Fatalf("--keep sin aceptar: %s", r.stdout)
	}
	expect(t, keep(a.run(deliveryPass+"\n", "push", "--account", "--keep", "--passphrase-stdin", "--accept", "account_share,keep_delivery", "--json")), 0, "push --keep")
	for i := 0; i < 2; i++ {
		expect(t, keep(b.run(deliveryPass+"\n", "pull", "--account", "--passphrase-stdin", "--accept", "account_share", "-y", "--json")), 0, "pull --keep")
	}
	if !strings.Contains(w.exec("ls "+credDir), ".age") {
		t.Fatal("con --keep la entrega sigue en el servidor")
	}
}

// noSecret: el token de prueba no aparece en el servidor, en los registros
// (argv y entorno de cada ssh) ni en ninguna salida --json.
func noSecret(t *testing.T, w *world, outputs []string) {
	if out, ok := w.execOK("grep -rl " + shq(testToken) + " /home/copysse /config /tmp"); ok {
		t.Fatalf("el token aparece en el servidor: %s", out)
	}
	logs, err := os.ReadFile(w.sshLog)
	must(t, err)
	if strings.Contains(string(logs), testToken) || strings.Contains(string(logs), deliveryPass) ||
		strings.Contains(string(logs), spacePass) || strings.Contains(string(logs), adminPass) {
		t.Fatal("un secreto aparece en argv o en el entorno de ssh")
	}
	for _, o := range outputs {
		if strings.Contains(o, testToken) || strings.Contains(o, deliveryPass) {
			t.Fatalf("un secreto aparece en la salida: %s", o)
		}
	}
	for _, m := range w.machine {
		if fileHas(t, filepath.Join(m.home, ".config", "copysse", "hub"), testToken) {
			t.Fatalf("%s guarda el token en el estado del servidor", m.name)
		}
	}
}

func fileHas(t *testing.T, root, s string) bool {
	found := false
	_ = filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
		if err == nil && fi.Mode().IsRegular() {
			if data, rerr := os.ReadFile(p); rerr == nil && strings.Contains(string(data), s) {
				found = true
			}
		}
		return nil
	})
	return found
}

func testRemove(t *testing.T, a *machine) {
	d := expect(t, a.run("", "server", "rm", "vps", "-y", "--json"), 0, "server rm")
	if d["local_keys_removed"].(float64) != 1 {
		t.Fatalf("server rm: %v", d)
	}
	if d := expect(t, a.run("", "server", "ls", "--json"), 0, "server ls"); len(list(d, "servers")) != 0 {
		t.Fatalf("server ls tras rm: %v", d)
	}
}
