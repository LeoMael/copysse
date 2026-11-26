package hub

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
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
	if d := (Client{}).Describe(srv, setupReq); !strings.Contains(d, "sudo -S") || !strings.Contains(d, "<script del usuario>") {
		t.Fatalf("Describe: %s", d)
	}
	// Tras la llave: si se adopta y el script que corre como el usuario.
	n := len(fe.argv)
	if fe.argv[n-2] != "0" || fe.argv[n-1] != setupUserScript {
		t.Fatalf("argv sin adoptar: %q", fe.argv[n-2])
	}
	r := setupReq
	r.Adopt = true
	_, _ = (Client{SSH: fe}).Provision(context.Background(), srv, r, "x")
	if fe.argv[len(fe.argv)-2] != "1" {
		t.Fatal("--adopt no llega al script")
	}
	if f := parseFacts("adopted=1\ncreated=0\n"); !f.Adopted || f.Created {
		t.Fatalf("adopted: %+v", f)
	}
}

func TestProvisionErrors(t *testing.T) {
	for code, want := range map[int]string{21: "root", 22: "crear el usuario", 24: "carpeta", 25: "enlaces", 26: "preparar la carpeta",
		32: "runuser", 33: "marcar", 35: "no terminó bien", 36: "otra preparación", 1: "sudo no aceptó", exitUsage: "rechazó"} {
		_, err := (Client{SSH: &fakeExec{code: code}}).Provision(context.Background(), srv, setupReq, "x")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("código %d: %v", code, err)
		}
	}
	// La cuenta no vale: errores propios, sin envolver (app añade qué hacer).
	for code, want := range map[int]error{27: app.ErrUnsafeUser, 28: app.ErrUnsafeUser, 29: app.ErrForeignUser,
		30: app.ErrUnsafeUser, 31: app.ErrUnsafeUser, 34: app.ErrStillRoot} {
		_, err := (Client{SSH: &fakeExec{code: code}}).Provision(context.Background(), srv, setupReq, "x")
		if !errors.Is(err, want) || strings.HasPrefix(err.Error(), "preparar") {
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
	w := &frameWriter{dir: dir, want: map[string]int64{sha: 3}}
	_, _ = w.Write([]byte(sha[:10]))
	_, _ = w.Write([]byte(sha[10:] + " 3\nab"))
	_, _ = w.Write([]byte("c"))
	if err := w.close(); err != nil || !w.done[sha] {
		t.Fatalf("frames: %v", err)
	}
	for _, in := range []string{strings.Repeat("x", 300), "otro 3\nabc", sha + " 9\nabc"} {
		w := &frameWriter{dir: t.TempDir(), want: map[string]int64{sha: 3}}
		_, _ = w.Write([]byte(in))
		if err := w.close(); !errors.Is(err, app.ErrIntegrity) {
			t.Errorf("%q: %v", in[:5], err)
		}
	}
	empty := sum(nil)
	w = &frameWriter{dir: t.TempDir(), want: map[string]int64{empty: 0}}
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

// runUserScript ejecuta setup_user.sh como el usuario de la prueba, con la
// carpeta, el almacén y la llave por stdin, como hace setup.sh.
func runUserScript(t *testing.T, home, hub, key string) (string, int) {
	t.Helper()
	cmd := exec.Command("sh", "-c", setupUserScript)
	cmd.Stdin = strings.NewReader(home + "\n" + hub + "\n" + key + "\n")
	out, err := cmd.Output()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return string(out), ee.ExitCode()
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(out), 0
}

func mode(t *testing.T, p string) os.FileMode {
	t.Helper()
	fi, err := os.Lstat(p)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Mode()
}

// TestUserScript: lo que hace el propio usuario dentro de su carpeta (A1).
func TestUserScript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("setup_user.sh necesita sh")
	}
	home := t.TempDir()
	must(t, os.Chmod(home, 0o755|os.ModeSetgid)) // como deja la carpeta `adduser -D`
	ak := filepath.Join(home, ".ssh", "authorized_keys")
	must(t, os.MkdirAll(filepath.Dir(ak), 0o755))
	must(t, os.WriteFile(ak, []byte("ssh-ed25519 OTRA leo@portatil\nssh-ed25519 AAAAKEY vieja-sin-restrict\n"), 0o644))
	key := "ssh-ed25519 AAAAKEY copysse"
	if out, code := runUserScript(t, home, "a/hub", key); code != 0 || out != "key_added=0\n" {
		t.Fatalf("primera vez: %d %q", code, out)
	}
	data, _ := os.ReadFile(ak)
	if string(data) != "ssh-ed25519 OTRA leo@portatil\nrestrict,pty "+key+"\n" {
		t.Fatalf("authorized_keys: %q", data)
	}
	for p, want := range map[string]os.FileMode{home: 0o700, filepath.Dir(ak): 0o700, ak: 0o600, filepath.Join(home, "a", "hub"): 0o700} {
		if m := mode(t, p); m.Perm() != want || m&os.ModeSetgid != 0 {
			t.Errorf("%s: %v", p, m)
		}
	}
	if out, code := runUserScript(t, home, "a/hub", key); code != 0 || out != "key_added=0\n" {
		t.Fatalf("idempotente: %d %q", code, out)
	}
	if out, _ := runUserScript(t, home, "a/hub", "ssh-ed25519 NUEVA copysse"); out != "key_added=1\n" {
		t.Fatalf("llave nueva: %q", out)
	}
	// Enlaces: nunca se siguen (25), ni en el almacén ni en .ssh.
	must(t, os.Symlink(t.TempDir(), filepath.Join(home, "enlace")))
	if _, code := runUserScript(t, home, "enlace/hub", key); code != 25 {
		t.Fatalf("almacén bajo un enlace: %d", code)
	}
	must(t, os.Rename(filepath.Dir(ak), filepath.Join(home, "ssh-real")))
	must(t, os.Symlink(filepath.Join(home, "ssh-real"), filepath.Dir(ak)))
	if _, code := runUserScript(t, home, "a/hub", key); code != 25 {
		t.Fatalf(".ssh enlace: %d", code)
	}
	for _, bad := range [][2]string{{home, "."}, {home, "./x"}, {home, "a/./b"}, {home, "a/.."}, {home, "/abs"}, {"relativa", "x"}} {
		if _, code := runUserScript(t, bad[0], bad[1], key); code != 10 {
			t.Errorf("%q: código %d", bad, code)
		}
	}
	if _, code := runUserScript(t, home, "x", "ssh-ed25519 'mala"); code != 10 {
		t.Fatalf("llave rara: %d", code)
	}
}

// TestRootScriptArgs: setup.sh valida todo antes de comprobar que es root
// (sin root, una petición buena acaba en 21 y nunca toca nada).
func TestRootScriptArgs(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("necesita sh y no ser root")
	}
	run := func(args ...string) int {
		cmd := exec.Command("sh", append([]string{"-c", setupScript, "setup", "provision"}, args...)...)
		err := cmd.Run()
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode()
		}
		return 0
	}
	key := "ssh-ed25519 AAAAKEY copysse"
	if c := run("copysse", ".copysse-hub", key, "0", setupUserScript); c != 21 {
		t.Fatalf("petición buena sin root: %d", c)
	}
	for _, bad := range [][]string{{"Root", "h", key, "0", "s"}, {"copysse", ".", key, "0", "s"}, {"copysse", "a/./b", key, "0", "s"},
		{"copysse", "/h", key, "0", "s"}, {"copysse", "a/../b", key, "0", "s"}, {"copysse", "h", "rsa x", "0", "s"},
		{"copysse", "h", key, "2", "s"}, {"copysse", "h", key, "0", ""}, {"copysse", ".ssh", key, "0", "s"},
		{"copysse", ".ssh/hub", key, "0", "s"}} {
		if c := run(bad...); c != 10 {
			t.Errorf("%q: código %d", bad, c)
		}
	}
}

// TestRootGroupsMatch: setup.sh quita los mismos grupos que server check
// considera equivalentes a root (R4).
func TestRootGroupsMatch(t *testing.T) {
	var script []string
	for _, line := range strings.Split(setupScript, "\n") {
		if v, ok := strings.CutPrefix(line, "ADMIN_GROUPS="); ok {
			script = strings.Fields(strings.Trim(v, `"`))
		}
	}
	want := app.RootGroups()
	slices.Sort(script)
	slices.Sort(want)
	if !slices.Equal(script, want) {
		t.Fatalf("setup.sh %q, server check %q", script, want)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
