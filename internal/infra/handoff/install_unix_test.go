//go:build unix

package handoff

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// fakeIDs pone delante en el PATH un id y un getent falsos: el usuario es
// «yo», su grupo principal se llama gn y tiene el gid gid; getent group
// responde group y getent passwd, passwd. Devuelve el entorno.
func fakeIDs(t *testing.T, gn, gid, group, passwd string) []string {
	t.Helper()
	dir := t.TempDir()
	id := "#!/bin/sh\ncase \"$1\" in -un) echo yo;; -gn) echo " + gn + ";; -g) echo " + gid + ";; *) exit 1;; esac\n"
	getent := "#!/bin/sh\ncase \"$1\" in group) printf '%s\\n' '" + group + "';; passwd) printf '" + passwd +
		"';; *) exit 2;; esac\n"
	mustAll(t, os.WriteFile(filepath.Join(dir, "id"), []byte(id), 0o700),
		os.WriteFile(filepath.Join(dir, "getent"), []byte(getent), 0o700))
	return []string{"PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH")}
}

// withTools pone delante en el PATH de env unas órdenes falsas (nombre →
// script).
func withTools(t *testing.T, env []string, tools map[string]string) []string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range tools {
		mustAll(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o700))
	}
	out := slices.Clone(env)
	for i, kv := range out {
		if rest, ok := strings.CutPrefix(kv, "PATH="); ok {
			out[i] = "PATH=" + dir + string(os.PathListSeparator) + rest
		}
	}
	return out
}

// filesNSS es un nsswitch.conf con las cuentas y los grupos solo en archivos.
const filesNSS = "passwd: files systemd\ngroup: files systemd # ldap\nhosts: files dns\n"

// nss da los cambios del script (localShell.swap) para que lea conf como
// /etc/nsswitch.conf y vea sssd corriendo solo si sssd.
func nss(t *testing.T, conf string, sssd bool) []string {
	t.Helper()
	dir := t.TempDir()
	p, sock := filepath.Join(dir, "nsswitch.conf"), filepath.Join(dir, "sss-nss")
	mustAll(t, os.WriteFile(p, []byte(conf), 0o600))
	if sssd {
		mustAll(t, os.WriteFile(sock, nil, 0o600))
	}
	return []string{"/etc/nsswitch.conf", p, "/var/lib/sss/pipes/nss", sock}
}

// dirGID es el gid de la carpeta p.
func dirGID(t *testing.T, p string) string {
	t.Helper()
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	return strconv.FormatUint(uint64(fi.Sys().(*syscall.Stat_t).Gid), 10)
}

// installHome es un $HOME 0700 con ~/.local y el binario que se sube.
func installHome(t *testing.T) (home, bin string) {
	home = t.TempDir()
	mustAll(t, os.Chmod(home, 0o700), os.Mkdir(filepath.Join(home, ".local"), 0o700))
	bin = filepath.Join(t.TempDir(), "copysse")
	mustAll(t, os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o700))
	return home, bin
}

// TestInstallScript: el script de --install-copysse (con sh de verdad) se
// niega con una carpeta que puede escribir un grupo que no es el privado
// del usuario (código 3) o si lo que llegó no es lo que se subió (código
// 4); si todo está bien, instala y dice dónde.
func TestInstallScript(t *testing.T) {
	home, bin := installHome(t)
	notPrivate := fakeIDs(t, "users", "100", "users:x:100:yo,otro", "")
	l := Link{SSH: localShell{home: home, env: notPrivate}}
	srv := domain.Server{Target: "copysse@vps"}
	p, err := l.Install(context.Background(), srv, bin)
	if err != nil || p != filepath.Join(home, ".local", "bin", "copysse") || !fileExists(p) {
		t.Fatalf("instalar: %q %v", p, err)
	}
	mustAll(t, os.Chmod(filepath.Join(home, ".local"), 0o770))
	if _, err := l.Install(context.Background(), srv, bin); !errors.Is(err, app.ErrEnvIncomplete) ||
		!strings.Contains(err.Error(), "pueden escribir otros") {
		t.Fatalf("carpeta escribible por el grupo: %v", err)
	}
	mustAll(t, os.Chmod(filepath.Join(home, ".local"), 0o700))
	l.SSH = localShell{home: home, corrupt: true, env: notPrivate}
	if _, err := l.Install(context.Background(), srv, bin); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("sha256 distinto: %v", err)
	}
}

// TestInstallScriptPrivateGroup (B-6 y los menores de R2-5): la escritura
// de grupo vale con el grupo privado del usuario (umask 002), y solo si se
// puede asegurar: no si tiene otro miembro, si es el principal de otro
// usuario, si no se llama como él, si otro grupo tiene su gid, si el
// usuario no sale en getent passwd (un directorio que no se enumera) o si
// las cuentas vienen de LDAP o de un sssd que corre; la de otros, nunca.
func TestInstallScriptPrivateGroup(t *testing.T) {
	home, bin := installHome(t)
	local := filepath.Join(home, ".local")
	g := dirGID(t, local)
	me := "yo:x:1000:" + g + "::/home/yo:/bin/sh\\n"
	group, sss := "yo:x:"+g+":", "passwd: sss files\ngroup: sss files\n"
	cases := []struct {
		name, gn, group, passwd, conf string
		sssd                          bool
		mode                          os.FileMode
		ok                            bool
	}{
		{"privado", "yo", group, me + "otro:x:1001:50::/o:/bin/sh\\n", filesNSS, false, 0o770, true},
		{"con otro miembro", "yo", "yo:x:" + g + ":otro", me, filesNSS, false, 0o770, false},
		{"principal de otro", "yo", group, me + "otro:x:1001:" + g + "::/o:/bin/sh\\n", filesNSS, false, 0o770, false},
		{"no se llama como el usuario", "users", "users:x:" + g + ":", me, filesNSS, false, 0o770, false},
		{"gid repetido", "yo", group + "\nstaff:x:" + g + ":otro", me, filesNSS, false, 0o770, false},
		{"el usuario no sale en la lista", "yo", group, "otro:x:1001:50::/o:/bin/sh\\n", filesNSS, false, 0o770, false},
		{"cuentas en LDAP", "yo", group, me, "passwd: files ldap\ngroup: files ldap\n", false, 0o770, false},
		{"sin la línea group", "yo", group, me, "passwd: files\n", false, 0o770, false},
		{"sss con sssd corriendo", "yo", group, me, sss, true, 0o770, false},
		{"sss sin sssd", "yo", group, me, sss, false, 0o770, true},
		{"escritura de otros", "yo", group, me, filesNSS, false, 0o772, false},
	}
	for _, c := range cases {
		mustAll(t, os.Chmod(local, c.mode))
		l := Link{SSH: localShell{home: home, env: fakeIDs(t, c.gn, g, c.group, c.passwd), swap: nss(t, c.conf, c.sssd)}}
		p, err := l.Install(context.Background(), domain.Server{Target: "copysse@vps"}, bin)
		if c.ok != (err == nil) || !c.ok && !strings.Contains(fmt.Sprint(err), "pueden escribir otros") {
			t.Errorf("%s: %q %v", c.name, p, err)
		}
	}
}

// TestInstallScriptACL (R2-5): con una ACL los bits de grupo son la máscara
// y no dicen quién escribe, así que una carpeta con ACL se rechaza aunque el
// grupo sea el privado: por el «+» de ls -ld o, si ls no lo enseña, por una
// entrada con nombre en getfacl. Con setfacl de verdad, si se puede.
func TestInstallScriptACL(t *testing.T) {
	home, bin := installHome(t)
	local := filepath.Join(home, ".local")
	mustAll(t, os.Chmod(local, 0o770))
	g := dirGID(t, local)
	ids := fakeIDs(t, "yo", g, "yo:x:"+g+":", "yo:x:1000:"+g+"::/home/yo:/bin/sh\\n")
	ls, err := exec.LookPath("ls")
	if err != nil {
		t.Fatal(err)
	}
	plusLS := "#!/bin/sh\n'" + ls + "' \"$@\" | awk '{ $1 = $1 \"+\"; print }'\n"
	acl := func(entries string) string {
		return "#!/bin/sh\nprintf '# file: x\\nuser::rwx\\n" + entries + "other::---\\n'\n"
	}
	cases := []struct {
		name  string
		tools map[string]string
		ok    bool
	}{
		{"sin ACL", map[string]string{"getfacl": acl("group::rwx\\n")}, true},
		{"«+» en ls -ld", map[string]string{"ls": plusLS, "getfacl": acl("group::rwx\\n")}, false},
		{"usuario con nombre en getfacl", map[string]string{"getfacl": acl("user:otro:rwx\\ngroup::rwx\\nmask::rwx\\n")}, false},
		{"grupo con nombre por defecto", map[string]string{"getfacl": acl("group::rwx\\ndefault:group:staff:rwx\\n")}, false},
	}
	srv := domain.Server{Target: "copysse@vps"}
	for _, c := range cases {
		l := Link{SSH: localShell{home: home, env: withTools(t, ids, c.tools), swap: nss(t, filesNSS, false)}}
		p, err := l.Install(context.Background(), srv, bin)
		if c.ok != (err == nil) || !c.ok && !strings.Contains(fmt.Sprint(err), "tiene una ACL") {
			t.Errorf("%s: %q %v", c.name, p, err)
		}
	}
	if exec.Command("setfacl", "-m", "u:nobody:rwx", local).Run() != nil {
		t.Log("sin setfacl (o sin ACL en este sistema de archivos): solo con ls y getfacl falsos")
		return
	}
	l := Link{SSH: localShell{home: home, env: ids, swap: nss(t, filesNSS, false)}}
	if _, err := l.Install(context.Background(), srv, bin); !errors.Is(err, app.ErrEnvIncomplete) {
		t.Fatalf("ACL de verdad con escritura para nobody: %v", err)
	}
}

// TestInstallScriptHomeLink (B-6): un $HOME que es un enlace se resuelve
// (cd -P) y copysse queda en la ruta de verdad; un ~/.local que es un
// enlace se sigue rechazando.
func TestInstallScriptHomeLink(t *testing.T) {
	real, bin := installHome(t)
	real, err := filepath.EvalSymlinks(real)
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "home")
	mustAll(t, os.Symlink(real, link))
	env := fakeIDs(t, "users", "100", "users:x:100:", "")
	l := Link{SSH: localShell{home: link, env: env}}
	p, err := l.Install(context.Background(), domain.Server{Target: "copysse@vps"}, bin)
	if want := filepath.Join(real, ".local", "bin", "copysse"); err != nil || p != want {
		t.Fatalf("$HOME enlazado: %q %v (quiero %q)", p, err, want)
	}
	other := t.TempDir()
	mustAll(t, os.RemoveAll(filepath.Join(real, ".local")), os.Symlink(other, filepath.Join(real, ".local")))
	if _, err := l.Install(context.Background(), domain.Server{Target: "copysse@vps"}, bin); !errors.Is(err, app.ErrEnvIncomplete) ||
		!strings.Contains(err.Error(), "es un enlace") {
		t.Fatalf("~/.local enlazado: %v", err)
	}
}
