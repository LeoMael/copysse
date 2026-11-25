package remote

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestQuote(t *testing.T) {
	cases := map[string]string{
		"copysse":            "copysse",
		"/usr/bin/copysse":   "/usr/bin/copysse",
		"~/bin/copysse":      "~/bin/copysse",
		"a b":                "'a b'",
		"it's":               `'it'\''s'`,
		"$(rm -rf x)":        `'$(rm -rf x)'`,
		"~/dir con espacios": "~/'dir con espacios'",
		"":                   "''",
	}
	for in, want := range cases {
		if got := Quote(in); got != want {
			t.Errorf("Quote(%q) = %q, se esperaba %q", in, got, want)
		}
	}
}

func TestArgsOptions(t *testing.T) {
	got := SSH{Batch: true, NoPTY: true, ControlDir: "/run/c"}.Args("vps", []string{"sh", "-c", "echo a; b"})
	want := []string{"-T", "-o", "BatchMode=yes"}
	if runtime.GOOS != "windows" {
		want = append(want, "-o", "ControlMaster=auto", "-o", "ControlPersist=60", "-o", "ControlPath=/run/c/%C")
	}
	want = append(want, "--", "vps", "sh", "-c", "'echo a; b'")
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("argv = %q\nse esperaba %q", got, want)
	}
	for _, a := range got {
		if strings.Contains(a, "StrictHostKeyChecking") {
			t.Fatal("nunca se desactiva la comprobación de la huella")
		}
	}
	if d := (SSH{}).Describe("h", []string{"x"}); d != "ssh -- h x" {
		t.Fatalf("Describe = %q", d)
	}
}

// fakeSSH escribe un ssh falso: guarda argv y stdin, imprime "salida",
// escribe msg en stderr y sale con code.
func fakeSSH(t *testing.T, code int, msg string) (string, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("ssh falso en sh")
	}
	logs := t.TempDir()
	bin := filepath.Join(t.TempDir(), "ssh")
	script := "#!/bin/sh\nfor a in \"$@\"; do printf '%s\\n' \"$a\"; done > '" + logs + "/argv'\ncat > '" + logs +
		"/stdin'\nprintf salida\necho '" + msg + "' >&2\nexit " + itoa(code) + "\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, logs
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func TestExec(t *testing.T) {
	bin, logs := fakeSSH(t, 7, "aviso")
	var out bytes.Buffer
	code, err := SSH{Bin: bin}.Exec(context.Background(), domain.Server{Target: "u@h"}, []string{"sh", "-c", "x y"},
		strings.NewReader("datos"), &out)
	if err != nil || code != 7 || out.String() != "salida" {
		t.Fatalf("code=%d err=%v out=%q", code, err, out.String())
	}
	argv, _ := os.ReadFile(filepath.Join(logs, "argv"))
	if string(argv) != "--\nu@h\nsh\n-c\n'x y'\n" {
		t.Fatalf("argv = %q", argv)
	}
	if in, _ := os.ReadFile(filepath.Join(logs, "stdin")); string(in) != "datos" {
		t.Fatalf("stdin = %q", in)
	}
}

func TestExecHidesSecretEnv(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("ssh falso en sh")
	}
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "sk-ant-oat01-no-debe-llegar")
	logs := t.TempDir()
	bin := filepath.Join(t.TempDir(), "ssh")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nenv > '"+logs+"/env'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := (SSH{Bin: bin}).Exec(context.Background(), domain.Server{Target: "h"}, nil, nil, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if env, _ := os.ReadFile(filepath.Join(logs, "env")); strings.Contains(string(env), "no-debe-llegar") {
		t.Fatal("ssh heredó un secreto del entorno")
	}
}

func TestExecConnectErrors(t *testing.T) {
	for msg, want := range map[string]string{
		"Host key verification failed.":     "known_hosts",
		"Permission denied (publickey).":    "--json",
		"ssh: Could not resolve hostname x": "revisa el nombre",
	} {
		bin, _ := fakeSSH(t, 255, msg)
		code, err := SSH{Bin: bin, Batch: true}.Exec(context.Background(), domain.Server{Target: "h"}, nil, nil, &bytes.Buffer{})
		if code != 255 || !errors.Is(err, app.ErrConnect) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: code=%d err=%v", msg, code, err)
		}
	}
}

func TestExecRejects(t *testing.T) {
	s := SSH{Bin: filepath.Join(t.TempDir(), "no-existe")}
	if _, err := s.Exec(context.Background(), domain.Server{Target: "-oProxyCommand=x"}, nil, nil, &bytes.Buffer{}); err == nil {
		t.Fatal("un destino con forma de opción debe fallar")
	}
	if _, err := s.Exec(context.Background(), domain.Server{Target: "h"}, nil, nil, &bytes.Buffer{}); err == nil ||
		!strings.Contains(err.Error(), "no se pudo ejecutar ssh") {
		t.Fatalf("sin ssh: %v", err)
	}
}

func TestCapped(t *testing.T) {
	var b bytes.Buffer
	c := &capped{buf: &b, max: 3}
	if n, _ := c.Write([]byte("abcdef")); n != 6 || b.String() != "abc" {
		t.Fatalf("n=%d %q", n, b.String())
	}
	if lastLine("a\nb\n") != "b" {
		t.Fatal("lastLine")
	}
}
