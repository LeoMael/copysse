package desktop

import (
	"context"
	"errors"
	"fmt"
	"time"

	"copysse/internal/app"
)

// answerLimit es lo que una operación espera una respuesta antes de
// cancelarse sola: con la ventana olvidada (o recargada) no queda viva para
// siempre, con sus carpetas temporales en claro.
const answerLimit = 30 * time.Minute

// errNoAnswer: nadie contestó a tiempo.
var errNoAnswer = errors.New("nadie contestó a la pregunta a tiempo: la operación se canceló")

// wait espera la respuesta a una pregunta de o, a que se cancele ctx o la
// operación, o a que venza answerLimit.
func wait[T any](ctx context.Context, o *op, reply <-chan T) (T, error) {
	t := time.NewTimer(o.limit)
	defer t.Stop()
	var none T
	select {
	case v := <-reply:
		return v, nil
	case <-ctx.Done():
		return none, ctx.Err()
	case <-o.ctx.Done():
		return none, o.ctx.Err()
	case <-t.C:
		return none, errNoAnswer
	}
}

// CancelAll cancela todas las operaciones en curso y vuelve sin esperarlas:
// la ventana se ha vuelto a cargar y ya nadie puede contestarlas. Es una
// función y no un método para que Wails no la publique.
func CancelAll(a *API) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, o := range a.ops {
		o.cancel()
	}
}

// guarded es run convirtiendo un pánico en un error: en esta gorutina
// cerraría la app entera, con las demás operaciones a medias.
func guarded(ctx context.Context, run runner, c app.Confirmer) (res outcome, err error) {
	defer func() {
		if p := recover(); p != nil {
			res, err = outcome{}, fmt.Errorf("%w: fallo interno de la operación", errPanic)
		}
	}()
	return run(ctx, c)
}

var errPanic = errors.New("no se pudo terminar")
