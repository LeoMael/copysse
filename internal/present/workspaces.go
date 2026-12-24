package present

import (
	"fmt"
	"sort"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// lockLabel dice cómo va lo que se guarda en un sitio.
func lockLabel(plain bool) string {
	if plain {
		return "SIN CIFRAR"
	}
	return "con frase"
}

// WorkspaceList dibuja `space ls`.
func WorkspaceList(r *app.WorkspaceListResult, o PlanOptions) Lines {
	out := info(fmt.Sprintf("Workspaces de %s:", san(r.Server.Name)))
	if len(r.Workspaces) == 0 {
		out = out.add(KindInfo, "  (ninguno)"+cliHint(o, ": crea uno con «copysse space new NOMBRE --encrypted» o --plain", ""))
	}
	for _, l := range r.Workspaces {
		out = append(out, workspaceLine(l, l.Name == r.Last, o)...)
	}
	if r.Loose.Objects+r.Loose.Creds > 0 {
		out = out.add(KindInfo, fmt.Sprintf("  Suelto: %s · %s%s", text.Pluralf(r.Loose.Objects+r.Loose.Creds, "%d cosa", "%d cosas"),
			text.HumanSize(r.Loose.Size), cliHint(o, " (míralo con «copysse loose ls»)", "")))
	}
	return out
}

func workspaceLine(l app.WorkspaceLine, last bool, o PlanOptions) Lines {
	line := fmt.Sprintf("  %-16s %s", san(l.Name), lockLabel(!l.Encrypted))
	switch {
	case l.Encrypted && l.Open:
		line += ", abierto aquí"
	case l.Encrypted:
		line += ", cerrado" + cliHint(o, " (ábrelo con «copysse space open "+san(l.Name)+"»)", "")
	}
	line += " · " + text.HumanSize(l.Size)
	if l.Chats != nil {
		line += " · " + text.Pluralf(*l.Chats, "%d conversación", "%d conversaciones")
	}
	if l.Skills != nil {
		line += " · " + text.Pluralf(*l.Skills, "%d skill", "%d skills")
	}
	if l.Creds > 0 {
		line += " · " + text.Pluralf(l.Creds, "%d cuenta por instalar", "%d cuentas por instalar")
	}
	if last {
		line += " · el último usado"
	}
	out := info(line)
	if l.Err != nil {
		out = out.add(KindError, "    ✗ "+san(ErrorText(l.Err, o.Hints)))
	}
	return out
}

// WorkspaceNew dibuja `space new`.
func WorkspaceNew(r *app.WorkspaceResult) Lines {
	out := Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ Workspace %s creado en %s (%s). Es el que se usa desde ahora.", san(r.Name), san(r.Server),
		lockLabel(!r.Encrypted))}}
	if r.Encrypted {
		out = out.add(KindWarn, "! Guarda la frase: sin ella no se abre en otro equipo, y no se puede recuperar.")
	}
	return out
}

// WorkspaceOpen dibuja `space open`.
func WorkspaceOpen(r *app.WorkspaceResult) Lines {
	what := "abierto en este equipo"
	switch {
	case !r.Encrypted:
		what = "va sin cifrar: no hace falta abrirlo"
	case r.Already:
		what = "ya estaba abierto en este equipo"
	}
	return Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ %s de %s, %s. Es el que se usa desde ahora.", san(r.Name), san(r.Server), what)}}
}

// WorkspacePreview dibuja lo que se va a crear sin cifrar o a borrar.
func WorkspacePreview(pv *app.WorkspacePreview) Lines {
	head := fmt.Sprintf("Servidor %s (%s), workspace %s", san(pv.Server.Name), san(pv.Server.Target), san(pv.Line.Name))
	if !pv.Remove {
		return info(head + ": se crea SIN CIFRAR.")
	}
	out := info(head).add(KindDanger, "Se borra entero del servidor:")
	out = append(out, workspaceLine(pv.Line, false, PlanOptions{NoCLIHints: true})...)
	if len(pv.Also) > 0 {
		out = out.add(KindInfo, "  Se van con él sus skills, que están en un sitio aparte.")
	}
	return out.add(KindInfo, "Lo que cualquier equipo ya bajó se queda como está.")
}

// WorkspaceRemove dibuja `space rm`.
func WorkspaceRemove(r *app.WorkspaceRemoveResult) Lines {
	if r.DryRun {
		return info("(simulación: no se borró nada)")
	}
	return Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ Workspace %s borrado de %s (%s).", san(r.Name), san(r.Server), text.HumanSize(r.Freed))}}
}

// ServerSummary dibuja `server summary`.
func ServerSummary(r *app.ServerSummary, o PlanOptions) Lines {
	out := info(fmt.Sprintf("Servidor %s (%s)", san(r.Server.Name), san(r.Server.Target)))
	if r.Workspaces != nil {
		out = append(out, WorkspaceList(r.Workspaces, o)...)
	}
	accounts := text.Pluralf(r.Accounts.Pending, "%d por instalar", "%d por instalar")
	if r.Accounts.Expired != nil && *r.Accounts.Expired > 0 {
		accounts += text.Pluralf(*r.Accounts.Expired, ", %d caducada", ", %d caducadas")
	}
	out = out.add(KindInfo, "Cuentas subidas: "+accounts)
	if s := r.Sessions; s != nil {
		out = out.add(KindInfo, "Abierto allí: "+sessionCounts(s))
	}
	for _, t := range r.Teams {
		out = out.add(KindInfo, fmt.Sprintf("Grupo %s (%s)", san(t.Team), san(t.Name)))
	}
	if s := r.Status; s != nil {
		out = append(out, statusLines(s)...)
	}
	parts := make([]string, 0, len(r.Errors))
	for p := range r.Errors {
		parts = append(parts, p)
	}
	sort.Strings(parts)
	for _, p := range parts {
		out = out.add(KindError, "✗ No se pudo mirar "+summaryParts[p]+": "+san(ErrorText(r.Errors[p], o.Hints)))
	}
	return out
}

var summaryParts = map[string]string{app.SummaryWorkspaces: "los workspaces", app.SummaryLoose: "lo suelto",
	app.SummarySessions: "lo que hay abierto", app.SummaryStatus: "el estado del servidor"}

func sessionCounts(s *app.SessionCounts) string {
	line := text.Pluralf(s.Handoffs, "%d traspaso", "%d traspasos")
	switch s.Missing {
	case app.MissingCopysse:
		return line + " (falta copysse en el servidor para ver lo demás)"
	case app.OldCopysse:
		return line + " (el copysse del servidor es antiguo: no sabe decir lo demás)"
	}
	return line + ", " + text.Pluralf(s.Open, "%d conversación", "%d conversaciones") + ", " +
		text.Pluralf(s.Processes, "%d agente más", "%d agentes más")
}

func statusLines(s *app.ServerStatus) Lines {
	who := "usuario " + san(s.User)
	if s.Dedicated {
		who += " (dedicado a copysse)"
	}
	out := info("Entra como " + who)
	if s.CanRoot {
		out = out.add(KindDanger, "! Ese usuario puede hacerse administrador del servidor.")
	}
	if s.Copysse.State == app.CopysseMissing {
		return out.add(KindInfo, "copysse no está instalado allí: solo hace falta para pasar el trabajo.")
	}
	if w := s.Copysse.UpdateWarning(); w != "" {
		return out.add(KindWarn, "! "+san(w))
	}
	return out.add(KindInfo, "copysse "+san(s.Copysse.Version)+" allí")
}

// spacePreview dibuja las de workspaces y lo suelto.
func spacePreview(p app.Preview, o PlanOptions) Lines {
	switch v := p.(type) {
	case *app.WorkspacePreview:
		return WorkspacePreview(v)
	case *app.LoosePushPreview:
		return loosePushPreview(v, o)
	case *app.LoosePullPreview:
		return loosePullPreview(v)
	case *app.LooseRemovePreview:
		return looseRemovePreview(v)
	}
	return extHubPreview(p, o)
}

// workspaceName es cómo se nombra un workspace en una frase.
func workspaceName(space string, plain bool) string {
	if space == domain.PersonalSpace {
		return "espacio personal"
	}
	name := "workspace " + san(space)
	if plain {
		name += " (sin cifrar)"
	}
	return name
}
