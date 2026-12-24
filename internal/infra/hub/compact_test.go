package hub

import (
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/remote"
)

// TestFitsWindows: las órdenes más largas caben en la línea de Windows (32767),
// con sitio para las opciones de ssh.
func TestFitsWindows(t *testing.T) {
	srv := domain.Server{Name: "vps", Target: "copysse@vps"}
	names := []string{"personal"}
	for range fetchBatch {
		names = append(names, strings.Repeat("a", 64)+".copysse")
	}
	fetch, err := storeArgv(srv, "fetch", names)
	if err != nil {
		t.Fatal(err)
	}
	key := "ssh-ed25519 " + strings.Repeat("A", 68) + " copysse"
	pre, err := sudoPrefix(app.SudoPassword)
	if err != nil {
		t.Fatal(err)
	}
	team, err := teamArgv(pre, app.ProvisionRequest{Team: "acme", User: domain.TeamUser("acme"), HubDir: ".copysse-hub", Member: "ana", PublicKey: key})
	if err != nil {
		t.Fatal(err)
	}
	for name, argv := range map[string][]string{"fetch": fetch, "grupo": team} {
		line := 0
		for _, a := range remote.QuoteAll(argv) {
			line += len(a) + strings.Count(a, `"`) + strings.Count(a, `\"`) + 3
		}
		if line > 31000 {
			t.Errorf("%s: %d letras", name, line)
		}
		t.Logf("%s: %d", name, line)
	}
	if strings.Contains(gateHubScript, "op_wsls()") || !strings.Contains(gateHubScript, "op_commit()") || !strings.Contains(script, "op_wsls()") {
		t.Error("la puerta de un grupo lleva hub.sh sin las órdenes de los workspaces")
	}
}
