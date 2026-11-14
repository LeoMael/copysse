package codex

import (
	"encoding/json"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

const (
	idMain  = "01a1b71e-f79a-7393-8d25-33bb7f3fe966"
	idMain2 = "01a1b700-0000-7000-8000-000000000001"
	idSub   = "01a1b726-b9e3-7303-94ec-dfdba1dbedfb"
	idOld   = "019c77e4-e16d-7123-98ef-b0594d265e69"
	idArch  = "019c99ee-7688-7780-b8d5-bd4a7ed2ea4e"

	relMain  = "2026/11/07/rollout-2026-11-07T12-47-02-" + idMain + ".jsonl"
	relMain2 = "2026/11/06/rollout-2026-11-06T09-00-00-" + idMain2 + ".jsonl"
	relSub   = "2026/11/07/rollout-2026-11-07T12-55-30-" + idSub + ".jsonl"
	relOld   = "2026/02/19/rollout-2026-02-19T16-53-34-" + idOld + ".jsonl"
	nameArch = "rollout-2026-02-26T07-31-07-" + idArch + ".jsonl"
)

// env aísla la prueba: HOME, respaldos y CODEX_HOME en carpetas temporales
// (nunca el ~/.codex real) y git sin repos alrededor.
func env(t testing.TB) string {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", filepath.Join(base, "home"))
	t.Setenv("USERPROFILE", filepath.Join(base, "home"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(base, "state"))
	t.Setenv("LOCALAPPDATA", filepath.Join(base, "state"))
	t.Setenv("CODEX_HOME", filepath.Join(base, "no-usar"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CEILING_DIRECTORIES", base)
	mkdir(t, filepath.Join(base, "home"))
	return base
}

func mkdir(t testing.TB, d string) {
	t.Helper()
	if err := os.MkdirAll(d, 0o700); err != nil {
		t.Fatal(err)
	}
}

func write(t testing.TB, p, data string) {
	t.Helper()
	mkdir(t, filepath.Dir(p))
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func js(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

type obj = map[string]any

// rolloutNew imita el formato de cli 0.167 (item_completed con UserMessage,
// thread_settings_applied, turn_context con permisos y world_state).
func rolloutNew(id, cwd, prompt string) string {
	lines := []string{
		js(obj{"timestamp": "2026-11-07T17:55:17.691Z", "type": "session_meta", "payload": obj{
			"id": id, "session_id": id, "timestamp": "2026-11-07T17:47:02.459Z", "cwd": cwd,
			"originator": "codex-tui", "cli_version": "0.167.0", "source": "cli",
			"runtime_workspace_roots": []string{cwd}, "base_instructions": obj{"text": "x"}}}),
		js(obj{"timestamp": "t", "type": "event_msg", "payload": obj{"type": "thread_settings_applied",
			"thread_settings": obj{"cwd": cwd, "runtime_workspace_roots": []string{cwd},
				"permission_profile": obj{"file_system": obj{"entries": []any{obj{"path": obj{"path": cwd + "/.git"}}}}}}}}),
		js(obj{"timestamp": "t", "type": "world_state", "payload": obj{"full": true, "state": obj{
			"environments": obj{"environments": obj{"local": obj{"cwd": cwd}}}}}}),
		js(obj{"timestamp": "t", "type": "turn_context", "payload": obj{"turn_id": "1", "cwd": cwd,
			"sandbox_policy":             obj{"type": "workspace-write", "writable_roots": []string{cwd}},
			"permission_profile":         obj{"file_system": obj{"entries": []any{obj{"path": obj{"path": cwd}}, obj{"path": obj{"path": "/etc"}}}}},
			"file_system_sandbox_policy": obj{"entries": []any{obj{"path": obj{"path": cwd + "/sub"}}}}}}),
		js(obj{"timestamp": "t", "type": "response_item", "payload": obj{"type": "message", "role": "user",
			"content": []any{obj{"type": "input_text", "text": "<environment_context>" + cwd + "</environment_context>"}}}}),
		js(obj{"timestamp": "t", "type": "event_msg", "payload": obj{"type": "item_completed",
			"item": obj{"type": "UserMessage", "id": "u1", "content": []any{obj{"type": "text", "text": prompt}}}}}),
		js(obj{"timestamp": "t", "type": "event_msg", "payload": obj{"type": "item_completed",
			"item": obj{"type": "CommandExecution", "cwd": "file://" + cwd + "/sub", "command": []string{"ls", cwd}}}}),
	}
	return strings.Join(lines, "\n") + "\n"
}

// rolloutOld imita cli 0.104 (event_msg/user_message).
func rolloutOld(id, cwd, prompt string) string {
	return js(obj{"timestamp": "2026-02-19T21:55:19.752Z", "type": "session_meta", "payload": obj{
		"id": id, "timestamp": "2026-02-19T21:53:34.574Z", "cwd": cwd, "originator": "codex_vscode",
		"cli_version": "0.104.0-alpha.1", "source": "vscode"}}) + "\n" +
		js(obj{"timestamp": "t", "type": "turn_context", "payload": obj{"cwd": cwd, "model": "m"}}) + "\n" +
		js(obj{"timestamp": "t", "type": "event_msg", "payload": obj{"type": "user_message", "message": prompt}}) + "\n"
}

func rolloutSub(id, parent, cwd string) string {
	return js(obj{"timestamp": "t", "type": "session_meta", "payload": obj{
		"id": id, "session_id": parent, "parent_thread_id": parent, "cwd": cwd, "cli_version": "0.167.0",
		"source": obj{"subagent": obj{"thread_spawn": obj{}}}}}) + "\n" +
		js(obj{"timestamp": "t", "type": "turn_context", "payload": obj{"cwd": cwd}}) + "\n"
}

// fakeHome crea un CODEX_HOME sintético y devuelve (home, cwd del proyecto).
func fakeHome(t testing.TB, base string) (string, string) {
	t.Helper()
	home := filepath.Join(base, "codexA")
	cwd := filepath.Join(base, "src", "proyecto")
	mkdir(t, cwd)
	sessions := filepath.Join(home, SessionsDir)
	write(t, filepath.Join(sessions, relMain), rolloutNew(idMain, cwd, "  arregla\n el   test  "))
	write(t, filepath.Join(sessions, relMain2), rolloutOld(idMain2, cwd, "segunda"))
	write(t, filepath.Join(sessions, relSub), rolloutSub(idSub, idMain, cwd))
	write(t, filepath.Join(sessions, relOld), rolloutOld(idOld, "/otra/carpeta", "hola"))
	write(t, filepath.Join(home, ArchivedDir, nameArch), rolloutOld(idArch, cwd, "archivada"))
	write(t, filepath.Join(sessions, "2026/11/07/notas.txt"), "no es sesión")
	write(t, filepath.Join(home, "state_5.sqlite"), "SQLite format 3")
	write(t, filepath.Join(home, IndexFile),
		js(indexEntry{idMain, "Nombre viejo", "2026-11-07T17:55:21Z"})+"\n"+
			"basura\n"+
			js(indexEntry{idMain, "Arreglar tests", "2026-11-08T00:00:00Z"})+"\n")
	// Fechas distintas para comprobar el orden.
	setAge(t, filepath.Join(sessions, relMain2), 2*time.Hour)
	setAge(t, filepath.Join(sessions, relOld), 48*time.Hour)
	return home, cwd
}

func setAge(t testing.TB, p string, age time.Duration) {
	t.Helper()
	mt := time.Now().Add(-age)
	if err := os.Chtimes(p, mt, mt); err != nil {
		t.Fatal(err)
	}
}

func account(name, home string) domain.Account {
	return domain.Account{Tool: domain.ToolCodex, Name: name, Home: home, IsDefault: name == domain.DefaultAccount}
}

// fakeCodex escribe un `codex` falso que imita `codex login status` y
// `codex --version` mirando $CODEX_HOME. En Windows devuelve una ruta
// inexistente (Codex "no instalado").
func fakeCodex(t testing.TB) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "codex")
	if runtime.GOOS == "windows" {
		return bin
	}
	script := `#!/bin/sh
echo "WARNING: proceeding, even though we could not create PATH aliases" >&2
case "$1 $2" in
"--version ") echo "codex-cli 0.167.0"; exit 0;;
"login status")
  if [ -f "$CODEX_HOME/config.toml" ]; then echo "Error loading configuration: bad" >&2; exit 1; fi
  if [ -f "$CODEX_HOME/auth.json" ]; then echo "Logged in using ChatGPT" >&2; exit 0; fi
  echo "Not logged in" >&2; exit 1;;
esac
exit 2
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

// testBundle es un paquete ya "extraído" a mano, para paquetes hostiles o
// del formato anterior.
type testBundle struct {
	root string
	m    app.Manifest
}

func newTestBundle(t *testing.T, m app.Manifest, files map[string]string) *testBundle {
	t.Helper()
	b := &testBundle{root: t.TempDir(), m: m}
	for p, data := range files {
		write(t, filepath.Join(b.root, filepath.FromSlash(p)), data)
		b.m.Files = append(b.m.Files, app.BundleFile{Path: p, Size: int64(len(data))})
	}
	return b
}

func (b *testBundle) Manifest() app.Manifest { return b.m }
func (b *testBundle) Root() string           { return b.root }
func (b *testBundle) Open(p string) (io.ReadCloser, error) {
	return os.Open(filepath.Join(b.root, filepath.FromSlash(path.Clean(p))))
}
