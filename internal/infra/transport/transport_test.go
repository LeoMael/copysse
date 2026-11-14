package transport

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secret"
)

const tok = "sk-ant-oat01-secreto"

func payload() domain.SecretPayload {
	return domain.SecretPayload{Format: domain.SecretFormat, Tool: domain.ToolClaude, Mode: domain.AuthToken,
		Account: "default", CreatedAt: time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC), SourceHost: "pc", Data: tok}
}

func TestRemoteQuote(t *testing.T) {
	cases := map[string]string{
		"copysse":            "copysse",
		"/usr/bin/copysse":   "/usr/bin/copysse",
		"~/bin/copysse":      "~/bin/copysse",
		"a b":                "'a b'",
		"it's":               `'it'\''s'`,
		"$(rm -rf x)":        `'$(rm -rf x)'`,
		"~/dir con espacios": "~/'dir con espacios'",
	}
	for in, want := range cases {
		if got := remoteQuote(in); got != want {
			t.Errorf("remoteQuote(%q) = %q, se esperaba %q", in, got, want)
		}
	}
}

func TestDescribe(t *testing.T) {
	r := app.Remote{Host: "user@otro", Account: "work", Bin: "~/bin/my copysse"}
	want := "ssh -- user@otro ~/'bin/my copysse' auth receive --account work"
	if got := (SSH{}).Describe(r); got != want {
		t.Errorf("Describe = %q", got)
	}
}

// TestSendRejects: el destino (equipo, ruta y cuenta) lo valida app.Auth.Send
// antes de llamar al transporte; aquí solo queda la carga.
func TestSendRejects(t *testing.T) {
	s := SSH{Bin: filepath.Join(t.TempDir(), "no-debe-ejecutarse")}
	p := payload()
	p.Data = "con espacio"
	if err := s.Send(context.Background(), app.Remote{Host: "h", Account: "a", Bin: "c"}, p); err == nil ||
		strings.Contains(err.Error(), "con espacio") {
		t.Errorf("carga inválida: %v", err)
	}
}

// fakeSSH escribe un ssh falso que guarda argv y stdin y sale con code.
func fakeSSH(t *testing.T, code int) (bin, logs string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("ssh falso en sh")
	}
	logs = t.TempDir()
	bin = filepath.Join(t.TempDir(), "ssh")
	script := "#!/bin/sh\nfor a in \"$@\"; do printf '%s\\n' \"$a\"; done > '" + logs + "/argv'\ncat > '" + logs +
		"/stdin'\necho remoto-dice-hola\nexit " + string(rune('0'+code)) + "\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, logs
}

func TestSend(t *testing.T) {
	bin, logs := fakeSSH(t, 0)
	var out, errb bytes.Buffer
	s := SSH{Bin: bin, Stdout: &out, Stderr: &errb}
	r := app.Remote{Host: "user@otro", Account: "work", Bin: "~/bin/my copysse"}
	if err := s.Send(context.Background(), r, payload()); err != nil {
		t.Fatal(err)
	}
	argv, _ := os.ReadFile(filepath.Join(logs, "argv"))
	if want := "--\nuser@otro\n~/'bin/my copysse'\nauth\nreceive\n--account\nwork\n"; string(argv) != want {
		t.Fatalf("argv:\n%q\nse esperaba\n%q", argv, want)
	}
	if strings.Contains(string(argv), tok) || strings.Contains(s.Describe(r), tok) {
		t.Fatal("el secreto aparece en argv")
	}
	stdin, _ := os.ReadFile(filepath.Join(logs, "stdin"))
	p, err := secret.ParsePayload(bytes.TrimSpace(stdin))
	if err != nil || p.Data != tok || !strings.HasSuffix(string(stdin), "\n") {
		t.Fatalf("carga por stdin: %v %v", p, err)
	}
	if out.String() != "remoto-dice-hola\n" {
		t.Errorf("salida: %q", out.String())
	}
	// Lo que llegó por stdin es exactamente lo que acepta Receive.
	got, err := SSH{Stdin: bytes.NewReader(stdin)}.Receive(context.Background())
	if err != nil || got.Data != tok || got.Account != "default" {
		t.Fatalf("Receive: %v %v", got, err)
	}
}

func TestSendExitError(t *testing.T) {
	bin, _ := fakeSSH(t, 3)
	s := SSH{Bin: bin, Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}
	err := s.Send(context.Background(), app.Remote{Host: "otro", Account: "work", Bin: "copysse"}, payload())
	if err == nil || !strings.Contains(err.Error(), "código 3") || !strings.Contains(err.Error(), "cuenta work") ||
		!strings.Contains(err.Error(), "ssh de otro") {
		t.Fatalf("err = %v", err)
	}
	s.Bin = filepath.Join(t.TempDir(), "no-existe")
	if err := s.Send(context.Background(), app.Remote{Host: "otro", Account: "work", Bin: "copysse"}, payload()); err == nil ||
		!strings.Contains(err.Error(), "no se pudo ejecutar ssh") {
		t.Fatalf("sin ssh: %v", err)
	}
}

func TestReceiveRejects(t *testing.T) {
	ctx := context.Background()
	for name, in := range map[string]string{
		"basura":      "no es json",
		"vacío":       "",
		"desconocido": `{"format":1,"tool":"claude","mode":"token","account":"a","data":"x","extra":1}`,
		"grande":      strings.Repeat("x", secret.MaxPayload+10),
	} {
		if _, err := (SSH{Stdin: strings.NewReader(in)}).Receive(ctx); err == nil {
			t.Errorf("%s: se esperaba error", name)
		}
	}
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := (SSH{Stdin: strings.NewReader("{}")}).Receive(cctx); err == nil {
		t.Error("contexto cancelado sin error")
	}
}
