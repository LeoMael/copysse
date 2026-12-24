//go:build sshit

package sshit

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

const hubDir = "/home/copysse/.copysse-hub"

// TestServer recorre los criterios de aceptación de la fase 1 (§11), las
// pruebas obligatorias de las cuentas (§13.8) y el grupo de la fase 2 (§4 y
// §14) contra un servidor de verdad.
// Las subpruebas van en orden: cada una parte de lo que dejó la anterior.
func TestServer(t *testing.T) {
	w := newWorld(t)
	a := w.newMachine("A", w.admin)
	bKey := w.keygen("equipoB")
	pub, err := os.ReadFile(bKey + ".pub")
	must(t, err)
	w.exec("printf '%s\\n' " + shq(strings.TrimSpace(string(pub))) + " >> /config/.ssh/authorized_keys")
	b := w.newMachine("B", bKey)

	// Los ayudantes (w.t) fallan en la subprueba que los llama: si una no
	// acaba, las siguientes corren igual.
	step := func(name string, fn func(*testing.T)) {
		t.Run(name, func(sub *testing.T) {
			w.t = sub
			defer func() { w.t = t }()
			fn(sub)
		})
	}
	step("setup", func(t *testing.T) { testSetup(t, w, a, b) })
	step("setup_race", func(t *testing.T) { testSetupRace(t, w, a) })
	step("setup_limits", func(t *testing.T) { testSetupLimits(t, w) })
	step("setup_accounts", func(t *testing.T) { testSetupAccounts(t, w, a) })
	step("check", func(t *testing.T) { testCheck(t, w, a) })
	step("push_pull_resume", func(t *testing.T) { testPushPull(t, w, a, b) })
	step("opaque_and_perms", func(t *testing.T) { testOpaque(t, w) })
	step("concurrent_push_forks", func(t *testing.T) { testConcurrent(t, a, b) })
	step("kill_mid_commit", func(t *testing.T) { testKill(t, w, a, b) })
	step("older_head", func(t *testing.T) { testOlderHead(t, w, a) })
	step("lock_busy", func(t *testing.T) { testLocked(t, w, a) })
	step("accounts", func(t *testing.T) { testAccounts(t, w, a, b) })
	step("no_passphrase", func(t *testing.T) { testNoPassphrase(t, w, a, b) })
	step("content", func(t *testing.T) { testContent(t, w, a, b) })
	step("team", func(t *testing.T) { testTeam(t, w, a, b) })
	step("handoff", func(t *testing.T) { testHandoff(t, w, a, b) })
	step("workspaces", func(t *testing.T) { testWorkspaces(t, w, a, b) })
	step("sessions", func(t *testing.T) { testSessions(t, w, a, b) })
	step("old_remote", func(t *testing.T) { testOldRemote(t, w, a) })
	step("server_rm", func(t *testing.T) { testRemove(t, a) })
}

func testSetup(t *testing.T, w *world, a, b *machine) {
	r := a.run(adminPass+"\n"+spacePass+"\n", "server", "setup", "admin@vps", "--name", "vps", "--passphrase-stdin", "--json")
	expect(t, r, 3, "setup sin --accept")
	if !strings.Contains(r.stdout, `"id":"server_setup","danger":true`) || !strings.Contains(r.stdout, "sudo -S") {
		t.Fatalf("la vista previa debe mostrar la orden de sudo: %s", r.stdout)
	}
	r = a.run(adminPass+"\n"+spacePass+"\n", "server", "setup", "admin@vps", "--name", "vps", "--passphrase-stdin",
		"--accept", "server_setup", "--json")
	d := expect(t, r, 0, "setup A")
	if d["user_created"] != true || d["sudo"] != false || d["password_locked"] != true || d["target"] != "copysse@vps" {
		t.Fatalf("setup A: %s", r.stdout)
	}
	if strings.Contains(r.stdout+r.stderr, adminPass) {
		t.Fatal("la contraseña de sudo aparece en la salida")
	}
	// El usuario creado: sin contraseña válida, sin sudo y la llave entra.
	if sh := w.exec("awk -F: '$1==\"copysse\"{print $2}' /etc/shadow"); strings.TrimSpace(sh) != "*" {
		t.Fatalf("contraseña del usuario dedicado: %q", sh)
	}
	if out, ok := w.execOK("su copysse -s /bin/sh -c 'sudo -n true'"); ok {
		t.Fatalf("el usuario dedicado puede usar sudo: %s", out)
	}
	if groups := w.exec("id -nG copysse"); strings.Contains(groups, "wheel") || strings.Contains(groups, "sudo") {
		t.Fatalf("grupos: %s", groups)
	}
	// Marcado como de copysse y con la llave limitada (sin reenvíos).
	if gecos := w.exec("awk -F: '$1==\"copysse\"{print $5}' /etc/passwd"); strings.TrimSpace(gecos) != "copysse" {
		t.Fatalf("GECOS: %q", gecos)
	}
	if ak := w.exec("cat /home/copysse/.ssh/authorized_keys"); !strings.HasPrefix(ak, "restrict,pty ssh-ed25519 ") {
		t.Fatalf("authorized_keys: %s", ak)
	}
	// Idempotente, y B se conecta con su propia llave.
	r = a.run(adminPass+"\n", "server", "setup", "admin@vps", "--name", "vps", "--passphrase-stdin", "--accept", "server_setup", "--json")
	if d := expect(t, r, 0, "setup A otra vez"); d["user_created"] != false || d["already_registered"] != true {
		t.Fatalf("setup idempotente: %s", r.stdout)
	}
	r = b.run(adminPass+"\n"+spacePass+"\n", "server", "setup", "admin@vps", "--name", "vps", "--passphrase-stdin",
		"--accept", "server_setup", "--json")
	if d := expect(t, r, 0, "setup B"); d["key_added"] != true {
		t.Fatalf("setup B: %s", r.stdout)
	}
	// Preparar solo conecta: el workspace se crea aparte, y B lo abre con la
	// misma frase.
	if d := expect(t, a.run(spacePass+"\n", "space", "new", "personal", "--encrypted", "--passphrase-stdin", "--json"), 0,
		"space new A"); d["created"] != true {
		t.Fatalf("space new: %v", d)
	}
	expect(t, b.run("otra-frase-distinta-9\n", "space", "open", "personal", "--passphrase-stdin", "--json"), 8, "frase equivocada")
	if d := expect(t, b.run(spacePass+"\n", "space", "open", "personal", "--passphrase-stdin", "--json"), 0, "space open B"); d["opened"] != true {
		t.Fatalf("space open: %v", d)
	}
}

func testCheck(t *testing.T, w *world, a *machine) {
	d := expect(t, a.run("", "server", "check", "--json"), 0, "check")
	for _, c := range list(d, "checks") {
		m := c.(map[string]any)
		if m["id"] == "sudo" && (m["level"] != "ok" || m["danger"] == true) {
			t.Fatalf("el usuario dedicado no debe tener sudo: %v", m)
		}
	}
	// Con el administrador con sudo sin contraseña sale el aviso de peligro.
	// (Con sudo que pide contraseña no se puede saber sin ella; un usuario
	// sin contraseña, como el dedicado, nunca podría usarlo.)
	r := a.run(spacePass+"\n", "server", "add", "adm", "admin@vps", "--hub-dir", "~/.hub-adm", "--passphrase-stdin", "--json")
	expect(t, r, 0, "server add adm")
	w.exec("echo 'admin ALL=(ALL) NOPASSWD: ALL' > /etc/sudoers.d/prueba && chmod 440 /etc/sudoers.d/prueba")
	r = a.run("", "server", "check", "adm", "--json")
	w.exec("rm -f /etc/sudoers.d/prueba")
	if !strings.Contains(r.stdout, `"id":"sudo","level":"warn"`) || !strings.Contains(r.stdout, `"danger":true`) {
		t.Fatalf("check del administrador: %s", r.stdout)
	}
	// Permisos abiertos: check los ve y, con -y, los corrige.
	w.exec("chmod 755 /config/.hub-adm")
	r = a.run("", "server", "check", "adm", "-y", "--json")
	if d := expect(t, r, 0, "check -y"); d["fixed"] != true {
		t.Fatalf("chmod: %s", r.stdout)
	}
	expect(t, a.run("", "server", "rm", "adm", "--purge", "-y", "--json"), 3, "rm --purge sin --accept")
	d = expect(t, a.run("", "server", "rm", "adm", "--purge", "-y", "--accept", "purge", "--json"), 0, "rm adm")
	if d["purged"] != true {
		t.Fatal("purge")
	}
	if _, ok := w.execOK("test -e /config/.hub-adm"); ok {
		t.Fatal("el almacén purgado sigue en el servidor")
	}
}

func testPushPull(t *testing.T, w *world, a, b *machine) {
	cwdA := a.project()
	cwdB := b.project()
	a.newChat(cwdA, chatID, "primer mensaje del proyecto")
	expect(t, a.run("", "push", "--json"), 3, "push sin -y")
	d := expect(t, a.run("", "push", "-y", "--json"), 0, "push A")
	if len(list(d, "pushed")) != 1 {
		t.Fatalf("push A: %v", d)
	}
	d = expect(t, b.run("", "pull", "--list", "--json"), 0, "pull --list B")
	if c := list(d, "chats"); len(c) != 1 || c[0].(map[string]any)["status"] != "server_only" {
		t.Fatalf("pull --list: %v", d)
	}
	d = expect(t, b.run("", "pull", "-y", "--json"), 0, "pull B")
	inst := list(d, "installed")
	if len(inst) != 1 {
		t.Fatalf("pull B: %v", d)
	}
	f := b.sessionFile(chatID)
	data, err := os.ReadFile(f)
	must(t, err)
	if !strings.Contains(string(data), cwdB) || strings.Contains(string(data), cwdA) {
		t.Fatalf("las rutas no se reescribieron a B: %s", data)
	}
	// Reanudar con el claude falso, con la orden que da pull.
	argv := inst[0].(map[string]any)["resume"].([]any)
	cmd := exec.Command(filepath.Join(w.binDir, argv[0].(string)), argv[1].(string), argv[2].(string))
	cmd.Dir, cmd.Env = cwdB, b.env()
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "reanudada "+chatID) {
		t.Fatalf("reanudar: %v %s", err, out)
	}
	if d := expect(t, b.run("", "push", "-y", "--json"), 0, "push B sin cambios"); d["unchanged"].(float64) != 1 {
		t.Fatalf("al día: %v", d)
	}
}

// testOpaque: el servidor no ve títulos ni proyectos, y todo es 0700/0600.
func testOpaque(t *testing.T, w *world) {
	for _, s := range []string{chatTitle, "proyecto-secreto", "primer mensaje", "tokengit", projName + "\""} {
		if out, ok := w.execOK("grep -rl " + shq(s) + " " + hubDir); ok {
			t.Fatalf("%q aparece en el servidor: %s", s, out)
		}
	}
	if out := w.exec("find " + hubDir + " -type f ! -perm 600"); strings.TrimSpace(out) != "" {
		t.Fatalf("archivos sin 0600: %s", out)
	}
	if out := w.exec("find " + hubDir + " -type d ! -perm 700"); strings.TrimSpace(out) != "" {
		t.Fatalf("carpetas sin 0700: %s", out)
	}
	if out := w.exec("ls /tmp /var/tmp"); strings.Contains(out, "copysse") {
		t.Fatalf("algo en /tmp del servidor: %s", out)
	}
}

// testConcurrent: dos subidas a la vez; una avanza y la otra queda como
// rama, sin perder líneas.
func testConcurrent(t *testing.T, a, b *machine) {
	a.appendLine(chatID, "linea-solo-de-A")
	b.appendLine(chatID, "linea-solo-de-B")
	var ra, rb result
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); ra = a.run("", "push", "-y", "--json") }()
	go func() { defer wg.Done(); rb = b.run("", "push", "-y", "--json") }()
	wg.Wait()
	da, db := expect(t, ra, 0, "push A"), expect(t, rb, 0, "push B")
	forks := len(list(da, "forked")) + len(list(db, "forked"))
	if forks != 1 {
		t.Fatalf("se esperaba exactamente una rama:\nA %s\nB %s", ra.stdout, rb.stdout)
	}
	expect(t, a.run("", "pull", "-y", "--json"), 0, "pull A")
	expect(t, b.run("", "pull", "-y", "--json"), 0, "pull B")
	for _, m := range []*machine{a, b} {
		if !m.hasText("linea-solo-de-A") || !m.hasText("linea-solo-de-B") {
			t.Fatalf("%s perdió líneas", m.name)
		}
	}
}

// testKill: matar la subida en distintos momentos deja HEAD coherente.
func testKill(t *testing.T, w *world, a, b *machine) {
	big := strings.Repeat("x", 3<<20)
	for _, delay := range []time.Duration{50, 150, 300, 600, 1200} {
		a.appendLine(chatID, "grande-"+big)
		cmd := exec.Command(w.bin, "push", "-y", "--json")
		cmd.Dir, cmd.Env = a.dir(), a.env()
		must(t, cmd.Start())
		time.Sleep(delay * time.Millisecond)
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		expect(t, b.run("", "pull", "--list", "--json"), 0, "HEAD coherente tras matar la subida")
		w.noTemp("lo que deja un SIGKILL lo barre la orden siguiente")
	}
	for i, sig := range []os.Signal{syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT, syscall.SIGQUIT} {
		cmd := exec.Command(w.bin, "push", "-y", "--json")
		cmd.Dir, cmd.Env = a.dir(), a.env()
		must(t, cmd.Start())
		time.Sleep(time.Duration(50+100*i) * time.Millisecond)
		_ = cmd.Process.Signal(sig)
		_ = cmd.Wait()
		w.noTemp(sig.String())
	}
	w.exec("rm -rf " + hubDir + "/spaces/personal/lock")
	expect(t, a.run("", "push", "-y", "--json"), 0, "push tras los cortes")
	expect(t, b.run("", "pull", "-y", "--json"), 0, "pull tras los cortes")
}

// testOlderHead: un HEAD más antiguo que el visto es el código 8.
func testOlderHead(t *testing.T, w *world, a *machine) {
	sp := hubDir + "/spaces/personal"
	head := w.exec("cat " + sp + "/HEAD")
	rev := strings.Fields(head)[0]
	w.exec("cd " + sp + " && p=$((" + rev + " - 1)) && printf '%s %s\\n' $p $(sha256sum index/$p.age | cut -d' ' -f1) > HEAD")
	r := a.run("", "pull", "--list", "--json")
	if r.code != 8 || errCode(r) != "integrity" {
		t.Fatalf("HEAD antiguo: %d %s", r.code, r.stdout)
	}
	w.exec("printf '%s' " + shq(head) + " > " + sp + "/HEAD")
	expect(t, a.run("", "pull", "--list", "--json"), 0, "HEAD restaurado")
}

// testLocked: con el candado ocupado más de la espera (aquí 1 s; en el
// binario normal, 15 s), el código 7.
func testLocked(t *testing.T, w *world, a *machine) {
	sp := hubDir + "/spaces/personal"
	w.exec("mkdir " + sp + "/lock && echo \"otro 1 $(date +%s) commit\" > " + sp + "/lock/owner")
	a.appendLine(chatID, "con candado")
	start := time.Now()
	r := a.run("", "push", "-y", "--json")
	if took := time.Since(start); r.code != 7 || errCode(r) != "busy" || took < lockWait || took > 14*time.Second {
		t.Fatalf("candado: %d en %s: %s", r.code, took, r.stdout)
	}
	w.exec("rm -rf " + sp + "/lock")
	expect(t, a.run("", "push", "-y", "--json"), 0, "push sin candado")
}
