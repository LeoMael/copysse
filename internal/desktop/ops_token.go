package desktop

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
	"copysse/internal/present"
)

// Llave automática (DESKTOP_BRIDGE.md, "Ampliación: llave automática"): la
// operación es también el app.TokenFlowUI del caso de uso. La URL sale como
// op:open_url (el frontend la muestra con "Abrir enlace"; no la abre sola), cada dato que pide la herramienta como
// op:input y la respuesta llega con Input. El token nunca pasa por aquí, y
// el valor de Input solo cruza el canal de la pregunta.

// Eventos de la llave automática.
const (
	EventOpenURL = "op:open_url"
	EventInput   = "op:input"
)

// OpenURLEvent es una URL https ya validada que el usuario puede abrir.
type OpenURLEvent struct {
	OpID string `json:"opId"`
	URL  string `json:"url"`
}

// InputEvent pide un dato; se contesta con Input(opId, inputId, value).
type InputEvent struct {
	OpID    string `json:"opId"`
	InputID string `json:"inputId"`
	Prompt  Line   `json:"prompt"`
	Secret  bool   `json:"secret"`
}

var _ app.TokenFlowUI = (*op)(nil)

// StartTokenSetup genera la llave de la cuenta con la herramienta (en una
// pseudoterminal) y la guarda. Si conviene el método manual, op:error llega
// con fallback: true.
func (a *API) StartTokenSetup(tool, account string) (string, error) {
	t, ok := a.d.Tools.Get(domain.ToolID(tool))
	if !ok {
		return "", userError(fmt.Errorf("%w: %s", app.ErrUnknownTool, tool))
	}
	if _, ok := app.As[app.TokenAutoGenerator](t); !ok {
		return "", errors.New("esta herramienta no sabe crear la llave sola: usa el método manual")
	}
	tg := target(tool, account)
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		ui, ok := c.(app.TokenFlowUI)
		if !ok {
			return outcome{}, fmt.Errorf("%w: la operación no es un TokenFlowUI", app.ErrMisconfig)
		}
		res, err := a.d.Auth.AutoToken(ctx, tg, ui)
		ls := present.AuthInstallResultWith(res, desktopOpts)
		if err == nil {
			ls = append(ls, a.offerUserEnv(ctx, tg, res, c)...)
		}
		return outcome{lines: ls}, err
	}), nil
}

// offerUserEnv pregunta con op:confirm (peligro) si usar la llave de la
// principal en todo Windows, cuando la app lo ofrece. Un "no" no es un
// fallo.
func (a *API) offerUserEnv(ctx context.Context, tg app.Target, res *app.AuthInstallResult, c app.Confirmer) present.Lines {
	if res == nil || !res.UserEnvOffer {
		return nil
	}
	r, err := a.d.Auth.TokenUserEnv(ctx, tg, c)
	if err != nil {
		return nil
	}
	return present.UserEnvResult(r)
}

// OpenURL emite op:open_url si u es una URL https con host.
func (o *op) OpenURL(_ context.Context, u string) error {
	if !sys.IsSafeHTTPS(u) {
		return errors.New("la herramienta pidió abrir una dirección que no es https")
	}
	o.events.Emit(EventOpenURL, OpenURLEvent{OpID: o.id, URL: u})
	return nil
}

// Input emite op:input y espera a Input(opId, inputId, value), a que se
// retire la pregunta (ctx) o a que se cancele la operación.
func (o *op) Input(ctx context.Context, prompt string, secret bool) (string, error) {
	reply := make(chan string, 1)
	o.mu.Lock()
	o.nextQ++
	id := fmt.Sprintf("in-%d", o.nextQ)
	if o.inputs == nil {
		o.inputs = map[string]chan string{}
	}
	o.inputs[id] = reply
	o.mu.Unlock()
	defer o.dropInput(id)
	o.events.Emit(EventInput, InputEvent{OpID: o.id, InputID: id, Secret: secret,
		Prompt: Line{Kind: kindName(present.KindInfo), Text: san(prompt)}})
	select {
	case v := <-reply:
		return v, nil
	case <-ctx.Done():
		return "", ctx.Err()
	case <-o.ctx.Done():
		return "", o.ctx.Err()
	}
}

// Progress no emite nada: el contrato no tiene eventos de progreso (el
// frontend muestra su propio texto con op:open_url y op:input).
func (o *op) Progress(context.Context, string) {}

func (o *op) dropInput(id string) {
	o.mu.Lock()
	delete(o.inputs, id)
	o.mu.Unlock()
}

// input entrega value a la pregunta pendiente inputID. El valor solo pasa
// por el canal (con hueco para uno): no se guarda en op.
func (o *op) input(inputID, value string) error {
	o.mu.Lock()
	reply, ok := o.inputs[inputID]
	delete(o.inputs, inputID)
	o.mu.Unlock()
	if !ok {
		return errors.New("esa pregunta ya no está pendiente")
	}
	reply <- value
	return nil
}

// Input contesta la pregunta inputId (op:input) de la operación opId.
func (a *API) Input(opID, inputID, value string) error {
	o, ok := a.lookup(opID)
	if !ok {
		return errors.New("la operación ya terminó")
	}
	return o.input(inputID, value)
}
