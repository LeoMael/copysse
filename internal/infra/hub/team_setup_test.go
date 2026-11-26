package hub

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
)

// teamUserHome es la carpeta de un usuario de grupo con una llave sin
// limitar en authorized_keys2 (lo que dejaría una cuenta que ya tuvo shell).
func teamUserHome(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("sh")
	}
	home := t.TempDir()
	mustT(t, os.MkdirAll(filepath.Join(home, ".ssh"), 0o700))
	mustT(t, os.WriteFile(filepath.Join(home, ".ssh", "authorized_keys2"), []byte("ssh-ed25519 AAAAsinlimite x\n"), 0o600))
	return home
}

func teamUser(t *testing.T, home string, lines ...string) string {
	t.Helper()
	out, code := runTeamUser(t, home, append([]string{home, ".copysse-hub", gateTeam}, lines...)...)
	if code != 0 {
		t.Fatalf("%q: código %d %s", lines, code, out)
	}
	return out
}

// TestTeamUserCleanup: B1, se aparta authorized_keys2; B3, cambiar la llave
// de un miembro da replaced=1 (root corta entonces sus sesiones); y el
// tope del almacén: default solo si no hay, set siempre, keep no lo toca.
func TestTeamUserCleanup(t *testing.T) {
	home := teamUserHome(t)
	out := teamUser(t, home, "ana", "add", "ssh-ed25519 AAAAana", "default:1000")
	if !strings.Contains(out, "keys2=1") || !strings.Contains(out, "replaced=0") || !strings.Contains(out, "max_store=1000") {
		t.Fatalf("primera vez: %s", out)
	}
	if _, err := os.Lstat(filepath.Join(home, ".ssh", "authorized_keys2")); err == nil {
		t.Fatal("authorized_keys2 sigue ahí")
	}
	if m, _ := filepath.Glob(filepath.Join(home, ".ssh", "authorized_keys2.apartado-por-copysse.*")); len(m) != 1 {
		t.Fatalf("apartado: %v", m)
	}
	out = teamUser(t, home, "ana", "add", "ssh-ed25519 AAAAnueva", "default:2000")
	if !strings.Contains(out, "replaced=1") || !strings.Contains(out, "keys2=0") || !strings.Contains(out, "max_store=1000") {
		t.Fatalf("cambiar la llave de ana: %s", out)
	}
	if out = teamUser(t, home, "ana", "add", "ssh-ed25519 AAAAnueva", "set:0"); !strings.Contains(out, "replaced=0") ||
		!strings.Contains(out, "max_store=0") {
		t.Fatalf("la misma llave otra vez: %s", out)
	}
	if out = teamUser(t, home, "ana", "rm", "", "keep"); !strings.Contains(out, "max_store=0") {
		t.Fatalf("keep: %s", out)
	}
	fi, err := os.Stat(filepath.Join(home, GateDir, "max_store"))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("max_store: %v %v", fi, err)
	}
	mustT(t, os.Symlink("/etc/passwd", filepath.Join(home, ".ssh", "authorized_keys2")))
	teamUser(t, home, "luis", "add", "ssh-ed25519 AAAAluis", "keep")
	if _, err := os.Stat("/etc/passwd"); err != nil {
		t.Fatal("apartar un enlace no toca lo que nombra")
	}
	for _, bad := range [][]string{{"ana", "add", "ssh-ed25519 A", "otro"}, {"ana", "add", "ssh-ed25519 A", "set:x"}} {
		if _, code := runTeamUser(t, home, append([]string{home, ".copysse-hub", gateTeam}, bad...)...); code != 10 {
			t.Errorf("%q: %d", bad, code)
		}
	}
	if _, code := runTeamUser(t, home, home, GateDir, gateTeam, "ana", "rm", "", "keep"); code != 10 {
		t.Errorf("la puerta como almacén: %d", code)
	}
}

// TestTeamUserList: ls lista las etiquetas de la puerta, cuenta las demás
// líneas y no cambia nada (ni aparta authorized_keys2 ni quita líneas).
func TestTeamUserList(t *testing.T) {
	home := teamUserHome(t)
	teamUser(t, home, "ana", "add", "ssh-ed25519 AAAAana", "default:1000")
	teamUser(t, home, "luis", "add", "ssh-ed25519 AAAAluis", "keep")
	ak := filepath.Join(home, ".ssh", "authorized_keys")
	f, err := os.OpenFile(ak, os.O_APPEND|os.O_WRONLY, 0)
	mustT(t, err)
	_, err = f.WriteString("ssh-ed25519 AAAAintruso copysse:mallory\n")
	mustT(t, err)
	mustT(t, f.Close())
	mustT(t, os.WriteFile(filepath.Join(home, ".ssh", "authorized_keys2"), []byte("x\n"), 0o600))
	before, err := os.ReadFile(ak)
	mustT(t, err)
	out := teamUser(t, home, "", "ls", "", "keep")
	k := parseTeamKeys(out)
	if len(k.Members) != 2 || k.Members[0] != "ana" || k.Members[1] != "luis" || k.Others != 1 || !k.Keys2 ||
		k.MaxStore != 1000 || !strings.HasSuffix(out, "end=1\n") {
		t.Fatalf("ls: %q %+v", out, k)
	}
	after, err := os.ReadFile(ak)
	mustT(t, err)
	if string(after) != string(before) {
		t.Fatal("ls cambió authorized_keys")
	}
	if _, err := os.Stat(filepath.Join(home, ".ssh", "authorized_keys2")); err != nil {
		t.Fatal("ls apartó authorized_keys2")
	}
	for _, bad := range [][]string{{"ana", "ls", "", "keep"}, {"", "ls", "", "set:1"}, {"", "ls", "ssh-ed25519 A", "keep"}} {
		if _, code := runTeamUser(t, home, append([]string{home, ".copysse-hub", gateTeam}, bad...)...); code != 10 {
			t.Errorf("%q: %d", bad, code)
		}
	}
}

// TestListKeysArgv: listar va con «ls keep» y sin miembro ni llave.
func TestListKeysArgv(t *testing.T) {
	req := app.ProvisionRequest{User: "copysse-acme", HubDir: ".copysse-hub", Sudo: app.SudoNoPasswd, Team: gateTeam}
	argv, err := listKeysArgv(req)
	if err != nil || argv[0] != "sudo" || argv[6] != "team" || argv[11] != gateTeam || argv[12] != "" || argv[13] != "ls" ||
		argv[14] != "keep" || argv[15] != "" {
		t.Fatalf("%q %v", argv, err)
	}
	req.User = "copysse"
	if _, err := listKeysArgv(req); err == nil {
		t.Fatal("el usuario de un grupo es copysse-<grupo>")
	}
	k := parseTeamKeys("member=ana\nmember=Mal\nothers=2\nkeys2=1\nmax_store=-\nend=1\n")
	if len(k.Members) != 1 || k.Others != 2 || !k.Keys2 || k.MaxStore != -1 {
		t.Fatalf("%+v", k)
	}
}

// TestRootTeamArgs: setup.sh, en un grupo, nunca adopta una cuenta (B1),
// exige el tope con su forma y deja ls sin miembro, sin llave y con keep;
// una petición buena sin root acaba en 21 sin tocar nada.
func TestRootTeamArgs(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("necesita sh y no ser root")
	}
	run := func(args ...string) int {
		cmd := exec.Command("sh", append([]string{"-c", setupScript, "setup", "team", "copysse-acme", ".copysse-hub"}, args...)...)
		return exitCode(t, cmd.Run())
	}
	key := "ssh-ed25519 AAAAKEY"
	for _, good := range [][]string{{"0", "s", gateTeam, "ana", "add", "default:10", key}, {"0", "s", gateTeam, "ana", "rm", "set:0", ""},
		{"0", "s", gateTeam, "", "ls", "keep", ""}} {
		if c := run(good...); c != 21 {
			t.Errorf("%q sin root: %d", good, c)
		}
	}
	for _, bad := range [][]string{{"1", "s", gateTeam, "ana", "add", "default:10", key}, {"0", "s", gateTeam, "ana", "add", "keep", key},
		{"0", "s", gateTeam, "ana", "add", "set:x", key}, {"0", "s", gateTeam, "ana", "ls", "keep", ""},
		{"0", "s", gateTeam, "", "ls", "set:1", ""}, {"0", "s", gateTeam, "ana", "rm", "set:1", key},
		{"0", "s", gateTeam, "", "add", "set:1", key}} {
		if c := run(bad...); c != 10 {
			t.Errorf("%q: código %d", bad, c)
		}
	}
}
