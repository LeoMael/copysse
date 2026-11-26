package transport

import (
	"reflect"
	"slices"
	"testing"

	"copysse/internal/app"
)

// TestSSHArgsEndOptionsBeforeHost: "--" va una sola vez y delante del
// equipo, así que ni un equipo con forma de opción (que app ya rechaza)
// llegaría a ssh como opción; la orden remota va detrás, sin otro "--".
// Delante solo van las opciones fijas de infra/remote (sin reenvíos).
func TestSSHArgsEndOptionsBeforeHost(t *testing.T) {
	r := app.Remote{Host: "-oProxyCommand=x", Account: "work", Bin: "copysse"}
	got := sshArgs(r)
	want := []string{"--", "-oProxyCommand=x", "copysse", "auth", "receive", "--account", "work"}
	i := slices.Index(got, "--")
	if i < 0 || !reflect.DeepEqual(got[i:], want) || !slices.Contains(got[:i], "ClearAllForwardings=yes") {
		t.Fatalf("argv = %q, se esperaba … %q", got, want)
	}
	n := 0
	for _, a := range got {
		if a == "--" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d \"--\" en %q", n, got)
	}
}
