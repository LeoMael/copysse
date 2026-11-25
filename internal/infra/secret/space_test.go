package secret

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestSpaceCipher(t *testing.T) {
	s := Space{}
	id, rcp, err := s.NewSpaceKey()
	if err != nil || !strings.HasPrefix(rcp, "age1") {
		t.Fatal(err)
	}
	if r, _ := s.Recipient(id); r != rcp {
		t.Fatal("Recipient")
	}
	var enc, dec bytes.Buffer
	if err := s.Seal(rcp, strings.NewReader("hola"), &enc); err != nil {
		t.Fatal(err)
	}
	if err := s.Open(id, bytes.NewReader(enc.Bytes()), &dec); err != nil || dec.String() != "hola" {
		t.Fatalf("%q %v", dec.String(), err)
	}
	other, _, _ := s.NewSpaceKey()
	if err := s.Open(other, bytes.NewReader(enc.Bytes()), &dec); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("otra llave: %v", err)
	}
	if s.Seal("nope", strings.NewReader(""), &enc) == nil || s.Open("nope", &enc, &dec) == nil {
		t.Fatal("llaves no válidas")
	}
	if _, err := s.Recipient("nope"); err == nil {
		t.Fatal("Recipient no válido")
	}
	wrapped, err := s.LockKey(id, "frase-de-doce-car")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.UnlockKey(wrapped, "frase-de-doce-car"); err != nil || got != id {
		t.Fatalf("UnlockKey: %v", err)
	}
	if _, err := s.UnlockKey(wrapped, "otra-frase-larga"); !errors.Is(err, app.ErrWrongPassphrase) {
		t.Fatalf("frase incorrecta: %v", err)
	}
	if _, err := s.LockKey(id, "corta"); err == nil {
		t.Fatal("frase corta")
	}
	notID, _ := Encrypt([]byte("no es una identidad"), "frase-de-doce-car")
	if _, err := s.UnlockKey(notID, "frase-de-doce-car"); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("no es identidad: %v", err)
	}
}

func TestPayloadLock(t *testing.T) {
	s := Space{}
	p := domain.SecretPayload{Format: 1, Tool: domain.ToolClaude, Mode: domain.AuthToken, Account: "default",
		CreatedAt: time.Now().UTC(), Data: "sk-ant-oat01-secreto"}
	data, err := s.LockPayload(p, "frase-de-entrega-1")
	if err != nil || bytes.Contains(data, []byte("secreto")) {
		t.Fatalf("lock: %v", err)
	}
	got, err := s.UnlockPayload(data, "frase-de-entrega-1")
	if err != nil || got.Data != p.Data {
		t.Fatalf("unlock: %v", err)
	}
	if _, err := s.UnlockPayload(data, "frase-incorrecta-1"); !errors.Is(err, app.ErrWrongPassphrase) || strings.Contains(err.Error(), "secreto") {
		t.Fatalf("frase incorrecta: %v", err)
	}
	if _, err := s.LockPayload(domain.SecretPayload{}, "frase-de-entrega-1"); err == nil {
		t.Fatal("carga vacía")
	}
	if _, err := s.LockPayload(p, "corta"); err == nil {
		t.Fatal("frase corta")
	}
}

func pipeWith(t *testing.T, s string) *os.File {
	p := filepath.Join(t.TempDir(), "in")
	if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func TestPassphrases(t *testing.T) {
	ctx := context.Background()
	p := &Passphrases{Prompt: &Prompt{In: pipeWith(t, "corta\nfrase-larga-de-prueba\nsudo\n"), Out: &bytes.Buffer{}}, FromStdin: true}
	if _, err := p.Passphrase(ctx, app.PassSpace, true); err == nil {
		t.Fatal("frase nueva corta")
	}
	if s, err := p.Passphrase(ctx, app.PassDelivery, true); err != nil || s != "frase-larga-de-prueba" {
		t.Fatalf("%q %v", s, err)
	}
	if s, err := p.Passphrase(ctx, app.PassSudo, false); err != nil || s != "sudo" {
		t.Fatalf("sudo: %q %v", s, err)
	}
	if _, err := (&Passphrases{NoPrompt: true}).Passphrase(ctx, app.PassSpace, false); !errors.Is(err, app.ErrUsage) {
		t.Fatal("--json sin --passphrase-stdin")
	}
	if _, err := p.Passphrase(ctx, "otra", false); !errors.Is(err, app.ErrMisconfig) {
		t.Fatal("tipo desconocido")
	}
}
