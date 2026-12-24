//go:build sshit

package sshit

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	chatID    = "7f3c2a10-1b2c-4d3e-8f40-5a6b7c8d9e0f"
	chatTitle = "Arreglar-el-login-TITULO-SECRETO"
	projName  = "web"
	remoteURL = "https://usuario:tokengit@example.com/leo/proyecto-secreto.git"
	testToken = "sk-ant-oat01-PRUEBAxTOKENxQUExNUNCAxDEBExAPARECER"
)

// token es una llave con la forma de las de Claude (80+ caracteres).
func token() string { return testToken + strings.Repeat("Z", 60) }

// project crea la carpeta del proyecto como repositorio git con el mismo
// remoto en todos los equipos (así pull lo reconoce sin rutas).
func (m *machine) project() string {
	dir := m.dir()
	must(m.w.t, os.MkdirAll(dir, 0o755))
	steps := [][]string{{"init", "-q"}, {"remote", "add", "origin", remoteURL}}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		steps = nil // ya se creó en otro paso
	}
	for _, args := range steps {
		cmd := exec.Command("git", args...)
		cmd.Dir, cmd.Env = dir, m.env()
		if out, err := cmd.CombinedOutput(); err != nil {
			m.w.t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	real, err := filepath.EvalSymlinks(dir)
	must(m.w.t, err)
	return real
}

func encode(p string) string {
	var b strings.Builder
	for _, r := range p {
		if r < 128 && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return b.String()
}

// sessionFile es el .jsonl de una conversación de Claude en este equipo.
func (m *machine) sessionFile(id string) string {
	matches, _ := filepath.Glob(filepath.Join(m.home, ".claude", "projects", "*", id+".jsonl"))
	if len(matches) != 1 {
		return ""
	}
	return matches[0]
}

// newChat crea una conversación de Claude en el proyecto.
func (m *machine) newChat(cwd, id, text string) string {
	dir := filepath.Join(m.home, ".claude", "projects", encode(cwd))
	must(m.w.t, os.MkdirAll(dir, 0o700))
	line := fmt.Sprintf(`{"type":"user","cwd":%q,"sessionId":%q,"version":"2.1.332","message":{"role":"user","content":%q}}`+"\n",
		cwd, id, text)
	line += fmt.Sprintf(`{"type":"ai-title","aiTitle":%q,"sessionId":%q}`+"\n", chatTitle, id)
	p := filepath.Join(dir, id+".jsonl")
	must(m.w.t, os.WriteFile(p, []byte(line), 0o600))
	return p
}

// appendLine añade una línea de usuario a la conversación.
func (m *machine) appendLine(id, text string) {
	f := m.sessionFile(id)
	if f == "" {
		m.w.t.Fatalf("%s: no está la conversación %s", m.name, id)
	}
	fh, err := os.OpenFile(f, os.O_APPEND|os.O_WRONLY, 0)
	must(m.w.t, err)
	defer fh.Close()
	_, err = fmt.Fprintf(fh, `{"type":"user","sessionId":%q,"message":{"role":"user","content":%q}}`+"\n", id, text)
	must(m.w.t, err)
}

// hasText dice si alguna conversación de Claude de este equipo contiene s.
func (m *machine) hasText(s string) bool {
	files, _ := filepath.Glob(filepath.Join(m.home, ".claude", "projects", "*", "*.jsonl"))
	for _, f := range files {
		if data, err := os.ReadFile(f); err == nil && strings.Contains(string(data), s) {
			return true
		}
	}
	return false
}

// expect comprueba el código de salida y devuelve "data".
func expect(t *testing.T, r result, code int, what string) map[string]any {
	t.Helper()
	if r.code != code {
		t.Fatalf("%s: código %d (se esperaba %d)\nstdout: %s\nstderr: %s", what, r.code, code, r.stdout, r.stderr)
	}
	if r.obj == nil {
		t.Fatalf("%s: la salida no es un objeto JSON: %q", what, r.stdout)
	}
	if v, _ := r.obj["v"].(float64); v != 1 {
		t.Fatalf("%s: sin v:1: %s", what, r.stdout)
	}
	d, _ := r.obj["data"].(map[string]any)
	return d
}

func list(d map[string]any, key string) []any {
	l, _ := d[key].([]any)
	return l
}

func errCode(r result) string {
	e, _ := r.obj["error"].(map[string]any)
	s, _ := e["code"].(string)
	return s
}
