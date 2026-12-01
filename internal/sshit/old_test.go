//go:build sshit

package sshit

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const userBin = "/home/copysse/.local/bin/copysse"

// oldBin compila el copysse de la revisión rev (git archive, en una carpeta
// nueva), diciendo que es la versión version. "" si la revisión no está (un
// clon sin etiquetas) o no compila.
func (w *world) oldBin(rev, version string) string {
	src, bin := filepath.Join(w.root, "src-"+rev), filepath.Join(w.root, "old-"+rev, "copysse")
	if _, err := os.Stat(bin); err == nil {
		return bin
	}
	must(w.t, os.MkdirAll(src, 0o700))
	root, err := filepath.Abs("../..")
	must(w.t, err)
	sh := exec.Command("sh", "-c", `git -C "$1" archive "$2" | tar -xf - -C "$3"`, "sh", root, rev, src)
	if out, err := sh.CombinedOutput(); err != nil || !fileExists(filepath.Join(src, "go.mod")) {
		w.t.Logf("sin la revisión %s: %v %s", rev, err, out)
		return ""
	}
	cmd := exec.Command("go", "build", "-ldflags", "-X main.Version="+version, "-o", bin, "./cmd/copysse")
	cmd.Dir, cmd.Env = src, append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		w.t.Logf("no compila %s: %v\n%s", rev, err, out)
		return ""
	}
	return bin
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// runWith es run con otro binario de copysse.
func (m *machine) runWith(bin, stdin string, args ...string) result {
	saved := m.w.bin
	m.w.bin = bin
	defer func() { m.w.bin = saved }()
	return m.run(stdin, args...)
}

// testNoPassphrase: la cuenta sin frase de entrega, también con un copysse
// v0.3.1 por medio: no la puede instalar, lo dice, no la consume, y aunque
// escriba el índice la entrega sigue valiendo.
func testNoPassphrase(t *testing.T, w *world, a, b *machine) {
	w.exec("rm -f " + credDir + "/*")
	accept := []string{"--accept", "account_share,no_delivery_passphrase", "--json"}
	r := a.run("", "push", "--account", "--no-delivery-passphrase", "--accept", "account_share", "--json")
	if r.code != 3 || !strings.Contains(r.stdout, `"id":"no_delivery_passphrase","danger":true`) {
		t.Fatalf("sin aceptar lo que se pierde: %d %s", r.code, r.stdout)
	}
	r = a.run("", "push", "--account", "--no-delivery-passphrase", "--team", "acme", "--json")
	if r.code != 2 {
		t.Fatalf("a un grupo: %d %s", r.code, r.stdout)
	}
	d := expect(t, a.run("", append([]string{"push", "--account", "--no-delivery-passphrase"}, accept...)...), 0, "push sin frase")
	deliv := d["delivery"].(map[string]any)
	id := deliv["id"].(string)
	if deliv["passphrase"] != false {
		t.Fatalf("push: %v", d)
	}
	if out, ok := w.execOK("grep -rl " + shq(testToken) + " /home/copysse"); ok {
		t.Fatalf("el token aparece en el servidor: %s", out)
	}
	if old := w.oldBin("v0.3.1", "v0.3.1"); old != "" {
		r = b.runWith(old, deliveryPass+"\n", "pull", "--account", "--passphrase-stdin", "--accept", "account_share", "-y", "--json")
		if r.code == 0 || !strings.Contains(r.stdout, "usa copysse >= v0.4.0") || strings.Contains(r.stdout, testToken) {
			t.Fatalf("v0.3.1: %d %s", r.code, r.stdout)
		}
		if out := strings.TrimSpace(w.exec("ls " + credDir)); !strings.HasSuffix(out, ".age") {
			t.Fatalf("v0.3.1 la consumió: %q", out)
		}
		b.appendLine(chatID, "escrito por v0.3.1")
		if r = b.runWith(old, "", "push", chatID, "-y", "--json"); r.code != 0 {
			t.Fatalf("push de v0.3.1: %d %s", r.code, r.stdout)
		}
	} else {
		t.Log("sin v0.3.1: se salta la prueba con un copysse antiguo")
	}
	// M1: sin pedirlo así, por su id y aceptando que no se puede comprobar, no.
	all := "account_share,unverified_delivery"
	for _, args := range [][]string{{"--accept", all}, {"--delivery", id, "--accept", all}, {"--no-delivery-passphrase", "--accept", all}} {
		if r = b.run("", append([]string{"pull", "--account", "-y", "--json"}, args...)...); r.code != 2 {
			t.Fatalf("%v: %d %s", args, r.code, r.stdout)
		}
	}
	named := []string{"pull", "--account", "--delivery", id, "--no-delivery-passphrase", "-y", "--json"}
	if r = b.run(deliveryPass+"\n", append(named, "--passphrase-stdin", "--accept", all)...); r.code != 2 {
		t.Fatalf("con una frase que se ignoraría: %d %s", r.code, r.stdout)
	}
	r = b.run("", append(named, "--accept", "account_share")...)
	if r.code != 3 || !strings.Contains(r.stdout, `"id":"unverified_delivery","danger":true`) {
		t.Fatalf("sin aceptar que no se puede comprobar: %d %s", r.code, r.stdout)
	}
	expect(t, b.run("", append(named, "--accept", all)...), 0, "pull sin frase")
	if out := strings.TrimSpace(w.exec("ls -A " + credDir)); out != "" {
		t.Fatalf("la usada sigue: %q", out)
	}
	// Borrar una entrega: su objeto y su línea.
	d = expect(t, a.run("", append([]string{"push", "--account", "--no-delivery-passphrase"}, accept...)...), 0, "otra")
	id2 := d["delivery"].(map[string]any)["id"].(string)
	expect(t, b.run("", "server", "account", "rm", id2, "--server", "vps", "--json"), 3, "rm sin -y")
	expect(t, b.run("", "server", "account", "rm", id2, "--server", "vps", "-y", "--json"), 0, "rm")
	r = a.run("", "server", "account", "ls", "--server", "vps", "--json")
	if strings.Contains(r.stdout, id2) || !strings.Contains(r.stdout, id) || strings.TrimSpace(w.exec("ls -A "+credDir)) != "" {
		t.Fatalf("tras borrar: %s", r.stdout)
	}
	if r = a.run("", "server", "account", "rm", id2, "--server", "vps", "-y", "--json"); r.code != 2 {
		t.Fatalf("la que no existe: %d %s", r.code, r.stdout)
	}
}

// putRemote deja bin como copysse del servidor.
func (w *world) putRemote(bin string) {
	out, err := exec.Command("podman", "cp", bin, w.name+":"+userBin).CombinedOutput()
	if err != nil {
		w.t.Fatalf("podman cp: %v %s", err, out)
	}
	w.exec("chown copysse " + userBin + " && chmod 700 " + userBin)
}

// testOldRemote: un copysse antiguo en el servidor. Con las correcciones de la
// auditoría, aviso; sin ellas, aunque diga que es la v0.3.1, se rechaza; y
// --install-copysse lo actualiza dejando su copia.
func testOldRemote(t *testing.T, w *world, a *machine) {
	p := filepath.Join(a.home, "proyectos", "app")
	dry := func() result { return a.runIn(p, "", "handoff", "vps", "--auth", "none", "--dry-run", "--json") }
	// La primera compilación con traspasos, anterior a la auditoría.
	if unsafe := w.oldBin("7a6048d", "v0.3.1"); unsafe != "" {
		w.putRemote(unsafe)
		r := dry()
		if r.code != 6 || !strings.Contains(r.stdout, "le faltan correcciones") {
			t.Fatalf("anterior a la auditoría: %d %s", r.code, r.stdout)
		}
	} else {
		t.Log("sin 7a6048d: se salta")
	}
	old := w.oldBin("v0.3.1", "v0.3.1")
	if old == "" {
		t.Skip("sin v0.3.1")
	}
	w.putRemote(old)
	if r := dry(); r.code != 0 || !strings.Contains(r.stdout, `"code":"copysse_outdated"`) {
		t.Fatalf("v0.3.1: %d %s", r.code, r.stdout)
	}
	d := expect(t, a.run("", "server", "sessions", "--server", "vps", "--json"), 0, "sessions con v0.3.1")
	if d["missing"] != "old_copysse" {
		t.Fatalf("sessions con v0.3.1: %v", d)
	}
	d = expect(t, a.run("", "server", "check", "vps", "--json"), 0, "check")
	if c := d["copysse"].(map[string]any); c["state"] != "outdated" || c["outdated"] != true || c["version"] != "v0.3.1" || c["here"] != version {
		t.Fatalf("check: %v", c)
	}
	expect(t, a.run("", "server", "check", "vps", "--install-copysse", "--json"), 3, "actualizar sin -y")
	d = expect(t, a.run("", "server", "check", "vps", "--install-copysse", "-y", "--json"), 0, "actualizar")
	if c := d["copysse"].(map[string]any); c["state"] != "current" || d["installed"] != userBin {
		t.Fatalf("actualizado: %v", d)
	}
	if out := w.exec(userBin + ".prev version"); !strings.Contains(out, "v0.3.1") {
		t.Fatalf("la copia del de antes: %s", out)
	}
	d = expect(t, a.run("", "server", "check", "vps", "--install-copysse", "--json"), 0, "ya está al día")
	if d["installed"] != nil {
		t.Fatalf("no hacía falta: %v", d)
	}
	user, _ := d["user"].(map[string]any)
	if user["name"] != "copysse" || user["dedicated"] != true || user["can_root"] != false || d["tmux"] == "" {
		t.Fatalf("estado: %v", d)
	}
}
