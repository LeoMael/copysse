package present

import (
	"copysse/internal/app"
	"copysse/internal/infra/text"
)

// ExportPlan dibuja lo que se va a empaquetar.
func ExportPlan(pv *app.ExportPreview) Lines {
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
		out = out.add(KindError, san(pv.Output)+" ya existe: no lo piso (elige otro nombre con -o)")
	}
	out = append(out, Warnings(p.Warnings)...)
	return out.add(KindInfo, "").add(KindDanger,
		"Ojo: las sesiones pueden contener datos sensibles (código, rutas, claves pegadas).",
		"No las subas a git ni las compartas por chat; borra la copia del USB al terminar.")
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
