//go:build sshit

package sshit

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"copysse/internal/compose"
	"copysse/internal/desktop"
	"copysse/internal/infra/askpass"
)

// TestMain: el ssh de TestLongSession lanza este mismo binario para pedir la
// contraseña, como hace con la app.
func TestMain(m *testing.M) {
	if code, ok := askpass.Main(os.Args, os.Getenv, os.Stdout); ok {
		os.Exit(code)
	}
	os.Exit(m.Run())
}

// finals recibe el final de cada operación de la app: "" si acabó bien.
type finals chan string

func (f finals) Emit(name string, payload any) {
	switch p := payload.(type) {
	case desktop.DoneEvent:
		f <- ""
	case desktop.ErrorEvent:
		f <- fmt.Sprintf("%s: %+v", name, p.Lines)
	}
}

type noDialogs struct{ desktop.Dialogs }

// usage es lo que tiene en marcha un proceso.
type usage struct {
	routines, fds, ssh, sockets int
	heap                        uint64
}

func (u usage) String() string {
	return fmt.Sprintf("gorutinas %d, descriptores %d, ssh %d, sockets %d, memoria %d KB", u.routines, u.fds, u.ssh, u.sockets, u.heap>>10)
}

func (w *world) usage(runDir string) usage {
	runtime.GC()
	runtime.GC()
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	fds, _ := os.ReadDir("/proc/self/fd")
	u := usage{routines: runtime.NumGoroutine(), fds: len(fds), ssh: len(w.sshAlive()), heap: ms.HeapAlloc}
	_ = filepath.WalkDir(runDir, func(_ string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			u.sockets++
		}
		return nil
	})
	return u
}

// sshAlive son los ssh vivos de esta prueba, también los que ya no son hijos
// suyos (una conexión maestra se queda sola). Una conexión maestra cambia su
// título y conserva la ruta de su socket.
func (w *world) sshAlive() []string {
	var out []string
	all, _ := filepath.Glob("/proc/[0-9]*/cmdline")
	for _, p := range all {
		b, err := os.ReadFile(p)
		if cmd := strings.ReplaceAll(string(b), "\x00", " "); err == nil && strings.Contains(cmd, w.root) && strings.HasPrefix(filepath.Base(cmd), "ssh") ||
			err == nil && strings.HasPrefix(cmd, "ssh: "+w.root) {
			out = append(out, filepath.Base(filepath.Dir(p))+" "+cmd)
		}
	}
	return out
}

// TestLongSession es la app abierta mucho rato: conecta con contraseña,
// mira el resumen y desconecta una y otra vez, con contraseñas malas y
// conexiones canceladas a medias. No crece nada y, al cerrarla con una
// conexión abierta, no queda ningún ssh ni ningún socket.
func TestLongSession(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("cuenta procesos con /proc")
	}
	w := newWorld(t)
	cfg := fmt.Sprintf("Host nuevo\n  HostName 127.0.0.1\n  User admin\n  Port %d\n  UserKnownHostsFile %s\n  GlobalKnownHostsFile /dev/null\n"+
		"  StrictHostKeyChecking yes\n  IdentityFile none\n  IdentityAgent none\n", w.port, filepath.Join(w.root, "known_hosts"))
	must(t, os.WriteFile(filepath.Join(w.root, "ssh_config"), []byte(cfg), 0o600))
	must(t, os.WriteFile(filepath.Join(w.binDir, "ssh"), fmt.Appendf(nil, "#!/bin/sh\nexec /usr/bin/ssh -F %q \"$@\"\n",
		filepath.Join(w.root, "ssh_config")), 0o700))
	m := &machine{w: w, name: "app", home: filepath.Join(w.root, "app")}
	run := filepath.Join(m.home, "r")
	must(t, os.MkdirAll(m.dir(), 0o755))
	must(t, os.MkdirAll(run, 0o700))
	for _, kv := range m.env() {
		k, v, _ := strings.Cut(kv, "=")
		t.Setenv(k, v)
	}

	g, err := compose.New(compose.Options{Version: version, Batch: true, SSHPersist: 30 * time.Minute})
	must(t, err)
	ev := make(finals, 16)
	api, err := desktop.New(desktop.FromGraph(g, ev, noDialogs{}))
	must(t, err)
	connect := func(pass string) string {
		t.Helper()
		id, err := api.StartServerConnect(desktop.ServerConnectReq{Name: "vps", Target: "nuevo"}, pass)
		must(t, err)
		return id
	}
	end := func() string {
		t.Helper()
		select {
		case e := <-ev:
			return e
		case <-time.After(time.Minute):
			t.Fatal("la operación no termina")
			return ""
		}
	}
	cycle := func(i int) {
		t.Helper()
		if i%4 == 1 {
			connect("mala")
			if end() == "" {
				t.Fatal("entró con una contraseña mala")
			}
		}
		if i%4 == 3 { // cancelada a medias, cada vez en un momento distinto
			id := connect(adminPass)
			time.Sleep(time.Duration(i*15%400) * time.Millisecond)
			must(t, api.Cancel(id))
			end()
			must(t, api.ServerDisconnect("vps"))
		}
		connect(adminPass)
		if e := end(); e != "" {
			t.Fatalf("vuelta %d: %s", i, e)
		}
		if _, err := api.ServerSummary("vps"); err != nil {
			t.Fatalf("resumen %d: %v", i, err)
		}
		if n := len(w.sshAlive()); n != 1 {
			t.Fatalf("vuelta %d: %d conexiones abiertas, y debía haber una: %q", i, n, w.sshAlive())
		}
		must(t, api.ServerDisconnect("vps"))
	}
	settle := func(max usage) (u usage) {
		for stop := time.Now().Add(10 * time.Second); time.Now().Before(stop); time.Sleep(50 * time.Millisecond) {
			if u = w.usage(run); u.routines <= max.routines && u.fds <= max.fds && u.ssh <= max.ssh && u.sockets <= max.sockets {
				break
			}
		}
		return u
	}

	for i := range 4 { // la primera vuelta crea lo que se queda
		cycle(i)
	}
	time.Sleep(time.Second)
	base := w.usage(run)
	base.ssh = 0
	for i := range 40 {
		cycle(i)
	}
	now := settle(base)
	t.Logf("antes:   %v\ndespués: %v", base, now)
	if now.routines > base.routines || now.fds > base.fds || now.ssh > 0 || now.sockets > base.sockets {
		t.Errorf("quedan cosas de más; ssh: %q", w.sshAlive())
	}
	if now.heap > base.heap+2<<20 {
		t.Errorf("la memoria crece: %d KB más en 40 vueltas", (now.heap-base.heap)>>10)
	}

	connect(adminPass)
	if e := end(); e != "" {
		t.Fatal(e)
	}
	if !desktop.Shutdown(api) {
		t.Error("al cerrar queda una operación")
	}
	g.Close()
	if u := settle(usage{routines: base.routines, fds: base.fds}); u.ssh > 0 {
		t.Errorf("al cerrar la app sigue vivo: %q", w.sshAlive())
	}
}
