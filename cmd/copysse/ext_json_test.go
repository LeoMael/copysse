package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// jsonOut ejecuta una orden y lee su único objeto JSON.
func jsonOut(t *testing.T, run func(out *bytes.Buffer) int) (map[string]any, int) {
	t.Helper()
	var out bytes.Buffer
	code := run(&out)
	dec := json.NewDecoder(&out)
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("no es JSON: %v", err)
	}
	if dec.More() {
		t.Fatal("hay más de un objeto")
	}
	if m["v"] != float64(1) {
		t.Fatalf("v = %v", m["v"])
	}
	return m, code
}

func (f *extFixture) json(args ...string) (map[string]any, int) {
	f.t.Helper()
	return jsonOut(f.t, func(out *bytes.Buffer) int {
		var errs bytes.Buffer
		c := testCLI(out, &errs)
		c.extWire = f.cli(out).extWire
		return c.main(append([]string{"ext"}, args...))
	})
}

func data(t *testing.T, m map[string]any) map[string]any {
	t.Helper()
	if m["ok"] != true {
		t.Fatalf("%v", m)
	}
	return m["data"].(map[string]any)
}

func TestExtListDiffJSON(t *testing.T) {
	f := newExtFixture(t)
	m, code := f.json("list", "--json")
	d := data(t, m)
	items := d["items"].([]any)
	if code != 0 || d["tool"] != "claude" || len(items) != 2 || m["cmd"] != "ext list" {
		t.Fatalf("%v", m)
	}
	it := items[0].(map[string]any)
	for _, k := range []string{"tool", "account", "kind", "name", "key", "origin", "scope", "size", "copyable", "removable", "runs_code",
		"has_secrets", "favorite"} {
		if _, ok := it[k]; !ok {
			t.Errorf("falta %s: %v", k, it)
		}
	}
	m, _ = f.json("diff", "--json", "--accounts", "default,trabajo")
	d = data(t, m)
	if len(d["columns"].([]any)) != 2 || len(d["rows"].([]any)) != 2 {
		t.Fatalf("%v", d)
	}
}

// Una opción mala da el sobre de error y el código 2 en todas las de ext.
func TestExtBadOptionsJSON(t *testing.T) {
	f := newExtFixture(t)
	for _, args := range [][]string{{"list", "--json", "--no-existe"}, {"list", "--json", "x"}, {"list", "--json", "--kind", "virus"},
		{"diff", "--json", "--all", "--accounts", "a,b"}, {"copy", "--json"}, {"export", "--json", "--from", "claude"},
		{"export", "--json", "--from", "claude", "--all", "--with-secrets"}, {"import", "--json"}, {"show", "--json"}, {"show", "sin-tipo", "--json"},
		{"rm", "--json"}, {"rm", "skill:x", "--scope", "luna", "--json"}, {"trash", "vaciar", "--json"}, {"trash", "restore", "--json"},
		{"trash", "empty", "--older-than", "3m", "--json"}, {"fav", "add", "--json"}, {"fav", "quizá", "--json"}, {"push", "--json"},
		{"push", "skill:a", "--fav", "--json"}, {"push", "skill:a", "--team", "acme", "--json"}, {"pull", "--json"},
		{"pull", "--list", "--all", "--json"}, {"pull", "--all", "--team", "acme", "--json"}, {"remote", "rm", "--json"}, {"remote", "show", "--json"}, {"remote", "show", "skill:x", "--team", "a", "--json"}, {"remote", "x", "--json"},
		{"remote", "ls", "--team", "acme", "--json"}, {"nada", "--json"}} {
		m, code := f.json(args...)
		e, _ := m["error"].(map[string]any)
		if code != 2 || m["ok"] != false || e["code"] != "usage" {
			t.Errorf("%v: código %d, %v", args, code, m)
		}
	}
	if f.applied() != 0 {
		t.Error("se escribió algo")
	}
}

// copy, export e import: código 3 con la vista previa; --dry-run la da en
// data, y -y acepta solo las normales.
func TestExtCopyExportImportJSON(t *testing.T) {
	f := newExtFixture(t)
	copyArgs := []string{"copy", "--from", "claude", "--to", "claude:trabajo", "--name", "skill:deploy", "--json"}
	m, code := f.json(copyArgs...)
	pv, _ := m["preview"].(map[string]any)
	if code != 3 || pv["kind"] != "ext_copy" || f.applied() != 0 || len(m["confirm"].([]any)) != 1 {
		t.Fatalf("sin -y: %d %v", code, m)
	}
	ext := pv["ext"].(map[string]any)
	if ext["install"].([]any)[0].(map[string]any)["action"] != "install" {
		t.Fatalf("%v", ext)
	}
	m, code = f.json(append(copyArgs, "--dry-run")...)
	d := data(t, m)
	if code != 0 || d["dry_run"] != true || d["preview"].(map[string]any)["kind"] != "ext_copy" || f.applied() != 0 {
		t.Fatalf("dry-run: %v", m)
	}
	m, code = f.json(append(copyArgs, "-y")...)
	if d := data(t, m); code != 0 || d["installed"] != float64(1) || f.applied() != 1 {
		t.Fatalf("%v", m)
	}
	// Lo que ejecuta código es de peligro: -y no basta con --json.
	risky := secretSkill("riesgo")
	risky.Ext.RunsCode = true
	f.claude.Accounts["default"] = append(f.claude.Accounts["default"], risky)
	run := []string{"copy", "--from", "claude", "--to", "claude:trabajo", "--name", "skill:riesgo", "--json", "-y"}
	if m, code = f.json(run...); code != 3 || m["confirm"].([]any)[0].(map[string]any)["id"] != "runs_code" {
		t.Fatalf("%d %v", code, m)
	}
	if _, code = f.json(append(run, "--accept", "runs_code")...); code != 0 {
		t.Fatalf("código %d", code)
	}
	raw, _ := json.Marshal(m)
	if strings.Contains(string(raw), "valor-secreto") {
		t.Fatal("un secreto salió en --json")
	}
	m, code = f.json("export", "--from", "claude", "--name", "skill:deploy", "-o", "/tmp/x.copysse", "--json")
	if code != 3 || m["preview"].(map[string]any)["kind"] != "ext_export" {
		t.Fatalf("%d %v", code, m)
	}
	m, _ = f.json("export", "--from", "claude", "--name", "skill:deploy", "-o", "/tmp/x.copysse", "--json", "-y")
	if d := data(t, m); d["path"] != "/tmp/x.copysse" || len(d["extensions"].([]any)) != 1 {
		t.Fatalf("%v", d)
	}
	m, code = f.json("import", "/tmp/x.copysse", "--to", "codex", "--json")
	if code != 3 || m["preview"].(map[string]any)["kind"] != "ext_import" {
		t.Fatalf("%d %v", code, m)
	}
	m, _ = f.json("import", "/tmp/x.copysse", "--to", "codex", "--json", "-y")
	if d := data(t, m); d["installed"] != float64(1) {
		t.Fatalf("%v", d)
	}
	m, code = f.json("copy", "--from", "claude", "--to", "codex", "--name", "skill:nada", "--json")
	if code != 1 || m["error"].(map[string]any)["code"] != "ext_not_found" {
		t.Fatalf("%d %v", code, m)
	}
}

// Las órdenes nuevas, con el grafo de verdad en un HOME temporal.
func TestExtManageJSON(t *testing.T) {
	home := t.TempDir()
	for _, k := range []string{"CLAUDE_CONFIG_DIR", "CODEX_HOME", "XDG_CONFIG_HOME", "XDG_STATE_HOME"} {
		t.Setenv(k, "")
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "local"))
	dir := filepath.Join(home, ".claude", "skills", "revisar")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: revisar\ndescription: x\n---\nhola\x1b[2J\n\tfin\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (map[string]any, int) {
		return jsonOut(t, func(out *bytes.Buffer) int {
			var errs bytes.Buffer
			return testCLI(out, &errs).main(append([]string{"ext"}, append(args, "--json")...))
		})
	}
	m, _ := run("show", "skill:revisar")
	if txt := data(t, m)["content"].(map[string]any)["text"]; txt != "---\nname: revisar\ndescription: x\n---\nhola?[2J\n\tfin\n" {
		t.Fatalf("%q", txt)
	}
	var out bytes.Buffer
	if err := testCLI(&out, &out).run(context.Background(), []string{"ext", "show", "skill:revisar"}); err != nil || strings.Contains(out.String(), "\x1b") ||
		!strings.Contains(out.String(), "SKILL.md") {
		t.Fatalf("%v %q", err, out.String())
	}
	m, _ = run("fav", "add", "skill:revisar")
	if l := data(t, m)["favorites"].([]any); len(l) != 1 {
		t.Fatalf("%v", l)
	}
	m, _ = run("list")
	if it := data(t, m)["items"].([]any)[0].(map[string]any); it["favorite"] != true || it["removable"] != true || it["size"] == float64(0) {
		t.Fatalf("%v", it)
	}
	m, code := run("rm", "skill:revisar")
	if code != 3 || m["preview"].(map[string]any)["kind"] != "ext_rm" || m["confirm"].([]any)[0].(map[string]any)["id"] != "ext_rm" {
		t.Fatalf("%d %v", code, m)
	}
	m, _ = run("rm", "skill:revisar", "-y")
	id := data(t, m)["removed"].([]any)[0].(map[string]any)["id"].(string)
	m, _ = run("trash", "list")
	if l := data(t, m)["items"].([]any); len(l) != 1 {
		t.Fatalf("%v", l)
	}
	if m, _ = run("trash", "restore", id); len(data(t, m)["restored"].([]any)) != 1 {
		t.Fatalf("%v", m)
	}
	run("rm", "skill:revisar", "-y")
	if m, code = run("trash", "empty", "-y"); code != 3 || m["preview"].(map[string]any)["kind"] != "ext_trash_empty" {
		t.Fatalf("%d %v", code, m)
	}
	if m, _ = run("trash", "empty", "--accept", "trash_empty"); len(data(t, m)["deleted"].([]any)) != 1 {
		t.Fatalf("%v", m)
	}
	if m, code = run("pull", "--list"); code != 2 {
		t.Fatalf("sin servidores: %d %v", code, m)
	}
}
