package present

import (
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// statusLabels son los estados de un chat con las palabras del usuario
// (las mismas de la app de escritorio; nunca "fork" ni "rev").
var statusLabels = map[app.SyncStatus]string{
	app.SyncUpToDate:    "Al día",
	app.SyncLocalOnly:   "Solo aquí",
	app.SyncServerOnly:  "Solo en el servidor",
	app.SyncLocalNewer:  "Más nueva aquí",
	app.SyncServerNewer: "Más nueva en el servidor",
	app.SyncDiverged:    "Se separaron: se guardará como copia aparte",
	app.SyncNone:        "Ya no está",
	app.SyncUnknown:     "No se pudo comparar con este equipo",
}

// StatusLabel es el estado de un chat en palabras del usuario.
func StatusLabel(s app.SyncStatus) string { return statusLabels[s] }

func chatLines(ls []app.HubChatLine) Lines {
	var out Lines
	for _, l := range ls {
		title := text.Trunc(san(l.Title), 60)
		if title == "" {
			title = "(sin título)"
		}
		line := fmt.Sprintf("  %-7s %s  «%s»  %s · %s", l.Tool, shortID(l.ID), title, StatusLabel(l.Status), text.HumanSize(l.Size))
		if l.Project.Name != "" {
			line += " · " + san(l.Project.Name)
		}
		if !l.PushedAt.IsZero() {
			line += " · subida el " + when(l.PushedAt) + " por " + san(l.By)
		}
		out = append(out, Line{Kind: KindInfo, Text: line})
	}
	return out
}

func shortID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

// HubPushPreview dibuja lo que va a subir push.
func HubPushPreview(pv *app.HubPushPreview) Lines { return HubPushPreviewWith(pv, PlanOptions{}) }

// HubPushPreviewWith es HubPushPreview con opciones (NoCLIHints: sin
// nombrar órdenes ni opciones de la CLI).
func HubPushPreviewWith(pv *app.HubPushPreview, o PlanOptions) Lines {
	out := info(fmt.Sprintf("Servidor %s (%s), %s", san(pv.Server.Name), san(pv.Server.Target), spaceLabel(pv.Space, pv.Team, pv.Plain)))
	switch {
	case len(pv.Chats) == 0:
		out = out.add(KindOK, "No hay nada que subir: todo está al día.")
	case pv.Team:
		out = out.add(KindInfo, "Se subirán al grupo (cifradas; el servidor no puede leerlas, las personas del grupo sí):")
		out = append(out, shareLines(pv.Chats)...)
		out = append(out, membersLine(pv.Members), memoryLine(pv.WithMemory, o))
	case pv.Plain:
		out = out.add(KindDanger, "Se subirán SIN CIFRAR (las puede leer quien entre en esa cuenta del servidor):")
		out = append(out, chatLines(pv.Chats)...)
	default:
		out = out.add(KindInfo, "Se subirán (cifradas; el servidor no puede leerlas):")
		out = append(out, chatLines(pv.Chats)...)
	}
	out = append(out, HubWarnings(pv.Warnings)...)
	if len(pv.Behind) > 0 {
		out = out.add(KindWarn, cliHint(o, "Más nuevas en el servidor (bájalas con «copysse pull»):",
			"Más nuevas en el servidor (bájalas antes de subirlas):"))
		out = append(out, chatLines(pv.Behind)...)
	}
	if pv.Unchanged > 0 {
		out = out.add(KindInfo, text.Pluralf(pv.Unchanged, "%d conversación al día.", "%d conversaciones al día."))
	}
	return out
}

// HubPullPreview dibuja lo que va a instalar pull.
func HubPullPreview(pv *app.HubPullPreview) Lines { return HubPullPreviewWith(pv, PlanOptions{}) }

// HubPullPreviewWith es HubPullPreview con opciones (NoCLIHints).
func HubPullPreviewWith(pv *app.HubPullPreview, o PlanOptions) Lines {
	out := info(fmt.Sprintf("Servidor %s (%s), %s", san(pv.Server.Name), san(pv.Server.Target), spaceLabel(pv.Space, pv.Team, pv.Plain)))
	if len(pv.Chats) == 0 {
		out = out.add(KindOK, "No hay nada que bajar.")
	} else {
		out = out.add(KindInfo, "Se instalarán (con respaldo de lo que se reemplace):")
		out = append(out, chatLines(pv.Chats)...)
	}
	if len(pv.LocalNewer) > 0 {
		out = out.add(KindWarn, cliHint(o, "Más nuevas aquí (súbelas con «copysse push»):", "Más nuevas aquí (súbelas antes):"))
		out = append(out, chatLines(pv.LocalNewer)...)
	}
	out = append(out, HubWarnings(pv.Warnings)...)
	return append(out, skippedLines(pv.Skipped)...)
}

// cliHint elige el texto con la orden de la CLI o, con NoCLIHints, el que
// no la nombra.
func cliHint(o PlanOptions, cli, plain string) string {
	if o.NoCLIHints {
		return plain
	}
	return cli
}

// spaceLabel es «espacio personal», «workspace notas» o «grupo acme».
func spaceLabel(space string, team, plain bool) string {
	if team {
		return "grupo " + san(space)
	}
	return workspaceName(space, plain)
}

// memoryLine dice si las instrucciones del agente y la memoria del proyecto
// van al grupo. Sin --with-memory se tapa lo que se reconoce en los registros (A1): cada
// conversación dice cuántos.
func memoryLine(with bool, o PlanOptions) Line {
	if with {
		return Line{Kind: KindDanger, Text: "! Van también tus instrucciones del agente y la memoria de cada proyecto" +
			cliHint(o, " (--with-memory)", "") + ": el grupo podrá leerlas."}
	}
	return Line{Kind: KindInfo, Text: "  En los registros se tapan tus instrucciones del agente (CLAUDE.md, AGENTS.md), la " +
		"memoria del proyecto y los datos de tu cuenta que se reconocen (en cada conversación, cuántos), y la carpeta de " +
		"memoria no se sube" + cliHint(o, " (súbelas con --with-memory)", "") + ". Tampoco van credenciales ni extensiones."}
}

// TeamPushNotes son las notas de una subida a un grupo: quiénes la leerán y
// qué pasa con tus instrucciones y la memoria. Las usa también la app.
func TeamPushNotes(pv *app.HubPushPreview, o PlanOptions) Lines {
	return Lines{membersLine(pv.Members), memoryLine(pv.WithMemory, o)}
}

// membersLine dice quiénes leerán lo que se suba (I7).
func membersLine(ms []string) Line {
	who := "nadie todavía"
	if len(ms) > 0 {
		who = san(strings.Join(ms, ", "))
	}
	return Line{Kind: KindInfo, Text: "  Lo leerán: " + who + " (los miembros declarados hoy); quien entre después en el " +
		"grupo también podrá leerlo."}
}

// skippedLines avisan de los chats que pull se salta (sigue con los demás).
func skippedLines(ss []app.HubSkippedChat) Lines {
	var out Lines
	for _, s := range ss {
		out = out.add(KindWarn, fmt.Sprintf("! Se salta %s «%s»: %s", shortID(s.Chat.ID), text.Trunc(san(s.Chat.Title), 60), san(s.Reason)))
	}
	return out
}

// PushResult dibuja el resultado de push.
func PushResult(r *app.PushResult) Lines {
	if r.DryRun {
		return info("(simulación: no se subió nada)")
	}
	var out Lines
	for _, p := range r.Pushed {
		out = out.add(KindOK, fmt.Sprintf("✓ Subida %s «%s» (%s)", shortID(p.ID), text.Trunc(san(p.Title), 60), text.HumanSize(p.Size)))
	}
	out = append(out, forkLines(r.Forked)...)
	if len(r.Pushed) == 0 && len(r.Forked) == 0 {
		out = out.add(KindOK, "Nada que subir.")
	}
	return out
}

// PullResult dibuja el resultado de pull, con cómo reanudar.
func PullResult(r *app.PullResult, sh domain.Shell) Lines {
	if r.DryRun {
		return info("(simulación: no se instaló nada)")
	}
	var out Lines
	for _, p := range r.Installed {
		out = out.add(KindOK, fmt.Sprintf("✓ Instalada %s «%s» de %s en la cuenta %s", shortID(p.ID), text.Trunc(san(p.Title), 60), san(p.By.Label()), san(p.Account)))
		next := "  Para seguir: "
		if p.Fork {
			next = "  Es de " + san(p.By.Label()) + " (declarado): síguela como rama tuya (la suya no cambia): "
		}
		for _, h := range p.Resume {
			out = out.add(KindInfo, next+ResumeLine(h.Cwd, h.Argv, h.Env, sh))
		}
	}
	out = append(out, forkLines(r.Forked)...)
	if len(r.Installed) == 0 {
		out = out.add(KindOK, "Nada que bajar.")
	}
	return append(out, skippedLines(r.Skipped)...)
}

func forkLines(fs []app.ForkedChat) Lines {
	var out Lines
	for _, f := range fs {
		out = out.add(KindWarn, fmt.Sprintf("! %s cambió aquí y en el servidor: lo de este equipo sigue entero como %s, "+
			"y %s tiene ahora la versión del servidor.", shortID(f.ID), f.NewID, shortID(f.ID)))
	}
	return out
}

// HubList dibuja `pull --list`.
func HubList(r *app.HubListResult) Lines {
	out := info(fmt.Sprintf("%s %s (%s, índice %d):", listTitles[r.Only], san(r.Server), spaceLabel(r.Space, r.Team, r.Plain), r.Rev))
	if len(r.Chats) == 0 {
		return out.add(KindInfo, "  (ninguna)")
	}
	return append(out, chatLines(r.Chats)...)
}

// listTitles es el título de `pull --list` según su filtro.
var listTitles = map[app.ListOnly]string{
	app.ListAll:    "Conversaciones en",
	app.ListRemote: "Guardadas en",
	app.ListLocal:  "Falta subir a",
}

// NeedsConfirmation explica qué falta aceptar (código 3).
func NeedsConfirmation(nc *app.NeedsConfirmation) Lines {
	var out Lines
	var danger, normal []string
	for _, c := range nc.Missing {
		out = append(out, Line{Kind: kindFor(c.Danger), Text: "  " + Confirmation(c)})
		if c.Danger {
			danger = append(danger, c.ID)
		} else {
			normal = append(normal, c.ID)
		}
	}
	if len(danger) > 0 {
		again := "Para seguir, repite la orden con --accept " + strings.Join(danger, ",")
		if pv, ok := nc.Preview.(interface{ Refs() []string }); ok {
			again += " y estas referencias: " + san(strings.Join(pv.Refs(), " "))
		}
		out = out.add(KindDanger, again)
	}
	if len(normal) > 0 {
		out = out.add(KindInfo, "Las confirmaciones normales ("+strings.Join(normal, ", ")+") se aceptan con -y.")
	}
	return out
}

func kindFor(danger bool) Kind {
	if danger {
		return KindDanger
	}
	return KindInfo
}
