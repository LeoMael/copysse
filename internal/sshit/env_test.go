//go:build sshit

package sshit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	image     = "lscr.io/linuxserver/openssh-server:latest"
	adminPass = "admin-pass-prueba"
	spacePass = "frase-del-espacio-123"
	lockWait  = time.Second
	quitIdle  = time.Second
	version   = "v0.4.0"
)

// world es el contenedor, el binario y la configuración de ssh compartida.
type world struct {
	t       *testing.T
	root    string
	name    string // contenedor
	port    int
	bin     string // copysse
	binDir  string // ssh envuelto y claude falso
	sshLog  string // argv y entorno de cada ssh (para buscar secretos)
	admin   string // llave del administrador (privada)
	machine map[string]*machine
}

// machine es un HOME local que simula un equipo.
type machine struct {
	w    *world
	name string
	home string
}

func newWorld(t *testing.T) *world {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("las pruebas sshit necesitan un sistema Unix")
	}
	if _, err := exec.LookPath("podman"); err != nil {
		t.Skip("sin podman: las pruebas con servidor se saltan")
	}
	root, err := os.MkdirTemp("", "cps-")
	must(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	w := &world{t: t, root: root, machine: map[string]*machine{}, sshLog: filepath.Join(root, "ssh.log")}
	w.binDir = filepath.Join(root, "bin")
	must(t, os.MkdirAll(w.binDir, 0o700))
	must(t, os.MkdirAll(w.tmp(), 0o700))
	t.Cleanup(func() { w.noTemp("al terminar") })
	w.build()
	w.admin = w.keygen("admin")
	w.start()
	w.sshWrapper()
	w.fakeTools()
	return w
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (w *world) build() {
	w.bin = filepath.Join(w.binDir, "copysse")
	// El candado ocupado espera 1 s en vez de 15 y --stop, 1 s sin
	// actividad en vez de 20 (solo este binario de prueba). Sin cgo: el
	// mismo binario corre en el contenedor (Alpine) tras --install-copysse.
	cmd := exec.Command("go", "build", "-ldflags", "-X copysse/internal/compose.lockWait="+lockWait.String()+
		" -X copysse/internal/compose.quitIdle="+quitIdle.String()+" -X main.Version="+version, "-o", w.bin, "copysse/cmd/copysse")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		w.t.Fatalf("compilar copysse: %v\n%s", err, out)
	}
}

func (w *world) keygen(name string) string {
	p := filepath.Join(w.root, name)
	out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", name, "-f", p).CombinedOutput()
	if err != nil {
		w.t.Fatalf("ssh-keygen: %v %s", err, out)
	}
	return p
}

func freePort(t *testing.T) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	must(t, err)
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// start arranca el contenedor. La imagen corre sshd como el usuario normal
// (solo deja entrar a ese usuario), así que se arranca otro sshd como root
// en el 2223, que es el que se publica: así entran el administrador y el
// usuario dedicado que crea `server setup`.
func (w *world) start() {
	if exec.Command("podman", "image", "exists", image).Run() != nil {
		if out, err := exec.Command("podman", "pull", image).CombinedOutput(); err != nil {
			w.t.Skipf("sin la imagen %s (%v): las pruebas con servidor se saltan\n%s", image, err, out)
		}
	}
	w.port = freePort(w.t)
	w.name = fmt.Sprintf("copysse-sshit-%d", os.Getpid())
	pub, err := os.ReadFile(w.admin + ".pub")
	must(w.t, err)
	args := []string{"run", "-d", "--rm", "--name", w.name, "-e", "PUID=1000", "-e", "PGID=1000",
		"-e", "USER_NAME=admin", "-e", "SUDO_ACCESS=true", "-e", "USER_PASSWORD=" + adminPass,
		"-e", "PUBLIC_KEY=" + strings.TrimSpace(string(pub)), "-p", fmt.Sprintf("127.0.0.1:%d:2223", w.port), image}
	if out, err := exec.Command("podman", args...).CombinedOutput(); err != nil {
		w.t.Skipf("no se pudo arrancar el contenedor: %v\n%s", err, out)
	}
	w.t.Cleanup(func() { _ = exec.Command("podman", "rm", "-f", w.name).Run() })
	w.waitFile("/config/ssh_host_keys/ssh_host_ed25519_key")
	w.waitFile("/config/sshd/sshd_config")
	w.exec("apk add --no-cache tmux git >/dev/null 2>&1 || true")
	out, err := exec.Command("podman", "exec", "-d", w.name, "/usr/sbin/sshd.pam", "-D", "-e", "-f", "/config/sshd/sshd_config",
		"-o", "Port=2223", "-o", "PasswordAuthentication=yes",
		"-o", "PerSourcePenalties=no", "-o", "PidFile=/run/sshd-root.pid", "-h", "/config/ssh_host_keys/ssh_host_ed25519_key").CombinedOutput()
	if err != nil {
		w.t.Fatalf("sshd como root: %v %s", err, out)
	}
	w.knownHosts()
}

func (w *world) waitFile(p string) {
	for i := 0; i < 60; i++ {
		if exec.Command("podman", "exec", w.name, "test", "-f", p).Run() == nil {
			return
		}
		time.Sleep(time.Second)
	}
	w.t.Fatalf("el contenedor no creó %s", p)
}

// knownHosts guarda la huella real del servidor: ssh la comprueba siempre
// (StrictHostKeyChecking=yes); copysse nunca la acepta por su cuenta.
func (w *world) knownHosts() {
	for i := 0; i < 30; i++ {
		out, err := exec.Command("ssh-keyscan", "-p", fmt.Sprint(w.port), "127.0.0.1").Output()
		if err == nil && len(out) > 0 {
			must(w.t, os.WriteFile(filepath.Join(w.root, "known_hosts"), out, 0o600))
			return
		}
		time.Sleep(time.Second)
	}
	w.t.Fatal("ssh-keyscan no respondió")
}

// sshWrapper es el ssh del sistema con la configuración de la prueba (ssh
// lee ~/.ssh del usuario real, no de $HOME). Anota argv y entorno.
func (w *world) sshWrapper() {
	// vpsadm es el mismo servidor con el administrador en el alias (sin
	// usuario en el destino): así solo el servidor sabe quién es.
	cfg := fmt.Sprintf("Host vps vpsadm\n  HostName 127.0.0.1\n  Port %d\n  UserKnownHostsFile %s\n  StrictHostKeyChecking yes\n"+
		"  LogLevel ERROR\nHost vpsadm\n  User admin\n", w.port, filepath.Join(w.root, "known_hosts"))
	must(w.t, os.WriteFile(filepath.Join(w.root, "ssh_config"), []byte(cfg), 0o600))
	script := fmt.Sprintf("#!/bin/sh\nprintf 'ARGV %%s\\n' \"$*\" >> %q\nenv | sed 's/^/ENV /' >> %q\n"+
		"exec /usr/bin/ssh -F %q -i \"$HOME/.ssh/id_ed25519\" \"$@\"\n", w.sshLog, w.sshLog, filepath.Join(w.root, "ssh_config"))
	must(w.t, os.WriteFile(filepath.Join(w.binDir, "ssh"), []byte(script), 0o700))
}

// fakeTools pone un claude y un codex falsos aquí (y en el servidor): dicen
// su versión y, al reanudar, si encuentran la conversación.
func (w *world) fakeTools() {
	claude := "#!/bin/sh\nif [ \"$1\" = --version ]; then echo '2.1.332 (Claude Code)'; exit 0; fi\n" +
		"if [ \"$1\" = --resume ]; then f=$(ls \"${CLAUDE_CONFIG_DIR:-$HOME/.claude}\"/projects/*/\"$2\".jsonl 2>/dev/null | head -n 1)\n" +
		"  [ -n \"$f\" ] && echo \"reanudada $2 en $(pwd)\" && exit 0; echo \"no está $2\"; exit 1; fi\nexit 0\n"
	codex := "#!/bin/sh\n[ \"$1\" = --version ] && echo 'codex-cli 0.172.0'\nexit 0\n"
	must(w.t, os.WriteFile(filepath.Join(w.binDir, "claude"), []byte(claude), 0o700))
	must(w.t, os.WriteFile(filepath.Join(w.binDir, "codex"), []byte(codex), 0o700))
	w.exec("printf '%s' " + shq(claude) + " > /usr/local/bin/claude && chmod 755 /usr/local/bin/claude")
}

// exec ejecuta una orden como root dentro del contenedor.
func (w *world) exec(cmd string) string {
	out, err := exec.Command("podman", "exec", w.name, "sh", "-c", cmd).CombinedOutput()
	if err != nil {
		w.t.Fatalf("en el contenedor %q: %v\n%s", cmd, err, out)
	}
	return string(out)
}

// execOK es exec sin fallar: devuelve si salió con 0.
func (w *world) execOK(cmd string) (string, bool) {
	out, err := exec.Command("podman", "exec", w.name, "sh", "-c", cmd).CombinedOutput()
	return string(out), err == nil
}

func shq(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// newMachine crea un equipo con su HOME y la llave con la que entra en el
// servidor (ssh la usa como ~/.ssh/id_ed25519).
func (w *world) newMachine(name, key string) *machine {
	m := &machine{w: w, name: name, home: filepath.Join(w.root, name)}
	must(w.t, os.MkdirAll(filepath.Join(m.home, ".ssh"), 0o700))
	must(w.t, os.MkdirAll(m.dir(), 0o755))
	for _, ext := range []string{"", ".pub"} {
		data, err := os.ReadFile(key + ext)
		must(w.t, err)
		must(w.t, os.WriteFile(filepath.Join(m.home, ".ssh", "id_ed25519"+ext), data, 0o600))
	}
	w.machine[name] = m
	return m
}

// result es lo que dejó una orden de copysse.
type result struct {
	code   int
	stdout string
	stderr string
	obj    map[string]any
}

// run ejecuta copysse en este equipo, con stdin y un entorno limpio.
func (m *machine) run(stdin string, args ...string) result {
	m.w.t.Helper()
	cmd := exec.Command(m.w.bin, args...)
	cmd.Dir = m.dir()
	cmd.Env = m.env()
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	r := result{stdout: out.String(), stderr: errb.String()}
	if ee, ok := err.(*exec.ExitError); ok {
		r.code = ee.ExitCode()
	} else if err != nil {
		m.w.t.Fatal(err)
	}
	_ = json.Unmarshal(out.Bytes(), &r.obj)
	return r
}

func (m *machine) env() []string {
	return []string{"HOME=" + m.home, "XDG_CONFIG_HOME=" + filepath.Join(m.home, ".config"),
		"XDG_STATE_HOME=" + filepath.Join(m.home, ".state"), "XDG_RUNTIME_DIR=" + filepath.Join(m.home, "r"),
		"TMPDIR=" + m.w.tmp(), "PATH=" + m.w.binDir + ":/usr/bin:/bin", "LANG=C.UTF-8", "GIT_CONFIG_NOSYSTEM=1"}
}

// tmp es la carpeta temporal de todos los equipos.
func (w *world) tmp() string { return filepath.Join(w.root, "tmp") }

// noTemp falla si copysse dejó algo en la carpeta temporal.
func (w *world) noTemp(what string) {
	w.t.Helper()
	ents, err := os.ReadDir(w.tmp())
	must(w.t, err)
	for _, e := range ents {
		w.t.Errorf("%s: quedó %s en la carpeta temporal", what, e.Name())
	}
}

// dir es la carpeta del proyecto de este equipo.
func (m *machine) dir() string { return filepath.Join(m.home, "proyectos", "web") }
