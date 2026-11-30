package hub

import (
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestProbeDedicated: la sonda reconoce la marca que pone root en setup.sh
// (GECOS) en la línea de esta cuenta, nunca su nombre; sin la línea o sin
// el archivo no se sabe y no lo dice. Por la puerta de un grupo, tampoco.
func TestProbeDedicated(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("hub.sh necesita sh")
	}
	u, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	me := u.Username + ":x:" + u.Uid + ":" + u.Gid + ":"
	const rest = ":/home/x:/bin/sh\n"
	other := "copysse:x:99999:99999:copysse" + rest
	for name, tc := range map[string]struct {
		passwd, gate string
		want         bool
	}{
		"marcada":                    {passwd: other + me + "copysse" + rest, want: true},
		"la marca es de otra cuenta": {passwd: other + me + "Mael" + rest},
		"sin GECOS":                  {passwd: me + rest},
		"parecida":                   {passwd: me + "copysse,,," + rest},
		"no está (LDAP, macOS)":      {passwd: other},
		"otro uid":                   {passwd: u.Username + ":x:99998:1:copysse" + rest},
		"sin /etc/passwd":            {},
		"por la puerta":              {passwd: me + "copysse" + rest, gate: "acme"},
	} {
		dir := t.TempDir()
		file := filepath.Join(dir, "passwd")
		if tc.passwd != "" {
			mustT(t, os.WriteFile(file, []byte(tc.passwd), 0o600))
		}
		cmd := exec.Command("sh", "-c", strings.ReplaceAll(script, "</etc/passwd", "<"+file), "hub", "probe", ".copysse-hub")
		cmd.Dir, cmd.Env = dir, []string{"HOME=" + dir, "PATH=/usr/bin:/bin", "SHELL=/bin/sh", "COPYSSE_GATE=" + tc.gate}
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := parseProbe(string(out)).Dedicated; got != tc.want {
			t.Errorf("%s: Dedicated=%v\n%s", name, got, out)
		}
	}
	// La marca es la misma que pone setup.sh, y un servidor o un hub.sh que
	// no la dicen no son dedicados.
	if !strings.Contains(setupScript, "GECOS=copysse\n") || !strings.Contains(script, `[ "$g" = copysse ]`) {
		t.Error("la marca de setup.sh y la de hub.sh no coinciden")
	}
	if parseProbe("os=Linux\nuser=copysse\n").Dedicated {
		t.Error("sin la clave no se sabe: no es dedicado")
	}
}
