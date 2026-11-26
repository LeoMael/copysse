package app

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"copysse/internal/domain"
)

type fakeForgetter struct {
	res   *MemberForget
	err   error
	label string
}

func (f *fakeForgetter) ForgetMember(_ context.Context, _, _, label string) (*MemberForget, error) {
	f.label = label
	return f.res, f.err
}

type fakeLister struct {
	got  ProvisionRequest
	pass string
	keys TeamKeys
}

func (l *fakeLister) ListTeamKeys(_ context.Context, _ domain.Server, r ProvisionRequest, pass string) (*TeamKeys, error) {
	l.got, l.pass = r, pass
	k := l.keys
	return &k, nil
}

func hasWarning(ws []domain.Warning, sub string) bool {
	return slices.ContainsFunc(ws, func(w domain.Warning) bool { return strings.Contains(w.Text, sub) })
}

// TestSetupTeamStoreAndCleanup (M3, B1, B3): --max-store llega a root con su
// valor (o el de por defecto, sin forzarlo), la vista previa y el resultado
// avisan del disco compartido y de la cuota, --adopt no va con --team y el
// resultado avisa de lo que se limpió o rodearía la puerta.
func TestSetupTeamStoreAndCleanup(t *testing.T) {
	ctx := context.Background()
	prov := &fakeProv{mode: SudoRoot, facts: ProvisionFacts{KeyAdded: true, PasswordLocked: true, Members: 2, MaxStore: 5 << 30,
		Replaced: true, Keys2Moved: true, SSHD: "keysfile,ca", Uncut: true, LingerOffFailed: true}}
	keys := &fakeSSHKeys{key: &SSHKey{Public: "ssh-ed25519 AAAAyo", Path: "/k.pub"}}
	s, _, _ := newSetupServers(prov, keys)
	accept := NewConfirmGate(true, []string{ConfirmServerSetup}, nil)
	req := ServerSetupRequest{Admin: "admin@vps", Team: "acme", Member: "ana", MemberKey: "/k.pub", MaxStore: "5G"}
	res, err := s.Setup(ctx, req, accept)
	if err != nil || prov.got.MaxStore != 5<<30 || !prov.got.MaxStoreSet {
		t.Fatalf("--max-store: %+v %v", prov.got, err)
	}
	if !hasWarning(res.Preview.Warnings, "comparte el disco") || !hasWarning(res.Preview.Warnings, "5.0 GB") ||
		!hasWarning(res.Warnings, "setquota -u copysse-acme 0 5242880 0 0") || !hasWarning(res.Warnings, "bhard=5120m") {
		t.Fatalf("avisos del disco: %+v / %+v", res.Preview.Warnings, res.Warnings)
	}
	for _, sub := range []string{"authorized_keys2", "AuthorizedKeysFile", "TrustedUserCAKeys", "pkill", "disable-linger"} {
		if !hasWarning(res.Warnings, sub) {
			t.Errorf("falta el aviso de %s: %+v", sub, res.Warnings)
		}
	}
	req.MaxStore = ""
	if _, err := s.Setup(ctx, req, accept); err != nil || prov.got.MaxStore != domain.DefaultTeamMaxStore || prov.got.MaxStoreSet {
		t.Fatalf("sin --max-store: %+v %v", prov.got, err)
	}
	for _, bad := range []ServerSetupRequest{{Admin: "admin@vps", Team: "acme", Adopt: true},
		{Admin: "admin@vps", Team: "acme", Default: true}, {Admin: "admin@vps", Team: "acme", MaxStore: "mucho"}, {Admin: "admin@vps", Team: "acme", MaxStore: "1M"}} {
		if _, err := s.Setup(ctx, bad, accept); !errors.Is(err, ErrUsage) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	prov.facts.SSHD = "na"
	if res, _ := s.Setup(ctx, req, accept); !hasWarning(res.Warnings, "sshd -T") {
		t.Fatalf("sin sshd -T: %+v", res.Warnings)
	}
}

// TestRemoveMemberForgets (fallo 3): quitar a un miembro lo quita del índice
// si este equipo tiene la llave del grupo; si no, o si falla, lo avisa.
func TestRemoveMemberForgets(t *testing.T) {
	ctx := context.Background()
	prov := &fakeProv{mode: SudoRoot, facts: ProvisionFacts{Removed: true, PasswordLocked: true}}
	s, _, _ := newSetupServers(prov, &fakeSSHKeys{})
	fg := &fakeForgetter{res: &MemberForget{Joined: true, Forgotten: []string{"Ana"}}}
	s.d.Members = fg
	accept := NewConfirmGate(true, []string{ConfirmServerSetup}, nil)
	rm := ServerSetupRequest{Admin: "admin@vps", Team: "acme", RemoveMember: "ana"}
	if res, err := s.Setup(ctx, rm, accept); err != nil || fg.label != "ana" || !slices.Equal(res.Forgotten, []string{"Ana"}) {
		t.Fatalf("con la llave del grupo: %+v %v", res, err)
	}
	for sub, f := range map[string]*fakeForgetter{
		"no tiene la llave del grupo":   {res: &MemberForget{}},
		"nadie se llama ana":            {res: &MemberForget{Joined: true}},
		"no se pudo quitar de la lista": {res: &MemberForget{}, err: errors.New("sin conexión")},
	} {
		s.d.Members = f
		res, err := s.Setup(ctx, rm, accept)
		if err != nil || res.Forgotten != nil || !hasWarning(res.Warnings, sub) {
			t.Errorf("%s: %+v %v", sub, res, err)
		}
	}
}

// TestListTeamMembers (fallo 4): lista sin confirmación, con la contraseña
// de sudo si hace falta, y solo con --team y sin las opciones que cambian.
func TestListTeamMembers(t *testing.T) {
	ctx := context.Background()
	prov := &fakeProv{mode: SudoPassword}
	s, _, ph := newSetupServers(prov, &fakeSSHKeys{})
	l := &fakeLister{keys: TeamKeys{Members: []string{"ana"}, MaxStore: -1}}
	s.d.TeamKeys = l
	res, err := s.ListTeamMembers(ctx, ServerSetupRequest{Admin: "admin@vps", Team: "acme"})
	if err != nil || l.got.User != "copysse-acme" || l.got.HubDir != ".copysse-hub" || l.got.Team != "acme" || l.pass != "frase-larga-de-prueba" || !slices.Equal(ph.asked, []string{PassSudo}) ||
		!slices.Equal(res.Keys.Members, []string{"ana"}) || res.Target != "copysse-acme@vps" {
		t.Fatalf("%+v %+v %v", l.got, res, err)
	}
	for _, bad := range []ServerSetupRequest{{Admin: "admin@vps"}, {Admin: "admin@vps", Team: "acme", RemoveMember: "ana"},
		{Admin: "admin@vps", Team: "acme", MaxStore: "1G"}, {Admin: "admin@vps", Team: "acme", Adopt: true}} {
		if _, err := s.ListTeamMembers(ctx, bad); !errors.Is(err, ErrUsage) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
}

// TestOrphanObjects: solo los que el índice no nombra, con más de una hora,
// con fecha y que no estaban ya en drop.
func TestOrphanObjects(t *testing.T) {
	now := time.Now()
	sha := func(c string) string { return strings.Repeat(c, 64) }
	next := &domain.HubIndex{Chats: map[string]*domain.HubChat{"x": {Revs: []domain.HubChatRev{{Object: sha("a")}}}}}
	list := []HubObjectInfo{{Name: sha("a"), Uploaded: now.Add(-3 * time.Hour)}, {Name: sha("b"), Uploaded: now.Add(-3 * time.Hour)},
		{Name: sha("c"), Uploaded: now.Add(-time.Minute)}, {Name: sha("d")}, {Name: sha("e"), Uploaded: now.Add(-2 * time.Hour)}}
	got := orphanObjects(list, next, []string{"objects/" + sha("e") + ".age"}, now)
	if !slices.Equal(got, []string{"objects/" + sha("b") + ".age"}) {
		t.Fatalf("%v", got)
	}
}
