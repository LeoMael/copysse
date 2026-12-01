package secret

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestWrapDelivery: la capa sin frase solo la abre quien tiene la llave del
// espacio, no se confunde con la que lleva frase (ni al revés) y un copysse
// antiguo, que la intenta abrir con una frase, enseña qué hacer.
func TestWrapDelivery(t *testing.T) {
	s := Space{}
	id, _, err := s.NewSpaceKey()
	if err != nil {
		t.Fatal(err)
	}
	other, _, _ := s.NewSpaceKey()
	p := domain.SecretPayload{Format: 1, Tool: domain.ToolClaude, Mode: domain.AuthToken, Account: "default",
		CreatedAt: time.Now().UTC(), Data: "sk-ant-oat01-secreto"}
	data, err := s.WrapDelivery(id, p, sealFor("dn-1"))
	if err != nil {
		t.Fatal(err)
	}
	got, seal, err := s.UnwrapDelivery(id, data)
	if err != nil || got.Data != p.Data || seal != sealFor("dn-1") {
		t.Fatalf("abrir: %+v %v", seal, err)
	}
	locked, err := s.LockDelivery(p, sealFor("dn-1"), "frase-de-entrega-1")
	if err != nil {
		t.Fatal(err)
	}
	bad := map[string][]byte{"con frase": locked, "vacía": nil, "sin cabecera": data[len(openHeader):],
		"cola": append(bytes.Clone(data), "{}"...), "otro tipo": bytes.Replace(data, []byte(openKind), []byte("no-passphrasf"), 1),
		"otra carga": bytes.Replace(data, []byte("secreto"), []byte("secretX"), 1),
		"otro sello": bytes.Replace(data, []byte("dn-1"), []byte("dn-2"), 1)}
	for name, b := range bad {
		if _, _, err := s.UnwrapDelivery(id, b); !errors.Is(err, app.ErrIntegrity) || strings.Contains(err.Error(), "secret") {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, _, err := s.UnwrapDelivery(other, data); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("otra llave: %v", err)
	}
	// Lo que hace un copysse hasta la v0.3.1 con ella.
	_, _, err = s.UnlockDelivery(data, "una-frase-cualquiera")
	if err == nil || !strings.Contains(err.Error(), "usa copysse >= v0.4.0") || strings.Contains(err.Error(), "secreto") {
		t.Fatalf("copysse antiguo: %v", err)
	}
	if _, err := s.WrapDelivery(id, p, sealFor("")); err == nil {
		t.Fatal("sin id")
	}
	if _, err := s.WrapDelivery(id, domain.SecretPayload{}, sealFor("dn-1")); err == nil {
		t.Fatal("sin carga")
	}
}
