package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/domain"
)

// failProv es un Provisioner cuya preparación falla con err.
type failProv struct {
	fakeProv
	err error
}

func (p *failProv) Provision(ctx context.Context, s domain.Server, r ProvisionRequest, pass string) (*ProvisionFacts, error) {
	p.got = r
	return nil, p.err
}

func setupKey() *fakeSSHKeys { return &fakeSSHKeys{key: &SSHKey{Public: "ssh-ed25519 A copysse"}} }

// TestServerSetupAdopt (M1): --adopt es una confirmación de peligro aparte
// (-y no basta) y llega al servidor.
func TestServerSetupAdopt(t *testing.T) {
	ctx := context.Background()
	prov := &fakeProv{mode: SudoNoPasswd, facts: ProvisionFacts{Adopted: true, PasswordLocked: true, Linger: "on"}}
	s, _, _ := newSetupServers(prov, setupKey())
	req := ServerSetupRequest{Admin: "admin@vps", User: "ajena", Adopt: true}
	_, err := s.Setup(ctx, req, NewConfirmGate(true, []string{ConfirmServerSetup}, nil))
	var nc *NeedsConfirmation
	if !errors.As(err, &nc) || len(nc.Missing) != 1 || nc.Missing[0].ID != ConfirmAdoptUser || !nc.Missing[0].Danger {
		t.Fatalf("--adopt sin --accept adopt_user: %v", err)
	}
	res, err := s.Setup(ctx, req, NewConfirmGate(true, []string{ConfirmServerSetup, ConfirmAdoptUser}, nil))
	if err != nil || !prov.got.Adopt || !res.Facts.Adopted || prov.got.User != "ajena" {
		t.Fatalf("adoptar: %+v %+v %v", prov.got, res, err)
	}
	if _, err := s.Setup(ctx, ServerSetupRequest{Admin: "admin@vps", Name: "otro", HubDir: "~/a/./b"},
		NewConfirmGate(true, []string{ConfirmServerSetup}, nil)); err != nil || prov.got.Adopt || prov.got.HubDir != "a/b" {
		t.Fatalf("sin --adopt y ruta limpia: %+v %v", prov.got, err)
	}
}

// TestServerSetupForeignUser (M1): la cuenta que no vale es un error propio
// con qué hacer; el propio administrador no vale ni siquiera para preguntar.
func TestServerSetupForeignUser(t *testing.T) {
	ctx := context.Background()
	gate := func() *ConfirmGate { return NewConfirmGate(true, []string{ConfirmServerSetup}, nil) }
	prov := &failProv{fakeProv: fakeProv{mode: SudoRoot}, err: ErrForeignUser}
	s, repo, _ := newSetupServers(&prov.fakeProv, setupKey())
	s.d.Provisioner = prov
	_, err := s.Setup(ctx, ServerSetupRequest{Admin: "root@vps", User: "ajena"}, gate())
	if !errors.Is(err, ErrForeignUser) || !strings.Contains(err.Error(), "--user ajena --adopt --accept server_setup,adopt_user") ||
		!strings.Contains(err.Error(), "la cuenta ajena ya existe") {
		t.Fatalf("ajena: %v", err)
	}
	prov.err = errors.Join(ErrUnsafeUser, errors.New("ya existe y tiene contraseña"))
	if _, err := s.Setup(ctx, ServerSetupRequest{Admin: "root@vps", User: "leo"}, gate()); !errors.Is(err, ErrUnsafeUser) ||
		!strings.Contains(err.Error(), "Elige otro usuario") {
		t.Fatalf("insegura: %v", err)
	}
	_, err = s.Setup(ctx, ServerSetupRequest{Admin: "leo@vps", User: "leo"}, gate())
	if !errors.Is(err, ErrUnsafeUser) || !strings.Contains(err.Error(), "propio administrador") || len(repo.list) != 0 {
		t.Fatalf("el administrador: %v", err)
	}
	if _, err := s.Setup(ctx, ServerSetupRequest{Admin: "root@vps", User: "root"}, gate()); !errors.Is(err, ErrUsage) {
		t.Fatalf("root: %v", err)
	}
}

// TestAdminGroups (B7): los grupos equivalentes a root dan el aviso de peligro.
func TestAdminGroups(t *testing.T) {
	for _, g := range []string{"sudo", "wheel", "docker", "lxd", "incus", "incus-admin", "libvirt", "microk8s", "disk", "kmem",
		"shadow", "staff"} {
		if c := sudoCheck(&ServerFacts{OS: "Linux", User: "copysse", UID: "1001", Groups: []string{"copysse", g}}); !c.Danger {
			t.Errorf("%s: %+v", g, c)
		}
	}
	// En macOS staff es el grupo de todos los usuarios; admin sí da root.
	if c := sudoCheck(&ServerFacts{OS: "Darwin", User: "leo", UID: "501", Groups: []string{"staff", "everyone"}}); c.Danger {
		t.Fatalf("staff en macOS: %+v", c)
	}
	if c := sudoCheck(&ServerFacts{OS: "Darwin", User: "leo", UID: "501", Groups: []string{"staff", "admin"}}); !c.Danger {
		t.Fatalf("admin en macOS: %+v", c)
	}
	if c := sudoCheck(&ServerFacts{User: "copysse", UID: "1001", Groups: []string{"copysse", "users"}}); c.Danger {
		t.Fatalf("sin grupos de administración: %+v", c)
	}
	if c := sudoCheck(&ServerFacts{User: "copysse", UID: "1001", Sudo: true}); !strings.Contains(c.Msg, "doas") {
		t.Fatalf("sudo o doas: %+v", c)
	}
}
