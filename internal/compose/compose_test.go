package compose

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/scratch"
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

// TestSweepScratch (R8): al arrancar se barren las carpetas que dejó un
// copysse que no pudo borrarlas, y solo esas.
func TestSweepScratch(t *testing.T) {
	tmp := t.TempDir()
	for _, v := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(v, tmp)
	}
	live, done, err := hubScratch("")()
	if err != nil || filepath.Dir(scratch.Outer(live)) != tmp {
		t.Fatalf("hubScratch: %q %v", live, err)
	}
	t.Cleanup(func() { _ = done() })
	past := time.Now().Add(-2 * staleScratch)
	mk := func(name string, marked bool) string {
		p := filepath.Join(tmp, name)
		if err := os.Mkdir(p, 0o700); err != nil {
			t.Fatal(err)
		}
		if marked {
			for f, text := range map[string]string{".copysse-scratch": "copysse: carpeta temporal " + name + "\n", ".copysse-lock": ""} {
				if err := os.WriteFile(filepath.Join(p, f), []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := os.Chtimes(p, past, past); err != nil {
			t.Fatal(err)
		}
		return p
	}
	var gone, kept []string
	for _, prefix := range []string{"copysse-hub-", "copysse-import-", "copysse-ext-", "copysse-ext-import-", "copysse-ignorados-"} {
		gone = append(gone, mk(prefix+"1", true))
		kept = append(kept, mk(prefix+"mi-copia", true), mk(prefix+"notas", false))
	}
	// De una versión anterior, sin marca: solo las que v0.3.1 ya barría.
	gone = append(gone, mk("copysse-hub-2", false))
	kept = append(kept, mk("copysse-import-2", false), mk("copysse-ext-2", false), mk("copysse-ignorados-2", false))
	if err := os.Chtimes(scratch.Outer(live), past, past); err != nil {
		t.Fatal(err)
	}
	SweepScratch()
	for _, p := range gone {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("sigue: %s", p)
		}
	}
	for _, p := range kept {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("se borró: %s", p)
		}
	}
	if _, err := os.Stat(live); err != nil {
		t.Fatalf("la que se usa se borró: %v", err)
	}
}
