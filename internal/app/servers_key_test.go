package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"testing"
)

// pathKeys es un LocalSSHKeys que recuerda la ruta pedida y, con missing,
// falla como un archivo que no existe.
type pathKeys struct {
	fakeSSHKeys
	asked   string
	missing bool
	created int
}

func (k *pathKeys) FindKey(ctx context.Context, path string) (*SSHKey, error) {
	k.asked = path
	if k.missing {
		return nil, fmt.Errorf("open %s.pub: %w", path, fs.ErrNotExist)
	}
	return k.fakeSSHKeys.FindKey(ctx, path)
}

func (k *pathKeys) CreateKey(ctx context.Context) (*SSHKey, error) {
	k.created++
	return k.fakeSSHKeys.CreateKey(ctx)
}

// TestServerKey (fallo 5): server key muestra la llave que usaría setup (la
// indicada, o la de la búsqueda por defecto), sin ninguna da ErrNoSSHKey y
// --create la crea solo tras la confirmación create_key.
func TestServerKey(t *testing.T) {
	ctx := context.Background()
	keys := &pathKeys{fakeSSHKeys: fakeSSHKeys{key: &SSHKey{Public: "ssh-rsa AAAAyo copysse", Path: "/h/.ssh/id_rsa.pub",
		Private: "/h/.ssh/id_rsa"}}}
	s, _, _ := newSetupServers(&fakeProv{}, nil)
	s.d.SSHKeys = keys
	res, err := s.Key(ctx, ServerKeyRequest{KeyPath: "/h/.ssh/id_rsa"}, nil)
	if err != nil || keys.asked != "/h/.ssh/id_rsa" || res.Type != "ssh-rsa" || res.Created || res.Key.Public != "ssh-rsa AAAAyo copysse" {
		t.Fatalf("con --key: %+v %q %v", res, keys.asked, err)
	}
	if res, err := s.Key(ctx, ServerKeyRequest{Create: true}, NewConfirmGate(false, nil, nil)); err != nil || res.Created || keys.created != 0 {
		t.Fatalf("--create con una llave ya aquí no crea nada: %+v %v", res, err)
	}
	keys.key = nil
	if _, err := s.Key(ctx, ServerKeyRequest{}, nil); !errors.Is(err, ErrNoSSHKey) {
		t.Fatalf("sin llave ni --create: %v", err)
	}
	_, err = s.Key(ctx, ServerKeyRequest{Create: true}, NewConfirmGate(false, nil, nil))
	var nc *NeedsConfirmation
	if !errors.As(err, &nc) || len(nc.Missing) != 1 || nc.Missing[0].ID != ConfirmCreateKey || keys.created != 0 {
		t.Fatalf("--create sin -y: %v", err)
	}
	if _, ok := nc.Preview.(*ServerKeyPreview); !ok {
		t.Fatalf("vista previa: %T", nc.Preview)
	}
	res, err = s.Key(ctx, ServerKeyRequest{Create: true}, NewConfirmGate(true, nil, nil))
	if err != nil || !res.Created || keys.created != 1 || res.Type != "ssh-ed25519" || res.Key.Path != "/h/.ssh/copysse_ed25519.pub" {
		t.Fatalf("--create -y: %+v %v", res, err)
	}
}

// TestServerKeyUsage: --create no va con --key y una --key que no existe es
// un error de uso con la ruta.
func TestServerKeyUsage(t *testing.T) {
	ctx := context.Background()
	keys := &pathKeys{missing: true}
	s, _, _ := newSetupServers(&fakeProv{}, nil)
	s.d.SSHKeys = keys
	if _, err := s.Key(ctx, ServerKeyRequest{Create: true, KeyPath: "/x"}, NewConfirmGate(true, nil, nil)); !errors.Is(err, ErrUsage) {
		t.Fatalf("--create con --key: %v", err)
	}
	if _, err := s.Key(ctx, ServerKeyRequest{KeyPath: "/no/esta"}, nil); !errors.Is(err, ErrUsage) || keys.asked != "/no/esta" {
		t.Fatalf("--key que no existe: %v", err)
	}
	s.d.SSHKeys = nil
	if _, err := s.Key(ctx, ServerKeyRequest{}, nil); !errors.Is(err, ErrMisconfig) {
		t.Fatalf("sin SSHKeys: %v", err)
	}
}

// TestServerKeyDedicated (prueba real en el VPS): con otra llave ya aquí
// (id_ed25519), Dedicated no la usa: crea la dedicada tras create_key; y no
// va con --key.
func TestServerKeyDedicated(t *testing.T) {
	ctx := context.Background()
	keys := &pathKeys{fakeSSHKeys: fakeSSHKeys{key: &SSHKey{Public: "ssh-ed25519 AAAAotra copysse", Path: "/h/.ssh/id_ed25519.pub"}}}
	s, _, _ := newSetupServers(&fakeProv{}, nil)
	s.d.SSHKeys = keys
	if _, err := s.Key(ctx, ServerKeyRequest{Dedicated: true}, nil); !errors.Is(err, ErrNoSSHKey) {
		t.Fatalf("sin la dedicada ni Create: %v", err)
	}
	_, err := s.Key(ctx, ServerKeyRequest{Dedicated: true, Create: true}, NewConfirmGate(false, nil, nil))
	var nc *NeedsConfirmation
	if !errors.As(err, &nc) || nc.Missing[0].ID != ConfirmCreateKey || keys.created != 0 {
		t.Fatalf("sin -y: %v", err)
	}
	res, err := s.Key(ctx, ServerKeyRequest{Dedicated: true, Create: true}, NewConfirmGate(true, nil, nil))
	if err != nil || !res.Created || keys.created != 1 || res.Key.Path != "/h/.ssh/copysse_ed25519.pub" {
		t.Fatalf("crear la dedicada: %+v %v", res, err)
	}
	if res, err := s.Key(ctx, ServerKeyRequest{Dedicated: true, Create: true}, nil); err != nil || res.Created {
		t.Fatalf("ya está: %+v %v", res, err)
	}
	if _, err := s.Key(ctx, ServerKeyRequest{Dedicated: true, KeyPath: "/x"}, nil); !errors.Is(err, ErrUsage) {
		t.Fatalf("--dedicated con --key: %v", err)
	}
}
