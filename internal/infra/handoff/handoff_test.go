package handoff

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

const testID = "h-20261124-1830-9f2e"

func spec() domain.HandoffSpec {
	return domain.HandoffSpec{Format: domain.HandoffSpecFormat, ID: testID, Tool: domain.ToolClaude, Chat: "x", Account: "default",
		Work: "web-abcdef", Tmux: "copysse-claude-web-abcdef", Snapshot: domain.SnapshotRsync, Files: []string{".env"}}
}

// TestWireRoundTrip: lo que se escribe se lee igual tras el ruido de un
// .bashrc; las piezas que no se admiten, demasiado grandes o repetidas, y
// la falta de marca o de cabecera fallan.
func TestWireRoundTrip(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "snap")
	if err := os.WriteFile(src, []byte("foto"), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	buf.WriteString("ruido del .bashrc\n")
	parts := []app.WirePart{{Name: app.PartSnapshot, Path: src}, {Name: app.PartToken, Data: []byte("llave")}}
	if err := (Wire{}).Write(&buf, spec(), parts); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	var got domain.HandoffSpec
	out := t.TempDir()
	m, err := Wire{}.Read(bytes.NewReader(raw), out, &got, app.AcceptParts)
	if err != nil || got.ID != testID || len(m) != 2 {
		t.Fatalf("read: %+v %v %v", got, m, err)
	}
	if b, _ := os.ReadFile(m[app.PartToken]); string(b) != "llave" {
		t.Fatalf("token: %q", b)
	}
	if fi, _ := os.Stat(m[app.PartSnapshot]); fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos: %v", fi.Mode())
	}
	none := func(string) int64 { return 0 }
	if _, err := (Wire{}).Read(bytes.NewReader(raw), t.TempDir(), &got, none); !errors.Is(err, errWire) {
		t.Fatalf("pieza no admitida: %v", err)
	}
	if _, err := (Wire{}).Read(strings.NewReader("nada\n"), t.TempDir(), &got, app.AcceptParts); !errors.Is(err, errWire) {
		t.Fatalf("sin marca: %v", err)
	}
	small := func(string) int64 { return 1 }
	if _, err := (Wire{}).Read(bytes.NewReader(raw), t.TempDir(), &got, small); !errors.Is(err, errWire) {
		t.Fatalf("demasiado grande: %v", err)
	}
	var other struct{ Otro int }
	if _, err := (Wire{}).Read(bytes.NewReader(raw), t.TempDir(), &other, app.AcceptParts); !errors.Is(err, errWire) {
		t.Fatalf("cabecera con campos desconocidos: %v", err)
	}
}

// TestSpace: la carpeta de trabajo, los --with-file (0600, sin seguir
// enlaces), el estado, la llave y el borrado dentro de la cuenta.
func TestSpace(t *testing.T) {
	home := t.TempDir()
	s := Space{Home: home}
	wd, err := s.MakeWork("web-abcdef", false)
	if err != nil || !s.WorkExists("web-abcdef") {
		t.Fatalf("crear: %v", err)
	}
	if _, err := s.MakeWork("web-abcdef", false); !errors.Is(err, app.ErrHubLocked) {
		t.Fatalf("ya existe: %v", err)
	}
	if _, err := s.MakeWork("../x", false); err == nil {
		t.Fatal("nombre no válido")
	}
	src := filepath.Join(home, "src")
	if err := os.WriteFile(src, []byte("S=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.PutFile(wd, "conf/.env", src); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(filepath.Join(wd, "conf", ".env")); fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos: %v", fi.Mode())
	}
	if err := os.Symlink(home, filepath.Join(wd, "enlace")); err != nil {
		t.Fatal(err)
	}
	if err := s.PutFile(wd, "enlace/.env", src); err == nil {
		t.Fatal("siguió un enlace")
	}
	if err := s.PutFile(wd, "../fuera", src); err == nil {
		t.Fatal("salió de la carpeta")
	}
	if d, err := s.EnsureDir(wd, "a/b"); err != nil || d != filepath.Join(wd, "a", "b") {
		t.Fatalf("ensure: %s %v", d, err)
	}
	if _, err := s.Purge(wd, app.SessionPurge{Paths: []string{filepath.Join(home, "src")}}); err == nil || !fileExists(src) {
		t.Fatal("borró fuera de la cuenta")
	}
	if _, err := s.Purge(home, app.SessionPurge{Paths: []string{src}}); err != nil || fileExists(src) {
		t.Fatalf("purge: %v", err)
	}
	testSpaceState(t, s)
	if err := s.RemoveWork("web-abcdef"); err != nil || s.WorkExists("web-abcdef") {
		t.Fatalf("borrar: %v", err)
	}
}

func testSpaceState(t *testing.T, s Space) {
	h := domain.HandoffHere{Spec: spec(), WorkDir: "/w", Cwd: "/w"}
	if err := s.Save("", h); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load("", testID)
	if err != nil || got.WorkDir != "/w" {
		t.Fatalf("load: %+v %v", got, err)
	}
	if list, _ := s.List(""); len(list) != 1 {
		t.Fatalf("list: %+v", list)
	}
	tok := filepath.Join(s.Home, "tok")
	if err := os.WriteFile(tok, []byte("sk-llave\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.PutToken("", testID, tok); err != nil || fileExists(tok) {
		t.Fatalf("token: %v", err)
	}
	if v, _ := s.TakeToken("", testID); string(v) != "sk-llave" {
		t.Fatalf("token: %q", v)
	}
	if v, err := s.TakeToken("", testID); v != nil || err != nil {
		t.Fatalf("la llave sigue en el disco tras leerla: %q %v", v, err)
	}
	if err := s.Remove("", testID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load("", testID); !errors.Is(err, app.ErrHubMissing) {
		t.Fatalf("tras borrar: %v", err)
	}
	if v, _ := s.TakeToken("", testID); v != nil {
		t.Fatal("la llave sigue")
	}
	if hub, _ := s.HubPath(""); hub != filepath.Join(s.Home, ".copysse-hub") {
		t.Fatalf("almacén: %s", hub)
	}
	if _, err := s.HubPath("/tmp/x"); err == nil {
		t.Fatal("almacén en /tmp")
	}
}

func fileExists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func TestRecords(t *testing.T) {
	ctx := context.Background()
	r := Records{Dir: filepath.Join(t.TempDir(), "h")}
	if l, err := r.List(ctx); err != nil || len(l) != 0 {
		t.Fatalf("vacío: %v %v", l, err)
	}
	rec := domain.HandoffRecord{ID: testID, Server: "vps", StartedAt: time.Now()}
	if err := r.Save(ctx, rec); err != nil {
		t.Fatal(err)
	}
	if err := r.Save(ctx, domain.HandoffRecord{ID: "../x"}); err == nil {
		t.Fatal("id no válido")
	}
	if l, _ := r.List(ctx); len(l) != 1 || l[0].Server != "vps" {
		t.Fatalf("list: %+v", l)
	}
	if err := r.Remove(ctx, testID); err != nil {
		t.Fatal(err)
	}
	if l, _ := r.List(ctx); len(l) != 0 {
		t.Fatal("sigue")
	}
}

func TestTmuxParseAndRefuse(t *testing.T) {
	p := parsePane("1 3 1795727309")
	if !p.Exists || !p.Dead || p.ExitCode != 3 || p.LastActivity.Unix() != 1795727309 {
		t.Fatalf("muerto: %+v", p)
	}
	if p := parsePane("0  1795727309"); p.Dead || p.LastActivity.IsZero() {
		t.Fatalf("vivo: %+v", p)
	}
	ctx := context.Background()
	tm := Tmux{Bin: "/no/existe"}
	if err := tm.Start(ctx, "copysse-x", "/w", []string{"a;b"}); err == nil {
		t.Fatal("argumento con ;")
	}
	if err := tm.Start(ctx, "otra", "/w", nil); err == nil {
		t.Fatal("nombre sin copysse-")
	}
	if err := tm.SendKeys(ctx, "copysse-x", []string{"C-c; rm"}); err == nil {
		t.Fatal("tecla no válida")
	}
	if err := tm.Kill(ctx, "copysse-x"); err != nil {
		t.Fatalf("kill sin tmux: %v", err)
	}
}

// fakeShell devuelve out con code.
type fakeShell struct {
	out  string
	code int
	argv []string
	in   []byte
}

func (f *fakeShell) ExecShared(_ context.Context, _ domain.Server, argv []string, in io.Reader, out io.Writer) (int, error) {
	f.argv = argv
	if in != nil {
		f.in, _ = io.ReadAll(in)
	}
	_, _ = io.WriteString(out, f.out)
	return f.code, nil
}

// TestLink: la orden remota lleva el almacén y los argumentos validados; la
// respuesta se lee tras la marca y los errores del otro lado se traducen.
func TestLink(t *testing.T) {
	ctx := context.Background()
	srv := domain.Server{Name: "vps", Target: "copysse@vps"}
	sh := &fakeShell{out: "ruido\n" + domain.HandoffMark + "\n" + `{"v":1,"ok":true,"data":{"handoffs":[{"id":"` + testID +
		`","state":"running","changes":2,"chat_size":9}]}}` + "\n"}
	l := Link{SSH: sh}
	ls, err := l.States(ctx, srv, "", []string{testID})
	if err != nil || len(ls) != 1 || ls[0].Changes != 2 || strings.Join(sh.argv[:5], " ") != "copysse handoff state --hub-dir ~/.copysse-hub" {
		t.Fatalf("states: %+v %v %v", ls, sh.argv, err)
	}
	// busy lleva solo el texto del servidor, sin el genérico de
	// ErrHubLocked (que trae un copysse anterior) pegado delante.
	sh.out = domain.HandoffMark + "\n" + `{"v":1,"ok":false,"error":{"code":"busy","text":"` + app.ErrHubLocked.Error() +
		`: el agente sigue en marcha"}}` + "\n"
	if err := l.Quit(ctx, srv, "", testID); !errors.Is(err, app.ErrHubLocked) || err.Error() != "en el servidor: el agente sigue en marcha" {
		t.Fatalf("busy: %v", err)
	}
	sh.out, sh.code = "", 127
	tok := []byte("sk-llave")
	if _, err := l.Clean(ctx, srv, "", testID, tok); !errors.Is(err, app.ErrEnvIncomplete) {
		t.Fatalf("sin copysse: %v", err)
	}
	if string(sh.in) != "sk-llave" || strings.Contains(strings.Join(sh.argv, " "), "sk-llave") || string(tok) == "sk-llave" {
		t.Fatalf("la llave de --keep-auth va por stdin y se pone a cero: %q %v %q", sh.in, sh.argv, tok)
	}
	if _, err := l.States(ctx, srv, "", []string{"x;y"}); err == nil {
		t.Fatal("id no válido")
	}
	if _, err := l.Inspect(ctx, srv, app.HandoffInspect{Work: "w", Tmux: "x"}); err == nil {
		t.Fatal("nombres no válidos")
	}
	if _, err := l.Inspect(ctx, srv, app.HandoffInspect{Runtimes: []string{"rm -rf"}}); err == nil {
		t.Fatal("entorno desconocido")
	}
}

func TestLinkInstallAndPack(t *testing.T) {
	ctx := context.Background()
	srv := domain.Server{Name: "vps", Target: "copysse@vps"}
	bin := filepath.Join(t.TempDir(), "copysse")
	if err := os.WriteFile(bin, []byte("binario"), 0o700); err != nil {
		t.Fatal(err)
	}
	sh := &fakeShell{out: domain.HandoffMark + "\n/home/copysse/.local/bin/copysse\n"}
	l := Link{SSH: sh}
	p, err := l.Install(ctx, srv, bin, "")
	if err != nil || p != "/home/copysse/.local/bin/copysse" || string(sh.in) != "binario" || sh.argv[0] != "sh" {
		t.Fatalf("install: %q %v", p, err)
	}
	sh.out = domain.HandoffMark + "\nruta con espacios y $x\n"
	if _, err := l.Install(ctx, srv, bin, ""); err == nil {
		t.Fatal("ruta rara")
	}
	sh.out = domain.HandoffMark + "\n" + `{"v":1,"ok":false,"error":{"code":"integrity","text":"mal"}}` + "\n"
	if _, err := l.Pack(ctx, srv, "", testID, t.TempDir()); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("pack con error: %v", err)
	}
}

func TestEnvAndShell(t *testing.T) {
	env := mergeEnv([]string{"A=1", "B=2"}, []string{"B=3", "C=4"})
	if strings.Join(env, ",") != "A=1,B=3,C=4" {
		t.Fatalf("env: %v", env)
	}
	t.Setenv("SHELL", "/usr/bin/fish")
	if loginShell() != "/bin/sh" {
		t.Fatal("fish no es de la familia sh")
	}
	t.Setenv("SHELL", "/bin/bash")
	if loginShell() != "/bin/bash" {
		t.Fatal("bash")
	}
	if v := (Runtimes{}).Versions(context.Background(), []string{"desconocido"}); len(v) != 0 {
		t.Fatalf("versiones: %v", v)
	}
}

// socketDir es una carpeta temporal en la que cabe la ruta de un socket (poco
// más de 100 letras), aunque la del sistema sea larga.
func socketDir(t *testing.T) string {
	t.Helper()
	root := os.TempDir()
	if len(root) > 60 {
		root = "/tmp"
	}
	dir, err := os.MkdirTemp(root, "cpt")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

// TestTmuxReal: con un tmux de verdad (en una carpeta de sockets propia),
// la sesión arranca, se ve viva, muere con Ctrl+C y queda a la vista con su
// código hasta cerrarla.
func TestTmuxReal(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("sin tmux")
	}
	t.Setenv("TMUX_TMPDIR", socketDir(t))
	ctx := context.Background()
	tm := Tmux{}
	name := "copysse-prueba-abcdef"
	if err := tm.Start(ctx, name, t.TempDir(), []string{"/bin/sleep", "30"}); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tm.Kill(ctx, name) }()
	if p, err := tm.Pane(ctx, name); err != nil || !p.Exists || p.Dead {
		t.Fatalf("viva: %+v %v", p, err)
	}
	if err := tm.SendKeys(ctx, name, []string{"C-c"}); err != nil {
		t.Fatal(err)
	}
	var p app.TmuxPane
	for i := 0; i < 20 && !p.Dead; i++ {
		time.Sleep(100 * time.Millisecond)
		p, _ = tm.Pane(ctx, name)
	}
	if !p.Exists || !p.Dead {
		t.Fatalf("tras Ctrl+C: %+v", p)
	}
	if err := tm.Kill(ctx, name); err != nil {
		t.Fatal(err)
	}
	if p, _ := tm.Pane(ctx, name); p.Exists {
		t.Fatal("sigue tras kill")
	}
}

// TestLinkAccept: la cabecera y las piezas viajan por stdin; un --with-file
// que es un enlace no sale.
func TestLinkAccept(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	for _, n := range []string{"snap", "chat", "env"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(n), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sh := &fakeShell{out: domain.HandoffMark + "\n" + `{"v":1,"ok":true,"data":{"workdir":"/w","cwd":"/w"}}` + "\n"}
	l := Link{SSH: sh}
	s := spec()
	s.Token = true
	parts := app.HandoffParts{Snapshot: filepath.Join(dir, "snap"), Chat: filepath.Join(dir, "chat"),
		Files: []string{filepath.Join(dir, "env")}, Token: []byte("sk-llave")}
	got, err := l.Accept(ctx, domain.Server{Target: "copysse@vps"}, "", s, parts)
	if err != nil || got.WorkDir != "/w" {
		t.Fatalf("accept: %+v %v", got, err)
	}
	var back domain.HandoffSpec
	m, err := Wire{}.Read(bytes.NewReader(sh.in), t.TempDir(), &back, app.AcceptParts)
	if err != nil || len(m) != 4 || back.ID != testID || strings.Contains(strings.Join(sh.argv, " "), "sk-llave") {
		t.Fatalf("lo que viajó: %v %v %v", m, err, sh.argv)
	}
	link := filepath.Join(dir, "enlace")
	if err := os.Symlink(filepath.Join(dir, "env"), link); err != nil {
		t.Fatal(err)
	}
	parts.Files = []string{link}
	if _, err := l.Accept(ctx, domain.Server{Target: "copysse@vps"}, "", s, parts); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("enlace: %v", err)
	}
}

// TestRemoveWorkReadOnly: una carpeta de solo lectura dentro de la carpeta
// de trabajo (como la caché de módulos de Go) no impide borrarla, y un
// enlace de dentro no se sigue.
func TestRemoveWorkReadOnly(t *testing.T) {
	home := t.TempDir()
	s := Space{Home: home}
	wd, err := s.MakeWork("web-abcdef", false)
	if err != nil {
		t.Fatal(err)
	}
	ro := filepath.Join(wd, "mod", "cache")
	outside := filepath.Join(home, "fuera")
	mustAll(t, os.MkdirAll(ro, 0o700), os.WriteFile(filepath.Join(ro, "x.go"), []byte("x"), 0o444),
		os.MkdirAll(outside, 0o700), os.WriteFile(filepath.Join(outside, "f"), []byte("f"), 0o600),
		os.Symlink(outside, filepath.Join(wd, "enlace")), os.Chmod(ro, 0o500), os.Chmod(filepath.Dir(ro), 0o500))
	if err := s.RemoveWork("web-abcdef"); err != nil || s.WorkExists("web-abcdef") {
		t.Fatalf("borrar con carpetas de solo lectura: %v", err)
	}
	if !fileExists(filepath.Join(outside, "f")) {
		t.Fatal("siguió el enlace")
	}
}

// TestPurgeLines: de un JSONL compartido solo se quitan las líneas que
// nombran el traspaso; sin nada que quitar, no se reescribe.
func TestPurgeLines(t *testing.T) {
	home := t.TempDir()
	hist := filepath.Join(home, "history.jsonl")
	body := `{"display":"hola","project":"/w/web"}` + "\n" + `{"display":"otro","project":"/src/web"}` + "\n" + "no es json\n" +
		`{"display":"y","project":"/w/web"}`
	mustAll(t, os.WriteFile(hist, []byte(body), 0o600))
	p := app.SessionPurge{Lines: []app.PurgeLines{{Path: hist, Key: []string{"project"}, Values: []string{"/w/web"}}}}
	if _, err := (Space{Home: home}).Purge(home, p); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(hist); string(b) != `{"display":"otro","project":"/src/web"}`+"\n"+"no es json\n" {
		t.Fatalf("history: %q", b)
	}
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	mustAll(t, os.Chtimes(hist, old, old))
	if _, err := (Space{Home: home}).Purge(home, p); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(hist); !fi.ModTime().Equal(old) {
		t.Fatal("se reescribió sin nada que quitar")
	}
}

// TestSweep: las carpetas temporales de un accept que murió hace más de una
// hora se borran; las que siguen recibiendo, no.
func TestSweep(t *testing.T) {
	s := Space{Home: t.TempDir()}
	states, err := s.states("")
	if err != nil {
		t.Fatal(err)
	}
	oldDir := filepath.Join(states, "in-accept-1") // sin marca: de una versión anterior
	mustAll(t, os.Mkdir(oldDir, 0o700))
	newDir, done2, err := s.Scratch("", "accept")
	if err != nil {
		t.Fatal(err)
	}
	defer done2()
	old := time.Now().Add(-2 * time.Hour)
	part := filepath.Join(oldDir, "part-0")
	mustAll(t, os.WriteFile(part, []byte("llave"), 0o600), os.Chtimes(part, old, old), os.Chtimes(oldDir, old, old),
		os.WriteFile(filepath.Join(newDir, "part-0"), []byte("x"), 0o600), os.Chtimes(newDir, old, old))
	if err := s.Sweep("", time.Hour); err != nil {
		t.Fatal(err)
	}
	if fileExists(oldDir) || !fileExists(newDir) {
		t.Fatalf("barrido: viejo %v, nuevo %v", fileExists(oldDir), fileExists(newDir))
	}
}

// localShell ejecuta la orden aquí con HOME=home y env (corrupt cambia lo
// que llega por stdin; swap son pares viejo, nuevo que se cambian en la
// orden, p. ej. la ruta de /etc/nsswitch.conf).
type localShell struct {
	home    string
	corrupt bool
	env     []string
	swap    []string
}

func (l localShell) ExecShared(ctx context.Context, _ domain.Server, argv []string, in io.Reader, out io.Writer) (int, error) {
	if l.corrupt {
		in = io.MultiReader(in, strings.NewReader("\n# cambiado\n"))
	}
	if len(l.swap) > 0 {
		r := strings.NewReplacer(l.swap...)
		argv = slices.Clone(argv)
		for i := range argv {
			argv[i] = r.Replace(argv[i])
		}
	}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Env = append(append(os.Environ(), "HOME="+l.home), l.env...)
	cmd.Stdin, cmd.Stdout = in, out
	err := cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode(), nil
	}
	return 0, err
}

func mustAll(t *testing.T, errs ...error) {
	t.Helper()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
}
