package present

import "copysse/internal/app"

// doctorKinds traduce los niveles de app.Doctor a tipos de línea.
var doctorKinds = map[app.CheckLevel]Kind{app.CheckOK: KindOK, app.CheckWarn: KindWarn, app.CheckFail: KindError}

// Doctor dibuja el informe de `copysse doctor` (✓, ! o ✗ por línea).
func Doctor(r *app.DoctorReport) Lines {
	if r == nil {
		return nil
	}
	out := make(Lines, 0, len(r.Checks))
	for _, c := range r.Checks {
		out = append(out, Check(doctorKinds[c.Level], c.Msg))
	}
	return out
}
