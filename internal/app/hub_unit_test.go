package app

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/domain"
)

func TestClassifyTable(t *testing.T) {
	l := &LogStat{Size: 10, SHA: "a"}
	grown := &LogStat{Size: 20, SHA: "b"}
	base := &domain.SyncBase{Rev: 2, LogSize: 10, LogSHA: "a"}
	same := &domain.HubChatRev{N: 2, LogSize: 10, LogSHA: "a"}
	ahead := &domain.HubChatRev{N: 3}
	behind := &domain.HubChatRev{N: 1}
	cases := []struct {
		local *LogStat
		base  *domain.SyncBase
		head  *domain.HubChatRev
		want  SyncStatus
	}{
		{nil, nil, nil, SyncNone},
		{nil, base, same, SyncServerOnly},
		{l, nil, nil, SyncLocalOnly},
		{l, nil, same, SyncUpToDate},
		{grown, nil, same, SyncDiverged},
		{l, base, same, SyncUpToDate},
		{grown, base, same, SyncLocalNewer},
		// Otra línea: se borró del servidor y se volvió a subir (numera desde 1).
		{l, base, behind, SyncDiverged},
		{l, base, &domain.HubChatRev{N: 1, LogSize: 10, LogSHA: "a"}, SyncUpToDate},
		{l, &domain.SyncBase{Parent: &domain.ChatParent{ID: "x"}}, same, SyncUpToDate},
		{grown, &domain.SyncBase{}, same, SyncDiverged},
		{l, base, ahead, SyncServerNewer},
		{grown, base, ahead, SyncDiverged},
	}
	for i, c := range cases {
		if got := classify(c.local, c.base, c.head); got != c.want {
			t.Errorf("caso %d: %s, se esperaba %s", i, got, c.want)
		}
	}
}

func TestNormalizeRemote(t *testing.T) {
	for in, want := range map[string]string{
		"https://user:tok@github.com/Leo/X.git": "github.com/leo/x",
		"git@github.com:leo/x.git":              "github.com/leo/x",
		"ssh://git@host:2222/a/b.git":           "host/a/b",
		"":                                      "",
	} {
		if got := NormalizeRemote(in); got != want {
			t.Errorf("%q → %q, se esperaba %q", in, got, want)
		}
	}
	if !sameProject(domain.HubProject{Name: "x"}, domain.HubProject{Name: "x"}) ||
		sameProject(domain.HubProject{Name: "x", Remote: "a"}, domain.HubProject{Name: "x", Remote: "b"}) {
		t.Fatal("sameProject")
	}
	testProjectDest(t)
	p := hubProject(domain.Project{Cwd: "/r/sub", Root: "/r", Git: &domain.GitInfo{Remote: "git@h:a/b"}})
	if p.Name != "r" || p.Subdir != "sub" || p.Remote != "h/a/b" {
		t.Fatalf("hubProject: %+v", p)
	}
}

// La subcarpeta de un chat sale del índice (otro equipo): nada que en
// Windows o en Unix pueda salir de la raíz del proyecto.
func testProjectDest(t *testing.T) {
	root := filepath.Join(t.TempDir(), "raiz")
	for _, bad := range []string{"../../etc", "a/../../b", "..", `..\..\x`, `a\b`, "C:/x", "c:x", "/etc", "//srv/x", "a/\x00b"} {
		if got, err := projectDest(root, domain.HubProject{Subdir: bad}); !errors.Is(err, ErrIntegrity) {
			t.Errorf("%q: %q %v", bad, got, err)
		}
	}
	for sub, want := range map[string]string{"": root, "web": filepath.Join(root, "web"), "a/b": filepath.Join(root, "a", "b")} {
		if got, err := projectDest(root, domain.HubProject{Subdir: sub}); err != nil || got != want {
			t.Errorf("%q: %q %v", sub, got, err)
		}
	}
}

func TestConfirmGateRules(t *testing.T) {
	ctx := context.Background()
	normal := domain.Confirmation{ID: "n"}
	danger := domain.Confirmation{ID: "d", Danger: true}
	g := NewConfirmGate(true, nil, nil)
	if ok, _ := g.Confirm(ctx, normal); !ok {
		t.Fatal("-y acepta las normales")
	}
	if ok, _ := g.Confirm(ctx, danger); ok {
		t.Fatal("-y nunca acepta una de peligro")
	}
	if m := g.missing([]domain.Confirmation{normal, danger}); len(m) != 1 || m[0].ID != "d" {
		t.Fatalf("missing: %v", m)
	}
	g = NewConfirmGate(false, []string{"d", ""}, approved{})
	if ok, _ := g.Confirm(ctx, danger); !ok {
		t.Fatal("--accept acepta la de peligro")
	}
	if ok, _ := g.Confirm(ctx, normal); !ok {
		t.Fatal("con terminal pregunta a Ask")
	}
	ch := domain.Choice{ID: "c", Options: []domain.ChoiceOption{{ID: "a"}, {ID: "b", Recommended: true}}}
	if id, _ := NewConfirmGate(true, nil, nil).Choose(ctx, ch); id != "b" {
		t.Fatalf("elección: %s", id)
	}
	pv := &HubPushPreview{}
	err := gated(g, pv, ErrCanceled)
	if errors.As(err, new(*NeedsConfirmation)) {
		t.Fatal("sin pendientes no es NeedsConfirmation")
	}
	g2 := NewConfirmGate(false, nil, nil)
	_, _ = g2.Confirm(ctx, normal)
	var nc *NeedsConfirmation
	if !errors.As(gated(g2, pv, ErrCanceled), &nc) || !strings.Contains(nc.Error(), "n") || !errors.Is(nc, ErrNeedsConfirmation) {
		t.Fatalf("gated: %v", nc)
	}
	sc := scope(approved{}, "x")
	if ok, _ := sc.Confirm(ctx, domain.Confirmation{ID: "x"}); !ok {
		t.Fatal("scope")
	}
	if id, _ := sc.Choose(ctx, ch); id != "b" {
		t.Fatalf("scope elige: %s", id)
	}
}

func TestPruneDeliveries(t *testing.T) {
	now := time.Now()
	var list []*domain.HubDelivery
	for i := 0; i < domain.KeepDeliveries+5; i++ {
		list = append(list, &domain.HubDelivery{ID: string(rune('a' + i%26)), Consumed: i%2 == 0, ExpiresAt: now.Add(time.Hour)})
	}
	out := pruneDeliveries(list, now)
	if len(out) != domain.KeepDeliveries {
		t.Fatalf("quedan %d", len(out))
	}
	for _, d := range out[:1] {
		if d.Consumed && d.State(now) == domain.DeliveryPending {
			t.Fatal("estado")
		}
	}
	pending := []*domain.HubDelivery{}
	for i := 0; i < domain.KeepDeliveries+2; i++ {
		pending = append(pending, &domain.HubDelivery{ExpiresAt: now.Add(time.Hour)})
	}
	if n := len(pruneDeliveries(pending, now)); n != domain.KeepDeliveries+2 {
		t.Fatalf("nunca se quita una pendiente: %d", n)
	}
}

func TestCheckAccountRequest(t *testing.T) {
	if _, err := checkAccountRequest("", "acme", 0); !errors.Is(err, ErrUsage) {
		t.Fatal("solo el espacio personal")
	}
	if d, err := checkAccountRequest("", "", 0); err != nil || d != domain.DefaultDeliveryTTL {
		t.Fatalf("por defecto: %v %v", d, err)
	}
	if _, err := checkAccountRequest("", "", 8*24*time.Hour); !errors.Is(err, ErrUsage) {
		t.Fatal("más de 7 días")
	}
	if accountName("") != domain.DefaultAccount || accountName("x") != "x" {
		t.Fatal("accountName")
	}
}

func TestServerChecks(t *testing.T) {
	srv := domain.Server{Target: "h"}
	f := &ServerFacts{OS: "Plan9", FreeKB: 10, Tools: map[string]bool{}, Versions: map[string]string{"tmux": "tmux 1.8"},
		HubExists: true, HubMode: "drwxr-xr-x", UID: "0", User: "root"}
	checks := serverChecks(f, srv, "v1.0.0")
	byKind := map[string]DoctorCheck{}
	for _, c := range checks {
		byKind[c.Kind] = c
	}
	if byKind["os"].Level != CheckFail || byKind["tools"].Level != CheckFail || byKind["space"].Level != CheckFail {
		t.Fatalf("fallos: %+v", checks)
	}
	if !byKind["sudo"].Danger || byKind["perms"].Fix == nil || byKind["tmux"].Level != CheckWarn {
		t.Fatalf("avisos: %+v", checks)
	}
	f = &ServerFacts{OS: "Linux", FreeKB: -1, Tools: map[string]bool{}, Groups: []string{"users", "wheel"}}
	if c := sudoCheck(f); !c.Danger || !strings.Contains(c.Msg, "wheel") {
		t.Fatalf("grupo wheel: %+v", c)
	}
	if spaceCheck(f).Level != CheckWarn || spaceCheck(&ServerFacts{FreeKB: 500 << 10}).Level != CheckWarn {
		t.Fatal("espacio")
	}
	if !atLeast("git version 2.54.1", 2, 20) || atLeast("raro", 1, 0) {
		t.Fatal("atLeast")
	}
	if (&CheckFailed{First: "x"}).Error() == "" || !errors.Is(&CheckFailed{}, ErrEnvIncomplete) {
		t.Fatal("CheckFailed")
	}
}

// --- server setup con dobles ---------------------------------------------

type fakeRepo struct{ list []domain.Server }

func (r *fakeRepo) ListServers(context.Context) ([]domain.Server, error) { return r.list, nil }
func (r *fakeRepo) SaveServer(_ context.Context, s domain.Server) error {
	for i := range r.list {
		if r.list[i].Name == s.Name {
			r.list[i] = s
			return nil
		}
	}
	r.list = append(r.list, s)
	return nil
}
func (r *fakeRepo) RemoveServer(context.Context, string) error { return nil }

type fakeAdmin struct{ spaces []string }

func (a *fakeAdmin) Spaces(context.Context, domain.Server) ([]string, error) { return a.spaces, nil }
func (a *fakeAdmin) InitSpace(context.Context, domain.Server, domain.SpaceInfo, []byte) error {
	a.spaces = append(a.spaces, domain.PersonalSpace)
	return nil
}
func (a *fakeAdmin) SpaceKey(context.Context, domain.Server, string) ([]byte, error) {
	return []byte("k"), nil
}
func (a *fakeAdmin) Purge(context.Context, domain.Server) error    { return nil }
func (a *fakeAdmin) FixPerms(context.Context, domain.Server) error { return nil }

type fakeProber struct{}

// Probe: el usuario de un grupo (copysse-…) entra por la puerta.
func (fakeProber) Probe(_ context.Context, srv domain.Server) (*ServerFacts, error) {
	tools := map[string]bool{}
	for _, t := range hubTools {
		tools[t] = true
	}
	return &ServerFacts{OS: "Linux", Tools: tools, FreeKB: 2 << 20, Versions: map[string]string{},
		Gate: strings.HasPrefix(srv.Target, domain.TeamUserPrefix)}, nil
}

type fakeKeys struct{ keys map[string]string }

func (k *fakeKeys) LoadKey(_ context.Context, s, sp string) (string, error) { return k.keys[s+sp], nil }
func (k *fakeKeys) SaveKey(_ context.Context, s, sp, id string) error {
	k.keys[s+sp] = id
	return nil
}
func (k *fakeKeys) KnownSpaces(context.Context, string) ([]string, error) { return nil, nil }
func (k *fakeKeys) RemoveServer(context.Context, string) (int, error)     { return 0, nil }

type fakeCipher struct{}

func (fakeCipher) NewSpaceKey() (string, string, error)         { return "AGE-SECRET-KEY-1", "age1x", nil }
func (fakeCipher) Recipient(string) (string, error)             { return "age1x", nil }
func (fakeCipher) Seal(string, io.Reader, io.Writer) error      { return nil }
func (fakeCipher) Open(string, io.Reader, io.Writer) error      { return nil }
func (fakeCipher) LockKey(id, _ string) ([]byte, error)         { return []byte(id), nil }
func (fakeCipher) UnlockKey(b []byte, _ string) (string, error) { return string(b), nil }
func (fakeCipher) IndexMAC(string, []byte) ([]byte, error)      { return []byte("mac"), nil }
func (fakeCipher) LockDelivery(domain.SecretPayload, domain.DeliverySeal, string) ([]byte, error) {
	return nil, nil
}
func (fakeCipher) UnlockDelivery([]byte, string) (domain.SecretPayload, domain.DeliverySeal, error) {
	return domain.SecretPayload{}, domain.DeliverySeal{}, nil
}

func (fakeCipher) WrapDelivery(string, domain.SecretPayload, domain.DeliverySeal) ([]byte, error) {
	return nil, nil
}
func (fakeCipher) UnwrapDelivery(string, []byte) (domain.SecretPayload, domain.DeliverySeal, error) {
	return domain.SecretPayload{}, domain.DeliverySeal{}, ErrIntegrity
}

type fakePhrases struct{ asked []string }

func (p *fakePhrases) Passphrase(_ context.Context, kind string, _ bool) (string, error) {
	p.asked = append(p.asked, kind)
	return "frase-larga-de-prueba", nil
}

type fakeProv struct {
	mode  string
	facts ProvisionFacts
	got   ProvisionRequest
	pass  string
}

func (p *fakeProv) SudoMode(context.Context, domain.Server) (string, error) { return p.mode, nil }
func (p *fakeProv) Provision(_ context.Context, _ domain.Server, r ProvisionRequest, pass string) (*ProvisionFacts, error) {
	p.got, p.pass = r, pass
	f := p.facts
	return &f, nil
}
func (p *fakeProv) Describe(domain.Server, ProvisionRequest) string { return "sudo -S sh -c …" }

type fakeSSHKeys struct{ key *SSHKey }

func (k *fakeSSHKeys) FindKey(context.Context, string) (*SSHKey, error) { return k.key, nil }
func (k *fakeSSHKeys) FindDedicated(context.Context) (*SSHKey, error) {
	if k.key != nil && strings.HasSuffix(k.key.Path, "copysse_ed25519.pub") {
		return k.key, nil
	}
	return nil, nil
}
func (k *fakeSSHKeys) CreateKey(context.Context) (*SSHKey, error) {
	k.key = &SSHKey{Public: "ssh-ed25519 AAAA copysse", Private: "/h/.ssh/copysse_ed25519", Path: "/h/.ssh/copysse_ed25519.pub"}
	return k.key, nil
}

func newSetupServers(prov *fakeProv, keys *fakeSSHKeys) (*Servers, *fakeRepo, *fakePhrases) {
	repo, ph := &fakeRepo{}, &fakePhrases{}
	s, _ := NewServers(ServersDeps{Repo: repo, Admin: &fakeAdmin{}, Prober: fakeProber{}, Keys: &fakeKeys{keys: map[string]string{}},
		Cipher: fakeCipher{}, Pass: fakeCipher{}, Passphrases: ph, Provisioner: prov, SSHKeys: keys})
	return s, repo, ph
}

func TestServerSetup(t *testing.T) {
	ctx := context.Background()
	prov := &fakeProv{mode: SudoPassword, facts: ProvisionFacts{Created: true, KeyAdded: true, PasswordLocked: true, Linger: "na"}}
	keys := &fakeSSHKeys{}
	s, repo, ph := newSetupServers(prov, keys)
	req := ServerSetupRequest{Admin: "admin@vps.example.com"}
	_, err := s.Setup(ctx, req, NewConfirmGate(true, nil, nil))
	var nc *NeedsConfirmation
	if !errors.As(err, &nc) || len(nc.Missing) != 1 || nc.Missing[0].ID != ConfirmServerSetup {
		t.Fatalf("sin --accept: %v", err)
	}
	_, err = s.Setup(ctx, req, NewConfirmGate(false, []string{ConfirmServerSetup}, nil))
	if !errors.As(err, &nc) || nc.Missing[0].ID != ConfirmCreateKey {
		t.Fatalf("crear la llave pide confirmación: %v", err)
	}
	res, err := s.Setup(ctx, req, NewConfirmGate(true, []string{ConfirmServerSetup}, nil))
	if err != nil || !res.KeyCreated || res.Server.Target != "copysse@vps.example.com" || res.Server.Name != "vps" {
		t.Fatalf("setup: %+v %v", res, err)
	}
	if prov.got.User != "copysse" || prov.got.HubDir != ".copysse-hub" || prov.pass == "" || ph.asked[0] != PassSudo {
		t.Fatalf("petición: %+v %q %v", prov.got, prov.pass, ph.asked)
	}
	if len(repo.list) != 1 || repo.list[0].Identity != "/h/.ssh/copysse_ed25519" || res.Registered == nil {
		t.Fatalf("registro: %+v", repo.list)
	}
	if len(res.Warnings) != 1 {
		t.Fatalf("avisos: %+v", res.Warnings)
	}
	// Idempotente: ya registrado, sin linger ni contraseña comprobada.
	prov.facts = ProvisionFacts{Linger: "failed"}
	prov.mode = SudoRoot
	res, err = s.Setup(ctx, req, NewConfirmGate(true, []string{ConfirmServerSetup}, nil))
	if err != nil || !res.Existing || res.Registered != nil || len(res.Warnings) != 2 || prov.pass != "" {
		t.Fatalf("otra vez: %+v %v", res, err)
	}
	// R4: si el usuario sigue pudiendo hacerse root, es un error y no se registra.
	prov.facts = ProvisionFacts{HasSudo: true, PasswordLocked: true}
	_, err = s.Setup(ctx, ServerSetupRequest{Admin: "admin@otro.example.com"}, NewConfirmGate(true, []string{ConfirmServerSetup}, nil))
	if !errors.Is(err, ErrUnsafeUser) || !errors.Is(err, ErrStillRoot) || !strings.Contains(err.Error(), "no se ha registrado") ||
		len(repo.list) != 1 {
		t.Fatalf("con sudo: %v %+v", err, repo.list)
	}
}

func TestServerSetupRejects(t *testing.T) {
	ctx := context.Background()
	s, repo, _ := newSetupServers(&fakeProv{mode: SudoNone}, &fakeSSHKeys{key: &SSHKey{Public: "ssh-ed25519 A copysse"}})
	for _, req := range []ServerSetupRequest{{Admin: "-oX"}, {Admin: "a@h", User: "Root!"}, {Admin: "a@h", HubDir: "/srv/x"}} {
		if _, err := s.Setup(ctx, req, NewConfirmGate(true, nil, nil)); !errors.Is(err, ErrUsage) {
			t.Errorf("%+v: %v", req, err)
		}
	}
	if _, err := s.Setup(ctx, ServerSetupRequest{Admin: "a@h"}, NewConfirmGate(true, nil, nil)); !errors.Is(err, ErrEnvIncomplete) {
		t.Fatalf("sin sudo: %v", err)
	}
	repo.list = []domain.Server{{Name: "h", Target: "otro@h"}}
	s.d.Provisioner = &fakeProv{mode: SudoNoPasswd}
	if _, err := s.Setup(ctx, ServerSetupRequest{Admin: "a@h"}, NewConfirmGate(true, []string{ConfirmServerSetup}, nil)); !errors.Is(err, ErrUsage) {
		t.Fatalf("mismo nombre, otro destino: %v", err)
	}
	if domain.ServerNameFor("[::1]") != "1" || domain.ServerNameFor("...") != "servidor" || len(domain.ServerNameFor(strings.Repeat("a", 50))) != 32 {
		t.Fatal("domain.ServerNameFor")
	}
	if _, err := (&Servers{}).Setup(ctx, ServerSetupRequest{}, nil); !errors.Is(err, ErrMisconfig) {
		t.Fatal("sin provisioner")
	}
}
