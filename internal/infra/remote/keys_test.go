package remote

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestKeys(t *testing.T) {
	if _, err := exec.LookPath("ssh-keygen"); err != nil {
		t.Skip("sin ssh-keygen")
	}
	ctx := context.Background()
	k := Keys{Dir: filepath.Join(t.TempDir(), ".ssh")}
	if key, err := k.FindKey(ctx, ""); err != nil || key != nil {
		t.Fatalf("sin llaves: %v %v", key, err)
	}
	key, err := k.CreateKey(ctx)
	if err != nil || !strings.HasPrefix(key.Public, "ssh-ed25519 ") || !strings.HasSuffix(key.Public, " copysse") ||
		key.Private != filepath.Join(k.Dir, DedicatedKey) {
		t.Fatalf("crear: %+v %v", key, err)
	}
	if fi, _ := os.Stat(k.Dir); fi.Mode().Perm() != 0o700 {
		t.Fatalf("permisos de .ssh: %v", fi.Mode())
	}
	if _, err := k.CreateKey(ctx); err == nil {
		t.Fatal("nunca pisa")
	}
	found, err := k.FindKey(ctx, "")
	if err != nil || found.Public != key.Public {
		t.Fatalf("buscar: %+v %v", found, err)
	}
	// El comentario del usuario no viaja: se cambia por "copysse".
	pub := filepath.Join(k.Dir, "otra.pub")
	if err := os.WriteFile(pub, []byte("ssh-ed25519 AAAAC3Nza leo@portátil; rm -rf /\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := k.FindKey(ctx, pub)
	if err != nil || got.Public != "ssh-ed25519 AAAAC3Nza copysse" || got.Private != "" {
		t.Fatalf("pública suelta: %+v %v", got, err)
	}
	if err := os.WriteFile(pub, []byte("no es una llave\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := k.FindKey(ctx, pub); err == nil {
		t.Fatal("no es una llave")
	}
	bad := Keys{Dir: filepath.Join(t.TempDir(), ".ssh"), Keygen: "/no/existe"}
	if _, err := bad.CreateKey(ctx); err == nil {
		t.Fatal("sin ssh-keygen")
	}
}

// TestFindDedicated: solo la dedicada, aunque haya otra (id_ed25519).
func TestFindDedicated(t *testing.T) {
	ctx := context.Background()
	k := Keys{Dir: t.TempDir()}
	if err := os.WriteFile(filepath.Join(k.Dir, "id_ed25519.pub"), []byte("ssh-ed25519 AAAAotra yo@pc\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if key, err := k.FindDedicated(ctx); err != nil || key != nil {
		t.Fatalf("con solo id_ed25519: %+v %v", key, err)
	}
	if err := os.WriteFile(filepath.Join(k.Dir, DedicatedKey+".pub"), []byte("ssh-ed25519 AAAAded copysse\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if key, err := k.FindDedicated(ctx); err != nil || key.Public != "ssh-ed25519 AAAAded copysse" {
		t.Fatalf("dedicada: %+v %v", key, err)
	}
}
