package hub

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/remote"
	"copysse/internal/infra/secret"
)

// localExec hace de ssh: ejecuta la orden remota (ya citada, como la
// recibiría la shell de login) con sh en una carpeta que hace de servidor.
type localExec struct {
	home string
	pre  string   // texto que imprime la shell antes (un .bashrc ruidoso)
	code int      // si no es 0, se devuelve sin ejecutar nada
	env  []string // variables de más (p. ej. un PATH con órdenes falsas)
}

func (l localExec) Exec(ctx context.Context, _ domain.Server, argv []string, in io.Reader, out io.Writer) (int, error) {
	if l.code != 0 {
		return l.code, nil
	}
	line := strings.Join(remote.QuoteAll(argv), " ")
	if l.pre != "" {
		line = "printf '" + l.pre + "'; " + line
	}
	cmd := exec.CommandContext(ctx, "sh", "-c", line)
	cmd.Dir, cmd.Stdin, cmd.Stdout = l.home, in, out
	cmd.Env = append(append(os.Environ(), "HOME="+l.home), l.env...)
	err := cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode(), nil
	}
	return 0, err
}

func newClient(t *testing.T) (Client, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("hub.sh necesita sh")
	}
	home := t.TempDir()
	return Client{SSH: localExec{home: home, pre: "ruido del bashrc\\n"}, LockWait: time.Second}, home
}

var srv = domain.Server{Name: "vps", Target: "u@h"}

func initSpace(t *testing.T, c Client) (identity, recipient string) {
	t.Helper()
	id, rcp, err := secret.Space{}.NewSpaceKey()
	if err != nil {
		t.Fatal(err)
	}
	info := domain.SpaceInfo{Name: "personal", Kind: domain.SpacePersonal, Recipient: rcp, CreatedAt: time.Now()}
	if err := c.InitSpace(context.Background(), srv, info, []byte("llave-envuelta")); err != nil {
		t.Fatal(err)
	}
	return id, rcp
}

func TestSpaces(t *testing.T) {
	c, home := newClient(t)
	ctx := context.Background()
	if s, err := c.Spaces(ctx, srv); err != nil || len(s) != 0 {
		t.Fatalf("sin almacén: %v %v", s, err)
	}
	if _, _, err := c.Head(ctx, srv, "personal"); !errors.Is(err, app.ErrHubMissing) {
		t.Fatalf("espacio que no existe: %v", err)
	}
	initSpace(t, c)
	if err := c.InitSpace(ctx, srv, domain.SpaceInfo{Name: "personal", Kind: "personal", Recipient: "age1" + strings.Repeat("q", 58), CreatedAt: time.Now()},
		[]byte("x")); !errors.Is(err, app.ErrHubExists) {
		t.Fatalf("dos veces: %v", err)
	}
	if s, _ := c.Spaces(ctx, srv); len(s) != 1 || s[0] != "personal" {
		t.Fatalf("espacios: %v", s)
	}
	if k, err := c.SpaceKey(ctx, srv, "personal"); err != nil || string(k) != "llave-envuelta" {
		t.Fatalf("llave: %q %v", k, err)
	}
	if h, idx, err := c.Head(ctx, srv, "personal"); err != nil || h.Rev != 0 || idx != nil {
		t.Fatalf("head vacío: %v %v", h, err)
	}
	hub := filepath.Join(home, ".copysse-hub")
	if fi, _ := os.Stat(hub); fi.Mode().Perm() != 0o700 {
		t.Fatalf("permisos del almacén: %v", fi.Mode())
	}
	for _, bad := range []domain.SpaceInfo{{Name: "X"}, {Name: "a", Kind: "otro"}, {Name: "a", Kind: "team", Recipient: "nope"}} {
		if c.InitSpace(ctx, srv, bad, []byte("k")) == nil {
			t.Errorf("%+v debería fallar", bad)
		}
	}
}

func commitIndex(t *testing.T, c Client, base int, index []byte, objs []app.HubUpload, drop []string) (int, error) {
	t.Helper()
	return c.Commit(context.Background(), srv, "personal", app.HubCommit{BaseRev: base, Index: index, IndexSHA: sum(index),
		Objects: objs, Drop: drop})
}

func writeTemp(t *testing.T, dir, name string, data []byte) string {
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCommitFetch(t *testing.T) {
	c, home := newClient(t)
	ctx := context.Background()
	initSpace(t, c)
	local := t.TempDir()
	obj := []byte("objeto cifrado")
	name := sum(obj)
	up := []app.HubUpload{{Name: name + ".age", Path: writeTemp(t, local, "o", obj)}}
	rev, err := commitIndex(t, c, 0, []byte("indice 1"), up, nil)
	if err != nil || rev != 1 {
		t.Fatalf("commit: %d %v", rev, err)
	}
	h, idx, err := c.Head(ctx, srv, "personal")
	if err != nil || h.Rev != 1 || string(idx) != "indice 1" {
		t.Fatalf("head: %+v %q %v", h, idx, err)
	}
	// Compare-and-swap: sobre una revisión vieja, ErrHubStale.
	if _, err := commitIndex(t, c, 0, []byte("otro"), nil, nil); !errors.Is(err, app.ErrHubStale) {
		t.Fatalf("stale: %v", err)
	}
	dst := t.TempDir()
	want := []app.HubObject{{Name: name, Size: int64(len(obj))}}
	if err := c.FetchObjects(ctx, srv, "personal", want, dst); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dst, name+".age")); !bytes.Equal(got, obj) {
		t.Fatalf("objeto: %q", got)
	}
	// Un objeto cambiado en el servidor no pasa la comprobación de sha256.
	sp := filepath.Join(home, ".copysse-hub", "spaces", "personal")
	writeTemp(t, filepath.Join(sp, "objects"), name+".age", []byte("cambiado!!"))
	if err := c.FetchObjects(ctx, srv, "personal", want, t.TempDir()); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("sha: %v", err)
	}
	missing := []app.HubObject{{Name: strings.Repeat("0", 64), Size: 1}}
	if err := c.FetchObjects(ctx, srv, "personal", missing, t.TempDir()); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("falta: %v", err)
	}
	// Un índice cambiado tampoco.
	writeTemp(t, filepath.Join(sp, "index"), "1.age", []byte("indice X"))
	if _, _, err := c.Head(ctx, srv, "personal"); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("índice cambiado: %v", err)
	}
	writeTemp(t, filepath.Join(sp, "index"), "1.age", []byte("indice 1"))
	// Borrar lo que sobra y quedarse con 10 índices.
	bad := []string{"objects/" + name + ".age", "objects/../../escape"}
	if _, err := commitIndex(t, c, 1, []byte("x"), nil, bad); err == nil {
		t.Fatal("un nombre de borrado no válido debe fallar")
	}
	for i := 1; i <= 11; i++ {
		var drop []string
		if i == 1 {
			drop = bad[:1]
		}
		if _, err := commitIndex(t, c, i, []byte("indice"+string(rune('a'+i))), nil, drop); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(sp, "objects", name+".age")); !os.IsNotExist(err) {
		t.Fatal("el objeto que sobra sigue")
	}
	ents, _ := os.ReadDir(filepath.Join(sp, "index"))
	if len(ents) != 10 {
		t.Fatalf("índices guardados: %d", len(ents))
	}
}

func TestLock(t *testing.T) {
	c, home := newClient(t)
	initSpace(t, c)
	lock := filepath.Join(home, ".copysse-hub", "spaces", "personal", "lock")
	if err := os.Mkdir(lock, 0o700); err != nil {
		t.Fatal(err)
	}
	writeTemp(t, lock, "owner", []byte("otro 1 "+itoa(time.Now().Unix())+" commit\n"))
	if _, err := commitIndex(t, c, 0, []byte("i"), nil, nil); !errors.Is(err, app.ErrHubLocked) {
		t.Fatalf("candado ocupado: %v", err)
	}
	// Uno de más de 120 s se da por abandonado.
	writeTemp(t, lock, "owner", []byte("otro 1 "+itoa(time.Now().Add(-5*time.Minute).Unix())+" commit\n"))
	if _, err := commitIndex(t, c, 0, []byte("i"), nil, nil); err != nil {
		t.Fatalf("candado abandonado: %v", err)
	}
	if _, err := os.Stat(lock); !os.IsNotExist(err) {
		t.Fatal("el candado debe soltarse")
	}
	if c.lockWait() != "1" || (Client{}).lockWait() != "15" {
		t.Fatal("espera del candado")
	}
	if left, _ := filepath.Glob(lock + ".stale.*"); len(left) != 0 {
		t.Fatalf("restos del candado roto: %v", left)
	}
}

// TestLockBreakRace (B2): quien ve un candado abandonado y va a romperlo,
// pero llega tarde (otro ya lo rompió y puso uno nuevo), no rompe el nuevo.
// El mv falso hace de ese otro proceso: justo antes de apartar el candado,
// lo cambia por uno recién hecho.
func TestLockBreakRace(t *testing.T) {
	c, home := newClient(t)
	initSpace(t, c)
	sp := filepath.Join(home, ".copysse-hub", "spaces", "personal")
	lock := filepath.Join(sp, "lock")
	must(t, os.Mkdir(lock, 0o700))
	old := "otro 1 " + itoa(time.Now().Add(-5*time.Minute).Unix()) + " commit\n"
	writeTemp(t, lock, "owner", []byte(old))
	fresh := "nuevo 2 " + itoa(time.Now().Unix()) + " commit\n"
	realMv, err := exec.LookPath("mv")
	must(t, err)
	bin := t.TempDir()
	fake := "#!/bin/sh\ncase $1 in */lock) if [ ! -e " + bin + "/hecho ]; then : >" + bin + "/hecho\n" +
		"  rm -rf \"$1\" && mkdir \"$1\" && printf '" + strings.TrimSuffix(fresh, "\n") + "\\n' >\"$1/owner\"; fi ;; esac\n" +
		"exec " + realMv + " \"$@\"\n"
	writeTemp(t, bin, "mv", []byte(fake))
	must(t, os.Chmod(filepath.Join(bin, "mv"), 0o700))
	c.SSH = localExec{home: home, env: []string{"PATH=" + bin + ":" + os.Getenv("PATH")}}
	if _, err := commitIndex(t, c, 0, []byte("i"), nil, nil); !errors.Is(err, app.ErrHubLocked) {
		t.Fatalf("el candado nuevo debe seguir ocupado: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(lock, "owner")); err != nil || string(got) != fresh {
		t.Fatalf("se rompió el candado nuevo: %q %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(sp, "HEAD")); !os.IsNotExist(err) {
		t.Fatal("se confirmó sin el candado")
	}
}

// TestHubIsHome (B6): ni la carpeta personal ni una que la contenga, tampoco
// a través de un enlace: purge haría rm -rf de ellas.
func TestHubIsHome(t *testing.T) {
	c, home := newClient(t)
	ctx := context.Background()
	writeTemp(t, home, "hub.json", []byte("{}"))
	for name, target := range map[string]string{"casa": ".", "arriba": ".."} {
		must(t, os.Symlink(target, filepath.Join(home, name)))
		s := domain.Server{Name: "x", Target: "u@h", HubDir: "~/" + name}
		if err := c.Purge(ctx, s); !errors.Is(err, app.ErrMisconfig) {
			t.Errorf("%s: %v", name, err)
		}
		if _, err := c.Spaces(ctx, s); !errors.Is(err, app.ErrMisconfig) {
			t.Errorf("%s spaces: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(home, "hub.json")); err != nil {
		t.Fatal("se borró la carpeta personal")
	}
	// R10: ~/.ssh tampoco, ni directamente ni a través de un enlace (aunque
	// tenga hub.json); la validación de domain no llega a un enlace.
	ssh := filepath.Join(home, ".ssh")
	must(t, os.MkdirAll(ssh, 0o700))
	writeTemp(t, ssh, "hub.json", []byte("{}"))
	must(t, os.Symlink(".ssh", filepath.Join(home, "llaves")))
	if err := c.Purge(ctx, domain.Server{Name: "x", Target: "u@h", HubDir: "~/llaves"}); !errors.Is(err, app.ErrMisconfig) {
		t.Errorf("~/llaves: %v", err)
	}
	for _, dir := range []string{"~/.ssh", ".ssh/x", home + "/.ssh"} {
		cmd := exec.Command("sh", "-c", script, "hub", "purge", dir)
		cmd.Env = append(os.Environ(), "HOME="+home)
		if err := cmd.Run(); err == nil || cmd.ProcessState.ExitCode() != exitUsage {
			t.Errorf("hub.sh %s: %v", dir, err)
		}
	}
	if _, err := os.Stat(filepath.Join(ssh, "hub.json")); err != nil {
		t.Fatal("se borró ~/.ssh")
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func TestCreds(t *testing.T) {
	c, home := newClient(t)
	ctx := context.Background()
	initSpace(t, c)
	data := []byte("entrega cifrada")
	exp := time.Now().Add(time.Hour)
	name := domain.CredObjectName(exp, sum(data))
	_, err := c.Commit(ctx, srv, "personal", app.HubCommit{Index: []byte("i"), IndexSHA: sum([]byte("i")),
		Creds: []app.HubUpload{{Name: name, Path: writeTemp(t, t.TempDir(), "c", data)}}})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := c.TakeCred(ctx, srv, "personal", name, true, &out); err != nil || out.String() != string(data) {
		t.Fatalf("keep: %q %v", out.String(), err)
	}
	out.Reset()
	if err := c.TakeCred(ctx, srv, "personal", name, false, &out); err != nil || out.String() != string(data) {
		t.Fatalf("take: %v", err)
	}
	// Ya apartada: nadie más puede tomarla.
	if err := c.TakeCred(ctx, srv, "personal", name, false, io.Discard); !errors.Is(err, app.ErrDeliveryGone) {
		t.Fatalf("dos veces: %v", err)
	}
	if err := c.ReturnCred(ctx, srv, "personal", name); err != nil {
		t.Fatal(err)
	}
	// Caducada: se borra en la siguiente orden, sea cual sea.
	cd := filepath.Join(home, ".copysse-hub", "spaces", "personal", "credenciales")
	if err := os.Rename(filepath.Join(cd, name), filepath.Join(cd, "1000-"+sum(data)+".age")); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Spaces(ctx, srv); err != nil {
		t.Fatal(err)
	}
	if ents, _ := os.ReadDir(cd); len(ents) != 0 {
		t.Fatalf("la caducada sigue: %v", ents)
	}
	if c.TakeCred(ctx, srv, "personal", "../x", false, io.Discard) == nil || c.ReturnCred(ctx, srv, "X", name) == nil {
		t.Fatal("nombres no válidos")
	}
}

func TestProbeAndAdmin(t *testing.T) {
	c, home := newClient(t)
	ctx := context.Background()
	f, err := c.Probe(ctx, srv)
	if err != nil || f.OS == "" || !f.Tools["sh"] || f.HubExists || f.User == "" {
		t.Fatalf("probe: %+v %v", f, err)
	}
	// copysse en ~/.local/bin (donde lo deja --install-copysse): ruta y
	// versión con `copysse version` (no --version). La shell de login de la
	// prueba no es la del usuario (que podría encontrar su copysse).
	t.Setenv("SHELL", "/bin/sh")
	t.Setenv("PATH", "/usr/bin:/bin")
	bin := filepath.Join(home, ".local", "bin", "copysse")
	if err := os.MkdirAll(filepath.Dir(bin), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n[ \"$1\" = version ] && echo 'copysse 9.9.9'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if f, _ = c.Probe(ctx, srv); f.CopyssePath != bin || f.Versions["copysse"] != "copysse 9.9.9" {
		t.Fatalf("copysse en el servidor: %q %q", f.CopyssePath, f.Versions["copysse"])
	}
	initSpace(t, c)
	hub := filepath.Join(home, ".copysse-hub")
	if err := os.Chmod(hub, 0o755); err != nil {
		t.Fatal(err)
	}
	if f, _ = c.Probe(ctx, srv); !f.HubExists || f.HubMode != "drwxr-xr-x" || f.OpenPerms == 0 {
		t.Fatalf("permisos abiertos: %+v", f)
	}
	if err := c.FixPerms(ctx, srv); err != nil {
		t.Fatal(err)
	}
	if f, _ = c.Probe(ctx, srv); f.HubMode != "drwx------" || f.OpenPerms != 0 {
		t.Fatalf("tras chmod: %+v", f)
	}
	// purge solo borra un almacén de verdad.
	notHub := domain.Server{Name: "x", Target: "u@h", HubDir: "~/no-es-hub"}
	if err := os.MkdirAll(filepath.Join(home, "no-es-hub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := c.Purge(ctx, notHub); err == nil || !strings.Contains(err.Error(), "no es un almacén") {
		t.Fatalf("purge de algo ajeno: %v", err)
	}
	if err := c.Purge(ctx, srv); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(hub); !os.IsNotExist(err) {
		t.Fatal("purge")
	}
	if dfAvail("x") != -1 || dfAvail("/dev 1 2 abc /") != -1 {
		t.Fatal("dfAvail")
	}
}

func TestCallErrors(t *testing.T) {
	ctx := context.Background()
	if _, err := (Client{SSH: localExec{code: 255}}).Spaces(ctx, domain.Server{Target: "h", HubDir: "/tmp/x"}); err == nil {
		t.Fatal("el almacén nunca va en /tmp")
	}
	for code, want := range map[int]error{exitStale: app.ErrHubStale, exitLocked: app.ErrHubLocked, exitNoTool: app.ErrEnvIncomplete,
		exitBadHead: app.ErrIntegrity, exitUsage: app.ErrMisconfig, exitMissing: app.ErrHubMissing} {
		if err := (Client{SSH: localExec{code: code}}).call(ctx, srv, "x", nil, nil, io.Discard); !errors.Is(err, want) {
			t.Errorf("código %d: %v", code, err)
		}
	}
	for _, code := range []int{exitUpload, exitNotHub, 99} {
		if err := (Client{SSH: localExec{code: code}}).call(ctx, srv, "x", nil, nil, io.Discard); err == nil {
			t.Errorf("código %d sin error", code)
		}
	}
	if exitError("take", exitNoObject) != app.ErrDeliveryGone || !errors.Is(exitError("fetch", exitNoObject), app.ErrIntegrity) {
		t.Fatal("exitNoObject")
	}
	// Sin marca: la shell de login no es POSIX.
	c := Client{SSH: localExec{home: t.TempDir()}}
	if err := c.call(ctx, srv, "nada", nil, nil, io.Discard); err == nil {
		t.Fatal("orden desconocida")
	}
}

func TestMarkWriter(t *testing.T) {
	var out bytes.Buffer
	m := &markWriter{dst: &out}
	for _, chunk := range []string{"basura @@copysse-hub-1@@ no\n@@copy", "sse-hub-1@@\ndatos", " y más"} {
		_, _ = m.Write([]byte(chunk))
	}
	if !m.seen || out.String() != "datos y más" {
		t.Fatalf("marca: %v %q", m.seen, out.String())
	}
	big := &markWriter{dst: io.Discard}
	_, _ = big.Write(bytes.Repeat([]byte("x"), 70<<10))
	if big.seen || len(big.pre) > 64<<10 {
		t.Fatal("preámbulo enorme")
	}
	lw := &limitWriter{max: 2}
	_, _ = lw.Write([]byte("abc"))
	if !lw.over {
		t.Fatal("limitWriter")
	}
}

func TestObjects(t *testing.T) {
	o := Objects{Cipher: secret.Space{}}
	id, rcp, _ := secret.Space{}.NewSpaceKey()
	dir := t.TempDir()
	src := writeTemp(t, dir, "plano", []byte("contenido"))
	sha, size, err := o.SealFile(rcp, src, dir)
	if err != nil || size == 0 || !domain.ValidObject(sha) {
		t.Fatalf("seal: %v", err)
	}
	dst := filepath.Join(dir, "abierto")
	if err := o.OpenFile(id, filepath.Join(dir, sha+".age"), dst); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dst); string(b) != "contenido" {
		t.Fatalf("%q", b)
	}
	other, _, _ := secret.Space{}.NewSpaceKey()
	bad := filepath.Join(dir, "otro")
	if err := o.OpenFile(other, filepath.Join(dir, sha+".age"), bad); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("otra llave: %v", err)
	}
	if _, err := os.Stat(bad); !os.IsNotExist(err) {
		t.Fatal("no debe quedar nada a medias")
	}
	name, path, err := o.SealBytes(rcp, []byte("x"), dir, "123-")
	if err != nil || !domain.ValidCredObject(name) || filepath.Base(path) != name {
		t.Fatalf("SealBytes: %s %v", name, err)
	}
	if _, _, err := (Objects{}).SealBytes(rcp, nil, dir, ""); !errors.Is(err, app.ErrMisconfig) {
		t.Fatal("sin cifrador")
	}
}
