package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/infra/bundle"
)

// shareChat es una conversación con las instrucciones, el email y la cuenta
// que Claude Code guarda en el registro, y una llave pegada.
func shareChat(cwd string) string {
	return strings.Join([]string{
		`{"type":"user","uuid":"a","parentUuid":null,"sessionId":"` + sessID + `","cwd":"` + cwd + `","version":"2.1.0","message":{"role":"user","content":"hola"}}`,
		`{"type":"attachment","uuid":"b","parentUuid":"a","attachment":{"type":"instructions","files":[{"path":"p","content":"MIS-NORMAS","type":"User"}]}}`,
		`{"type":"session-owner","accountUuid":"CUENTA-1","sessionId":"` + sessID + `","userEmail":"yo@x.invalid"}`,
		`{"type":"assistant","uuid":"c","parentUuid":"b","message":{"role":"assistant","content":[{"type":"text","text":"AKIAABCDEFGHIJKLMNOP"}]}}`,
	}, "\n") + "\n"
}

func shareSetup(t *testing.T) (home, repo string) {
	home = sessEnv(t)
	repo = filepath.Join(home, "src", "repo")
	mustMkdir(t, repo)
	writeSessionFile(t, filepath.Join(home, ".claude"), repo, "t")
	path := filepath.Join(home, ".claude", "projects", encodeDir(repo), sessID+".jsonl")
	if err := os.WriteFile(path, []byte(shareChat(repo)), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(repo)
	return home, repo
}

// jsonMap ejecuta la orden y lee su único objeto JSON.
func jsonMap(t *testing.T, args ...string) (int, map[string]any) {
	t.Helper()
	var o, e bytes.Buffer
	code := realMain(args, &o, &e)
	var m map[string]any
	if err := json.Unmarshal(o.Bytes(), &m); err != nil || m["v"] != 1.0 {
		t.Fatalf("%v: %v\n%s\n%s", args, err, o.String(), e.String())
	}
	return code, m
}

// TestSessionExportShare: el archivo para otra persona no lleva las
// instrucciones, la memoria ni la cuenta, lo dice antes de crearlo (código
// 3) y, al importarlo, la conversación se puede continuar.
func TestSessionExportShare(t *testing.T) {
	home, _ := shareSetup(t)
	pkg := filepath.Join(home, "s.copysse")
	args := []string{"session", "export", "--latest", "--share", "--with-memory", "-o", pkg, "--json"}
	code, m := jsonMap(t, args...)
	plan := m["preview"].(map[string]any)["export"].(map[string]any)
	if code != 3 || m["cmd"] != "session export" || plan["share"] != true || plan["with_memory"] != false ||
		plan["hidden"].(map[string]any)["memory"] != 1.0 || plan["hidden"].(map[string]any)["identity"] != 2.0 ||
		plan["secrets"].([]any)[0].(map[string]any)["kind"] != domain.SecretAWS {
		t.Fatalf("código %d: %v", code, m)
	}
	if _, err := os.Stat(pkg); err == nil {
		t.Fatal("lo creó sin confirmar")
	}
	code, m = jsonMap(t, append(args, "-y")...)
	data := m["data"].(map[string]any)
	if code != 0 || m["ok"] != true || data["path"] != pkg || data["size"].(float64) <= 0 || len(data["chats"].([]any)) != 1 {
		t.Fatalf("código %d: %v", code, m)
	}

	acc := addAccount(t, "otra")
	dest := filepath.Join(home, "dst", "repo")
	mustMkdir(t, dest)
	out, err := runOut(t, "session", "import", pkg, "--cwd", dest, "--account", "otra", "--with-memory", "-y")
	if err != nil || !strings.Contains(out, "claude-otra --resume "+sessID) {
		t.Fatalf("importar: %v\n%s", err, out)
	}
	dir := filepath.Join(acc.Home, "projects", encodeDir(dest))
	if _, err := os.Stat(filepath.Join(dir, "memory")); err == nil {
		t.Error("el archivo llevaba la memoria")
	}
	checkShared(t, filepath.Join(dir, sessID+".jsonl"), dest)
}

// checkShared: cada línea sigue siendo JSON, con su cadena uuid/parentUuid y
// la carpeta de destino, y no queda nada de quien lo compartió.
func checkShared(t *testing.T, path, dest string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"MIS-NORMAS", "CUENTA-1", "yo@x.invalid"} {
		if bytes.Contains(b, []byte(gone)) {
			t.Errorf("el archivo lleva %s:\n%s", gone, b)
		}
	}
	parents := map[string]any{}
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var rec map[string]any
		if err := json.Unmarshal([]byte(l), &rec); err != nil {
			t.Fatalf("línea rota: %s", l)
		}
		if id, ok := rec["uuid"].(string); ok {
			parents[id] = rec["parentUuid"]
		}
	}
	if len(parents) != 3 || parents["a"] != nil || parents["b"] != "a" || parents["c"] != "b" {
		t.Errorf("cadena rota: %v", parents)
	}
	if !bytes.Contains(b, []byte(`"cwd":"`+dest+`"`)) || !bytes.Contains(b, []byte(domain.ShareMarker)) {
		t.Errorf("ruta o marca:\n%s", b)
	}
}

// Sin --share todo sigue igual y la vista previa lo avisa; las opciones que
// no existen (no hay forma de meter la sesión de la cuenta) son un error.
func TestSessionExportOwnAndUsage(t *testing.T) {
	home, _ := shareSetup(t)
	pkg := filepath.Join(home, "s.copysse")
	out, err := runOut(t, "session", "export", "--latest", "-o", pkg, "-y")
	if err != nil || !strings.Contains(out, "si es para otra persona, usa --share") || strings.Contains(out, "se taparon") {
		t.Fatalf("%v\n%s", err, out)
	}
	out, err = runOut(t, "session", "export", "--latest", "--share", "-o", pkg+"2", "-y")
	if err != nil || !strings.Contains(out, "se taparon: 1 registro con tus instrucciones o la memoria, 2 datos de tu cuenta") ||
		!strings.Contains(out, "llave de AWS") || strings.Contains(out, "AKIAABC") || strings.Contains(out, "usa --share") {
		t.Fatalf("%v\n%s", err, out)
	}
	if code, m := jsonMap(t, "session", "export", "--latest", "-o", pkg, "-y", "--json"); code != 1 ||
		!strings.Contains(m["error"].(map[string]any)["text"].(string), "ya existe") {
		t.Errorf("ya existe: %d %v", code, m)
	}
	if _, err := runOut(t, "session", "export", "--latest", "--share"); err == nil || !strings.Contains(err.Error(), "cancelado") {
		t.Errorf("sin -y ni terminal: %v", err)
	}
}

// TestAccountListJSON: `account ls --json` da lo de la tabla y nunca la
// llave guardada.
func TestAccountListJSON(t *testing.T) {
	home := isolate(t)
	fakeBin(t, home, "claude", claudeLogger(filepath.Join(home, "claude.log")))
	mustMkdir(t, filepath.Join(home, ".claude"))
	acc := addAccount(t, "2")
	mustMkdir(t, acc.Home)
	writeToken(t, "2", "sk-secreto")
	for _, name := range []string{"ls", "list"} {
		code, m := jsonMap(t, "account", name, "--json", "-t", "claude")
		list := m["data"].(map[string]any)["accounts"].([]any)
		if code != 0 || m["cmd"] != "account ls" || len(list) != 2 {
			t.Fatalf("código %d: %v", code, m)
		}
		two := list[1].(map[string]any)
		if two["number"] != 2.0 || two["state"] != "logged_in" || two["method"] != "oauth_token" || two["home"] != acc.Home {
			t.Errorf("cuenta 2: %v", two)
		}
		if b, _ := json.Marshal(m); bytes.Contains(b, []byte("sk-secreto")) {
			t.Errorf("sale la llave: %s", b)
		}
	}
}

// Una opción mala con --json da el sobre de error y el código 2, también si
// va antes de --json; sin --json, el texto y el código 2.
func TestJSONUsageErrors(t *testing.T) {
	isolate(t)
	for _, cmd := range [][]string{{"account", "ls"}, {"session", "export"}} {
		for _, bad := range [][]string{{"--json", "--xx"}, {"--xx", "--json"}, {"-t", "nada", "--json"}} {
			code, m := jsonMap(t, append(slices.Clone(cmd), bad...)...)
			e, _ := m["error"].(map[string]any)
			if code != 2 || m["ok"] != false || m["cmd"] != strings.Join(cmd, " ") || e["code"] != "usage" {
				t.Errorf("%v %v: %d %v", cmd, bad, code, m)
			}
		}
		var o, e bytes.Buffer
		if code := realMain(append(slices.Clone(cmd), "-t", "nada"), &o, &e); code != 2 || o.Len() > 0 {
			t.Errorf("%v: %d %s", cmd, code, o.String())
		}
	}
}

// El manifiesto del archivo para otra persona no dice el nombre del equipo ni
// la carpeta personal.
func TestSessionExportShareAnonymous(t *testing.T) {
	home, _ := shareSetup(t)
	pkg := filepath.Join(home, "s.copysse")
	if _, err := runOut(t, "session", "export", "--latest", "--share", "-o", pkg, "-y"); err != nil {
		t.Fatal(err)
	}
	b, err := (bundle.IO{TempDir: t.TempDir()}).Extract(t.Context(), pkg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Close() }()
	if src := b.Manifest().Source; src.Hostname != "" || src.Home != "" || src.OS == "" {
		t.Errorf("origen: %+v", src)
	}
}
