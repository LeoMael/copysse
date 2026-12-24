package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func okData(t *testing.T, code int, obj map[string]any, out string) map[string]any {
	t.Helper()
	d, ok := obj["data"].(map[string]any)
	if code != 0 || !ok {
		t.Fatalf("código %d: %s", code, out)
	}
	return d
}

func mustJSON(t *testing.T, stdin string, args ...string) map[string]any {
	t.Helper()
	code, obj, out := jsonRun(t, stdin, append(args, "--json")...)
	return okData(t, code, obj, strings.Join(args, " ")+": "+out)
}

func wantCode(t *testing.T, exit int, id, stdin string, args ...string) map[string]any {
	t.Helper()
	code, obj, out := jsonRun(t, stdin, append(args, "--json")...)
	if e, _ := obj["error"].(map[string]any); code != exit || e["code"] != id {
		t.Fatalf("%v: %d %s", args, code, out)
	}
	return obj
}

const spacePass = "frase-larga-de-prueba\n"

// TestSpaceCommands: las formas de docs/API_v0.5.0.md §2.9.
func TestSpaceCommands(t *testing.T) {
	_, proj := hubCLI(t)
	mustJSON(t, "", "server", "add", "vps", "leo@vps")
	if d := mustJSON(t, "", "space", "ls"); len(d["workspaces"].([]any)) != 0 || d["server"] != "vps" || d["last"] != "" {
		t.Fatalf("vacío: %v", d)
	}
	wantCode(t, 2, "usage", "", "push", "--project", proj)
	wantCode(t, 2, "usage", "", "space", "new", "copysse-x", "--plain")
	if o := wantCode(t, 3, "needs_confirmation", "", "space", "new", "notas", "--plain", "-y"); o["preview"].(map[string]any)["kind"] != "space_new" {
		t.Fatalf("vista previa: %v", o)
	}
	if d := mustJSON(t, "", "space", "new", "notas", "--plain", "--accept", "plain_space"); d["created"] != true || d["encrypted"] != false {
		t.Fatalf("new --plain: %v", d)
	}
	if d := mustJSON(t, spacePass, "space", "new", "trabajo", "--encrypted", "--passphrase-stdin"); d["encrypted"] != true {
		t.Fatalf("new --encrypted: %v", d)
	}
	wantCode(t, 1, "exists", spacePass, "space", "new", "trabajo", "--encrypted", "--passphrase-stdin")
	if d := mustJSON(t, "", "push", "--project", proj, "-y"); d["space"] != "trabajo" || d["encrypted"] != true {
		t.Fatalf("push: %v", d)
	}
	if d := mustJSON(t, "", "push", "--project", proj, "--space", "notas", "-y"); d["space"] != "notas" || d["encrypted"] != false {
		t.Fatalf("push --space: %v", d)
	}
	wantCode(t, 1, "hub_missing", "", "pull", "--space", "nada", "--project", proj, "-y")
	d := mustJSON(t, "", "space", "ls", "--items")
	first := d["workspaces"].([]any)[0].(map[string]any)
	if d["last"] != "notas" || first["name"] != "notas" || first["chats"] != float64(1) || first["skills"] != float64(0) || first["open"] != true || first["plain_ok"] != true {
		t.Fatalf("ls --items: %v", d)
	}
	if d := mustJSON(t, "", "space", "open", "trabajo"); d["already"] != true || d["opened"] != false {
		t.Fatalf("open: %v", d)
	}
	s := mustJSON(t, "", "server", "summary")
	if len(s["workspaces"].([]any)) != 2 || len(s["errors"].(map[string]any)) != 0 || s["accounts"].(map[string]any)["expired"] != float64(0) || s["sessions"] == nil {
		t.Fatalf("summary: %v", s)
	}
	if d := mustJSON(t, "", "server", "show", "--space", "notas"); len(d["stored"].([]any)) != 1 || d["loose"] != nil {
		t.Fatalf("show --space: %v", d)
	}
	wantCode(t, 3, "needs_confirmation", "", "space", "rm", "notas", "-y")
	if d := mustJSON(t, "", "space", "rm", "notas", "--accept", "space_rm"); d["removed"] != true || d["local_key_removed"] != false {
		t.Fatalf("rm: %v", d)
	}
	// En la terminal, las mismas órdenes con texto.
	for _, c := range []struct{ args, want string }{{"space ls --items", "trabajo"}, {"server summary", "Workspaces de vps"},
		{"space help", "space new"}, {"loose help", "loose rm"}, {"loose ls", "No hay nada suelto"}} {
		if code, _, out := jsonRun(t, "", strings.Fields(c.args)...); code != 0 || !strings.Contains(out, c.want) {
			t.Errorf("%s: %d %s", c.args, code, out)
		}
	}
}

func TestSpaceDowngradeCode(t *testing.T) {
	home, proj := hubCLI(t)
	mustJSON(t, "", "server", "add", "vps", "leo@vps")
	mustJSON(t, spacePass, "space", "new", "trabajo", "--encrypted", "--passphrase-stdin")
	info := filepath.Join(home, "servidor", ".copysse-hub", "spaces", "trabajo", "space.json")
	if err := os.WriteFile(info, []byte(`{"format":1,"kind":"workspace","name":"trabajo","encrypted":false,"created_at":1}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	wantCode(t, 8, "space_downgrade", "", "push", "--project", proj, "-y", "--accept", "plain_space")
	wantCode(t, 8, "space_downgrade", spacePass, "space", "open", "trabajo", "--passphrase-stdin")
}

func TestLooseCommands(t *testing.T) {
	home, proj := hubCLI(t)
	mustJSON(t, "", "server", "add", "vps", "leo@vps")
	wantCode(t, 2, "usage", "", "push", "--plain")
	wantCode(t, 2, "usage", "", "push", "--loose", "--space", "x")
	wantCode(t, 2, "usage", "", "push", "--loose", "--team", "acme")
	wantCode(t, 2, "usage", "", "push", "--account", "--loose", "--plain")
	wantCode(t, 2, "usage", "", "pull", "l-000000000000", "--space", "x")
	wantCode(t, 2, "usage", "", "pull", "--replace")
	wantCode(t, 3, "needs_confirmation", "", "push", "--loose", "--plain", "--project", proj, "-y")
	p := mustJSON(t, "", "push", "--loose", "--plain", "--label", "uno", "--project", proj, "-y", "--accept", "loose_plain")
	plain := p["loose"].([]any)[0].(map[string]any)
	if plain["mode"] != "plain" || plain["chat_id"] != sessID || plain["label"] != "uno" {
		t.Fatalf("plain: %v", p)
	}
	s := mustJSON(t, spacePass, "push", "--loose", "--project", proj, "-y", "--passphrase-stdin")
	sealed := s["loose"].([]any)[0].(map[string]any)
	if sealed["mode"] != "passphrase" || sealed["chat_id"] != nil || sealed["title"] != nil {
		t.Fatalf("con frase: %v", s)
	}
	if l := mustJSON(t, "", "loose", "ls"); len(l["items"].([]any)) != 2 {
		t.Fatalf("ls: %v", l)
	}
	if err := os.RemoveAll(filepath.Join(home, ".claude", "projects")); err != nil {
		t.Fatal(err)
	}
	wantCode(t, 8, "wrong_passphrase", "otra-frase-distinta-1\n", "pull", sealed["id"].(string), "--cwd", proj, "-y", "--passphrase-stdin")
	got := mustJSON(t, spacePass, "pull", sealed["id"].(string), "--cwd", proj, "-y", "--passphrase-stdin")
	in := got["installed"].([]any)
	if len(in) != 1 || in[0].(map[string]any)["id"] != sessID || got["kind"] != "chat" {
		t.Fatalf("pull: %v", got)
	}
	_, obj, out := jsonRun(t, "", "pull", plain["id"].(string), "--cwd", proj, "-y", "--replace", "--json")
	if ws, _ := obj["warnings"].([]any); len(ws) == 0 || ws[0].(map[string]any)["code"] != "plain_unverified" {
		t.Fatalf("aviso: %s", out)
	}
	wantCode(t, 3, "needs_confirmation", "", "loose", "rm", plain["id"].(string), "-y")
	if d := mustJSON(t, "", "loose", "rm", plain["id"].(string), sealed["id"].(string), "--accept", "loose_rm"); len(d["removed"].([]any)) != 2 {
		t.Fatalf("rm: %v", d)
	}
}
