package present

import (
	"fmt"
	"time"

	"copysse/internal/app"
	"copysse/internal/infra/text"
)

// when es una fecha en la hora de este equipo.
func when(t time.Time) string { return t.Local().Format("2006-01-02 15:04") }

// ServerShow dibuja lo que hay en el servidor: «Trabajando allí» y
// «Guardado allí». Con NoCLIHints y HintDesktop no nombra la CLI.
func ServerShow(r *app.ServerShowResult, now time.Time, o PlanOptions) Lines {
	var out Lines
	if r.Server.Name != "" {
		out = info(fmt.Sprintf("Servidor %s (%s)", san(r.Server.Name), san(r.Server.Target)), "", "Trabajando allí:")
		out = append(out, workLines(r.Working, now, o)...)
		out = out.add(KindInfo, "")
	}
	out = out.add(KindInfo, "Guardado allí:")
	for _, s := range r.Spaces {
		out = append(out, spaceLines(s, o)...)
	}
	if r.Server.Name != "" {
		out = append(out, accountBlock(r.Accounts, o)...)
		out = append(out, skillBlock(r.Skills, o)...)
		out = append(out, looseBlock(r.Loose, o)...)
	}
	return out
}

// accountBlock son las entregas de cuenta, o por qué no se pudieron leer.
func accountBlock(a app.ServerAccounts, o PlanOptions) Lines {
	out := info("", "Cuentas:")
	if a.Err != nil {
		return out.add(KindError, "  ✗ No se pudo leer: "+san(ErrorText(a.Err, o.Hints)))
	}
	if len(a.Deliveries) == 0 {
		return out.add(KindInfo, "  (ninguna)")
	}
	for _, l := range a.Deliveries {
		out = out.add(KindInfo, deliveryLine(l))
	}
	return out
}

// skillBlock son las extensiones subidas.
func skillBlock(s app.ServerSkills, o PlanOptions) Lines {
	if s.List == nil && s.Err == nil {
		return nil
	}
	out := info("", "Skills:")
	if s.Err != nil {
		return out.add(KindError, "  ✗ No se pudo leer: "+san(ErrorText(s.Err, o.Hints)))
	}
	if len(s.List.Exts) == 0 {
		return out.add(KindInfo, "  (ninguna)")
	}
	for _, x := range s.List.Exts {
		line := fmt.Sprintf("  %-7s %s «%s»  %s  subida el %s por %s · %s", san(string(x.Tool)), san(string(x.Kind)), titleOf(x.Name),
			StatusLabel(x.Status), when(x.PushedAt), san(x.By.Label()), text.HumanSize(x.StoredSize))
		if x.RunsCode {
			line += " · ejecuta código"
		}
		out = out.add(KindInfo, line)
	}
	return out
}

// looseBlock es lo que va fuera de los workspaces (nada si no hay).
func looseBlock(l app.ServerLoose, o PlanOptions) Lines {
	if l.Err != nil {
		return info("", "Suelto:").add(KindError, "  ✗ No se pudo leer: "+san(ErrorText(l.Err, o.Hints)))
	}
	if l.List == nil || len(l.List.Items) == 0 {
		return nil
	}
	return append(info(""), LooseList(l.List)...)
}

func workLines(w app.ServerWork, now time.Time, o PlanOptions) Lines {
	if w.Err != nil {
		return Lines(nil).add(KindError, "  ✗ No se pudo leer: "+san(ErrorText(w.Err, o.Hints)))
	}
	if len(w.Handoffs) == 0 {
		return info("  (nada)")
	}
	var out Lines
	for _, l := range HandoffStatus(w.Handoffs, now) {
		out = out.add(l.Kind, "  "+l.Text)
	}
	return out
}

// spaceLines es lo guardado en un espacio, o por qué no se pudo leer.
func spaceLines(s app.HubSpaceContent, o PlanOptions) Lines {
	head := "  Tu " + workspaceName(s.Space, s.Plain)
	if s.Team {
		head = "  Grupo " + san(s.Space) + " (" + san(s.Server) + ")"
	}
	if s.Locked {
		return info(head + ": con frase, sin abrir en este equipo" + cliHint(o, " («copysse space open "+san(s.Space)+"»)", ""))
	}
	if s.Err != nil {
		return info(head+":").add(KindError, "    ✗ No se pudo leer: "+san(ErrorText(s.Err, o.Hints)))
	}
	out := info(fmt.Sprintf("%s: %s, %s", head, text.Pluralf(len(s.Chats), "%d conversación", "%d conversaciones"),
		text.HumanSize(s.Size)))
	for _, c := range s.Chats {
		out = append(out, storedLines(c, "    ", o)...)
	}
	return out
}

// storedLines es una conversación guardada, en dos líneas.
func storedLines(c app.HubStoredChat, pad string, o PlanOptions) Lines {
	first := fmt.Sprintf("%s%-7s %s  «%s»  %s", pad, san(string(c.Tool)), shortID(c.ID), titleOf(c.Title), StatusLabel(c.Status))
	if c.Status == app.SyncUnknown && !o.NoCLIHints && c.Note != "" {
		first += " (" + san(c.Note) + ")"
	}
	second := fmt.Sprintf("%s        subida el %s por %s · %s", pad, when(c.PushedAt), san(c.By.Label()), versionsText(c))
	if c.Project.Name != "" {
		second += " · " + san(c.Project.Name)
	}
	if !c.Author.Same(c.By) {
		second += " · la creó " + san(c.Author.Label())
	}
	if c.Parent != nil {
		second += " · rama de " + shortID(san(c.Parent.ID))
	}
	if c.Keep != nil {
		second += " · no se puede borrar desde este equipo"
	}
	return info(first, second)
}

func titleOf(s string) string {
	if s = text.Trunc(san(s), 60); s == "" {
		return "(sin título)"
	}
	return s
}

// versionsText es «3 versiones · 1,2 MiB»: las que se guardan. El número de
// la última no se enseña: identifica, pero no cuenta (no empieza en 1).
func versionsText(c app.HubStoredChat) string {
	return text.Pluralf(c.Versions, "%d versión", "%d versiones") + " · " + text.HumanSize(c.StoredSize)
}

// ChatVersions dibuja las versiones guardadas de un chat, con el número que
// las identifica (el de HERRAMIENTA:ID@N).
func ChatVersions(r *app.HubChatVersions) Lines {
	out := info(fmt.Sprintf("«%s» (%s %s), en %s de %s:", titleOf(r.Chat.Title), san(string(r.Chat.Tool)), r.Chat.ID,
		spaceLabel(r.Space, r.Team, r.Plain), san(r.Server)))
	for i, v := range r.Versions {
		line := fmt.Sprintf("  %s · %s · %s · n.º %d", when(v.PushedAt), san(v.By.Label()), text.HumanSize(v.Size), v.N)
		if i == 0 {
			line += " (la última)"
		}
		if v.WithMemory {
			line += " · con la memoria del proyecto"
		}
		out = out.add(KindInfo, line)
	}
	return out
}

// ChatRemovePreviewWith dibuja lo que se va a borrar del servidor.
func ChatRemovePreviewWith(pv *app.ChatRemovePreview, o PlanOptions) Lines {
	out := info(fmt.Sprintf("Servidor %s (%s), %s", san(pv.Server.Name), san(pv.Server.Target), spaceLabel(pv.Space, pv.Team, pv.Plain)))
	out = out.add(KindDanger, "Se borrarán del servidor, con todas sus versiones:")
	for _, c := range pv.Chats {
		out = append(out, storedLines(c, "  ", o)...)
		if !o.NoCLIHints {
			out = out.add(KindInfo, "          referencia: "+san(c.Ref()))
		}
	}
	out = out.add(KindInfo, "Se liberan "+text.HumanSize(pv.Freed)+". Lo de este equipo no se toca: las que están aquí "+
		"pasan a «"+StatusLabel(app.SyncLocalOnly)+"».")
	note := "Los otros equipos que ya las bajaron las conservan."
	if pv.Team {
		note = "Las personas del grupo que ya las bajaron las conservan."
	}
	out = out.add(KindInfo, note)
	return append(out, HubWarnings(pv.Warnings)...)
}

// ChatRemoveResult dibuja el resultado de `server chat rm`.
func ChatRemoveResult(r *app.ChatRemoveResult) Lines {
	if r.DryRun {
		return info("(simulación: no se borró nada)")
	}
	var out Lines
	for _, c := range r.Removed {
		out = out.add(KindOK, fmt.Sprintf("✓ Borrada del servidor %s «%s» · %s", shortID(c.ID), titleOf(c.Title), StatusLabel(c.Status)))
	}
	out = out.add(KindInfo, "Se liberaron "+text.HumanSize(r.Freed)+" en "+san(r.Server)+".")
	return append(out, HubWarnings(r.Warnings)...)
}
