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
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/remote"
	"copysse/internal/infra/secret"
)

const gateTeam = "acme"

var teamSrv = domain.Server{Name: "vps-acme", Target: "copysse-acme@h", Team: gateTeam}

// gateExec hace de sshd con la llave de un miembro: ejecuta SIEMPRE la orden
// forzada del grupo, desde la carpeta del usuario, con lo que pidió el
// cliente en SSH_ORIGINAL_COMMAND (la orden ya citada, como la manda ssh).
type gateExec struct{ home string }

func (g gateExec) Exec(ctx context.Context, _ domain.Server, argv []string, in io.Reader, out io.Writer) (int, error) {
	return g.run(ctx, strings.Join(remote.QuoteAll(argv), " "), in, out)
}

func (g gateExec) run(ctx context.Context, original string, in io.Reader, out io.Writer) (int, error) {
	cmd := exec.CommandContext(ctx, "sh", "-c", ForcedCommand(gateTeam, ".copysse-hub"))
	cmd.Dir, cmd.Stdin, cmd.Stdout = g.home, in, out
	cmd.Env = []string{"HOME=" + g.home, "PATH=/usr/bin:/bin", "SSH_ORIGINAL_COMMAND=" + original}
	err := cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode(), nil
	}
	return 0, err
}

// newGate instala la puerta como lo haría setup_team.sh y devuelve un
// cliente que entra por ella.
func newGate(t *testing.T) (Client, gateExec) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("la puerta necesita sh")
	}
	home := t.TempDir()
	for rel, body := range GateFiles() {
		p := filepath.Join(home, rel)
		mustT(t, os.MkdirAll(filepath.Dir(p), 0o700))
		mustT(t, os.WriteFile(p, []byte(body), 0o600))
	}
	g := gateExec{home: home}
	return Client{SSH: g, LockWait: time.Second}, g
}

func mustT(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// TestTeamGateRoundTrip: por la puerta funcionan las órdenes del almacén
// del grupo: crear el espacio, leerlo, subir en piezas y bajar.
func TestTeamGateRoundTrip(t *testing.T) {
	c, g := newGate(t)
	ctx := context.Background()
	_, rcp, err := secret.Space{}.NewSpaceKey()
	mustT(t, err)
	info := domain.SpaceInfo{Name: gateTeam, Kind: domain.SpaceTeam, Recipient: rcp, CreatedAt: time.Now()}
	mustT(t, c.InitSpace(ctx, teamSrv, info, []byte("llave-envuelta")))
	if sp, err := c.Spaces(ctx, teamSrv); err != nil || len(sp) != 1 || sp[0] != gateTeam {
		t.Fatalf("espacios: %v %v", sp, err)
	}
	if k, err := c.SpaceKey(ctx, teamSrv, gateTeam); err != nil || string(k) != "llave-envuelta" {
		t.Fatalf("llave: %q %v", k, err)
	}
	obj := []byte("objeto cifrado")
	op := filepath.Join(t.TempDir(), "o.age")
	mustT(t, os.WriteFile(op, obj, 0o600))
	idx := []byte("indice")
	cm := app.HubCommit{Index: idx, IndexSHA: sum(idx), Objects: []app.HubUpload{{Name: sum(obj) + ".age", Path: op}}}
	if rev, err := c.Commit(ctx, teamSrv, gateTeam, cm); err != nil || rev != 1 {
		t.Fatalf("commit: %d %v", rev, err)
	}
	head, enc, err := c.Head(ctx, teamSrv, gateTeam)
	if err != nil || head.Rev != 1 || string(enc) != "indice" {
		t.Fatalf("head: %+v %q %v", head, enc, err)
	}
	dir := t.TempDir()
	mustT(t, c.FetchObjects(ctx, teamSrv, gateTeam, []app.HubObject{{Name: sum(obj), Size: int64(len(obj))}}, dir))
	if f, err := c.Probe(ctx, teamSrv); err != nil || !f.HubExists || f.Versions["copysse"] != "" || f.Versions["claude"] != "" {
		t.Fatalf("probe por la puerta (sin ejecutar la shell de login): %+v %v", f, err)
	}
	if _, err := os.Stat(filepath.Join(g.home, ".copysse-hub", "spaces", gateTeam, "objects", sum(obj)+".age")); err != nil {
		t.Fatal(err)
	}
	cm.Creds = []app.HubUpload{{Name: "1-" + strings.Repeat("a", 64) + ".age", Path: op}}
	if _, err := c.Commit(ctx, teamSrv, gateTeam, cm); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("una cuenta nunca va a un grupo: %v", err)
	}
}

// TestTeamGateRejects: un miembro que pide cualquier otra cosa (una shell,
// otra orden, otro espacio, borrar, las entregas, un tar, inyectar órdenes,
// sftp o scp) no consigue nada: la puerta sale con 10 y no se ejecuta ni se
// escribe nada.
func TestTeamGateRejects(t *testing.T) {
	c, g := newGate(t)
	ctx := context.Background()
	_, rcp, _ := secret.Space{}.NewSpaceKey()
	mustT(t, c.InitSpace(ctx, teamSrv, domain.SpaceInfo{Name: gateTeam, Kind: domain.SpaceTeam, Recipient: rcp,
		CreatedAt: time.Now()}, []byte("k")))
	pwned := filepath.Join(g.home, "pwned")
	sha := strings.Repeat("a", 64)
	for _, cmd := range []string{"", "sh", "sh -i", "bash -c id", "/bin/sh", "hub", "hub purge", "hub head personal",
		"hub head acme;touch " + pwned, "hub head $(touch " + pwned + ")", "hub head `touch pwned`", "hub head acme && touch pwned",
		"hub head acme | sh", "hub fetch acme ../../etc/passwd", "hub take acme 1-" + sha + ".age 0",
		"hub untake acme 1-" + sha + ".age", "hub commit acme 0 " + sha + " 1 tar", "hub commit acme 0 " + sha + " 1",
		"hub init otro team age1x 1", "hub init acme personal age1x 1", "hub head ACME", "hub key acme acme",
		"internal-sftp", "/usr/lib/openssh/sftp-server", "scp -t .", "rsync --server . .", "git-upload-pack .",
		"hub head acme\nid", "hub\thead\tacme", "sh -c '" + script + "' hub purge .copysse-hub"} {
		var out bytes.Buffer
		code, err := g.run(ctx, cmd, strings.NewReader(""), &out)
		if err != nil || code != 10 {
			t.Errorf("%.60q: código %d %v (salida %q)", cmd, code, err, out.String())
		}
	}
	if _, err := os.Stat(pwned); err == nil {
		t.Fatal("se ejecutó una orden del miembro")
	}
	if _, err := os.Stat(filepath.Join(g.home, ".copysse-hub", "hub.json")); err != nil {
		t.Fatalf("el almacén tiene que seguir ahí: %v", err)
	}
}

// TestTeamFramesRejects: una subida en piezas con nombres que salen del
// almacén, tipos que no valen, tamaños que no cuadran o cabeceras mal
// hechas no deja nada (código 15) y HEAD no se mueve.
func TestTeamFramesRejects(t *testing.T) {
	c, g := newGate(t)
	ctx := context.Background()
	_, rcp, _ := secret.Space{}.NewSpaceKey()
	mustT(t, c.InitSpace(ctx, teamSrv, domain.SpaceInfo{Name: gateTeam, Kind: domain.SpaceTeam, Recipient: rcp,
		CreatedAt: time.Now()}, []byte("k")))
	idx := frameHead("F", "index.age", "3")
	end := frameHead("E")
	for name, body := range map[string][]byte{
		"fuera":         cat(frameHead("F", "../../pwned", "2"), []byte("xx"), idx, []byte("abc"), end),
		"ssh":           cat(frameHead("F", "objects/../../../.ssh/authorized_keys", "2"), []byte("xx"), end),
		"entrega":       cat(frameHead("F", "credenciales/1-"+strings.Repeat("a", 64)+".age", "1"), []byte("x"), idx, []byte("abc"), end),
		"objeto raro":   cat(frameHead("F", "objects/x.age", "1"), []byte("x"), idx, []byte("abc"), end),
		"corto":         cat(idx, []byte("ab")),
		"sin fin":       cat(idx, []byte("abc")),
		"repetido":      cat(idx, []byte("abc"), idx, []byte("abc"), end),
		"sin relleno":   cat([]byte("F index.age 3\n"), []byte("abc"), end),
		"con salto":     cat([]byte("F index.age\n3"+strings.Repeat(" ", 85)+"\n"), []byte("abc"), end),
		"comodín":       cat(frameHead("F", "objects/*", "1"), []byte("x"), idx, []byte("abc"), end),
		"índice enorme": cat(frameHead("F", "index.age", "999999999999"), end),
	} {
		code, err := g.run(ctx, "hub commit acme 0 "+strings.Repeat("a", 64)+" 1 frames", bytes.NewReader(body), io.Discard)
		if err != nil || code != 15 {
			t.Errorf("%s: código %d %v", name, code, err)
		}
	}
	for _, p := range []string{"pwned", ".copysse-hub/pwned", ".ssh/authorized_keys", ".copysse-hub/spaces/acme/HEAD"} {
		if _, err := os.Stat(filepath.Join(g.home, p)); err == nil {
			t.Errorf("%s no debería existir", p)
		}
	}
}

func cat(parts ...[]byte) []byte { return bytes.Join(parts, nil) }

// El script del usuario del grupo lleva la puerta y hub.sh en documentos en
// línea: ninguno puede tener la línea que los cierra.
func TestTeamUserScriptEmbeds(t *testing.T) {
	for _, body := range []string{gateScript, script, setupTeamScript} {
		for _, l := range strings.Split(body, "\n") {
			if l == gateEOF || l == hubEOF {
				t.Fatalf("una línea cierra el documento en línea: %q", l)
			}
		}
	}
	s := teamUserScript()
	if !strings.Contains(s, "gate_file() {") || !strings.Contains(s, "hub_file() {") || !strings.HasSuffix(s, setupTeamScript) {
		t.Fatal("teamUserScript")
	}
}

// runTeamUser ejecuta el script del usuario del grupo como lo hace setup.sh
// (aquí como el usuario de la prueba) y devuelve su salida.
func runTeamUser(t *testing.T, home string, lines ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("sh", "-c", teamUserScript())
	cmd.Dir, cmd.Stdin = home, strings.NewReader(strings.Join(lines, "\n")+"\n")
	out, err := cmd.Output()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return string(out), ee.ExitCode()
	}
	mustT(t, err)
	return string(out), 0
}

// TestTeamUserKeys: cada llave va limitada por la puerta; quitar un miembro
// quita su línea; la misma llave con otro nombre se sustituye; cualquier
// línea que no sea de la puerta (una llave sin limitar) se quita; y la
// puerta y hub.sh quedan instalados en 0600.
func TestTeamUserKeys(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh")
	}
	home := t.TempDir()
	mustT(t, os.MkdirAll(filepath.Join(home, ".ssh"), 0o700))
	ak := filepath.Join(home, ".ssh", "authorized_keys")
	mustT(t, os.WriteFile(ak, []byte("# comentario\nssh-ed25519 AAAAsinlimite intruso\n\n"), 0o600))
	run := func(member, action, key string) string {
		out, code := runTeamUser(t, home, home, ".copysse-hub", gateTeam, member, action, key, "default:1000")
		if code != 0 {
			t.Fatalf("%s %s: código %d %s", action, member, code, out)
		}
		return out
	}
	if out := run("ana", "add", "ssh-ed25519 AAAAana"); !strings.Contains(out, "key_added=1") || !strings.Contains(out, "dropped=1") {
		t.Fatalf("añadir a ana: %s", out)
	}
	run("luis", "add", "ssh-ed25519 AAAAluis")
	if out := run("ana", "add", "ssh-ed25519 AAAAana"); !strings.Contains(out, "key_added=0") || !strings.Contains(out, "members=2") {
		t.Fatalf("otra vez ana: %s", out)
	}
	run("bea", "add", "ssh-ed25519 AAAAluis")
	if out := run("ana", "rm", ""); !strings.Contains(out, "removed=1") || !strings.Contains(out, "members=1") {
		t.Fatalf("quitar a ana: %s", out)
	}
	data, err := os.ReadFile(ak)
	mustT(t, err)
	want := `restrict,command="` + ForcedCommand(gateTeam, ".copysse-hub") + `" ssh-ed25519 AAAAluis copysse:bea` + "\n"
	if string(data) != want {
		t.Fatalf("authorized_keys:\n%s\nse esperaba:\n%s", data, want)
	}
	for rel, body := range GateFiles() {
		p := filepath.Join(home, rel)
		b, err := os.ReadFile(p)
		fi, _ := os.Stat(p)
		if err != nil || string(b) != body || fi.Mode().Perm() != 0o600 {
			t.Fatalf("%s: %v %v", rel, fi.Mode(), err)
		}
	}
	if _, code := runTeamUser(t, home, home, ".copysse-hub", gateTeam, "Mal", "add", "ssh-ed25519 AAAA", "keep"); code != 10 {
		t.Fatalf("miembro no válido: %d", code)
	}
	mustT(t, os.Remove(filepath.Join(home, GateDir, "hub.sh")))
	mustT(t, os.Symlink("/etc/passwd", filepath.Join(home, GateDir, "hub.sh")))
	if _, code := runTeamUser(t, home, home, ".copysse-hub", gateTeam, "ana", "add", "ssh-ed25519 AAAAana", "keep"); code != 25 {
		t.Fatalf("un enlace en la puerta no se sigue: %d", code)
	}
}

// TestTeamProvisionArgv: la preparación de un grupo va como root con
// `setup team` y su script; quitar un miembro no lleva llave.
func TestTeamProvisionArgv(t *testing.T) {
	req := app.ProvisionRequest{User: "copysse-acme", HubDir: ".copysse-hub", Sudo: app.SudoRoot, PublicKey: "ssh-ed25519 AAAA",
		Team: gateTeam, Member: "ana"}
	argv, err := provisionArgv(req)
	if err != nil || argv[4] != "team" || argv[5] != "copysse-acme" || argv[8] != teamUserScript() || argv[9] != gateTeam ||
		argv[10] != "ana" || argv[11] != "add" || argv[12] != "default:0" || argv[13] != "ssh-ed25519 AAAA" {
		t.Fatalf("add: %q %q %v", argv[3:8], argv[9:], err)
	}
	req.Remove, req.MaxStore, req.MaxStoreSet = true, 5<<30, true
	if argv, err := provisionArgv(req); err != nil || argv[11] != "rm" || argv[12] != "set:5368709120" || argv[13] != "" {
		t.Fatalf("rm: %v", err)
	}
	req.Adopt = true
	if _, err := provisionArgv(req); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("un grupo nunca adopta una cuenta: %v", err)
	}
	for _, bad := range []app.ProvisionRequest{{User: "copysse", Team: gateTeam, Member: "ana", Sudo: app.SudoRoot},
		{User: "copysse-acme", Team: gateTeam, Member: "Ana", Sudo: app.SudoRoot, PublicKey: "ssh-ed25519 A"},
		{User: "copysse-acme", Team: gateTeam, Member: "ana", Sudo: app.SudoRoot}} {
		if _, err := provisionArgv(bad); err == nil {
			t.Errorf("%+v debería fallar", bad)
		}
	}
	d := Client{}.Describe(domain.Server{Target: "admin@h"}, app.ProvisionRequest{User: "copysse-acme", HubDir: ".copysse-hub",
		Sudo: app.SudoPassword, Team: gateTeam, Member: "ana", Remove: true})
	if !strings.Contains(d, "setup team copysse-acme .copysse-hub 0 '<script del usuario del grupo>' acme ana rm default:0") {
		t.Fatal(d)
	}
	f := parseFacts("created=1\nremoved=1\nmembers=3\ndropped=2\nreplaced=1\nkeys2=1\nsshd=keysfile,ca\nmax_store=0\n" +
		"linger=off_failed\ncut=0\n")
	if !f.Created || !f.Removed || f.Members != 3 || f.Dropped != 2 || !f.Replaced || !f.Keys2Moved || f.SSHD != "keysfile,ca" ||
		f.MaxStore != 0 || !f.LingerOffFailed || !f.Uncut {
		t.Fatalf("%+v", f)
	}
	if f := parseFacts("max_store=-\n"); f.MaxStore != -1 {
		t.Fatalf("sin tope puesto: %+v", f)
	}
}
