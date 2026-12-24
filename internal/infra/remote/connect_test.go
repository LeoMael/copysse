package remote

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/askpass"
)

// TestMain: el ssh falso llama a este binario como SSH_ASKPASS.
func TestMain(m *testing.M) {
	if code, ok := askpass.Main(os.Args, os.Getenv, os.Stdout); ok {
		os.Exit(code)
	}
	os.Exit(m.Run())
}

// askingSSH es un ssh que entra con la contraseña «buena» y conoce -V y -G.
func askingSSH(t *testing.T) (SSH, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("ssh falso en sh")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	script := `#!/bin/sh
case $1 in
-V) echo 'OpenSSH_9.9p1, OpenSSL 3' >&2; exit 0 ;;
-G) printf 'user leo\nhostname vps.example\nport 22\nidentityfile ~/.ssh/nada\n'; exit 0 ;;
esac
printf '%s\n' "$*" >>'` + log + `'; env >>'` + log + `'
[ -n "$COPYSSE_ASKPASS" ] || { echo 'leo@vps.example: Permission denied (publickey,password).' >&2; exit 255; }
p=$("$SSH_ASKPASS" "leo@vps.example's password: ")
[ "$p" = buena ] && { echo dentro; exit 0; }
echo 'leo@vps.example: Permission denied (publickey,password).' >&2
exit 255
`
	bin := filepath.Join(dir, "ssh")
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return SSH{Bin: bin, Batch: true, Offers: &Offers{}, ControlDir: dir}, log
}

func TestOfferPassword(t *testing.T) {
	s, log := askingSSH(t)
	ctx, srv := context.Background(), domain.Server{Name: "vps", Target: "vps", Port: 2200}
	try := func(o *app.SSHOffer) error {
		if o != nil {
			release, err := s.Offer(ctx, srv, *o)
			if err != nil {
				t.Fatal(err)
			}
			defer release()
		}
		_, err := s.ExecShared(ctx, srv, []string{"true"}, nil, io.Discard)
		return err
	}
	if err := try(&app.SSHOffer{Password: []byte("buena")}); err != nil {
		t.Fatalf("con la buena: %v", err)
	}
	data, _ := os.ReadFile(log)
	if strings.Contains(string(data), "buena") || strings.Contains(string(data), "BatchMode=yes") ||
		!strings.Contains(string(data), "NumberOfPasswordPrompts=1") || !strings.Contains(string(data), "-p 2200") {
		t.Fatalf("argv y entorno: %s", data)
	}
	if err := try(&app.SSHOffer{Password: []byte("mala")}); !errors.Is(err, app.ErrWrongPassword) || errors.Is(err, app.ErrConnect) {
		t.Fatalf("con la mala: %v", err)
	}
	if err := try(&app.SSHOffer{}); !errors.Is(err, app.ErrNeedsPassword) {
		t.Fatalf("sin contraseña: %v", err)
	}
	if err := try(nil); !errors.Is(err, app.ErrNeedsPassword) {
		t.Fatalf("sin oferta: %v", err)
	}
	if s.Offers.get(srv) != nil {
		t.Fatal("la oferta sigue tras release")
	}
}

// TestOfferArgs: con la frase de una llave, el servidor no escribe ninguna
// pregunta (podría imitar la de la frase).
func TestOfferArgs(t *testing.T) {
	for _, c := range []struct {
		pass, key string
		want      []string
	}{
		{"p", "", nil},
		{"p", "k", []string{"KbdInteractiveAuthentication=no"}},
		{"", "k", []string{"KbdInteractiveAuthentication=no", "PasswordAuthentication=no"}},
	} {
		b, err := askpass.Listen("/x", askpass.Offer{Password: []byte(c.pass), KeyPass: []byte(c.key)}, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		got := strings.Join(offerArgs(b), " ")
		b.Close()
		want := "-o NumberOfPasswordPrompts=1"
		for _, o := range c.want {
			want += " -o " + o
		}
		if got != want {
			t.Errorf("%q %q: %s", c.pass, c.key, got)
		}
	}
}

func TestAskpassVersion(t *testing.T) {
	for v, want := range map[string]bool{"OpenSSH_8.3p1": false, "OpenSSH_8.4p1": true, "OpenSSH_10.6p1, OpenSSL": true,
		"OpenSSH_for_Windows_8.1p1": false, "OpenSSH_for_Windows_9.5p1": true, "dropbear": false} {
		if askpassVersion(v) != want {
			t.Errorf("%s: %v", v, !want)
		}
	}
}

func TestSSHConfigHosts(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, ".ssh")
	write := func(name, body string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("config", "Include conf.d/*\n# nada\nHost vps web *.lan !no\n  HostName=2.2.2.2\n  User leo\n  Port 2200\n"+
		"  IdentityFile ~/.ssh/k\nHost *\n  User otro\nMatch exec \"touch /tmp/x\"\n  User nadie\n")
	write("conf.d/a", "Host salto\n  ProxyJump vps\n")
	s := SSH{Bin: "/no/existe"} // con «Match exec» no se ejecuta ssh
	hosts, err := s.Hosts(context.Background())
	if err != nil || len(hosts) != 3 {
		t.Fatalf("%+v %v", hosts, err)
	}
	if h := hosts[0]; h.Alias != "salto" || h.ProxyJump != "vps" {
		t.Errorf("incluido: %+v", h)
	}
	if h := hosts[1]; h.Alias != "vps" || h.User != "leo" || h.HostName != "2.2.2.2" || h.Port != 2200 || h.Resolved ||
		len(h.Identity) != 1 || h.Identity[0] != filepath.Join(dir, "k") {
		t.Errorf("vps: %+v", h)
	}
	if _, ok := s.ResolveTarget(context.Background(), domain.Server{Name: "x", Target: "vps"}); ok {
		t.Error("con «Match exec» no se resuelve")
	}
}

func TestListKeys(t *testing.T) {
	dir := t.TempDir()
	const pub = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIJc0rVfXqqD6lJ0Yp1oXnJ3Y0q0xYb8w5yq3b7c6d5e4 leo@secreto"
	for name, body := range map[string]string{
		"id_ed25519": "-----BEGIN OPENSSH PRIVATE KEY-----\nx", "id_ed25519.pub": pub,
		DedicatedKey: "-----BEGIN OPENSSH PRIVATE KEY-----\nx", DedicatedKey + ".pub": pub,
		"vieja": "-----BEGIN RSA PRIVATE KEY-----\nx", "known_hosts": "vps ssh-ed25519 AAAA", "config": "Host x\n", "suelta.pub": pub,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	_, keys, err := Keys{Dir: dir}.ListKeys(context.Background())
	if err != nil || len(keys) != 3 {
		t.Fatalf("%+v %v", keys, err)
	}
	if k := keys[0]; !k.Dedicated || k.Type != "ssh-ed25519" || domain.ValidFingerprint(k.Fingerprint) != nil {
		t.Errorf("la dedicada va primero: %+v", k)
	}
	if k := keys[2]; k.Name != "vieja" || k.Type != "" || k.Fingerprint != "" {
		t.Errorf("sin .pub: %+v", k)
	}
	if _, keys, err := (Keys{Dir: filepath.Join(dir, "no")}).ListKeys(context.Background()); err != nil || keys != nil {
		t.Errorf("sin carpeta: %v %v", keys, err)
	}
}
