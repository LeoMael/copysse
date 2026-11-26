package app_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestTeamForgetMember (fallo 3 de la revisión): quitar a un miembro lo
// quita también de la lista de miembros del índice si este equipo tiene la
// llave del grupo, y team ls deja de nombrarlo; sin la llave, no se conecta
// y lo dice.
func TestTeamForgetMember(t *testing.T) {
	f, _ := newTeamFlow(t)
	a, b, c := f.machine("A"), f.machine("B"), f.machine("C")
	ctx := context.Background()
	a.addTeam(t)
	if _, err := a.team(t, false, "mael", domain.ConfirmTeamShare); err != nil {
		t.Fatal(err)
	}
	b.addTeam(t)
	if _, err := b.team(t, true, "Ana", domain.ConfirmTeamShare); err != nil {
		t.Fatal(err)
	}
	g := a.graph()
	r, err := g.Hub.ForgetMember(ctx, teamName, teamServer.Target, "ana")
	if err != nil || !r.Joined || r.Server != teamServer.Name || !slices.Equal(r.Forgotten, []string{"Ana"}) {
		t.Fatalf("quitar a ana: %+v %v", r, err)
	}
	list, err := g.Team.List(ctx, "")
	if err != nil || len(list) != 1 || !slices.Equal(list[0].Members, []string{"mael"}) {
		t.Fatalf("team ls: %+v %v", list, err)
	}
	if r, err := g.Hub.ForgetMember(ctx, teamName, "copysse-acme@otro", "ana"); err != nil || len(r.Forgotten) != 0 || !r.Joined {
		t.Fatalf("otra vez (por el único servidor del grupo): %+v %v", r, err)
	}
	c.addTeam(t)
	if r, err := c.graph().Hub.ForgetMember(ctx, teamName, teamServer.Target, "mael"); err != nil || r.Joined || r.Forgotten != nil {
		t.Fatalf("sin la llave del grupo: %+v %v", r, err)
	}
	if r, err := c.graph().Hub.ForgetMember(ctx, "otro", "copysse-otro@vps", "mael"); err != nil || r.Server != "" {
		t.Fatalf("sin servidor de ese grupo: %+v %v", r, err)
	}
}

// TestTeamPushDropsOrphans (M3): al confirmar, push borra los objetos que el
// índice no nombra y se subieron hace más de una hora (por la puerta, con
// `hub objects`); los recientes se quedan.
func TestTeamPushDropsOrphans(t *testing.T) {
	f, home := newTeamFlow(t)
	a := f.machine("A")
	a.addTeam(t)
	if _, err := a.team(t, false, "mael", domain.ConfirmTeamShare); err != nil {
		t.Fatal(err)
	}
	objs := filepath.Join(home, ".copysse-hub", "spaces", teamName, "objects")
	old, fresh := filepath.Join(objs, strings.Repeat("ab", 32)+".age"), filepath.Join(objs, strings.Repeat("cd", 32)+".age")
	mustDo(t, os.WriteFile(old, []byte("huérfano"), 0o600), os.WriteFile(fresh, []byte("reciente"), 0o600))
	past := time.Now().Add(-2 * time.Hour)
	mustDo(t, os.Chtimes(old, past, past))
	a.chat(flowID, "hola grupo")
	if _, err := a.teamPush(app.PushRequest{}, true, domain.ConfirmTeamNew); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatalf("el huérfano antiguo sigue: %v", err)
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Fatalf("el reciente no se borra: %v", err)
	}
	if n, _ := filepath.Glob(filepath.Join(objs, "*.age")); len(n) != 2 {
		t.Fatalf("objetos: %v", n)
	}
}
