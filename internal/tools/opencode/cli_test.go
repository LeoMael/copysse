package opencode

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var bg = context.Background()

func TestDetect(t *testing.T) {
	setupFake(t)
	v, ok := New(nil).Detect(bg)
	if !ok || v != "2.2.5" {
		t.Fatalf("Detect = %q, %v", v, ok)
	}
	missing := New(&Client{Bin: filepath.Join(t.TempDir(), "no-existe")})
	if _, ok := missing.Detect(bg); ok {
		t.Fatal("Detect debería fallar")
	}
	if _, err := missing.Client.AuthList(bg); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, quiero ErrNotFound", err)
	}
}

func TestClientListSessions(t *testing.T) {
	f := setupFake(t)
	proj := t.TempDir()
	c := &Client{}
	ss, err := c.ListSessions(bg, proj, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(ss) != 2 {
		t.Fatalf("quiero 2 sesiones (la de ID raro se descarta), hay %d: %+v", len(ss), ss)
	}
	a := ss[1]
	if a.ID != "ses_AAA111" || a.Title != "Mi título?[31m" || a.Directory != "/proj" || a.ProjectID != "aba436" {
		t.Fatalf("sesión = %+v", a)
	}
	if ss[0].Title != "" || ss[0].Updated.UnixMilli() != 1794602565791 || ss[0].Created.IsZero() {
		t.Fatalf("sesión sin título = %+v", ss[0])
	}
	if got := f.lastCall(t); got != "session list --format json --max-count 5" {
		t.Fatalf("argv = %q", got)
	}
	pwd, _ := os.ReadFile(f.pwd)
	realProj, _ := filepath.EvalSymlinks(proj)
	if strings.TrimSpace(string(pwd)) != realProj {
		t.Fatalf("se ejecutó en %q, quiero %q", pwd, realProj)
	}
	t.Setenv("FAKE_EMPTY", "1")
	if ss, err = c.ListSessions(bg, "", 0); err != nil || len(ss) != 0 {
		t.Fatalf("lista vacía: %v, %v", ss, err)
	}
}

func TestStandaloneWithEnv(t *testing.T) {
	f := setupFake(t)
	tool := New(&Client{Env: []string{"XDG_DATA_HOME=/tmp/x"}})
	if _, err := tool.Client.ListSessions(bg, "", 0); err != nil {
		t.Fatal(err)
	}
	if got := f.lastCall(t); !strings.HasPrefix(got, "--standalone session list") {
		t.Fatalf("con Env debe usar --standalone: %q", got)
	}
	if _, ok := tool.Detect(bg); !ok {
		t.Fatal("Detect")
	}
	if got := f.lastCall(t); got != "--version" {
		t.Fatalf("--version no lleva --standalone: %q", got)
	}
	if _, err := New(nil).Client.ListSessions(bg, "", 0); err != nil {
		t.Fatal(err)
	}
	if got := f.lastCall(t); strings.Contains(got, "--standalone") {
		t.Fatalf("sin Env no se usa --standalone: %q", got)
	}
}

func TestClientExportSession(t *testing.T) {
	f := setupFake(t)
	c := &Client{}
	var buf bytes.Buffer
	if err := c.ExportSessionTo(bg, "ses_AAA111", &buf, true); err != nil || !strings.Contains(buf.String(), `"info"`) {
		t.Fatalf("ExportSessionTo: %q, %v", buf.String(), err)
	}
	if got := f.lastCall(t); got != "session export --sanitize ses_AAA111" {
		t.Fatalf("argv = %q", got)
	}
	err := c.ExportSessionTo(bg, "ses_NOPE", &buf, false)
	if err == nil || !strings.Contains(err.Error(), "Session not found") {
		t.Fatalf("err = %v", err)
	}
	n := len(f.calls())
	for _, id := range []string{"--help", "../x", "", "ses_a b"} {
		if err := c.ExportSessionTo(bg, id, &buf, false); err == nil {
			t.Fatalf("ID %q aceptado", id)
		}
	}
	if len(f.calls()) != n {
		t.Fatal("un ID no válido no debe llegar a opencode")
	}
}

func TestClientImportSession(t *testing.T) {
	f := setupFake(t)
	c := &Client{}
	in := filepath.Join(t.TempDir(), "s.json")
	if err := os.WriteFile(in, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := c.ImportSession(bg, in, "/otro/proyecto")
	if err != nil || r.ID != "ses_AAA111" || r.AlreadyExists {
		t.Fatalf("resultado = %+v, %v", r, err)
	}
	if got := f.lastCall(t); got != "session import --directory /otro/proyecto "+in {
		t.Fatalf("argv = %q", got)
	}
	t.Setenv("FAKE_EXISTS", "1")
	if r, err = c.ImportSession(bg, in, ""); err != nil || !r.AlreadyExists {
		t.Fatalf("ya existía: %+v, %v", r, err)
	}
	if got := f.lastCall(t); got != "session import "+in {
		t.Fatalf("argv = %q", got)
	}
	for _, bad := range [][2]string{{filepath.Join(t.TempDir(), "falta.json"), ""}, {"-x", ""}, {in, "--evil"}, {t.TempDir(), ""}} {
		if _, err := c.ImportSession(bg, bad[0], bad[1]); err == nil {
			t.Fatalf("aceptado: %q", bad)
		}
	}
}

func TestClientAuth(t *testing.T) {
	f := setupFake(t)
	c := &Client{}
	in, err := c.AuthList(bg)
	if err != nil || len(in) != 1 || len(in[0].Connections) != 2 || in[0].Connections[0].Label != "Anthropic 2" {
		t.Fatalf("AuthList = %+v, %v", in, err)
	}
	var buf bytes.Buffer
	if err := c.AuthExportTo(bg, "anthropic", &buf); err != nil || !strings.Contains(buf.String(), "sk-SECRETO") {
		t.Fatalf("AuthExportTo: %v", err)
	}
	if got := f.lastCall(t); got != "auth export anthropic" {
		t.Fatalf("argv = %q", got)
	}
	if err := c.AuthExportTo(bg, "-x", &buf); err == nil {
		t.Fatal("proveedor con '-' aceptado")
	}
	r, err := c.AuthImportFrom(bg, strings.NewReader(`[{"secreto":1}]`))
	if err != nil || r.Imported != 1 || r.Skipped != 2 {
		t.Fatalf("AuthImportFrom: %+v, %v", r, err)
	}
	if got := f.lastCall(t); got != "auth import" {
		t.Fatalf("argv = %q (el secreto no debe ir en argv)", got)
	}
	if got, _ := os.ReadFile(f.stdin); string(got) != `[{"secreto":1}]` {
		t.Fatalf("stdin = %q", got)
	}
}

func TestClean(t *testing.T) {
	in := "\x1b[91m\x1b[1mError: \x1b[0minvalid x-api-key\n┌  Switch account\n│\n■  Credential not found\n│\n└  Failed\n"
	if got := Clean(in); got != "Error: invalid x-api-key; Switch account; Credential not found" {
		t.Fatalf("Clean = %q", got)
	}
	if got := ResumeHint("ses_AAA111"); got != "opencode -s ses_AAA111" {
		t.Fatal(got)
	}
}
