package app

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"copysse/internal/domain"
)

// sealCipher abre cualquier entrega con la carga y el sello fijados.
type sealCipher struct {
	fakeCipher
	p    domain.SecretPayload
	seal domain.DeliverySeal
}

func (c sealCipher) UnlockDelivery([]byte, string) (domain.SecretPayload, domain.DeliverySeal, error) {
	return c.p, c.seal, nil
}

// La carga tiene que ser la del registro del índice: mismo id y caducidad
// (sellados dentro) y misma herramienta y modo (el modo decide las
// confirmaciones de peligro que se pidieron).
func TestOpenDeliveryChecksSeal(t *testing.T) {
	sealed := []byte("entrega cifrada")
	sum := sha256.Sum256(sealed)
	exp := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	d := &domain.HubDelivery{ID: "d-1", Tool: domain.ToolClaude, Mode: domain.AuthToken, ExpiresAt: exp,
		Object: "1795000000-" + hex.EncodeToString(sum[:]) + ".age"}
	good := domain.SecretPayload{Tool: domain.ToolClaude, Mode: domain.AuthToken, Data: "x"}
	creds, codex := good, good
	creds.Mode, codex.Tool = domain.AuthCreds, domain.ToolCodex
	cases := map[string]sealCipher{
		"otro modo":        {p: creds, seal: d.Seal()},
		"otra herramienta": {p: codex, seal: d.Seal()},
		"otro id":          {p: good, seal: domain.DeliverySeal{ID: "d-2", ExpiresAt: exp}},
		"otra caducidad":   {p: good, seal: domain.DeliverySeal{ID: "d-1", ExpiresAt: exp.Add(time.Hour)}},
	}
	for name, c := range cases {
		h := &Hub{d: HubDeps{Cipher: fakeCipher{}, Pass: c}}
		if _, err := h.openDelivery(&view{}, d, sealed, "frase"); !errors.Is(err, ErrIntegrity) {
			t.Errorf("%s: %v", name, err)
		}
	}
	h := &Hub{d: HubDeps{Cipher: fakeCipher{}, Pass: sealCipher{p: good, seal: d.Seal()}}}
	if p, err := h.openDelivery(&view{}, d, sealed, "frase"); err != nil || p.Data != "x" {
		t.Fatalf("la buena: %v", err)
	}
}
