package app

import (
	"context"
	"fmt"
	"time"

	"copysse/internal/domain"
)

// review pasa el plan al Reviewer si el Confirmer lo es.
func review(ctx context.Context, c Confirmer, p Preview) error {
	r, ok := c.(Reviewer)
	if !ok {
		return nil
	}
	if err := r.Review(ctx, p); err != nil {
		return fmt.Errorf("revisión del plan: %w", err)
	}
	return nil
}

// confirmAll pregunta cada confirmación en orden; un "no" devuelve ErrCanceled.
func confirmAll(ctx context.Context, c Confirmer, cs ...domain.Confirmation) error {
	if c == nil {
		return fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	for _, q := range cs {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("confirmación %s: %w", q.ID, err)
		}
		ok, err := c.Confirm(ctx, q)
		if err != nil {
			return fmt.Errorf("confirmación %s: %w", q.ID, err)
		}
		if !ok {
			return fmt.Errorf("%w (%s)", ErrCanceled, q.ID)
		}
	}
	return nil
}

// reviewAndConfirm muestra el plan y hace las preguntas.
func reviewAndConfirm(ctx context.Context, c Confirmer, p Preview, cs ...domain.Confirmation) error {
	if c == nil {
		return fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	if err := review(ctx, c, p); err != nil {
		return err
	}
	return confirmAll(ctx, c, cs...)
}

// choose hace la elección ch y devuelve el ID de la opción elegida. Con un
// Chooser, pregunta él; sin Chooser, pregunta con Confirm si se acepta la
// recomendada ("no" = ErrCanceled); con c nil (sin nadie a quien
// preguntar, como -y) elige la recomendada.
func choose(ctx context.Context, c Confirmer, ch domain.Choice) (string, error) {
	rec, ok := ch.Recommended()
	if !ok {
		return "", fmt.Errorf("%w: la elección %s no tiene opciones", ErrMisconfig, ch.ID)
	}
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("elección %s: %w", ch.ID, err)
	}
	if c == nil {
		return rec.ID, nil
	}
	ch2, isChooser := c.(Chooser)
	if !isChooser {
		q := domain.Confirmation{ID: ch.ID, Text: ch.Text + " ¿" + rec.Label + "?"}
		if err := confirmAll(ctx, c, q); err != nil {
			return "", err
		}
		return rec.ID, nil
	}
	id, err := ch2.Choose(ctx, ch)
	if err != nil {
		return "", fmt.Errorf("elección %s: %w", ch.ID, err)
	}
	if _, ok := ch.Option(id); !ok {
		return "", fmt.Errorf("elección %s: opción desconocida %q", ch.ID, id)
	}
	return id, nil
}

// approved es el Confirmer de una operación que el usuario ya aceptó con
// otra pregunta (p. ej. crear la cuenta nueva elegida al importar).
type approved struct{}

func (approved) Confirm(context.Context, domain.Confirmation) (bool, error) { return true, nil }

// clockNow usa el reloj inyectado o, si no hay, la hora del sistema.
func clockNow(clock func() time.Time) time.Time {
	if clock != nil {
		return clock()
	}
	return time.Now()
}
