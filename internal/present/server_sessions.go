package present

import (
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// ServerSessions dibuja `server sessions`: los traspasos, las conversaciones
// abiertas y los agentes sueltos.
func ServerSessions(r *app.ServerSessionsResult, o PlanOptions) Lines {
	out := info(fmt.Sprintf("Servidor %s (%s)", san(r.Server.Name), san(r.Server.Target)))
	out = append(out, missingLines(r, o)...)
	out = out.add(KindInfo, "Traspasos:")
	out = append(out, blockLines(r.HandoffsErr, len(r.Handoffs), o)...)
	for _, h := range r.Handoffs {
		out = append(out, remoteHandoffLines(h, o)...)
	}
	if r.Missing == app.MissingCopysse {
		return out
	}
	out = out.add(KindInfo, "Conversaciones:")
	out = append(out, blockLines(r.SessionsErr, len(r.Sessions), o)...)
	for _, s := range r.Sessions {
		out = append(out, remoteChatLines(s, o)...)
	}
	if len(r.Processes) > 0 {
		out = out.add(KindInfo, "Agentes abiertos sin conversación conocida:")
	}
	for _, p := range r.Processes {
		out = out.add(KindInfo, "  "+procText(p, o))
	}
	if r.Truncated {
		out = out.add(KindWarn, "  Hay más: se enseñan los más recientes.")
	}
	return out
}

// missingLines dice qué falta en el servidor para mirarlo todo.
func missingLines(r *app.ServerSessionsResult, o PlanOptions) Lines {
	what := map[string]string{
		app.MissingCopysse: "copysse no está en el servidor: sin él no se sabe qué hay abierto.",
		app.OldCopysse: fmt.Sprintf("El copysse del servidor (%s) es antiguo: no sabe decir todo lo que hay abierto.",
			Dash(san(r.Copysse.Version)))}[r.Missing]
	if what == "" {
		return nil
	}
	if !o.NoCLIHints {
		what += " Súbelo con «copysse server check --install-copysse»."
	}
	return Lines(nil).add(KindWarn, what)
}

func blockLines(err error, n int, o PlanOptions) Lines {
	if err != nil {
		return Lines(nil).add(KindWarn, "  No se pudo mirar: "+san(ErrorText(err, o.Hints)))
	}
	if n == 0 {
		return info("  (nada)")
	}
	return nil
}

var agentStates = map[string]string{domain.HandoffRunning: "en marcha", domain.HandoffStopped: "parado", domain.HandoffMissing: "sin sesión"}

func remoteHandoffLines(h app.RemoteHandoff, o PlanOptions) Lines {
	who := "lo pasó este equipo"
	if !h.Here() {
		who = "lo pasó " + firstNonEmpty(san(h.From), "otro equipo (no consta cuál)") + ": solo se trae desde él"
	}
	state := agentStates[h.Live.State] + "  " + text.Pluralf(h.Live.Changes, "%d cambio", "%d cambios")
	if h.Unreadable {
		state = "no se puede leer su estado"
	}
	out := info(fmt.Sprintf("  %s  %s  %s  %s · %s", h.ID, Dash(san(string(h.Tool))), Dash(san(h.Work)), state, who))
	if h.Err != "" {
		out = out.add(KindWarn, "      "+san(h.Err))
	}
	if len(h.Attach) > 0 && !o.NoCLIHints {
		out = out.add(KindInfo, "      entrar: copysse server session attach "+h.ID)
	}
	return out
}

func remoteChatLines(s app.RemoteChat, o PlanOptions) Lines {
	line := fmt.Sprintf("  %-7s %s  «%s»", san(string(s.Tool)), shortID(s.ID), titleOf(s.Title))
	if s.Project != "" {
		line += "  " + san(s.Project)
	}
	if s.Account != domain.DefaultAccount {
		line += "  cuenta " + san(s.Account)
	}
	if !s.LastUsed.IsZero() {
		line += "  " + when(s.LastUsed)
	}
	if s.Handoff != "" {
		return info(line + "  · traspaso " + s.Handoff)
	}
	out := info(line)
	if s.Open != nil {
		out = out.add(KindInfo, "      abierta: "+procText(*s.Open, o))
	}
	return out
}

func procText(p domain.RemoteProc, o PlanOptions) string {
	parts := []string{san(string(p.Tool))}
	if domain.ValidPID(p.PID) {
		parts = append(parts, fmt.Sprintf("pid %d", p.PID))
	}
	if !p.Started.IsZero() {
		parts = append(parts, "desde "+when(p.Started))
	}
	if p.Cwd != "" {
		parts = append(parts, "en "+san(p.Cwd))
	}
	if !o.NoCLIHints && domain.ValidPID(p.PID) && !p.Started.IsZero() {
		parts = append(parts, "ref "+p.Ref())
	}
	return strings.Join(parts, " · ")
}

// ServerStopPreview dibuja lo que se va a parar.
func ServerStopPreview(pv *app.ServerStopPreview, o PlanOptions) Lines {
	out := info(fmt.Sprintf("Servidor %s (%s), se va a parar:", san(pv.Server.Name), san(pv.Server.Target)))
	if pv.Handoff != nil {
		return append(out, remoteHandoffLines(*pv.Handoff, PlanOptions{NoCLIHints: true})...)
	}
	if pv.Chat != nil {
		out = out.add(KindInfo, "  «"+titleOf(pv.Chat.Title)+"»  "+san(pv.Chat.Project))
	}
	return out.add(KindDanger, "  "+procText(*pv.Proc, o))
}

// ServerStopResult dibuja `server session stop`.
func ServerStopResult(r *app.ServerStopResult) Lines {
	return Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ Parado en %s: %s.", san(r.Server), san(r.Ref))}}
}

// ServerSessionRmPreview dibuja la conversación que va a la papelera de allí.
func ServerSessionRmPreview(pv *app.ServerSessionRmPreview) Lines {
	out := info(fmt.Sprintf("Servidor %s (%s), a su papelera:", san(pv.Server.Name), san(pv.Server.Target)))
	return append(out, remoteChatLines(pv.Chat, PlanOptions{NoCLIHints: true})...)
}

// ServerSessionRmResult dibuja `server session rm`.
func ServerSessionRmResult(r *app.ServerSessionRmResult) Lines {
	if r.DryRun {
		return info("(simulación: no se borró nada)")
	}
	return Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ «%s» está en la papelera de %s.", titleOf(r.Preview.Chat.Title), san(r.Server))}}
}

// ServerAttach dibuja la orden para entrar.
func ServerAttach(h *app.RemoteHandoff) Lines {
	return info("Para entrar en la sesión:", "  "+text.QuoteArgvSh(h.Attach))
}

// DeviceLines dibuja `copysse device`.
func DeviceLines(d domain.Device, previous string) Lines {
	var out Lines
	if previous != "" {
		out = out.add(KindOK, fmt.Sprintf("✓ Este equipo pasa a llamarse «%s» (antes «%s»).", san(d.Name), san(previous)))
	} else {
		out = out.add(KindInfo, "Este equipo: «"+san(d.Name)+"»  ("+san(d.ID)+")")
	}
	if len(d.Aliases) > 0 {
		out = out.add(KindInfo, "Nombres anteriores: "+san(strings.Join(d.Aliases, ", ")))
	}
	return out
}
