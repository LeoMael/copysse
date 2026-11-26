package desktop

import (
	"context"
	"testing"

	"copysse/internal/app"
)

// Una frase nueva del servidor que llega de la pantalla sigue la misma regla
// que en la CLI: largo, caracteres distintos y letras con algo más.
func TestOpPhrasesNewFollowRule(t *testing.T) {
	ctx := context.Background()
	for _, weak := range []string{"corta", "aaaaaaaaaaaaaaaa", "1234567890123", "soloLetrasLargas"} {
		p := &opPhrases{space: weak, delivery: weak}
		if _, err := p.Passphrase(ctx, app.PassDelivery, true); err == nil {
			t.Errorf("entrega %q: se esperaba error", weak)
		}
		if _, err := p.Passphrase(ctx, app.PassSpace, false); err != nil {
			t.Errorf("la del espacio ya existente no se comprueba: %v", err)
		}
	}
	p := &opPhrases{delivery: "frase de entrega SECRETA"}
	if v, err := p.Passphrase(ctx, app.PassDelivery, true); err != nil || v != "frase de entrega SECRETA" {
		t.Fatalf("%q %v", v, err)
	}
}
