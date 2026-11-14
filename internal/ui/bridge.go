package ui

import (
	"context"
	"errors"

	tea "charm.land/bubbletea/v2"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// errBack es la respuesta a una revisión que el usuario deja (vuelve atrás,
// cambia una opción o cierra la pantalla). La app la trata como cancelación.
var errBack = errors.New("el usuario volvió atrás en la TUI")

// op es una operación de la app que corre en su propia goroutine. Es su
// app.Confirmer y su app.Reviewer: cada pregunta llega a la TUI como un
// promptMsg y la goroutine espera la respuesta (o la cancelación del contexto).
//
// Protocolo: la TUI tiene como mucho un next() pendiente por operación. Tras
// un promptMsg no vuelve a escuchar hasta contestar (answer lo hace); tras el
// doneMsg la operación ha terminado.
type op struct {
	ctx     context.Context
	events  chan tea.Msg
	replies chan bool
}

var (
	_ app.Confirmer = (*op)(nil)
	_ app.Reviewer  = (*op)(nil)
)

// promptMsg: la operación espera respuesta a una revisión o a una pregunta.
type promptMsg struct {
	op      *op
	preview app.Preview          // != nil: revisión del plan
	confirm *domain.Confirmation // != nil: pregunta
}

// doneMsg: la operación terminó.
type doneMsg struct {
	op  *op
	res any
	err error
}

// startOp lanza run en una goroutine y devuelve la operación y el comando que
// recibe su primer evento.
func (m *Model) startOp(run func(ctx context.Context, o *op) (any, error)) (*op, tea.Cmd) {
	o := &op{ctx: m.ctx, events: make(chan tea.Msg), replies: make(chan bool, 1)}
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		res, err := run(o.ctx, o)
		o.send(doneMsg{op: o, res: res, err: err})
	}()
	return o, o.next()
}

func (o *op) send(msg tea.Msg) bool {
	select {
	case o.events <- msg:
		return true
	case <-o.ctx.Done():
		return false
	}
}

// next espera el siguiente evento de la operación.
func (o *op) next() tea.Cmd {
	return func() tea.Msg {
		select {
		case msg := <-o.events:
			return msg
		case <-o.ctx.Done():
			return nil
		}
	}
}

// answer contesta la pregunta pendiente y vuelve a escuchar a la operación.
func (o *op) answer(ok bool) tea.Cmd {
	o.replies <- ok
	return o.next()
}

func (o *op) ask(ctx context.Context, p promptMsg) (bool, error) {
	if !o.send(p) {
		return false, o.ctx.Err()
	}
	select {
	case ok := <-o.replies:
		return ok, nil
	case <-ctx.Done():
		return false, ctx.Err()
	case <-o.ctx.Done():
		return false, o.ctx.Err()
	}
}

// Confirm pregunta en la TUI; "no" hace que la app cancele.
func (o *op) Confirm(ctx context.Context, c domain.Confirmation) (bool, error) {
	return o.ask(ctx, promptMsg{op: o, confirm: &c})
}

// Review muestra el plan en la TUI y espera a que el usuario siga o vuelva.
func (o *op) Review(ctx context.Context, p app.Preview) error {
	ok, err := o.ask(ctx, promptMsg{op: o, preview: p})
	if err != nil {
		return err
	}
	if !ok {
		return errBack
	}
	return nil
}

// task es lo que una pantalla sabe de su operación en curso.
type task struct {
	op     *op
	prompt *promptMsg // pregunta pendiente; nil si no hay
	replan bool       // al terminar (cancelada), volver a planificar
}

// owns indica si el evento es de la operación en curso.
func (t *task) owns(o *op) bool { return t != nil && t.op != nil && t.op == o }

// start registra una operación nueva.
func (t *task) start(o *op) {
	t.op, t.prompt, t.replan = o, nil, false
}

// reply contesta la pregunta pendiente (si la hay).
func (t *task) reply(ok bool) tea.Cmd {
	if t.prompt == nil {
		return nil
	}
	p := t.prompt
	t.prompt = nil
	return p.op.answer(ok)
}

// restart deja la operación (contestando "no" a lo pendiente) y, cuando
// termine, vuelve a planificar. Devuelve nil si no había nada pendiente: el
// llamador planifica directamente.
func (t *task) restart() tea.Cmd {
	if t.prompt == nil {
		return nil
	}
	t.replan = true
	return t.reply(false)
}

// abandon deja la operación: lo que responda después se ignora.
func (t *task) abandon() tea.Cmd {
	cmd := t.reply(false)
	t.op, t.replan = nil, false
	return cmd
}

// waitingReview indica si la operación espera la revisión del plan.
func (t *task) waitingReview() bool { return t.prompt != nil && t.prompt.preview != nil }

// question es la pregunta pendiente o nil.
func (t *task) question() *domain.Confirmation {
	if t.prompt == nil {
		return nil
	}
	return t.prompt.confirm
}

// canceled indica que la app paró porque se contestó "no" o se volvió atrás.
func canceled(err error) bool {
	return errors.Is(err, app.ErrCanceled) || errors.Is(err, errBack)
}
