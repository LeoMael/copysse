package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestTeamLeave (fallo 7): quitar el servidor de un grupo es salir del grupo
// en este equipo. La confirmación lo dice; se borran el registro, la llave
// del grupo y su estado (el consentimiento), y volver a unirse pide otra vez
// la frase. --purge sigue sin valer para un grupo.
func TestTeamLeave(t *testing.T) {
	f, _ := newTeamFlow(t)
	a := f.machine("A")
	a.addTeam(t)
	if _, err := a.team(t, false, "mael", domain.ConfirmTeamShare); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	g := a.graph()
	if _, err := g.Servers.Remove(ctx, teamServer.Name, true, gate(true, domain.ConfirmPurge)); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("purge del grupo: %v", err)
	}
	_, err := g.Servers.Remove(ctx, teamServer.Name, false, gate(false))
	var nc *app.NeedsConfirmation
	if !errors.As(err, &nc) || !strings.Contains(nc.Missing[0].Text, "Salir del grupo acme") || nc.Missing[0].Danger {
		t.Fatalf("sin -y: %v", err)
	}
	if pv, ok := nc.Preview.(*app.ServerPreview); !ok || pv.Server.Team != teamName {
		t.Fatalf("vista previa: %#v", nc.Preview)
	}
	res, err := g.Servers.Remove(ctx, teamServer.Name, false, gate(true))
	if err != nil || res.Team != teamName || res.KeysFound != 1 || res.Purged {
		t.Fatalf("salir: %+v %v", res, err)
	}
	if list, err := g.Team.List(ctx, ""); err != nil || len(list) != 0 {
		t.Fatalf("el grupo sigue aquí: %+v %v", list, err)
	}
	a.addTeam(t)
	if list, err := a.graph().Team.List(ctx, ""); err != nil || len(list) != 1 || list[0].Joined || list[0].Consent {
		t.Fatalf("al volver a registrarlo, la llave y el consentimiento ya no están: %+v %v", list, err)
	}
}
