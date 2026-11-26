package secret

import (
	"bytes"
	"crypto/ecdh"
	"errors"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func sealFor(id string) domain.DeliverySeal {
	return domain.DeliverySeal{ID: id, ExpiresAt: time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)}
}

func TestDeliveryLock(t *testing.T) {
	s := Space{}
	p := domain.SecretPayload{Format: 1, Tool: domain.ToolClaude, Mode: domain.AuthToken, Account: "default",
		CreatedAt: time.Now().UTC(), Data: "sk-ant-oat01-secreto"}
	data, err := s.LockDelivery(p, sealFor("d-1"), "frase-de-entrega-1")
	if err != nil || bytes.Contains(data, []byte("secreto")) {
		t.Fatalf("lock: %v", err)
	}
	got, seal, err := s.UnlockDelivery(data, "frase-de-entrega-1")
	if err != nil || got.Data != p.Data || seal != sealFor("d-1") {
		t.Fatalf("unlock: %+v %v", seal, err)
	}
	if _, _, err := s.UnlockDelivery(data, "frase-incorrecta-1"); !errors.Is(err, app.ErrWrongPassphrase) || strings.Contains(err.Error(), "secreto") {
		t.Fatalf("frase incorrecta: %v", err)
	}
	for name, lock := range map[string]func() ([]byte, error){
		"carga vacía": func() ([]byte, error) {
			return s.LockDelivery(domain.SecretPayload{}, sealFor("d-1"), "frase-de-entrega-1")
		},
		"frase corta": func() ([]byte, error) { return s.LockDelivery(p, sealFor("d-1"), "corta") },
		"frase débil": func() ([]byte, error) { return s.LockDelivery(p, sealFor("d-1"), "aaaaaaaaaaaaaaaa") },
		"sin id":      func() ([]byte, error) { return s.LockDelivery(p, sealFor(""), "frase-de-entrega-1") },
		"sin caducar": func() ([]byte, error) { return s.LockDelivery(p, domain.DeliverySeal{ID: "d-1"}, "frase-de-entrega-1") },
	} {
		if _, err := lock(); err == nil {
			t.Errorf("%s: se esperaba error", name)
		}
	}
}

// Una carga suelta (sin sello) cifrada con la frase de entrega no vale como
// entrega: la capa interna tiene que traer el id y la caducidad.
func TestUnlockDeliveryNeedsSeal(t *testing.T) {
	p := domain.SecretPayload{Format: 1, Tool: domain.ToolClaude, Mode: domain.AuthToken, Data: "sk-ant-oat01-x"}
	plain, _ := MarshalPayload(p)
	bare, err := Encrypt(plain, "frase-de-entrega-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := (Space{}).UnlockDelivery(bare, "frase-de-entrega-1"); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("sin sello: %v", err)
	}
}

func TestCheckNewPassphrase(t *testing.T) {
	for _, weak := range []string{"corta", "aaaaaaaaaaaa", "AaAaAaAaAaAa", "123456789012", "abcdefghijkl", "contraseñass", "abab-abab-abab"} {
		if err := CheckNewPassphrase(weak); err == nil {
			t.Errorf("%q debería rechazarse", weak)
		}
	}
	for _, ok := range []string{"frase-del-espacio-123", "frase de paso SECRETA", "caballo grapa batería", "Sol y luna 42"} {
		if err := CheckNewPassphrase(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
}

// R9: sin las palabras demasiado comunes (también escritas en leet) y sin
// el nombre del usuario, la frase tiene que seguir cumpliendo la regla.
func TestCheckNewPassphraseCommonWords(t *testing.T) {
	for _, weak := range []string{"password1234", "P@ssw0rd-2024!", "qwerty123456", "Contraseña-2024", "contrasena 2024",
		"copysse-12345!", "1234567890ab", "letmein-2024!", "Admin-Admin-1"} {
		if err := checkPassphrase(weak, nil); err == nil {
			t.Errorf("%q debería rechazarse", weak)
		}
	}
	if err := checkPassphrase("password1234", nil); err == nil || !strings.Contains(err.Error(), "palabras demasiado comunes") {
		t.Fatalf("el motivo: %v", err)
	}
	if err := checkPassphrase("mael-1234-5678x", []string{"Mael", "", "yo"}); err == nil {
		t.Fatal("el nombre del usuario no cuenta")
	}
	if err := checkPassphrase("mael-1234-5678x", []string{"yo"}); err != nil {
		t.Fatalf("un nombre corto no se busca: %v", err)
	}
	for _, ok := range []string{"mi contraseña es larga 7", "caballo-password-grapa", "frase-de-entrega-456", "administración del 42"} {
		if err := checkPassphrase(ok, []string{"leo"}); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
}

// La llave del MAC sale de los 32 bytes de la identidad: son el escalar
// X25519 cuyo punto público es el destinatario del espacio.
func TestIndexMACUsesIdentityBytes(t *testing.T) {
	s := Space{}
	id, rcp, _ := s.NewSpaceKey()
	scalar, err := identityBytes(id)
	if err != nil {
		t.Fatal(err)
	}
	priv, err := ecdh.X25519().NewPrivateKey(scalar)
	if err != nil {
		t.Fatal(err)
	}
	pub, ok := bech32Data(rcp)
	if !ok || !bytes.Equal(priv.PublicKey().Bytes(), pub) {
		t.Fatal("los bytes de la identidad no son su escalar X25519")
	}
	a, _ := s.IndexMAC(id, []byte("índice"))
	b, _ := s.IndexMAC(id, []byte("índice"))
	other, _, _ := s.NewSpaceKey()
	c, _ := s.IndexMAC(other, []byte("índice"))
	d, _ := s.IndexMAC(id, []byte("otro"))
	if len(a) != 32 || !bytes.Equal(a, b) || bytes.Equal(a, c) || bytes.Equal(a, d) {
		t.Fatal("IndexMAC")
	}
	if _, err := s.IndexMAC("AGE-SECRET-KEY-1NOPE", nil); err == nil {
		t.Fatal("identidad no válida")
	}
}
