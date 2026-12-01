package app

import (
	"context"
	"errors"

	"copysse/internal/domain"
)

// ConfirmGate es el Confirmer de las órdenes del servidor (docs/SERVIDOR.md
// §7), igual para la CLI, --json y la app de escritorio:
//   - una confirmación nombrada en Accept (--accept ID) se acepta siempre;
//   - una de peligro sin --accept nunca se acepta con -y: queda pendiente y
//     la operación termina con NeedsConfirmation (código 3), salvo que haya
//     alguien de verdad a quien preguntársela (AskDanger);
//   - una normal se acepta con Yes (-y) o la contesta Ask (la terminal);
//     sin Ask (--json) queda pendiente.
//
// Las elecciones toman la recomendada con Yes o sin Ask, y lo anotan.
type ConfirmGate struct {
	yes     bool
	accept  map[string]bool
	ask     Confirmer
	danger  bool // las de peligro se le preguntan a ask
	pending []domain.Confirmation
	chosen  []ChosenOption
}

// ChosenOption es una elección que se resolvió sola (la recomendada).
type ChosenOption struct {
	Choice string
	Option string
}

var (
	_ Confirmer = (*ConfirmGate)(nil)
	_ Reviewer  = (*ConfirmGate)(nil)
	_ Chooser   = (*ConfirmGate)(nil)
)

// NewConfirmGate crea el confirmador; ask nil = no hay a quién preguntar.
func NewConfirmGate(yes bool, accept []string, ask Confirmer) *ConfirmGate {
	g := &ConfirmGate{yes: yes, accept: map[string]bool{}, ask: ask}
	for _, id := range accept {
		g.accept[id] = true
	}
	return g
}

// AskDanger hace que las de peligro se le pregunten a ask, que tiene que ser
// una persona (una terminal), también con -y.
func (g *ConfirmGate) AskDanger() { g.danger = g.ask != nil }

// Confirm aplica las reglas del tipo.
func (g *ConfirmGate) Confirm(ctx context.Context, q domain.Confirmation) (bool, error) {
	switch {
	case g.accept[q.ID]:
		return true, nil
	case q.Danger && g.danger:
		return g.ask.Confirm(ctx, q)
	case q.Danger:
	case g.yes:
		return true, nil
	case g.ask != nil:
		return g.ask.Confirm(ctx, q)
	}
	g.pending = append(g.pending, q)
	return false, nil
}

// Review pasa el plan a Ask si sabe mostrarlo.
func (g *ConfirmGate) Review(ctx context.Context, p Preview) error {
	if r, ok := g.ask.(Reviewer); ok {
		return r.Review(ctx, p)
	}
	return nil
}

// Choose pregunta a Ask si puede (sin -y) y si no toma la recomendada.
func (g *ConfirmGate) Choose(ctx context.Context, ch domain.Choice) (string, error) {
	if c, ok := g.ask.(Chooser); ok && !g.yes {
		return c.Choose(ctx, ch)
	}
	rec, ok := ch.Recommended()
	if !ok {
		return "", ErrMisconfig
	}
	g.chosen = append(g.chosen, ChosenOption{Choice: ch.ID, Option: rec.ID})
	return rec.ID, nil
}

// missing son las confirmaciones de asks que no se aceptarían.
func (g *ConfirmGate) missing(asks []domain.Confirmation) []domain.Confirmation {
	var out []domain.Confirmation
	for _, q := range asks {
		if g.accept[q.ID] {
			continue
		}
		if q.Danger && !g.danger || (!q.Danger && !g.yes && g.ask == nil) {
			out = append(out, q)
		}
	}
	return out
}

// Chosen son las elecciones resueltas solas.
func (g *ConfirmGate) Chosen() []ChosenOption { return g.chosen }

// gateAsk muestra el plan y hace las preguntas. Con un ConfirmGate, si
// falta aceptar alguna, no pregunta ninguna y devuelve NeedsConfirmation
// con todas las que faltan (así SSHorus o la app las enseñan juntas).
func gateAsk(ctx context.Context, c Confirmer, pv Preview, asks ...domain.Confirmation) error {
	if err := review(ctx, c, pv); err != nil {
		return err
	}
	if g, ok := c.(*ConfirmGate); ok {
		if m := g.missing(asks); len(m) > 0 {
			return &NeedsConfirmation{Preview: pv, Missing: m}
		}
	}
	return gated(c, pv, confirmAll(ctx, c, asks...))
}

// gated convierte una cancelación por confirmaciones pendientes del
// ConfirmGate (p. ej. de una importación anidada) en NeedsConfirmation.
func gated(c Confirmer, pv Preview, err error) error {
	g, ok := c.(*ConfirmGate)
	if !ok || !errors.Is(err, ErrCanceled) || len(g.pending) == 0 {
		return err
	}
	return &NeedsConfirmation{Preview: pv, Missing: g.pending}
}

// scoped es el Confirmer de una operación anidada (importar un chat, instalar
// una cuenta) cuando el usuario ya aceptó el plan entero: lo que está en ok
// se da por contestado y lo demás (p. ej. reemplazar una sesión abierta) lo
// decide el Confirmer de fuera. No muestra planes anidados.
type scoped struct {
	base Confirmer
	ok   map[string]bool
}

func scope(base Confirmer, ids ...string) scoped {
	s := scoped{base: base, ok: map[string]bool{}}
	for _, id := range ids {
		s.ok[id] = true
	}
	return s
}

func (s scoped) Confirm(ctx context.Context, q domain.Confirmation) (bool, error) {
	if s.ok[q.ID] {
		return true, nil
	}
	return s.base.Confirm(ctx, q)
}

func (s scoped) Choose(ctx context.Context, ch domain.Choice) (string, error) {
	if c, ok := s.base.(Chooser); ok {
		return c.Choose(ctx, ch)
	}
	return choose(ctx, s.base, ch)
}
