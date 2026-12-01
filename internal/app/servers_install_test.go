package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/domain"
)

type fakeUploader struct{ got, inUse string }

func (f *fakeUploader) Install(_ context.Context, _ domain.Server, bin, inUse string) (string, error) {
	f.got, f.inUse = bin, inUse
	return "/home/copysse/.local/bin/copysse", nil
}

// TestInstallCopysse: sube este binario solo con install_copysse (normal:
// -y basta) y si el sistema y la arquitectura coinciden; con --bin no.
func TestInstallCopysse(t *testing.T) {
	ctx := context.Background()
	s, repo, _ := newSetupServers(&fakeProv{}, nil)
	repo.list = []domain.Server{{Name: "vps", Target: "copysse@vps"}}
	s.d.Prober = archProber{}
	up := &fakeUploader{}
	s.d.Upload = &CopysseUpload{Link: up, Self: func() (string, error) { return "/yo/copysse", nil }, GOOS: "linux",
		GOARCH: "amd64", Version: "1.0.0"}
	_, err := s.InstallCopysse(ctx, "vps", NewConfirmGate(false, nil, nil))
	var nc *NeedsConfirmation
	if !errors.As(err, &nc) || nc.Missing[0].ID != ConfirmInstallCopysse || up.got != "" {
		t.Fatalf("sin -y: %v", err)
	}
	if p, err := s.InstallCopysse(ctx, "vps", NewConfirmGate(true, nil, nil)); err != nil || up.got != "/yo/copysse" || p == "" {
		t.Fatalf("con -y: %q %v", p, err)
	}
	s.d.Upload.GOARCH = "arm64"
	if _, err := s.InstallCopysse(ctx, "vps", NewConfirmGate(true, nil, nil)); !errors.Is(err, ErrEnvIncomplete) {
		t.Fatalf("otra arquitectura: %v", err)
	}
	repo.list[0].Bin = "/opt/copysse"
	if _, err := s.InstallCopysse(ctx, "vps", NewConfirmGate(true, nil, nil)); !errors.Is(err, ErrUsage) {
		t.Fatalf("con --bin: %v", err)
	}
	if !samePlatform("linux", "amd64", "Linux", "x86_64") || samePlatform("darwin", "arm64", "Linux", "aarch64") {
		t.Fatal("samePlatform")
	}
	if !sameOrNewer("copysse 0.3.1", "0.3.0") || sameOrNewer("copysse 0.2.9", "0.3.0") || !sameOrNewer("x", "dev") {
		t.Fatal("sameOrNewer")
	}
}

type archProber struct{}

func (archProber) Probe(ctx context.Context, srv domain.Server) (*ServerFacts, error) {
	f, err := fakeProber{}.Probe(ctx, srv)
	f.Arch = "x86_64"
	return f, err
}

// TestUpdateCopysse: uno más antiguo, o que no se puede comparar, se cambia
// (la pregunta dice que queda su copia); uno igual o más nuevo, nunca; y uno
// fuera de ~/.local/bin no se toca.
func TestUpdateCopysse(t *testing.T) {
	ctx := context.Background()
	s, repo, _ := newSetupServers(&fakeProv{}, nil)
	repo.list = []domain.Server{{Name: "vps", Target: "copysse@vps"}}
	for _, c := range []struct {
		version, path string
		up            bool
		want          error
	}{
		{"v0.3.1", "/home/c/.local/bin/copysse", true, nil},
		{"0.1.0-dev", "/home/c/.local/bin/copysse", true, nil},
		{"", "/home/c/.local/bin/copysse", true, nil},
		{"v0.4.0", "/home/c/.local/bin/copysse", false, nil},
		{"v0.5.0", "/usr/local/bin/copysse", false, nil},
		{"v0.3.1", "/usr/local/bin/copysse", false, ErrEnvIncomplete},
	} {
		up := &fakeUploader{}
		s.d.Prober = versionProber{c.version, c.path}
		s.d.Upload = &CopysseUpload{Link: up, Self: func() (string, error) { return "/yo/copysse", nil }, GOOS: "linux", GOARCH: "amd64",
			Version: "v0.4.0"}
		_, err := s.InstallCopysse(ctx, "vps", NewConfirmGate(true, nil, nil))
		if !errors.Is(err, c.want) || (err != nil) != (c.want != nil) || (up.got != "") != c.up {
			t.Errorf("%+v: %q %v", c, up.got, err)
		}
		var nc *NeedsConfirmation
		if _, err := s.InstallCopysse(ctx, "vps", NewConfirmGate(false, nil, nil)); c.up && (!errors.As(err, &nc) ||
			!strings.Contains(nc.Missing[0].Text, "copysse.prev")) {
			t.Errorf("%+v: la pregunta: %v", c, err)
		}
		s.d.Version = "v0.4.0"
		res, err := s.Check(ctx, "vps", nil)
		if err != nil || res.Status.Copysse.Path != c.path || res.Status.User != "copysse" {
			t.Errorf("%+v: estado %+v %v", c, res, err)
		}
		for _, ch := range res.Checks {
			if ch.Kind == "copysse" && (ch.Level == CheckOK) != (c.version == "v0.4.0" || c.version == "v0.5.0") {
				t.Errorf("%+v: %+v", c, ch)
			}
		}
	}
}

type versionProber struct{ version, path string }

func (p versionProber) Probe(ctx context.Context, srv domain.Server) (*ServerFacts, error) {
	f, err := archProber{}.Probe(ctx, srv)
	f.CopyssePath, f.User, f.UID = p.path, "copysse", "1001"
	f.Versions["copysse"] = p.version
	return f, err
}

type fakeAudit struct {
	ok  bool
	err error
}

func (a fakeAudit) RefusesEmptyToken(context.Context, domain.Server, string) (bool, error) {
	return a.ok, a.err
}

// B6: uno que se declara igual o más nuevo y no pasa la comprobación no deja
// sin salida: se cambia con su confirmación de peligro.
func TestInstallCopysseLiar(t *testing.T) {
	ctx := context.Background()
	s, repo, _ := newSetupServers(&fakeProv{}, nil)
	repo.list = []domain.Server{{Name: "vps", Target: "copysse@vps"}}
	s.d.Prober = versionProber{"v9.9.9", "/home/c/.local/bin/copysse"}
	run := func(a fakeAudit, accept ...string) (*fakeUploader, error) {
		up := &fakeUploader{}
		s.d.Upload = &CopysseUpload{Link: up, Audit: a, Self: func() (string, error) { return "/yo/copysse", nil }, GOOS: "linux", GOARCH: "amd64",
			Version: "v0.4.0"}
		_, err := s.InstallCopysse(ctx, "vps", NewConfirmGate(true, accept, nil))
		return up, err
	}
	if up, err := run(fakeAudit{ok: true}, ConfirmReinstallCopysse); err != nil || up.got != "" {
		t.Errorf("de verdad más nuevo: no se toca: %q %v", up.got, err)
	}
	var nc *NeedsConfirmation
	if up, err := run(fakeAudit{}); !errors.As(err, &nc) || nc.Missing[0].ID != ConfirmReinstallCopysse || !nc.Missing[0].Danger || up.got != "" {
		t.Errorf("-y no basta: %v", err)
	}
	for _, a := range []fakeAudit{{}, {err: errors.New("no sabe responder")}} {
		if up, err := run(a, ConfirmReinstallCopysse); err != nil || up.got != "/yo/copysse" || up.inUse != "/home/c/.local/bin/copysse" {
			t.Errorf("%+v: %+v %v", a, up, err)
		}
	}
	if up, err := run(fakeAudit{err: ErrConnect}, ConfirmReinstallCopysse); !errors.Is(err, ErrConnect) || up.got != "" {
		t.Errorf("sin conexión no se cambia: %v", err)
	}
}
