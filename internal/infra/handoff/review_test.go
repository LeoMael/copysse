package handoff

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/infra/scratch"
)

// Pruebas de regresión de la revisión independiente de la corrección de la
// auditoría de la fase 3 (docs/AUDITORIA_FASE3.md: B-4, B-5, B-7 y B4).

// TestSweepKeepsLiveScratch (B-4): la carpeta temporal de una orden que
// sigue en marcha se toca cada poco y Sweep no la barre aunque lo de dentro
// lleve más de una hora sin cambios; cuando la orden termina, desaparece.
func TestSweepKeepsLiveScratch(t *testing.T) {
	s := Space{Home: t.TempDir(), touch: 10 * time.Millisecond}
	dir, done, err := s.Scratch("", "h-20261124-1830-aaaa")
	if err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * time.Hour)
	part := filepath.Join(dir, "back")
	outer := scratch.Outer(dir)
	mustAll(t, os.WriteFile(part, []byte("foto"), 0o600), os.Chtimes(part, old, old), os.Chtimes(dir, old, old), os.Chtimes(outer, old, old))
	touched := func() bool { fi, err := os.Stat(outer); return err == nil && time.Since(fi.ModTime()) < time.Hour }
	deadline := time.Now().Add(5 * time.Second)
	for !touched() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if err := s.Sweep("", time.Hour); err != nil {
		t.Fatal(err)
	}
	if !fileExists(part) {
		t.Fatal("Sweep borró la carpeta temporal de una orden en marcha")
	}
	done()
	done()
	if fileExists(outer) {
		t.Fatal("la carpeta temporal sigue tras terminar")
	}
}

// TestSweepOrphanToken (B-7): una llave sin estado de más de una hora (de un
// accept que murió entre la llave y el estado) se barre; la de un traspaso
// con estado, o una reciente, no.
func TestSweepOrphanToken(t *testing.T) {
	s := Space{Home: t.TempDir()}
	dir, err := s.states("")
	if err != nil {
		t.Fatal(err)
	}
	const orphan, live, fresh = "h-20261124-1830-aaaa", "h-20261124-1830-bbbb", "h-20261124-1830-cccc"
	old := time.Now().Add(-2 * time.Hour)
	for _, id := range []string{orphan, live, fresh} {
		mustAll(t, os.WriteFile(filepath.Join(dir, id+".token"), []byte("llave"), 0o600))
	}
	mustAll(t, os.WriteFile(filepath.Join(dir, live+".json"), []byte("{}"), 0o600),
		os.Chtimes(filepath.Join(dir, orphan+".token"), old, old), os.Chtimes(filepath.Join(dir, live+".token"), old, old))
	if err := s.Sweep("", time.Hour); err != nil {
		t.Fatal(err)
	}
	if fileExists(filepath.Join(dir, orphan+".token")) {
		t.Fatal("queda la llave sin estado")
	}
	if !fileExists(filepath.Join(dir, live+".token")) || !fileExists(filepath.Join(dir, fresh+".token")) {
		t.Fatal("se barrió la llave de un traspaso con estado o una reciente")
	}
}

// TestPurgeLinkedHistory (B-5): un history.jsonl que es un enlace (dotfiles)
// no se toca ni hace fallar la limpieza: se devuelve como aviso, y lo demás
// se borra igual.
func TestPurgeLinkedHistory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("enlaces")
	}
	home := t.TempDir()
	dots := filepath.Join(t.TempDir(), "history.jsonl")
	body := `{"project":"/w/web"}` + "\n"
	hist, chat := filepath.Join(home, "history.jsonl"), filepath.Join(home, "projects", "w", "x.jsonl")
	mustAll(t, os.WriteFile(dots, []byte(body), 0o600), os.Symlink(dots, hist), os.MkdirAll(filepath.Dir(chat), 0o700),
		os.WriteFile(chat, []byte("x"), 0o600))
	p := app.SessionPurge{Paths: []string{filepath.Dir(chat)},
		Lines: []app.PurgeLines{{Path: hist, Key: []string{"project"}, Values: []string{"/w/web"}}}}
	skipped, err := (Space{Home: home}).Purge(home, p)
	if err != nil || len(skipped) != 1 || skipped[0] != hist {
		t.Fatalf("history enlazado: %v %v", skipped, err)
	}
	if b, _ := os.ReadFile(dots); string(b) != body || fileExists(chat) {
		t.Fatalf("se tocó el destino del enlace (%q) o no se borró lo demás", b)
	}
}

// TestPurgeMatchNoLinks (B4): los restos por id se borran por nombre en su
// carpeta (solo los que coinciden), y nada tras una carpeta que es un
// enlace: se devuelve como aviso.
func TestPurgeMatchNoLinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("enlaces")
	}
	home := t.TempDir()
	todos, outside := filepath.Join(home, "todos"), t.TempDir()
	mustAll(t, os.MkdirAll(todos, 0o700), os.WriteFile(filepath.Join(todos, "abc-agent-1.json"), []byte("t"), 0o600),
		os.WriteFile(filepath.Join(todos, "abcd-agent-1.json"), []byte("t"), 0o600),
		os.WriteFile(filepath.Join(outside, "abc.txt"), []byte("ajeno"), 0o600),
		os.Symlink(outside, filepath.Join(home, "debug")))
	p := app.SessionPurge{Paths: []string{filepath.Join(home, "debug", "abc.txt"), filepath.Join(home, "session-env", "abc")},
		Match: []app.PurgeMatch{{Dir: todos, Prefix: "abc-", Suffix: ".json"}, {Dir: filepath.Join(home, "debug"), Prefix: "abc"}}}
	skipped, err := (Space{Home: home}).Purge(home, p)
	if err != nil || len(skipped) != 2 {
		t.Fatalf("purge: %v %v", skipped, err)
	}
	if fileExists(filepath.Join(todos, "abc-agent-1.json")) || !fileExists(filepath.Join(todos, "abcd-agent-1.json")) {
		t.Fatal("todos: no se borró el de la conversación o se borró el de otra")
	}
	if !fileExists(filepath.Join(outside, "abc.txt")) {
		t.Fatal("siguió el enlace de debug/")
	}
	if _, err := (Space{Home: home}).Purge(home, app.SessionPurge{Match: []app.PurgeMatch{{Dir: todos, Prefix: "../x"}}}); err == nil {
		t.Fatal("un nombre con / no se rechaza")
	}
}

// Lo que deja una orden muerta (con su candado libre) se barre enseguida, sin
// esperar a que lleve una hora sin cambios.
func TestSweepDeadScratch(t *testing.T) {
	s := Space{Home: t.TempDir()}
	dir, done, err := s.Scratch("", "accept")
	if err != nil {
		t.Fatal(err)
	}
	outer := scratch.Outer(dir)
	mustAll(t, os.WriteFile(filepath.Join(dir, "token"), []byte("llave"), 0o600), s.Sweep("", time.Hour))
	if !fileExists(dir) {
		t.Fatal("Sweep borró la de una orden en marcha")
	}
	dead := filepath.Join(filepath.Dir(outer), "in-h-20261124-1830-aaaa-7")
	mustAll(t, os.MkdirAll(filepath.Join(dead, "d"), 0o700), os.WriteFile(filepath.Join(dead, "d", "token"), []byte("llave"), 0o600),
		os.WriteFile(filepath.Join(dead, ".copysse-scratch"), []byte("copysse: carpeta temporal "+filepath.Base(dead)+"\n"), 0o600),
		os.WriteFile(filepath.Join(dead, ".copysse-lock"), nil, 0o600))
	// Lo que solo se parece no se toca, por antiguo que sea.
	old := time.Now().Add(-48 * time.Hour)
	var mine []string
	for _, name := range []string{"in-accept-notas", "in-copia-1", "in-1", "in-accept-01"} {
		p := filepath.Join(filepath.Dir(outer), name)
		mustAll(t, os.Mkdir(p, 0o700), os.WriteFile(filepath.Join(p, "x"), nil, 0o600), os.Chtimes(filepath.Join(p, "x"), old, old), os.Chtimes(p, old, old))
		mine = append(mine, p)
	}
	mustAll(t, s.Sweep("", time.Hour))
	if fileExists(dead) {
		t.Fatal("la de una orden muerta sigue")
	}
	for _, p := range mine {
		if !fileExists(p) {
			t.Errorf("se borró %s", p)
		}
	}
	done()
}
