package present

import (
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// PlanOptions ajusta cómo se dibuja un plan o un resultado.
type PlanOptions struct {
	// Hints: los siguientes pasos como comandos (HintCLI, por defecto) o
	// como acciones de la app de escritorio (HintDesktop).
	Hints HintStyle
	// NoCLIHints omite las pistas de opciones de la CLI (p. ej. "repite con
	// --cwd DIR"); la TUI explica sus propias teclas.
	NoCLIHints bool
	// AssumeYes: las preguntas se aceptan sin mostrarse (-y), así que el
	// plan es el único aviso de un destino que decidió el paquete aunque
	// app ya lo haya "confirmado".
	AssumeYes bool
}

// ImportPlan dibuja lo que va a instalar una importación: origen, destino,
// sesiones, extras, reescritura, reemplazos, avisos (incluida la diferencia
// de versión) y las confirmaciones que se pedirán.
func ImportPlan(pv *app.ImportPreview) Lines { return ImportPlanWith(pv, PlanOptions{}) }

// ImportPlanWith es ImportPlan con opciones.
func ImportPlanWith(pv *app.ImportPreview, o PlanOptions) Lines {
	if pv == nil || pv.Plan == nil {
		return nil
	}
	sum := pv.Plan.Summary
	out := importHeader(pv)
	for _, s := range sessionsOf(pv) {
		out = out.add(KindInfo, sessionLine(s))
	}
	for _, it := range sum.Items {
		out = append(out, itemLine(it))
	}
	if sum.RewriteFrom != "" {
		out = out.add(KindInfo, fmt.Sprintf("Se reescribirán las rutas de la sesión: %s → %s (solo esos campos)",
			san(sum.RewriteFrom), san(sum.RewriteTo)))
	}
	for _, id := range sum.Replace {
		out = out.add(KindWarn, "Se reemplazará la sesión existente "+san(id)+" (con respaldo)")
	}
	out = append(out, Warnings(importWarnings(pv))...)
	out = append(out, destFromManifest(pv, o)...)
	if len(pv.Plan.Confirmations) > 0 {
		out = out.add(KindInfo, "", "Se te pedirá confirmar:")
		out = append(out, Confirmations(pv.Plan.Confirmations)...)
	}
	if pv.DryRun {
		out = out.add(KindInfo, "", "(--dry-run: no se escribirá nada)")
	}
	return out
}

func importHeader(pv *app.ImportPreview) Lines {
	m := pv.Manifest
	out := info(
		fmt.Sprintf("Paquete de %s (%s), %s, creado %s", san(firstNonEmpty(m.Source.Hostname, "otro equipo")), san(m.Source.OS),
			san(string(m.Tool)), m.CreatedAt.Local().Format("2006-01-02 15:04")),
		"Proyecto original: "+san(firstNonEmpty(pv.Plan.Summary.Source.Cwd, m.Project.Cwd)),
		"Proyecto aquí:     "+san(pv.Plan.Summary.DestCwd),
		"Cuenta:            "+san(pv.Account.Name)+" ("+san(pv.Account.Home)+")",
	)
	if pv.Native != nil {
		out = out.add(KindWarn, "Importación con la propia herramienta (su CLI): --dry-run no puede simularla.")
	}
	return out
}

func sessionsOf(pv *app.ImportPreview) []domain.Session {
	if len(pv.Plan.Summary.Sessions) > 0 {
		return pv.Plan.Summary.Sessions
	}
	return pv.Manifest.Sessions
}

// itemLine dibuja un extra de la importación (memoria, checkpoints, índice).
func itemLine(it domain.ImportItem) Line {
	name := itemName(it.Kind)
	switch {
	case it.Skipped && it.Kind == domain.ItemMemory:
		return Line{KindWarn, "  • " + name + ": OMITIDA (el paquete la trae; usa --with-memory solo si confías en su origen)"}
	case it.Skipped && it.Kind == domain.ItemCheckpoints:
		return Line{KindWarn, "  • " + name + ": OMITIDOS (el paquete los trae; usa --with-checkpoints para importarlos)"}
	case it.Skipped:
		return Line{KindInfo, "  • " + name + ": omitido"}
	case it.Merge:
		return Line{KindInfo, "  • " + name + " → " + san(it.Dest) + " (se fusiona, no se pisa)"}
	}
	return Line{KindInfo, "  • " + name + " → " + san(it.Dest)}
}

func itemName(kind string) string {
	switch kind {
	case domain.ItemMemory:
		return "memoria del proyecto"
	case domain.ItemCheckpoints:
		return "checkpoints"
	case domain.ItemIndex:
		return "índice de sesiones"
	}
	return san(kind)
}

// importWarnings junta los avisos del adaptador con el estado git del origen
// y la comparación de versiones.
func importWarnings(pv *app.ImportPreview) []domain.Warning {
	ws := append([]domain.Warning(nil), pv.Plan.Warnings...)
	if g := pv.Manifest.Project.Git; g != nil && g.Remote != "" {
		ws = append(ws, domain.Warning{Code: domain.WarnGitState, Text: fmt.Sprintf(
			"en el origen el repo estaba en la rama %s, commit %.10s (%s)", g.Branch, g.Head, g.Remote)})
	}
	if w, ok := VersionWarning(pv.Tool, pv.Manifest.ToolVersion, pv.LocalVersion, pv.LocalFound); ok {
		ws = append(ws, w)
	}
	return ws
}

// VersionWarning avisa si la herramienta falta aquí o tiene otra versión.
func VersionWarning(tool domain.ToolID, source, local string, found bool) (domain.Warning, bool) {
	switch {
	case !found:
		return domain.Warning{Code: domain.WarnToolMissing, Text: fmt.Sprintf("no encontré `%s` en este equipo", tool)}, true
	case source != "" && local != "" && source != local:
		return domain.Warning{Code: domain.WarnVersionMismatch, Text: fmt.Sprintf(
			"versión de %s distinta: origen %s, aquí %s; el formato interno puede cambiar entre versiones",
			tool, source, local)}, true
	}
	return domain.Warning{}, false
}

// destFromManifest avisa del destino que decidió el paquete, salvo que el
// usuario ya lo haya visto y aceptado en la pregunta ConfirmDestCwd.
func destFromManifest(pv *app.ImportPreview, o PlanOptions) Lines {
	if !pv.Plan.Summary.DestFromManifest || pv.DestConfirmed && !o.AssumeYes {
		return nil
	}
	dest := ">>>     " + san(pv.Plan.Summary.DestCwd)
	if o.NoCLIHints {
		return info("").add(KindDanger, ">>> La carpeta de destino la decide el paquete:", dest)
	}
	return info("").add(KindDanger,
		">>> No indicaste --cwd: la carpeta de destino la decide el paquete:", dest,
		">>> Si no es la tuya, cancela y repite con --cwd DIR.")
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}
