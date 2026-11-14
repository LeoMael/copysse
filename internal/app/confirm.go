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

// clockNow usa el reloj inyectado o, si no hay, la hora del sistema.
func clockNow(clock func() time.Time) time.Time {
	if clock != nil {
		return clock()
	}
	return time.Now()
}
