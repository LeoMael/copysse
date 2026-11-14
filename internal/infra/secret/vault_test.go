package secret

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/domain"
)

const frase = "frase-larga-de-prueba"

func TestVaultRoundTrip(t *testing.T) {
	isolate(t)
	ctx := context.Background()
	dst := filepath.Join(t.TempDir(), "x.copysse-auth")
	v := &Vault{Prompt: &Prompt{In: pipe(t, frase+"\n"+frase+"\n"), Out: &bytes.Buffer{}}}
	p := validPayload()
	if err := v.Seal(ctx, dst, p); err != nil {
		t.Fatal(err)
	}
	enc, _ := os.ReadFile(dst)
	if bytes.Contains(enc, []byte("sk-secreto")) || !bytes.HasPrefix(enc, []byte("-----BEGIN AGE")) {
		t.Fatalf("cifrado: %.60q", enc)
	}
	if fi, _ := os.Stat(dst); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Errorf("permisos: %v", fi.Mode())
	}
	// Nunca pisa.
	v.Prompt = &Prompt{In: pipe(t, frase+"\n"+frase+"\n"), Out: &bytes.Buffer{}}
	if err := v.Seal(ctx, dst, p); err == nil || !strings.Contains(err.Error(), "no lo piso") {
		t.Fatalf("pisar: %v", err)
	}
	// Desde archivo.
	v.Prompt = &Prompt{In: pipe(t, frase+"\n"), Out: &bytes.Buffer{}}
	got, err := v.Unseal(ctx, dst)
	if err != nil || got != p {
		t.Fatalf("Unseal = %v, %v", got, err)
	}
	// Frase incorrecta.
	v.Prompt = &Prompt{In: pipe(t, "otra-frase-equivocada\n"), Out: &bytes.Buffer{}}
	if _, err := v.Unseal(ctx, dst); !errors.Is(err, ErrWrongPassphrase) {
		t.Fatalf("frase incorrecta: %v", err)
	}
	// Desde stdin: la frase se pide a la terminal.
	tty := pipe(t, frase+"\n")
	v = &Vault{Stdin: bytes.NewReader(enc), OpenTTY: func() (*os.File, error) { return tty, nil }, Prompt: &Prompt{Out: &bytes.Buffer{}}}
	if got, err := v.Unseal(ctx, "-"); err != nil || got != p {
		t.Fatalf("Unseal(-) = %v, %v", got, err)
	}
	// Sin terminal para la frase.
	v = &Vault{Stdin: bytes.NewReader(enc), OpenTTY: func() (*os.File, error) { return nil, errors.New("sin tty") }}
	if _, err := v.Unseal(ctx, "-"); err == nil {
		t.Fatal("sin terminal: se esperaba error")
	}
}

func TestVaultRejects(t *testing.T) {
	isolate(t)
	ctx := context.Background()
	dir := t.TempDir()
	v := &Vault{Prompt: &Prompt{In: pipe(t, "corta\ncorta\n"), Out: &bytes.Buffer{}}}
	if err := v.Seal(ctx, filepath.Join(dir, "a"), validPayload()); err == nil {
		t.Error("frase corta aceptada")
	}
	if _, err := os.Stat(filepath.Join(dir, "a")); err == nil {
		t.Error("creó el archivo con una frase rechazada")
	}
	bad := validPayload()
	bad.Data = ""
	if err := v.Seal(ctx, filepath.Join(dir, "b"), bad); err == nil {
		t.Error("carga inválida aceptada")
	}
	big := filepath.Join(dir, "grande")
	os.WriteFile(big, bytes.Repeat([]byte("x"), 4*MaxPayload+1), 0o600)
	if _, err := v.Unseal(ctx, big); err == nil || !strings.Contains(err.Error(), "demasiado grande") {
		t.Errorf("archivo enorme: %v", err)
	}
	if _, err := v.Unseal(ctx, filepath.Join(dir, "no-existe")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("inexistente: %v", err)
	}
	// Un cifrado válido de algo que no es una carga.
	enc, _ := Encrypt([]byte(`{"format":1,"tool":"claude","x":1}`), frase)
	f := filepath.Join(dir, "rara")
	os.WriteFile(f, enc, 0o600)
	v.Prompt = &Prompt{In: pipe(t, frase+"\n"), Out: &bytes.Buffer{}}
	if _, err := v.Unseal(ctx, f); err == nil {
		t.Error("carga con campos desconocidos aceptada")
	}
}

func TestVaultCancelledAndDefaults(t *testing.T) {
	isolate(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	dir := t.TempDir()
	v := &Vault{}
	if err := v.Seal(ctx, filepath.Join(dir, "a"), validPayload()); !errors.Is(err, context.Canceled) {
		t.Errorf("Seal cancelado: %v", err)
	}
	if pr := v.prompt(); pr.in() != os.Stdin || pr.out() != os.Stderr || v.Prompt != pr {
		t.Error("valores por defecto de Prompt")
	}
	f := filepath.Join(dir, "f")
	os.WriteFile(f, []byte("x"), 0o600)
	if _, err := v.Unseal(ctx, f); !errors.Is(err, context.Canceled) {
		t.Errorf("Unseal cancelado: %v", err)
	}
}

func TestTokenEdgeCases(t *testing.T) {
	isolate(t)
	ctx := context.Background()
	s := TokenStore{Dir: t.TempDir()}
	p, _ := s.Path(domain.ToolClaude, "d")
	// Una carpeta en lugar del archivo no es un token.
	os.MkdirAll(p, 0o700)
	if ok, err := s.HasToken(ctx, domain.ToolClaude, "d"); ok || err != nil {
		t.Errorf("carpeta: %v %v", ok, err)
	}
	if _, err := s.Token(ctx, domain.ToolClaude, "d"); err == nil || errors.Is(err, ErrNoToken) {
		t.Errorf("leer una carpeta: %v", err)
	}
	if err := s.SetToken(ctx, domain.ToolClaude, "d", "tok"); err == nil {
		t.Error("SetToken sobre una carpeta: se esperaba error")
	}
	for _, f := range []func() error{
		func() error { _, err := s.HasToken(ctx, "X/", "a"); return err },
		func() error { _, err := s.Token(ctx, "X/", "a"); return err },
		func() error { return s.SetToken(ctx, "X/", "a", "t") },
		func() error { return s.DeleteToken(ctx, "X/", "a") },
	} {
		if f() == nil {
			t.Error("identificador de herramienta mal formado aceptado")
		}
	}
}
