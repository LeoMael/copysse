package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
)

// manageEnv deja una conversación de Claude con texto hostil.
func manageEnv(t *testing.T) (home, log string) {
	t.Helper()
	home = sessEnv(t)
	repo := filepath.Join(home, "src", "repo")
	mustMkdir(t, repo)
	writeSessionFile(t, filepath.Join(home, ".claude"), repo, `titulo \u001b[31mrojo`)
	t.Chdir(repo)
	return home, filepath.Join(home, ".claude", "projects", encodeDir(repo), sessID+".jsonl")
}

func dataOf(t *testing.T, obj map[string]any) map[string]any {
	t.Helper()
	d, ok := obj["data"].(map[string]any)
	if !ok || obj["ok"] != true {
		t.Fatalf("%v", obj)
	}
	return d
}

func errorCode(obj map[string]any) any {
	e, _ := obj["error"].(map[string]any)
	return e["code"]
}

// first es el primer objeto de la lista key de d.
func first(t *testing.T, d map[string]any, key string) map[string]any {
	t.Helper()
	l, _ := d[key].([]any)
	if len(l) == 0 {
		t.Fatalf("%s vacío en %v", key, d)
	}
	return l[0].(map[string]any)
}

// El JSON de las órdenes de conversaciones, con el contrato que lee el
// equipo que pregunta por ssh.
func TestSessionManageJSON(t *testing.T) {
	home, log := manageEnv(t)
	code, obj, _ := jsonRun(t, "", "session", "list", "--json")
	d := dataOf(t, obj)
	s := first(t, d, "sessions")
	for _, k := range []string{"tool", "account", "id", "title", "project", "last_used", "created", "size", "messages", "state"} {
		if _, ok := s[k]; !ok {
			t.Errorf("falta %s en %v", k, s)
		}
	}
	proj := s["project"].(map[string]any)
	if code != 0 || s["id"] != sessID || s["tool"] != "claude" || s["state"] != "idle" || s["messages"] != float64(1) || proj["name"] != "repo" ||
		s["title"] != "titulo ?[31mrojo" || d["processes"] == nil {
		t.Errorf("%d %v", code, d)
	}
	if _, has := s["open"]; has {
		t.Errorf("open sin estar abierta: %v", s)
	}
	mustMkdir(t, filepath.Join(home, ".claude", "sessions"))
	pid := filepath.Join(home, ".claude", "sessions", fmt.Sprint(os.Getpid())+".json")
	if err := os.WriteFile(pid, []byte(fmt.Sprintf(`{"pid":%d,"sessionId":%q,"cwd":"/x"}`, os.Getpid(), sessID)), 0o600); err != nil {
		t.Fatal(err)
	}
	code, obj, _ = jsonRun(t, "", "session", "list", "--all", "--all-accounts", "--open", "--json")
	if s := first(t, dataOf(t, obj), "sessions"); code != 0 || s["state"] != "open" || s["open"].(map[string]any)["cwd"] != "/x" {
		t.Errorf("%d %v", code, s)
	}
	if code, obj, _ := jsonRun(t, "", "session", "rm", sessID, "-y", "--json"); code != 1 || errorCode(obj) != "chat_open" {
		t.Errorf("rm de una abierta: %d %v", code, obj)
	}
	if err := os.Remove(pid); err != nil {
		t.Fatal(err)
	}
	_, obj, _ = jsonRun(t, "", "session", "info", sessID[:8], "--json")
	if d := dataOf(t, obj); d["log"] != log || first(t, d, "files")["path"] != log || d["versions"].([]any)[0] != "2.1.0" || d["branch"] != "" {
		t.Errorf("%v", d)
	}
	_, obj, _ = jsonRun(t, "", "session", "show", sessID, "--json")
	d = dataOf(t, obj)
	if m := first(t, d, "messages"); m["n"] != float64(1) || m["kind"] != "text" || m["text"] != "hola" || m["role"] != "user" || d["total"] != float64(1) || d["more"] != false {
		t.Errorf("%v", d)
	}
}

func TestSessionTrashFlow(t *testing.T) {
	home, log := manageEnv(t)
	code, obj, _ := jsonRun(t, "", "session", "rm", sessID, "--json")
	if code != 3 || obj["preview"].(map[string]any)["kind"] != "session_rm" || first(t, obj, "confirm")["id"] != domain.ConfirmSessionRm {
		t.Fatalf("%d %v", code, obj)
	}
	_, obj, _ = jsonRun(t, "", "session", "rm", sessID, "--dry-run", "--json")
	if d := dataOf(t, obj); d["dry_run"] != true || first(t, d, "sessions")["id"] != sessID {
		t.Errorf("%v", d)
	}
	if _, err := os.Stat(log); err != nil {
		t.Fatal(err)
	}
	_, obj, _ = jsonRun(t, "", "session", "rm", sessID, "-y", "--json")
	moved := first(t, dataOf(t, obj), "moved")
	if _, err := os.Stat(log); err == nil || moved["session"] != sessID {
		t.Fatalf("%v", moved)
	}
	trash := filepath.Join(home, ".config", "copysse", "trash")
	if fi, err := os.Stat(trash); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("%v %v", fi, err)
	}
	_, obj, _ = jsonRun(t, "", "session", "trash", "list", "--json")
	if e := first(t, dataOf(t, obj), "entries"); e["id"] != moved["id"] || e["expires_at"] == "" {
		t.Errorf("%v", e)
	}
	if code, obj, _ := jsonRun(t, "", "session", "trash", "empty", "-y", "--json"); code != 3 || first(t, obj, "confirm")["danger"] != true {
		t.Errorf("empty con -y: %d %v", code, obj)
	}
	if err := os.WriteFile(log, []byte("otra cosa\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, obj, _ = jsonRun(t, "", "session", "trash", "list", "--json")
	if e := first(t, dataOf(t, obj), "entries"); e["state"] != "conflict" || e["conflicts"] == nil {
		t.Errorf("%v", e)
	}
	if code, obj, _ := jsonRun(t, "", "session", "trash", "restore", moved["id"].(string), "--json"); code != 1 || errorCode(obj) != "trash_conflict" {
		t.Errorf("%d %v", code, obj)
	}
	_, obj, _ = jsonRun(t, "", "session", "trash", "restore", moved["id"].(string), "--partial", "--json")
	if d := dataOf(t, obj); len(d["aside"].([]any)) != 1 {
		t.Errorf("%v", d)
	}
	if data, err := os.ReadFile(log); err != nil || string(data) != "otra cosa\n" {
		t.Errorf("se pisó: %q %v", data, err)
	}
	if err := os.Rename(log+".copysse-"+moved["id"].(string), log); err != nil {
		t.Fatal(err)
	}
	_, obj, _ = jsonRun(t, "", "session", "rm", sessID, "-y", "--json")
	moved = first(t, dataOf(t, obj), "moved")
	_, obj, _ = jsonRun(t, "", "session", "trash", "restore", moved["id"].(string), "--json")
	if d := dataOf(t, obj); d["restored"].(map[string]any)["session"] != sessID {
		t.Errorf("%v", d)
	}
	if _, err := os.Stat(log); err != nil {
		t.Fatal(err)
	}
	if out, err := runOut(t, "session", "rm", sessID, "-y"); err != nil || strings.Contains(out, "\x1b") || !strings.Contains(out, "✓ En la papelera") {
		t.Errorf("%v\n%s", err, out)
	}
	_, obj, _ = jsonRun(t, "", "session", "trash", "empty", "--accept", "trash_empty", "--json")
	if d := dataOf(t, obj); d["deleted"] != float64(1) {
		t.Errorf("%v", d)
	}
	if code, obj, _ := jsonRun(t, "", "session", "trash", "restore", moved["id"].(string), "--json"); code != 2 || errorCode(obj) != "usage" {
		t.Errorf("%d %v", code, obj)
	}
}

// Un uso incorrecto es el código 2, con su sobre de error en --json.
func TestSessionManageUsage(t *testing.T) {
	manageEnv(t)
	for _, args := range [][]string{{"list", "--sort", "x"}, {"list", "--older-than", "3m"}, {"list", "sobra"}, {"list", "--nada"},
		{"list", "--all-accounts", "--account", "default"}, {"list", "-t", "nada"}, {"info"}, {"info", "a", "b"}, {"info", "corto"}, {"show", "00000000-no-esta"},
		{"show", sessID, "--from", "x"}, {"show", sessID, "--limit", "-1"}, {"rm"}, {"rm", "00000000-no-esta", "-y"}, {"prune"},
		{"prune", "--older-than", "0d"}, {"prune", "--older-than", "90d", "id"}, {"trash"}, {"trash", "nada"}, {"trash", "restore"},
		{"trash", "restore", "t-no-esta-aqui"}, {"trash", "empty", "--older-than", "x"}, {"trash", "list", "sobra"}} {
		code, obj, _ := jsonRun(t, "", append(append([]string{"session"}, args...), "--json")...)
		if code != 2 || obj["ok"] != false || errorCode(obj) != "usage" {
			t.Errorf("%v: %d %v", args, code, obj)
		}
	}
	code, obj, _ := jsonRun(t, "", "session", "prune", "--all", "--older-than", "90d", "--json")
	if d := dataOf(t, obj); code != 0 || len(d["moved"].([]any)) != 0 {
		t.Errorf("%d %v", code, d)
	}
	if out, err := runOut(t, "session", "show", sessID); err != nil || !strings.Contains(out, "[1] Tú") || !strings.Contains(out, "hola") {
		t.Errorf("%v\n%s", err, out)
	}
	if out, err := runOut(t, "session", "info", sessID); err != nil || strings.Contains(out, "\x1b") || !strings.Contains(out, sessID) {
		t.Errorf("%v\n%s", err, out)
	}
}
