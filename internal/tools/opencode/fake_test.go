package opencode

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeScript imita a opencode 2.2.5 con las salidas observadas en pruebas
// aisladas (los mensajes de import van a stderr, como en el real). Anota cada
// argv (un argumento por línea, "--" entre llamadas) en $FAKE_LOG, la carpeta
// de trabajo en $FAKE_PWD y lo que recibe por stdin en $FAKE_STDIN.
const fakeScript = `#!/bin/sh
for a in "$@"; do printf '%s\n' "$a" >> "$FAKE_LOG"; done
echo -- >> "$FAKE_LOG"
pwd > "$FAKE_PWD"
[ "$1" = "--standalone" ] && shift
for a in "$@"; do last="$a"; done
case "$1 $2" in
"--version ")
  echo "opencode v2.2.5" ;;
"session list")
  if [ -n "$FAKE_LIST_FAIL" ]; then echo "database is locked" >&2; exit 1; fi
  if [ -n "$FAKE_EMPTY" ]; then echo "[]"; exit 0; fi
  cat <<'EOF'
[
  {"id": "ses_BBB222", "updated": 1794602565791, "created": 1794602565316,
   "projectId": "aba436", "directory": "/proj"},
  {"id": "ses_AAA111", "title": "Mi título\u001b[31m", "updated": 1794602573876, "created": 1794602573454,
   "projectId": "aba436", "directory": "/proj"},
  {"id": "../evil", "updated": 1, "created": 1, "projectId": "x", "directory": "/x"}
]
EOF
  ;;
"session export")
  if [ "$last" = "ses_NOPE" ]; then echo "Session not found: ses_NOPE" >&2; exit 1; fi
  printf '{"info":{"id":"%s","title":"Info %s","directory":"/otro","projectID":"p9","time":{"created":1,"updated":1794602000000}},"messages":[]}\n' "$last" "$last" ;;
"session import")
  if [ -n "$FAKE_EXISTS" ]; then echo "Session already exists" >&2; exit 0; fi
  echo "Imported session: ses_AAA111" >&2 ;;
"auth list")
  if [ -n "$FAKE_EMPTY" ]; then echo "[]"; exit 0; fi
  cat <<'EOF'
[{"id":"anthropic","name":"Anthropic","connections":[
  {"type":"credential","id":"cred_1","label":"Anthropic 2","method":"key"},
  {"type":"credential","id":"cred_2","label":"Anthropic","method":"oauth"}]}]
EOF
  ;;
"auth export")
  if [ -n "$FAKE_EMPTY" ]; then echo "[]"; exit 0; fi
  if [ -n "$FAKE_FAIL" ]; then echo "boom sin secretos" >&2; exit 1; fi
  echo '[{"id":"cred_1","integrationID":"anthropic","label":"A","active":true,"value":{"type":"key","key":"sk-SECRETO"}}]' ;;
"auth import")
  cat > "$FAKE_STDIN"
  echo "Imported 1 credentials, skipped 2 already present" >&2 ;;
"auth switch"|"auth logout")
  echo "┌  Switch account"
  if [ "$4" = "nope" ]; then printf '│\n■  Credential not found for Anthropic: nope\n│\n└  Failed\n'; exit "${FAKE_RC:-1}"; fi
  printf '│\n◇  Switched account for Anthropic\n│\n└  Done\n' ;;
*)
  echo "comando desconocido: $*" >&2; exit 2 ;;
esac
`

type fake struct {
	dir, log, pwd, stdin string
}

// setupFake pone el opencode falso al principio del PATH.
func setupFake(t *testing.T) *fake {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("el opencode falso es un script sh")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "opencode"), []byte(fakeScript), 0o755); err != nil {
		t.Fatal(err)
	}
	f := &fake{dir: dir, log: filepath.Join(dir, "log"), pwd: filepath.Join(dir, "pwd"), stdin: filepath.Join(dir, "stdin")}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_LOG", f.log)
	t.Setenv("FAKE_PWD", f.pwd)
	t.Setenv("FAKE_STDIN", f.stdin)
	return f
}

// calls devuelve los argv anotados por el script falso.
func (f *fake) calls() [][]string {
	data, err := os.ReadFile(f.log)
	if err != nil {
		return nil
	}
	var res [][]string
	var cur []string
	for _, ln := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		if ln == "--" {
			res = append(res, cur)
			cur = nil
			continue
		}
		cur = append(cur, ln)
	}
	return res
}

func (f *fake) lastCall(t *testing.T) string {
	t.Helper()
	c := f.calls()
	if len(c) == 0 {
		t.Fatal("opencode no se llamó")
	}
	return strings.Join(c[len(c)-1], " ")
}
