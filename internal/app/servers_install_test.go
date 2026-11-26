package app

import (
	"context"
	"errors"
	"testing"

	"copysse/internal/domain"
)

type fakeUploader struct{ got string }

func (f *fakeUploader) Install(_ context.Context, _ domain.Server, bin string) (string, error) {
	f.got = bin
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
