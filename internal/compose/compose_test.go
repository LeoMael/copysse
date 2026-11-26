package compose

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"copysse/internal/domain"
)

func payload() domain.SecretPayload {
	return domain.SecretPayload{Format: domain.SecretFormat, Tool: domain.ToolClaude, Mode: domain.AuthToken,
		Account: "default", CreatedAt: time.Now().UTC(), SourceHost: "equipo", Data: "tok-xyz"}
}

// TestPassphraseVaultRoundTrip: lo que Seal cifra con una frase lo descifra
// Unseal con la misma, y con otra no.
func TestPassphraseVaultRoundTrip(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "x.copysse-auth")
	v, err := NewPassphraseVault("una frase de paso larga")
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Seal(context.Background(), dst, payload()); err != nil {
		t.Fatal(err)
	}
	got, err := v.Unseal(context.Background(), dst)
	if err != nil || got.Data != "tok-xyz" {
		t.Fatalf("Unseal: %v %v", got, err)
	}
	other, _ := NewPassphraseVault("otra frase de paso larga")
	if _, err := other.Unseal(context.Background(), dst); err == nil {
		t.Error("descifró con otra frase de paso")
	}
}

func TestPassphraseVaultRejects(t *testing.T) {
	if _, err := NewPassphraseVault("dos\nlíneas de frase"); err == nil {
		t.Error("aceptó un salto de línea")
	}
	v, _ := NewPassphraseVault("corta")
	if err := v.Seal(context.Background(), filepath.Join(t.TempDir(), "x"), payload()); err == nil {
		t.Error("aceptó una frase de paso corta")
	}
	if _, err := v.Unseal(context.Background(), "-"); err == nil {
		t.Error("aceptó leer de stdin")
	}
}

// TestNewBuildsEverything: el grafo se construye sin E/S y AuthWith da otro
// Auth con su propio vault.
func TestNewBuildsEverything(t *testing.T) {
	g, err := New(Options{Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if g.Tools == nil || g.Sessions == nil || g.Resolver == nil || g.Accounts == nil || g.ShellSetup == nil ||
		g.Creds == nil || g.Overview == nil || g.Auth == nil || g.Doctor == nil || g.Prompt == nil || g.Extensions == nil {
		t.Fatalf("grafo incompleto: %+v", g)
	}
	v, _ := NewPassphraseVault("una frase de paso larga")
	a, err := g.AuthWith(v)
	if err != nil || a == nil || a == g.Auth {
		t.Fatalf("AuthWith: %v %v", a, err)
	}
	x, err := g.ExtensionsWith(v)
	if err != nil || x == nil || x == g.Extensions {
		t.Fatalf("ExtensionsWith: %v %v", x, err)
	}
	if r, err := Registry(); err != nil || len(r.IDs()) != len(g.Tools.IDs()) {
		t.Fatalf("Registry: %v", err)
	}
}

// TestScratchDirIsPrivateAndRemovable: la carpeta temporal del secreto es
// 0700 y su limpieza la borra.
func TestScratchDirIsPrivateAndRemovable(t *testing.T) {
	base := t.TempDir()
	dir, cleanup, err := scratchDir(base)()
	if err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(dir); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("carpeta: %v %v", fi, err)
	}
	if err := cleanup(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("la carpeta sigue: %v", err)
	}
}

// TestSweepHubScratch (R8): al arrancar se barren las carpetas del servidor
// que dejó un copysse que no pudo borrarlas, y solo las antiguas.
func TestSweepHubScratch(t *testing.T) {
	tmp := t.TempDir()
	for _, v := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(v, tmp)
	}
	old, done, err := hubScratch("")()
	if err != nil || filepath.Dir(old) != tmp {
		t.Fatalf("hubScratch: %q %v", old, err)
	}
	t.Cleanup(func() { _ = done() })
	fresh, done2, err := hubScratch("")()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = done2() })
	past := time.Now().Add(-2 * staleScratch)
	if err := os.Chtimes(old, past, past); err != nil {
		t.Fatal(err)
	}
	SweepHubScratch()
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("la antigua sigue")
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Fatalf("la nueva se borró: %v", err)
	}
}
