package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// ConfirmHandoffStop es cerrar el agente de un traspaso de este equipo
// (normal: no se pierde nada y después se trae).
const ConfirmHandoffStop = "handoff_stop"

// ServerStopRequest es `server session stop`. ID es un traspaso (h-…), una
// conversación abierta (id, principio de su id, «herramienta:id» o
// «herramienta:cuenta:id») o un proceso («herramienta:pid@inicio»,
// RemoteProc.Ref).
type ServerStopRequest struct {
	Server string
	ID     string
}

// ServerStopPreview es lo que se va a parar: un traspaso (Handoff) o un
// proceso (Proc, con la conversación que tiene abierta, si se sabe).
type ServerStopPreview struct {
	Server  domain.Server
	Handoff *RemoteHandoff
	Proc    *domain.RemoteProc
	Chat    *RemoteChat
}

func (*ServerStopPreview) isPreview() {}

// Ref nombra lo que se para tal como se ve.
func (pv *ServerStopPreview) Ref() string {
	if pv.Handoff != nil {
		return pv.Handoff.ID
	}
	return pv.Proc.Ref()
}

// ServerStopResult es el resultado de Stop.
type ServerStopResult struct {
	Server  string
	Ref     string
	Preview *ServerStopPreview
}

// Stop para lo que hay abierto en el servidor. Un traspaso de este equipo se
// cierra como con `handoff back --stop` (confirmación normal); el de otro
// equipo, o un agente que no arrancó copysse, es la confirmación de peligro
// server_stop, atada a lo que se enseñó: el servidor comprueba que sea el
// mismo proceso antes de pedirle que termine, y nunca lo mata.
func (x *ServerSessions) Stop(ctx context.Context, req ServerStopRequest, c Confirmer) (*ServerStopResult, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	p, err := x.place(ctx, req.Server)
	if err != nil {
		return nil, err
	}
	if p.bin == "" {
		return nil, noRemoteCopysse(p.srv)
	}
	res, err := x.list(ctx, p, false)
	if err != nil {
		return nil, err
	}
	pv, pinned, err := stopTarget(res, req.ID)
	if err != nil {
		return nil, err
	}
	pv.Server = p.srv
	if pv.Proc != nil {
		if err := requireProcPinned(c, pv, pinned); err != nil {
			return nil, err
		}
	}
	if err := gateAsk(ctx, c, pv, stopAsk(pv)); err != nil {
		return nil, err
	}
	if err := x.stop(ctx, p, pv); err != nil {
		return nil, err
	}
	return &ServerStopResult{Server: p.srv.Name, Ref: pv.Ref(), Preview: pv}, nil
}

func (x *ServerSessions) stop(ctx context.Context, p *place, pv *ServerStopPreview) error {
	switch h := pv.Handoff; {
	case h == nil:
		return x.d.Remote.StopProc(ctx, p.srv, p.bin, *pv.Proc)
	case h.Here():
		_, err := x.d.Handoff.stop(ctx, p.srv, h.Record)
		return err
	default:
		return x.d.Handoff.d.Link.Quit(ctx, p.srv, p.bin, h.ID)
	}
}

// stopTarget es lo que nombra ref; pinned si lo ata a lo que se vio.
func stopTarget(res *ServerSessionsResult, ref string) (*ServerStopPreview, bool, error) {
	if domain.ValidHandoffID(ref) == nil {
		pv, err := stopHandoff(res, ref)
		return pv, true, err
	}
	// Sin los traspasos no se sabe si lo que se va a parar es el agente de uno.
	if err := firstErr(res.SessionsErr, res.HandoffsErr); err != nil {
		return nil, false, err
	}
	want, pinned, isProc := domain.ParseProcRef(ref)
	if !isProc {
		pv, err := stopChat(res, ref)
		return pv, false, err
	}
	pv := findProc(res, want)
	if pv == nil || (pinned && !domain.SameStart(pv.Proc.Started, want.Started)) {
		return nil, false, processChanged(want)
	}
	pv, err := checkProc(res, pv)
	return pv, pinned, err
}

func stopHandoff(res *ServerSessionsResult, id string) (*ServerStopPreview, error) {
	h := findHandoff(res.Handoffs, id)
	switch {
	case h == nil && res.HandoffsErr != nil:
		return nil, res.HandoffsErr
	case h == nil:
		return nil, noRemoteSession(id)
	case h.Err != "":
		return nil, fmt.Errorf("no se pudo mirar el traspaso %s: %s", id, h.Err)
	case h.Live.State != domain.HandoffRunning:
		return nil, usageError("el agente del traspaso %s ya no está en marcha", id)
	}
	return &ServerStopPreview{Handoff: h}, nil
}

// stopChat para el proceso que tiene abierta la conversación ref.
func stopChat(res *ServerSessionsResult, ref string) (*ServerStopPreview, error) {
	chat, err := findChat(res.Sessions, ref)
	if err != nil {
		return nil, err
	}
	if chat.Handoff != "" {
		return stopHandoff(res, chat.Handoff)
	}
	if chat.Open == nil {
		return nil, usageError("la conversación %s no está abierta en el servidor", shortID(chat.ID))
	}
	if !domain.ValidPID(chat.Open.PID) {
		return nil, usageError("no se sabe qué proceso tiene abierta la conversación %s: ciérralo en el servidor", shortID(chat.ID))
	}
	return checkProc(res, &ServerStopPreview{Proc: chat.Open, Chat: chat})
}

// findProc busca el proceso entre las conversaciones abiertas y los agentes
// sueltos.
func findProc(res *ServerSessionsResult, want domain.RemoteProc) *ServerStopPreview {
	for i, c := range res.Sessions {
		if c.Open != nil && c.Open.PID == want.PID && c.Tool == want.Tool {
			return &ServerStopPreview{Proc: c.Open, Chat: &res.Sessions[i]}
		}
	}
	for i, p := range res.Processes {
		if p.PID == want.PID && p.Tool == want.Tool {
			return &ServerStopPreview{Proc: &res.Processes[i]}
		}
	}
	return nil
}

// checkProc: el agente de un traspaso se para por su id, y sin saber cuándo
// empezó, o de qué conversación es, no se puede estar seguro de qué se para.
func checkProc(res *ServerSessionsResult, pv *ServerStopPreview) (*ServerStopPreview, error) {
	for _, h := range res.Handoffs {
		if h.MayHold(*pv.Proc) {
			return nil, handoffAgent(h.HandoffThere)
		}
	}
	if n := chatsOf(res.Sessions, *pv.Proc); n > 1 {
		return nil, usageError("%d conversaciones dicen estar abiertas en el proceso %d: no se sabe cuál se pararía, así que no lo "+
			"paro (ciérralo en el servidor)", n, pv.Proc.PID)
	}
	if pv.Proc.Started.IsZero() {
		return nil, usageError("no se puede asegurar qué es el proceso %d (no se sabe cuándo empezó, o su programa no es de verdad "+
			"%s), así que no lo paro: ciérralo en el servidor", pv.Proc.PID, pv.Proc.Tool)
	}
	return pv, nil
}

// chatsOf es cuántas conversaciones dicen que las tiene abiertas p.
func chatsOf(list []RemoteChat, p domain.RemoteProc) int {
	n := 0
	for _, c := range list {
		if c.Open != nil && c.Open.PID == p.PID && c.Tool == p.Tool {
			n++
		}
	}
	return n
}

// requireProcPinned: aceptado de antemano (--accept), nadie ve qué proceso se
// para, así que hay que nombrarlo con su hora de inicio.
func requireProcPinned(c Confirmer, pv *ServerStopPreview, pinned bool) error {
	g, ok := c.(*ConfirmGate)
	if pinned || !ok || !g.accept[domain.ConfirmServerStop] {
		return nil
	}
	return usageHint("falta decir qué proceso exacto se para", fmt.Sprintf(": con --accept %s se nombra con la hora a la que "+
		"empezó. Ahora mismo es: %s", domain.ConfirmServerStop, pv.Ref()))
}

func stopAsk(pv *ServerStopPreview) domain.Confirmation {
	if h := pv.Handoff; h != nil && h.Here() {
		return domain.Confirmation{ID: ConfirmHandoffStop, Text: fmt.Sprintf("¿Cerrar el agente del traspaso %s en %s? Se "+
			"cierra cuando termine su respuesta; su trabajo sigue allí hasta que lo traigas.", h.ID, pv.Server.Name)}
	} else if h != nil {
		return domain.Confirmation{ID: domain.ConfirmServerStop, Danger: true, Text: fmt.Sprintf("El traspaso %s lo pasó otro "+
			"equipo (%s) y su agente está trabajando en %s. Se cerrará cuando termine su respuesta; su trabajo sigue allí, pero "+
			"solo se puede traer desde ese equipo. ¿Cerrarlo?", h.ID, originText(h.From), pv.Server.Name)}
	}
	p, what := pv.Proc, ""
	if pv.Chat != nil && pv.Chat.Title != "" {
		what = " con «" + text.Trunc(text.Sanitize(pv.Chat.Title), 60) + "»"
	}
	return domain.Confirmation{ID: domain.ConfirmServerStop, Danger: true, Text: fmt.Sprintf("%s%s está abierto en %s y no lo "+
		"arrancó copysse (pid %d, desde %s). Se le pedirá que termine: lo que esté haciendo se corta y puede perder lo que no "+
		"haya guardado. Si no termina, no se fuerza. ¿Pararlo?", p.Tool, what, pv.Server.Name, p.PID,
		p.Started.Local().Format("2006-01-02 15:04:05"))}
}

// originText es de dónde dice que viene un traspaso (declarado).
func originText(from string) string {
	if from == "" {
		return "no consta cuál"
	}
	return text.Trunc(text.Sanitize(from), 80)
}
