package transport

import (
	"reflect"
	"testing"

	"copysse/internal/app"
)

// TestSSHArgsEndOptionsBeforeHost: "--" va una sola vez y delante del
// equipo, así que ni un equipo con forma de opción (que app ya rechaza)
// llegaría a ssh como opción; la orden remota va detrás, sin otro "--".
func TestSSHArgsEndOptionsBeforeHost(t *testing.T) {
	r := app.Remote{Host: "-oProxyCommand=x", Account: "work", Bin: "copysse"}
	got := sshArgs(r)
	want := []string{"--", "-oProxyCommand=x", "copysse", "auth", "receive", "--account", "work"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, se esperaba %q", got, want)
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
