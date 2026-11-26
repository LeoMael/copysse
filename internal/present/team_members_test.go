package present

import (
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present/jsonv1"
)

// B3: el mensaje de quitar o cambiar una llave solo dice que se cortaron las
// sesiones si se cortaron; y lo que --remove-member quitó del índice.
func TestTeamSetupCutMessage(t *testing.T) {
	pv := &app.ServerSetupPreview{User: "copysse-acme", Team: "acme", Member: "ana", Remove: true,
		Warnings: []domain.Warning{{Code: domain.WarnGeneric, Text: "el almacén del grupo comparte el disco"}}}
	res := &app.ServerSetupResult{Preview: pv, Facts: &app.ProvisionFacts{Removed: true, Members: 1}, Forgotten: []string{"Ana"}}
	if got := hubText(ServerSetupResult(res)); !strings.Contains(got, "se cortaron las sesiones") ||
		!strings.Contains(got, "Quitado de la lista de miembros del grupo: Ana") {
		t.Fatal(got)
	}
	res.Facts.Uncut = true
	if got := hubText(ServerSetupResult(res)); strings.Contains(got, "se cortaron") {
		t.Fatalf("sin pkill no se cortó nada: %s", got)
	}
	pv.Remove, res.Facts = false, &app.ProvisionFacts{Replaced: true, KeyAdded: true}
	if got := hubText(ServerSetupResult(res)); !strings.Contains(got, "Llave de ana cambiada") || !strings.Contains(got, "se cortaron") {
		t.Fatal(got)
	}
	if got := hubText(ServerSetupPreview(pv)); !strings.Contains(got, "comparte el disco") {
		t.Fatalf("la vista previa lleva los avisos: %s", got)
	}
	if p := jsonv1.PreviewOf(pv); len(p.Warnings) != 1 {
		t.Fatalf("--json de la vista previa: %+v", p)
	}
	d := jsonv1.ServerSetup(&app.ServerSetupResult{Preview: pv, Facts: &app.ProvisionFacts{MaxStore: 0, Replaced: true, SSHD: "ok"}})
	if d.MaxStore == nil || *d.MaxStore != 0 || !d.MemberReplaced || d.SSHD != "ok" {
		t.Fatalf("--json: %+v", d)
	}
}

// --list-members: las etiquetas, las líneas de más, authorized_keys2 y el tope.
func TestTeamMembers(t *testing.T) {
	r := &app.TeamMembersResult{Team: "acme", Admin: "root@vps", Target: "copysse-acme@vps",
		Keys: app.TeamKeys{Members: []string{"ana", "luis"}, Others: 1, Keys2: true, MaxStore: 10 << 30}}
	got := hubText(TeamMembersCLI(r))
	for _, want := range []string{"2 miembros", "• ana", "• luis", "1 línea", "authorized_keys2", "10.0 GB", "--remove-member"} {
		if !strings.Contains(got, want) {
			t.Errorf("falta %q: %s", want, got)
		}
	}
	r.Keys = app.TeamKeys{MaxStore: -1}
	if got := hubText(TeamMembers(r)); !strings.Contains(got, "ninguna llave") || !strings.Contains(got, "ninguno puesto") {
		t.Fatal(got)
	}
	d := jsonv1.ServerMembers(r)
	if d.Members == nil || d.MaxStore != nil || d.Team != "acme" {
		t.Fatalf("%+v", d)
	}
}
