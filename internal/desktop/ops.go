package desktop

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// op es una operación larga en curso. Es su app.Confirmer, su app.Reviewer
// y su app.Chooser: cada plan sale como op:review, cada pregunta como
// op:confirm y cada elección como op:choose, y la goroutine de la operación
// espera a Answer o Choose (o a que se cancele).
type op struct {
	id      string
	ctx     context.Context
	limit   time.Duration // lo que espera una respuesta (answerLimit)
	cancel  context.CancelFunc
	events  Events
	mu      sync.Mutex
	pending map[string]chan bool
	choices map[string]pendingChoice // elecciones de op:choose (ops_choose.go)
	inputs  map[string]chan string   // datos pedidos con op:input (ops_token.go)
	nextQ   int
	// reviewed es el último plan enseñado (op:review): algunas preguntas
	// llevan sus detalles (confirmDetails). Solo lo usa la gorutina de la
	// operación.
	reviewed app.Preview
}

var (
	_ app.Confirmer = (*op)(nil)
	_ app.Reviewer  = (*op)(nil)
)

// outcome es lo que una operación muestra al terminar: con éxito (op:done)
// o antes del mensaje de error (op:error, p. ej. qué quedó hecho y dónde
// está el respaldo).
type outcome struct {
	lines  present.Lines
	resume []string
	// forkOf, en paralelo a resume: de quién es la conversación si
	// continuarla crea una rama (DoneEvent.ResumeFork).
	forkOf []string
	// memberKeys: las llaves de un grupo (StartTeamMembers, DoneEvent.MemberKeys).
	memberKeys []string
	// handoff y back: el traspaso hecho o lo que volvió (DoneEvent).
	handoff *HandoffStarted
	back    *HandoffReturn
	// secretCode: el código de emparejar (DoneEvent.SecretCode).
	secretCode string
}

// runner ejecuta el caso de uso de una operación con c como Confirmer.
type runner func(ctx context.Context, c app.Confirmer) (outcome, error)

// start registra la operación, la lanza y devuelve su opId. Los eventos
// pueden llegar antes de que el frontend reciba el opId (el contrato lo
// permite). Siempre se emite exactamente un op:done u op:error final, y es
// lo último que hace la goroutine: antes la operación sale del registro y se
// cancela su contexto, así que quien recibe el evento final ya no la
// encuentra (Answer, Choose y Cancel dicen que terminó) y nada de la
// operación sigue cambiando después.
func (a *API) start(run runner) string {
	ctx, cancel := context.WithCancel(a.base)
	a.mu.Lock()
	a.nextOp++
	o := &op{id: fmt.Sprintf("op-%d", a.nextOp), ctx: ctx, cancel: cancel, limit: a.limit, events: a.d.Events,
		pending: map[string]chan bool{}}
	if a.closed { // la ventana se cerró: no empieza nada nuevo
		a.mu.Unlock()
		cancel()
		o.finish(outcome{}, context.Canceled)
		return o.id
	}
	a.ops[o.id] = o
	a.wg.Add(1)
	a.mu.Unlock()
	go func() {
		defer a.wg.Done()
		res, err := guarded(ctx, run, o)
		// Cualquier operación puede cambiar cuentas o credenciales: el
		// estado guardado (caché de la herramienta) ya no vale.
		app.InvalidateStatus(a.d.Tools)
		a.forget(o)
		o.finish(res, err)
	}()
	return o.id
}

func (a *API) forget(o *op) {
	o.cancel()
	a.mu.Lock()
	delete(a.ops, o.id)
	a.mu.Unlock()
}

func (a *API) lookup(opID string) (*op, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	o, ok := a.ops[opID]
	return o, ok
}

// finish emite el evento final.
func (o *op) finish(res outcome, err error) {
	if err == nil {
		o.events.Emit(EventDone, DoneEvent{OpID: o.id, Lines: lines(res.lines), Resume: orEmpty(res.resume),
			ResumeFork: orEmpty(res.forkOf), MemberKeys: orEmpty(res.memberKeys), Handoff: res.handoff, Back: res.back, SecretCode: res.secretCode})
		return
	}
	last := present.ErrorLine(userError(err))
	if canceled(err) {
		last = present.Line{Kind: present.KindWarn, Text: userMessage(err)}
	}
	o.events.Emit(EventError, ErrorEvent{OpID: o.id, Lines: lines(append(res.lines, last)), Canceled: canceled(err),
		Fallback: errors.Is(err, app.ErrFallback), NeedsPassword: errors.Is(err, app.ErrNeedsPassword)})
}

// Review emite el plan; no espera respuesta (la decisión llega con la
// pregunta que sigue).
func (o *op) Review(_ context.Context, p app.Preview) error {
	o.reviewed = p
	o.events.Emit(EventReview, ReviewEvent{OpID: o.id, Lines: lines(reviewLines(p))})
	return nil
}

// Confirm emite la pregunta y espera a Answer, a que se cancele la
// operación (Cancel, cierre de la ventana) o a que se cancele ctx.
func (o *op) Confirm(ctx context.Context, q domain.Confirmation) (bool, error) {
	reply := make(chan bool, 1)
	o.mu.Lock()
	o.nextQ++
	id := fmt.Sprintf("c-%d", o.nextQ)
	o.pending[id] = reply
	o.mu.Unlock()
	defer o.drop(id)
	kind := present.KindInfo
	if q.Danger {
		kind = present.KindDanger
	}
	ev := ConfirmEvent{OpID: o.id, ConfirmID: id, Kind: q.ID, Danger: q.Danger,
		Question: Line{Kind: kindName(kind), Text: present.WithoutCLIFlags(present.Confirmation(q))}}
	confirmDetails(&ev, q, o.reviewed)
	o.events.Emit(EventConfirm, ev)
	return wait(ctx, o, reply)
}

func (o *op) drop(id string) {
	o.mu.Lock()
	delete(o.pending, id)
	o.mu.Unlock()
}

// answer entrega la respuesta a la pregunta pendiente confirmID.
func (o *op) answer(confirmID string, yes bool) error {
	o.mu.Lock()
	reply, ok := o.pending[confirmID]
	delete(o.pending, confirmID)
	o.mu.Unlock()
	if !ok {
		return errors.New("esa pregunta ya no está pendiente")
	}
	reply <- yes
	return nil
}

// Answer contesta la pregunta confirmId de la operación opId.
func (a *API) Answer(opID, confirmID string, yes bool) error {
	o, ok := a.lookup(opID)
	if !ok {
		return errors.New("la operación ya terminó")
	}
	return o.answer(confirmID, yes)
}

// Cancel cancela la operación opId. La app no corta las fases que protege
// (instalar, crear o quitar una cuenta): las termina y la operación acaba
// con su evento final de siempre. Cancelar una operación terminada no hace
// nada.
func (a *API) Cancel(opID string) error {
	if o, ok := a.lookup(opID); ok {
		o.cancel()
	}
	return nil
}
