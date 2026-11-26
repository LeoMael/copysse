package app

import (
	"context"
	"errors"
	"testing"

	"copysse/internal/domain"
)

// TestServerSetupTeam (§14): --team prepara copysse-<grupo> con la llave de
// este equipo como miembro y registra el servidor como el del grupo (sin
// espacio personal); con --member-key, la llave de otra persona y sin
// registrar nada; con --remove-member, sin llave. Todo con la confirmación
// de peligro server_setup.
func TestServerSetupTeam(t *testing.T) {
	ctx := context.Background()
	prov := &fakeProv{mode: SudoRoot, facts: ProvisionFacts{Created: true, KeyAdded: true, PasswordLocked: true, Linger: "skip",
		Members: 1}}
	keys := &fakeSSHKeys{key: &SSHKey{Public: "ssh-ed25519 AAAAyo", Private: "/h/.ssh/id_ed25519", Path: "/h/.ssh/id_ed25519.pub"}}
	s, repo, _ := newSetupServers(prov, keys)
	s.d.Me = func() domain.Member { return domain.Member{Name: "Mael.L", Device: "pc"} }
	accept := func() *ConfirmGate { return NewConfirmGate(true, []string{ConfirmServerSetup}, nil) }
	req := ServerSetupRequest{Admin: "admin@vps.example.com", Team: "acme"}
	if _, err := s.Setup(ctx, req, NewConfirmGate(true, nil, nil)); !errors.Is(err, ErrNeedsConfirmation) {
		t.Fatalf("sin --accept: %v", err)
	}
	res, err := s.Setup(ctx, req, accept())
	if err != nil || prov.got.User != "copysse-acme" || prov.got.Team != "acme" || prov.got.Member != "mael-l" ||
		prov.got.PublicKey != "ssh-ed25519 AAAAyo" || prov.got.Remove {
		t.Fatalf("setup --team: %+v %v", prov.got, err)
	}
	if res.Server.Name != "vps-acme" || res.Server.Target != "copysse-acme@vps.example.com" || res.Server.Team != "acme" ||
		res.Server.Identity != "/h/.ssh/id_ed25519" || res.Registered == nil || res.Registered.Created {
		t.Fatalf("registro del grupo: %+v", res)
	}
	if list, _ := repo.ListServers(ctx); len(list) != 1 || list[0].Team != "acme" || list[0].Default {
		t.Fatalf("servidores: %+v", list)
	}
	other := ServerSetupRequest{Admin: "admin@vps.example.com", Team: "acme", Member: "ana", MemberKey: "/llaves/ana.pub"}
	if res, err := s.Setup(ctx, other, accept()); err != nil || prov.got.Member != "ana" || res.Registered != nil || res.Existing {
		t.Fatalf("--member-key no registra este equipo: %+v %v", res, err)
	}
	rm := ServerSetupRequest{Admin: "admin@vps.example.com", Team: "acme", RemoveMember: "ana"}
	if _, err := s.Setup(ctx, rm, accept()); err != nil || !prov.got.Remove || prov.got.PublicKey != "" || prov.got.Member != "ana" {
		t.Fatalf("--remove-member: %+v %v", prov.got, err)
	}
	for _, bad := range []ServerSetupRequest{
		{Admin: "admin@vps", Team: "personal"}, {Admin: "admin@vps", Team: "un-grupo-con-nombre-largo-x"},
		{Admin: "admin@vps", Team: "acme", User: "otro"}, {Admin: "admin@vps", Team: "acme", Member: "Ana"},
		{Admin: "admin@vps", Team: "acme", MemberKey: "/k", RemoveMember: "ana"}, {Admin: "admin@vps", Member: "ana"},
	} {
		if _, err := s.Setup(ctx, bad, accept()); !errors.Is(err, ErrUsage) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
}

// TestTeamResolve: un grupo solo va al servidor de ese grupo y el espacio
// personal nunca al de un grupo.
func TestTeamResolve(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepo{list: []domain.Server{{Name: "vps", Target: "copysse@h", Default: true},
		{Name: "vps-acme", Target: "copysse-acme@h", Team: "acme"}, {Name: "vps-otro", Target: "copysse-otro@h", Team: "otro"}}}
	if s, err := resolveFor(ctx, repo, "", ""); err != nil || s.Name != "vps" {
		t.Fatalf("personal: %v %v", s, err)
	}
	if s, err := resolveFor(ctx, repo, "", "acme"); err != nil || s.Name != "vps-acme" {
		t.Fatalf("grupo: %v %v", s, err)
	}
	for _, c := range [][2]string{{"vps", "acme"}, {"vps-acme", ""}, {"vps-otro", "acme"}, {"", "nuevo"}} {
		if _, err := resolveFor(ctx, repo, c[0], c[1]); !errors.Is(err, ErrUsage) {
			t.Errorf("%v: %v", c, err)
		}
	}
	if keyLabelFor("José_Ñ") != "jos" || keyLabelFor("…") != "miembro" || teamServerName("un-equipo-con-un-nombre-larguisimo", "acme") != "un-equipo-con-un-nombre-lar-acme" {
		t.Fatal(keyLabelFor("José_Ñ"), teamServerName("un-equipo-con-un-nombre-larguisimo", "acme"))
	}
}
