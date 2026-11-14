package desktop

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

var _ app.Chooser = (*op)(nil)

// pendingChoice es una elección emitida que espera Choose.
type pendingChoice struct {
	reply   chan string
	options map[string]bool
}

// Choose emite la elección como op:choose y espera a Choose(opId, chooseId,
// optionId), a que se cancele la operación (Cancel, cierre de la ventana) o
// a que se cancele ctx: sin respuesta no se elige nada.
func (o *op) Choose(ctx context.Context, ch domain.Choice) (string, error) {
	shown := present.SanitizeChoice(ch)
	pc := pendingChoice{reply: make(chan string, 1), options: map[string]bool{}}
	opts := make([]ChoiceOption, 0, len(shown.Options))
	for _, opt := range shown.Options {
		pc.options[opt.ID] = true
		opts = append(opts, ChoiceOption{ID: opt.ID, Label: opt.Label, Detail: opt.Detail, Recommended: opt.Recommended})
	}
	o.mu.Lock()
	o.nextQ++
	id := fmt.Sprintf("ch-%d", o.nextQ)
	if o.choices == nil {
		o.choices = map[string]pendingChoice{}
	}
	o.choices[id] = pc
	o.mu.Unlock()
	defer o.dropChoice(id)
	o.events.Emit(EventChoose, ChooseEvent{OpID: o.id, ChooseID: id, Options: opts,
		Question: Line{Kind: kindName(present.KindInfo), Text: shown.Text}})
	select {
	case opt := <-pc.reply:
		return opt, nil
	case <-ctx.Done():
		return "", ctx.Err()
	case <-o.ctx.Done():
		return "", o.ctx.Err()
	}
}

func (o *op) dropChoice(id string) {
	o.mu.Lock()
	delete(o.choices, id)
	o.mu.Unlock()
}

// choose entrega la opción elegida a la elección pendiente chooseID.
func (o *op) choose(chooseID, optionID string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	pc, ok := o.choices[chooseID]
	if !ok {
		return errors.New("esa elección ya no está pendiente")
	}
	if !pc.options[optionID] {
		return errors.New("esa opción no existe")
	}
	delete(o.choices, chooseID)
	pc.reply <- optionID
	return nil
}

// Choose contesta la elección chooseId de la operación opId con optionId.
// Para no elegir nada, Cancel(opId).
func (a *API) Choose(opID, chooseID, optionID string) error {
	o, ok := a.lookup(opID)
	if !ok {
		return errors.New("la operación ya terminó")
	}
	return o.choose(chooseID, optionID)
}
