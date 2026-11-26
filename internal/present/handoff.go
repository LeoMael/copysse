package present

import (
	"fmt"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// HandoffPreview dibuja lo que va a hacer `copysse handoff` (§5): qué se
// lleva, qué no, la cuenta y lo que dijo la comprobación del servidor.
func HandoffPreview(pv *app.HandoffPreview) Lines {
	out := info(fmt.Sprintf("Pasar el trabajo a %s (%s):", san(pv.Server.Name), san(pv.Server.Target)))
	out = out.add(KindInfo,
		fmt.Sprintf("  Proyecto %s (%s), con %s", san(pv.Project), san(pv.Root), snapshotText(pv)),
		fmt.Sprintf("  La conversación %s «%s» (%s)", shortID(pv.Chat), text.Trunc(san(pv.Title), 60), san(string(pv.Tool))),
		"  Allí: ~/"+san(domain.WorkDir(pv.Work))+", sesión tmux "+san(pv.Tmux)+", cuenta "+san(pv.Account))
	if len(pv.Files) > 0 {
		out = out.add(KindDanger, "! Se llevan también (suelen tener secretos): "+san(strings.Join(pv.Files, ", ")))
	}
	out = out.add(authKind(pv.Auth), "  "+authText(pv.Auth))
	out = append(out, ServerChecks(&app.ServerCheckResult{Checks: pv.Checks})...)
	return append(out, HubWarnings(pv.Warnings)...)
}

func snapshotText(pv *app.HandoffPreview) string {
	if pv.Snapshot == domain.SnapshotRsync {
		return "el árbol entero (sin .git ni los archivos con secretos)"
	}
	return fmt.Sprintf("lo que no tiene commit (%s; no los ignorados)", text.Pluralf(pv.Changes, "%d archivo", "%d archivos"))
}

func authKind(auth string) Kind {
	if auth == domain.HandoffAuthToken {
		return KindDanger
	}
	return KindInfo
}

func authText(auth string) string {
	if auth == domain.HandoffAuthToken {
		return "Va tu llave de acceso: quedará en el servidor (0600) hasta que vuelvas, y entonces se borra."
	}
	return "No va ninguna cuenta: se usa la sesión que tenga la cuenta del servidor."
}

// HandoffResult dibuja el traspaso hecho y cómo verlo.
func HandoffResult(r *app.HandoffResult) Lines {
	if r.DryRun {
		return info("(simulación: no se pasó nada)")
	}
	rec := r.Record
	return Lines{}.add(KindOK, fmt.Sprintf("✓ El trabajo sigue en %s (traspaso %s).", san(rec.Server), rec.ID)).
		add(KindInfo, "  Carpeta allí: "+san(rec.WorkDir),
			"  Para verlo: "+text.QuoteArgvSh(r.Attach),
			"  Para traerlo de vuelta: copysse handoff back --id "+rec.ID)
}

// HandoffStatus dibuja los traspasos en marcha.
func HandoffStatus(ls []app.HandoffLine, now time.Time) Lines {
	if len(ls) == 0 {
		return info("No hay ningún traspaso en marcha.")
	}
	var out Lines
	for _, l := range ls {
		r := l.Record
		out = out.add(KindInfo, fmt.Sprintf("%s  %s en %s · %s · %s", r.ID, san(r.Project), san(r.Server), san(string(r.Tool)),
			liveText(l, now)))
		if l.Err != "" {
			out = out.add(KindWarn, "  ! No se pudo preguntar al servidor: "+san(l.Err))
			continue
		}
		out = out.add(KindInfo, "  Para verlo: "+text.QuoteArgvSh(l.Attach))
	}
	return out
}

func liveText(l app.HandoffLine, now time.Time) string {
	changes := text.Pluralf(l.Live.Changes, "%d archivo cambiado", "%d archivos cambiados")
	switch l.Live.State {
	case domain.HandoffRunning:
		return fmt.Sprintf("en marcha desde hace %s · %s", since(l.Record.StartedAt, now), changes)
	case domain.HandoffStopped:
		code := 0
		if l.Live.ExitCode != nil {
			code = *l.Live.ExitCode
		}
		return fmt.Sprintf("el agente terminó (código %d) · %s", code, changes)
	}
	return "sin sesión en el servidor · " + changes
}

func since(t, now time.Time) string {
	d := now.Sub(t).Round(time.Minute)
	if d < time.Hour {
		return fmt.Sprintf("%d min", int(d.Minutes()))
	}
	return fmt.Sprintf("%d h", int(d.Hours()))
}

// HandoffBackPreview dibuja lo que va a hacer `handoff back`.
func HandoffBackPreview(pv *app.HandoffBackPreview) Lines {
	r := pv.Record
	out := info(fmt.Sprintf("Traer de vuelta el trabajo de %s (traspaso %s):", san(pv.Server.Name), r.ID),
		fmt.Sprintf("  Se traen %s y la conversación «%s». Lo que cambiaste aquí se conserva; si los dos tocasteis lo "+
			"mismo, se marca para que elijas.", text.Pluralf(pv.Live.Changes, "%d cambio", "%d cambios"), text.Trunc(san(r.Title), 60)))
	if pv.Clean {
		return out.add(KindInfo, "  Después se borran del servidor la carpeta de trabajo, la conversación y la llave.")
	}
	return out.add(KindWarn, "! El servidor se queda como está (--keep-remote).")
}

// HandoffBackResult dibuja la vuelta.
func HandoffBackResult(r *app.HandoffBackResult) Lines {
	m := r.Merge
	out := Lines{}.add(KindOK, fmt.Sprintf("✓ De vuelta: %s (sin commit; revísalos con git status).",
		text.Pluralf(m.Applied, "%d archivo", "%d archivos")))
	if m.Branch != "" {
		out = out.add(KindInfo, "  Historia del servidor en la rama "+san(m.Branch)+"; lo de aquí antes de volver, en "+san(m.Backup))
	} else if m.Backup != "" {
		out = out.add(KindInfo, "  Lo que se reemplazó aquí está en "+san(m.Backup))
	}
	for _, c := range m.Conflicts {
		out = out.add(KindWarn, "! Conflicto: "+san(c))
	}
	switch r.Chat {
	case app.ChatForked:
		out = out.add(KindWarn, "! La conversación también cambió aquí: lo de aquí sigue entero como "+r.ForkID)
	case app.ChatReplaced, app.ChatInstalled:
		out = out.add(KindOK, "✓ Conversación traída.")
	}
	if r.Cleaned {
		out = out.add(KindOK, "✓ Servidor limpio: sin carpeta de trabajo, sin conversación y sin llave.")
	}
	return out
}
