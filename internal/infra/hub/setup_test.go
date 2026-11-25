package hub

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// fakeExec responde con out y code, y guarda argv y la entrada.
type fakeExec struct {
	out  string
	code int
	argv []string
	in   string
}

func (f *fakeExec) Exec(_ context.Context, _ domain.Server, argv []string, in io.Reader, out io.Writer) (int, error) {
	f.argv = argv
	b, _ := io.ReadAll(in)
	f.in = string(b)
	_, _ = io.WriteString(out, f.out)
	return f.code, nil
}

var setupReq = app.ProvisionRequest{User: "copysse", HubDir: ".copysse-hub", PublicKey: "ssh-ed25519 AAAAC3 copysse", Sudo: app.SudoPassword}

func TestProvision(t *testing.T) {
	fe := &fakeExec{out: "ruido\n" + mark + "created=1\nkey_added=1\nlocked=1\nsudo=0\nlinger=na\nhome=/home/copysse\nshell=/bin/bash\n"}
	f, err := (Client{SSH: fe}).Provision(context.Background(), srv, setupReq, "contraseña-sudo")
	if err != nil || !f.Created || !f.KeyAdded || !f.PasswordLocked || f.HasSudo || f.Linger != "na" || f.Home != "/home/copysse" {
		t.Fatalf("hechos: %+v %v", f, err)
	}
	// La contraseña va por stdin a `sudo -S`, nunca en argv.
	if fe.in != "contraseña-sudo\n" || strings.Join(fe.argv[:4], " ") != "sudo -S -p " {
		t.Fatalf("argv %q stdin %q", fe.argv[:4], fe.in)
	}
	for _, a := range fe.argv {
		if strings.Contains(a, "contraseña-sudo") {
			t.Fatal("la contraseña está en argv")
		}
	}
	for mode, pre := range map[string]string{app.SudoRoot: "sh", app.SudoNoPasswd: "sudo"} {
		r := setupReq
		r.Sudo = mode
		_, _ = (Client{SSH: fe}).Provision(context.Background(), srv, r, "x")
		if fe.argv[0] != pre || fe.in != "" {
			t.Errorf("%s: argv %q stdin %q", mode, fe.argv, fe.in)
		}
	}
	if d := (Client{}).Describe(srv, setupReq); !strings.Contains(d, "sudo -S") || !strings.Contains(d, "<script") {
		t.Fatalf("Describe: %s", d)
	}
}

func TestProvisionErrors(t *testing.T) {
	for code, want := range map[int]string{21: "root", 22: "crear el usuario", 24: "carpeta", 25: "enlaces", 26: "ajustar",
		1: "sudo no aceptó", exitUsage: "rechazó"} {
		_, err := (Client{SSH: &fakeExec{code: code}}).Provision(context.Background(), srv, setupReq, "x")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("código %d: %v", code, err)
		}
	}
	bad := setupReq
	bad.PublicKey = "ssh-ed25519 AAA'; rm -rf /"
	if _, err := (Client{SSH: &fakeExec{}}).Provision(context.Background(), srv, bad, ""); err == nil {
		t.Fatal("llave con comillas")
	}
	bad = setupReq
	bad.User = "Root"
	if _, err := (Client{SSH: &fakeExec{}}).Provision(context.Background(), srv, bad, ""); err == nil {
		t.Fatal("usuario no válido")
	}
	bad = setupReq
	bad.Sudo = "magia"
	if _, err := (Client{SSH: &fakeExec{}}).Provision(context.Background(), srv, bad, ""); !errors.Is(err, app.ErrMisconfig) {
		t.Fatal("modo de sudo")
	}
}

func TestSudoMode(t *testing.T) {
	c, _ := newClient(t)
	mode, err := c.SudoMode(context.Background(), srv)
	if err != nil {
		t.Fatal(err)
	}
	switch mode {
	case app.SudoRoot, app.SudoNoPasswd, app.SudoPassword, app.SudoNone:
	default:
		t.Fatalf("modo %q", mode)
	}
	if _, err := (Client{SSH: &fakeExec{out: mark + "raro\n"}}).SudoMode(context.Background(), srv); err == nil {
		t.Fatal("respuesta rara")
	}
}

func TestHeadParse(t *testing.T) {
	for _, bad := range []string{"", "x y\n", "-1 a\n", "2 nosha\n", "2 " + strings.Repeat("a", 64) + "\ncontenido"} {
		if _, _, err := parseHead([]byte(bad)); !errors.Is(err, app.ErrIntegrity) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	h, idx, err := parseHead([]byte("3 " + sum([]byte("ok")) + "\nok"))
	if err != nil || h.Rev != 3 || string(idx) != "ok" {
		t.Fatalf("%+v %q %v", h, idx, err)
	}
}

func TestFrames(t *testing.T) {
	dir := t.TempDir()
	obj := "abc"
	sha := sum([]byte(obj))
	w := &frameWriter{dir: dir, want: map[string]bool{sha: true}}
	_, _ = w.Write([]byte(sha[:10]))
	_, _ = w.Write([]byte(sha[10:] + " 3\nab"))
	_, _ = w.Write([]byte("c"))
	if err := w.close(); err != nil || !w.done[sha] {
		t.Fatalf("frames: %v", err)
	}
	for _, in := range []string{strings.Repeat("x", 300), "otro 3\nabc", sha + " 9\nabc"} {
		w := &frameWriter{dir: t.TempDir(), want: map[string]bool{sha: true}}
		_, _ = w.Write([]byte(in))
		if err := w.close(); !errors.Is(err, app.ErrIntegrity) {
			t.Errorf("%q: %v", in[:5], err)
		}
	}
	empty := sum(nil)
	w = &frameWriter{dir: t.TempDir(), want: map[string]bool{empty: true}}
	_, _ = w.Write([]byte(empty + " 0\n"))
	if err := w.close(); err != nil || !w.done[empty] {
		t.Fatalf("objeto vacío: %v", err)
	}
}

func TestCommitChecks(t *testing.T) {
	ok := app.HubCommit{Index: []byte("i"), IndexSHA: sum([]byte("i"))}
	cases := []app.HubCommit{
		{Index: []byte("i"), IndexSHA: "malo"},
		{Index: ok.Index, IndexSHA: ok.IndexSHA, Objects: []app.HubUpload{{Name: "x.age"}}},
		{Index: ok.Index, IndexSHA: ok.IndexSHA, Creds: []app.HubUpload{{Name: "x.age"}}},
	}
	for i, cm := range cases {
		if checkCommit("personal", cm) == nil {
			t.Errorf("caso %d debería fallar", i)
		}
	}
	if checkCommit("X", ok) == nil || checkCommit("personal", ok) != nil {
		t.Fatal("espacio")
	}
	if !validDrop("credenciales/1-"+strings.Repeat("a", 64)+".age.taken") || validDrop("otra/cosa") {
		t.Fatal("validDrop")
	}
}
