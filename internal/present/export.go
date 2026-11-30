package present

import (
	"copysse/internal/app"
	"copysse/internal/infra/text"
)

// ExportPlan dibuja lo que se va a empaquetar.
func ExportPlan(pv *app.ExportPreview) Lines { return ExportPlanWith(pv, PlanOptions{}) }

// ExportPlanWith es ExportPlan con opciones (NoCLIHints: sin nombrar
// opciones de la CLI).
func ExportPlanWith(pv *app.ExportPreview, o PlanOptions) Lines {
	if pv == nil || pv.Plan == nil {
		return nil
	}
	p := pv.Plan
	out := info("Proyecto: " + san(p.Project.Cwd))
	if !pv.Account.IsMain() {
		out = out.add(KindInfo, "Cuenta:   "+san(pv.Account.Name)+" ("+san(pv.Account.Home)+")")
	}
	for _, s := range p.Sessions {
		out = out.add(KindInfo, sessionLine(s))
	}
	if p.WithMemory {
		out = out.add(KindInfo, "  • memoria del proyecto")
	}
	if p.WithCheckpoints {
		out = out.add(KindInfo, "  • checkpoints")
	}
	out = out.add(KindInfo, "Total: "+text.HumanSize(p.TotalSize())+" → "+san(pv.Output))
	if pv.OutputExists {
		out = out.add(KindError, san(pv.Output)+" ya existe: no lo piso"+
			cliHint(o, " (elige otro nombre con -o)", ": elige otro nombre"))
	}
	out = append(out, forOtherLines(pv, o)...)
	out = append(out, Warnings(p.Warnings)...)
	return out.add(KindInfo, "").add(KindDanger,
		"Ojo: las sesiones pueden contener datos sensibles (código, rutas, claves pegadas).",
		"No las subas a git ni las compartas por chat; borra la copia del USB al terminar.")
}

// forOtherLines dicen, de un archivo para otra persona, lo que se tapa y los
// posibles secretos; de uno para los propios equipos, que lleva lo suyo.
func forOtherLines(pv *app.ExportPreview, o PlanOptions) Lines {
	if !pv.ForOther {
		return info("El archivo lleva tu email y tus instrucciones; si es para otra persona, " +
			cliHint(o, "usa --share", "marca «Es para otra persona»"))
	}
	out := info("Es para otra persona:")
	hidden := scrubLines(pv.Share)
	if len(hidden) == 0 {
		hidden = info("      no había nada tuyo que tapar")
	}
	out = append(out, hidden...)
	if len(pv.Secrets) > 0 {
		out = out.add(KindDanger, "      ! posibles secretos: "+SecretCounts(pv.Secrets))
	}
	return out
}

// ExportResult dibuja el paquete recién creado y cómo usarlo en el otro equipo.
func ExportResult(r *app.ExportResult) Lines {
	if r == nil || r.Bundle == nil {
		return nil
	}
	path := san(r.Bundle.Path)
	out := Lines{
		{KindOK, "Listo: " + path + " (" + text.HumanSize(r.Bundle.Size) + ", permisos 600)"},
		{KindInfo, "En el otro equipo: copysse session import " + san(text.QuoteSh(baseName(r.Bundle.Path)))},
	}
	return append(out, Warnings(r.Bundle.Warnings)...)
}

// baseName es el último componente de una ruta Unix o Windows.
func baseName(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' || p[i] == '\\' {
			return p[i+1:]
		}
	}
	return p
}
