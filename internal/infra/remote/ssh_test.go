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
	s := SSH{Batch: true, NoPTY: true, ControlDir: "/run/c"}
	argv := []string{"sh", "-c", "echo a; b"}
	base := append(append([]string{}, hardening...), "-T", "-o", "BatchMode=yes")
	tail := []string{"--", "vps", "sh", "-c", "'echo a; b'"}
	// Exec (y Args) nunca multiplexa: la conexión del administrador no deja
	// una maestra viva, aunque haya ControlDir.
	want := append(append(append([]string{}, base...), noMux...), tail...)
	if got := s.Args("vps", argv); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("argv = %q\nse esperaba %q", got, want)
	}
	mux := noMux
	if runtime.GOOS != "windows" {
		mux = []string{"-o", "ControlMaster=auto", "-o", "ControlPersist=60", "-o", "ControlPath=/run/c/%C"}
	}
	want = append(append(append([]string{}, base...), mux...), tail...)
	if got := s.argsFor(domain.Server{Target: "vps"}, argv, true); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("compartido: argv = %q\nse esperaba %q", got, want)
	}
	if got := (SSH{}).argsFor(domain.Server{Target: "vps"}, argv, true); !strings.Contains(strings.Join(got, " "), "ControlPath=none") {
		t.Fatalf("sin ControlDir no se multiplexa: %q", got)
	}
	for _, a := range s.Args("vps", argv) {
		if strings.Contains(a, "StrictHostKeyChecking") {
			t.Fatal("nunca se desactiva la comprobación de la huella")
		}
	}
}

// Nada se reenvía (ni lo que diga ~/.ssh/config) y un servidor caído no
// deja la orden esperando sin fin.
func TestArgsHardening(t *testing.T) {
	got := " " + strings.Join(SSH{}.Args("h", nil), " ") + " "
	for _, want := range []string{" -a ", " -x ", "ClearAllForwardings=yes", "ForwardAgent=no", "PermitLocalCommand=no",
		"ConnectTimeout=10", "ServerAliveInterval=15", "ServerAliveCountMax=3", "ControlMaster=no"} {
		if !strings.Contains(got, want) {
			t.Errorf("falta %q en %q", want, got)
		}
	}
	if !strings.HasSuffix(got, " -- h ") {
		t.Fatalf("el destino va tras --: %q", got)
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
	if !strings.HasSuffix(string(argv), "\n--\nu@h\nsh\n-c\n'x y'\n") || !strings.HasPrefix(string(argv), "-a\n-x\n") {
		t.Fatalf("argv = %q", argv)
	}
	if in, _ := os.ReadFile(filepath.Join(logs, "stdin")); string(in) != "datos" {
		t.Fatalf("stdin = %q", in)
	}
}

// ssh solo recibe las variables de envAllow: ni los tokens de las
// herramientas ni ninguna otra (con un SendEnv llegarían al servidor).
func TestExecPassesOnlyAllowedEnv(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("ssh falso en sh")
	}
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "sk-ant-oat01-no-debe-llegar")
	t.Setenv("MI_TOKEN_PROPIO", "tampoco-debe-llegar")
	t.Setenv("LC_ALL", "es_ES.UTF-8")
	t.Setenv("SSH_AUTH_SOCK", "/run/agente")
	logs := t.TempDir()
	bin := filepath.Join(t.TempDir(), "ssh")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nenv > '"+logs+"/env'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := (SSH{Bin: bin}).Exec(context.Background(), domain.Server{Target: "h"}, nil, nil, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	env, _ := os.ReadFile(filepath.Join(logs, "env"))
	if strings.Contains(string(env), "debe-llegar") {
		t.Fatal("ssh heredó una variable que no está en la lista")
	}
	for _, want := range []string{"LC_ALL=es_ES.UTF-8", "SSH_AUTH_SOCK=/run/agente", "PATH="} {
		if !strings.Contains(string(env), want) {
			t.Errorf("falta %s", want)
		}
	}
}

func TestAllowedEnv(t *testing.T) {
	got := allowedEnv([]string{"HOME=/h", "Path=C:\\x", "LC_CTYPE=C", "LC_=x", "LCX=1", "GITHUB_TOKEN=t", "OPENAI_API_KEY=k", "SystemRoot=C:\\Windows"})
	want := "HOME=/h|Path=C:\\x|LC_CTYPE=C|SystemRoot=C:\\Windows"
	if strings.Join(got, "|") != want {
		t.Fatalf("allowedEnv = %q", got)
	}
}

// R6: un ProxyCommand de AWS SSM, gcloud IAP o detrás de un proxy recibe lo
// que necesita, pero nunca las llaves de la nube en el entorno (también las
// de Claude Code con Bedrock).
func TestAllowedEnvProxyCommand(t *testing.T) {
	pass := []string{"https_proxy=http://proxy:3128", "HTTP_PROXY=http://proxy:3128", "no_proxy=localhost", "ALL_PROXY=socks5://p",
		"AWS_PROFILE=prod", "AWS_REGION=eu-west-1", "AWS_CONFIG_FILE=/h/.aws/config", "AWS_SHARED_CREDENTIALS_FILE=/h/.aws/c",
		"CLOUDSDK_CONFIG=/h/.config/gcloud", "CLOUDSDK_CORE_PROJECT=p"}
	keep := []string{"AWS_ACCESS_KEY_ID=AKIA", "AWS_SECRET_ACCESS_KEY=s", "AWS_SESSION_TOKEN=t", "aws_security_token=t",
		"AWS_BEARER_TOKEN_BEDROCK=b", "AWS_CONTAINER_AUTHORIZATION_TOKEN=c", "CLOUDSDK_AUTH_ACCESS_TOKEN_FILE=/f", "AWS=x",
		"CLOUDSDK_=x", "HTTP_PROXY_PASSWORD=p", "ANTHROPIC_API_KEY=k"}
	got := strings.Join(allowedEnv(append(append([]string{}, pass...), keep...)), "|")
	if got != strings.Join(pass, "|") {
		t.Fatalf("allowedEnv = %q", got)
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

// TestAttachArgv: la orden para engancharse lleva el mismo endurecimiento
// que Exec (sin reenvíos del agente ni de X11, ni los de ~/.ssh/config),
// con terminal, sin multiplexar ni BatchMode, y "--" delante del destino.
func TestAttachArgv(t *testing.T) {
	srv := domain.Server{Target: "copysse@vps", Identity: "/home/yo/.ssh/id_vps"}
	got := AttachArgv(srv, []string{"tmux", "-L", "copysse", "attach", "-t", "copysse-x"})
	line := strings.Join(got, " ")
	for _, want := range []string{"ssh -a -x ", "ClearAllForwardings=yes", "ForwardAgent=no", "ForwardX11=no", " -t ",
		"ControlMaster=no", "ControlPath=none", "-i /home/yo/.ssh/id_vps -o IdentitiesOnly=yes",
		"-- copysse@vps tmux -L copysse attach -t copysse-x"} {
		if !strings.Contains(line, want) {
			t.Errorf("falta %q en %q", want, line)
		}
	}
	if strings.Contains(line, "BatchMode") || strings.Contains(line, "ControlPersist") {
		t.Errorf("attach no puede ir en BatchMode ni multiplexado: %q", line)
	}
	if got[len(got)-8] != "--" {
		t.Errorf("el destino va justo tras «--»: %q", got)
	}
}
