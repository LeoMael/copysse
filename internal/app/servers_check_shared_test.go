package app

import (
	"reflect"
	"testing"

	"copysse/internal/domain"
)

// TestServerCheckSharedUser: como almacén, un usuario que no es dedicado no
// es un problema: server check dice lo mismo con los dos.
func TestServerCheckSharedUser(t *testing.T) {
	f := &ServerFacts{OS: "Linux", FreeKB: 50 << 20, User: "mael", UID: "1000", Tools: map[string]bool{}, Dedicated: true}
	for _, n := range hubTools {
		f.Tools[n] = true
	}
	srv := domain.Server{Name: "vps", Target: "mael@vps"}
	dedicated := serverChecks(f, srv, "v1.0.0")
	f.Dedicated = false
	if got := serverChecks(f, srv, "v1.0.0"); !reflect.DeepEqual(got, dedicated) {
		t.Fatalf("server check cambia con un usuario normal: %+v", got)
	}
	if c := sudoCheck(f); c.Level != CheckOK || c.Danger {
		t.Fatalf("sudo: %+v", c)
	}
}
