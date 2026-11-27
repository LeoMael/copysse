package handoff

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Regresiones de la prueba real en el VPS (fase 3): la limpieza no deja
// carpetas vacías que no estaban antes ni el socket de tmux sin servidor.

// TestCleanLeavesNoEmptyDirs: mirar (WorkExists, Sweep, List) no crea
// ~/copysse-work ni <almacén>/handoffs; borrar la última carpeta de trabajo
// quita ~/copysse-work, y la purga quita la carpeta que contenía una
// carpeta borrada si queda vacía (~/.claude/projects), pero no la de un
// archivo suelto (sessions/) ni una que no queda vacía.
func TestCleanLeavesNoEmptyDirs(t *testing.T) {
	home := t.TempDir()
	s := Space{Home: home}
	hub := filepath.Join(home, ".copysse-hub")
	mustMkdir(t, hub)
	if s.WorkExists("web-abcdef") || s.Sweep("", time.Hour) != nil {
		t.Fatal("mirar falló")
	}
	if list, err := s.List(""); err != nil || len(list) != 0 {
		t.Fatalf("list: %v %v", list, err)
	}
	for _, p := range []string{filepath.Join(home, domain.WorkRoot), filepath.Join(hub, stateDir)} {
		if _, err := os.Lstat(p); err == nil {
			t.Fatalf("mirar creó %s", p)
		}
	}
	for _, w := range []string{"web-abcdef", "api-123456"} {
		if _, err := s.MakeWork(w, false); err != nil {
			t.Fatal(err)
		}
	}
	mustDo(t, s.RemoveWork("web-abcdef"))
	if _, err := os.Lstat(filepath.Join(home, domain.WorkRoot)); err != nil {
		t.Fatal("quitó ~/copysse-work con otra carpeta de trabajo dentro")
	}
	mustDo(t, s.RemoveWork("api-123456"))
	if _, err := os.Lstat(filepath.Join(home, domain.WorkRoot)); err == nil {
		t.Fatal("~/copysse-work vacía se quedó")
	}
	if _, err := s.MakeWork("web-abcdef", true); err != nil {
		t.Fatalf("crear otra vez tras quitar la raíz: %v", err)
	}
	purgeTidy(t, s, home)
}

func purgeTidy(t *testing.T, s Space, home string) {
	claude := filepath.Join(home, ".claude")
	proj := filepath.Join(claude, "projects", "-home-copysse-copysse-work-web-abcdef")
	other := filepath.Join(claude, "file-history", "otra")
	pid := filepath.Join(claude, "sessions", "1.json")
	for _, d := range []string{proj, other, filepath.Join(claude, "file-history", "mia")} {
		mustMkdir(t, d)
	}
	mustDo(t, os.WriteFile(filepath.Join(proj, "x.jsonl"), []byte("{}\n"), 0o600), os.MkdirAll(filepath.Dir(pid), 0o700),
		os.WriteFile(pid, []byte("{}"), 0o600))
	_, err := s.Purge(claude, app.SessionPurge{Paths: []string{proj, filepath.Join(claude, "file-history", "mia"), pid}})
	mustDo(t, err)
	if _, err := os.Lstat(filepath.Join(claude, "projects")); err == nil {
		t.Fatal("~/.claude/projects vacía se quedó")
	}
	for _, keep := range []string{other, filepath.Join(claude, "sessions"), claude} {
		if _, err := os.Lstat(keep); err != nil {
			t.Fatalf("se quitó %s", keep)
		}
	}
}

// TestRemoveStaleSocket: un socket sin nadie que escuche se borra; uno con
// su servidor vivo, no.
func TestRemoveStaleSocket(t *testing.T) {
	dir, err := os.MkdirTemp("", "cps") // corto: un socket no admite rutas largas
	mustDo(t, err)
	defer os.RemoveAll(dir)
	live := filepath.Join(dir, "vivo")
	l, err := net.Listen("unix", live)
	if err != nil {
		t.Skip("sin sockets unix:", err)
	}
	defer l.Close()
	stale := filepath.Join(dir, "viejo")
	ul, err := net.ListenUnix("unix", &net.UnixAddr{Name: stale, Net: "unix"})
	mustDo(t, err)
	ul.SetUnlinkOnClose(false)
	mustDo(t, ul.Close())
	removeStaleSocket(live)
	removeStaleSocket(stale)
	if _, err := os.Lstat(live); err != nil {
		t.Fatal("borró el socket de un servidor vivo")
	}
	if _, err := os.Lstat(stale); err == nil {
		t.Fatal("el socket sin servidor se quedó")
	}
}

// TestTmuxKillLastLeavesNoSocket: con un tmux de verdad, cerrar la última
// sesión de -L copysse no deja el socket; con otra viva, sí.
func TestTmuxKillLastLeavesNoSocket(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("sin tmux")
	}
	dir, err := os.MkdirTemp("", "cpt")
	mustDo(t, err)
	defer os.RemoveAll(dir)
	t.Setenv("TMUX_TMPDIR", dir)
	ctx, tm := context.Background(), Tmux{}
	for _, n := range []string{"copysse-prueba-aaaaaa", "copysse-prueba-bbbbbb"} {
		mustDo(t, tm.Start(ctx, n, dir, []string{"/bin/sleep", "30"}))
	}
	sock := socketPath(domain.TmuxSocket)
	mustDo(t, tm.Kill(ctx, "copysse-prueba-aaaaaa"))
	if _, err := os.Lstat(sock); err != nil {
		t.Fatalf("con otra sesión viva, el socket %s no está: %v", sock, err)
	}
	mustDo(t, tm.Kill(ctx, "copysse-prueba-bbbbbb"))
	if _, err := os.Lstat(sock); err == nil {
		t.Fatalf("tras la última sesión, el socket %s se quedó", sock)
	}
}

func mustMkdir(t *testing.T, d string) {
	t.Helper()
	mustDo(t, os.MkdirAll(d, 0o700))
}

func mustDo(t *testing.T, errs ...error) {
	t.Helper()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
}
