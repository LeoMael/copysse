package present

import "copysse/internal/app"

// SetupPlan dibuja lo que necesita el equipo: lo que falta, lo que ya está
// y lo que no se puede hacer sin un administrador.
func SetupPlan(items []app.SetupItem) Lines {
	if len(items) == 0 {
		return info("Este equipo no necesita nada más para usar copysse.")
	}
	var todo, done, blocked Lines
	for _, it := range items {
		switch {
		case it.Blocked != "":
			blocked = blocked.add(KindWarn, "  • "+san(it.Title)+": "+san(it.Blocked))
		case it.Needed:
			todo = todo.add(KindInfo, "  • "+san(it.Title)+" ("+san(it.Detail)+")")
		default:
			done = done.add(KindOK, "  ✓ "+san(it.Title))
		}
	}
	var out Lines
	if len(todo) > 0 {
		out = append(info("Para que copysse funcione en este equipo, se va a hacer (solo para tu usuario, sin administrador):"), todo...)
	}
	if len(done) > 0 {
		out = append(out.add(KindInfo, "Ya está:"), done...)
	}
	if len(blocked) > 0 {
		out = append(out.add(KindInfo, "No se puede hacer sin un administrador (copysse no lo intenta):"), blocked...)
	}
	return out
}

// SetupResult dibuja lo que hizo la preparación.
func SetupResult(r *app.SetupResult) Lines {
	if r == nil {
		return nil
	}
	var out Lines
	if len(r.Applied) == 0 {
		out = SetupPlan(r.Plan)
	}
	for _, a := range r.Applied {
		if a.Err != nil {
			out = out.add(KindError, "No se pudo: "+san(a.Err.Error()))
			continue
		}
		out = append(out, FixResult(a.Fix)...)
	}
	if r.Marked {
		out = out.add(KindOK, "Equipo preparado.")
	}
	return out
}
