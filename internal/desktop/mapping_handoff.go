package desktop

import (
	"errors"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
	"copysse/internal/present"
)

// Conversión de los resultados de «Pasar el trabajo» a los DTOs del puente.
// Las pistas de la CLI de las comprobaciones (DoctorCheck.CLIHint:
// --install-copysse, --replace, --with-file) no llegan: aquí se dice lo que
// hay que pulsar.

// fixInstallCopysse es el «arreglo» de la comprobación copysse: subir el de
// este equipo (StartInstallCopysse).
const fixInstallCopysse = "install-copysse"

// checkDetails son las explicaciones de la app para las comprobaciones cuya
// pista nombra la CLI (por su Kind).
var checkDetails = map[string]string{
	"copysse": "Pulsa «Subir copysse» para llevar el de este equipo (si el servidor es del mismo sistema).",
	"ignored": "Si el agente los necesita, añádelos en «Archivos extra».",
	"busy":    "Tráelo de vuelta (Inicio → En el servidor) o marca «Reemplazar el trabajo que hay allí».",
	"account": "Créala en el servidor o escribe otra en «Tu cuenta allí» → Cuenta en el servidor.",
}

// handoffChecks son las comprobaciones de un traspaso con el tipo de
// Diagnóstico y sin pistas de la CLI; si falta copysse, con su botón.
func handoffChecks(checks []app.DoctorCheck) []Check {
	out := serverChecks(&app.ServerCheckResult{Checks: checks})
	for i, c := range checks {
		out[i].Title = present.WithoutCLIFlags(out[i].Title)
		if d, ok := checkDetails[c.Kind]; ok && c.TerminalDetail() != "" {
			out[i].Detail = d
		}
		if c.Kind == "copysse" && c.Level == app.CheckFail {
			out[i].FixID, out[i].FixLabel = fixInstallCopysse, "Subir copysse"
		}
	}
	return out
}

func needsCopysse(checks []app.DoctorCheck) bool {
	for _, c := range checks {
		if c.Kind == "copysse" && c.Level == app.CheckFail {
			return true
		}
	}
	return false
}

// busyCheck: ya hay un traspaso de ese proyecto allí, con fallo
// (CheckFailed.Busy) o, al reemplazarlo, con aviso.
func busyCheck(checks []app.DoctorCheck) bool {
	for _, c := range checks {
		if c.Kind == app.CheckBusy {
			return true
		}
	}
	return false
}

// failedPlan es la vista previa de una comprobación con fallos: solo las
// comprobaciones.
func failedPlan(cf *app.CheckFailed) HandoffPlan {
	return HandoffPlan{Busy: busyCheck(cf.Checks), NeedsCopysse: needsCopysse(cf.Checks), Checks: handoffChecks(cf.Checks),
		Ignored: sanList(cf.Ignored), Files: []string{}, Lines: []Line{}, Warnings: []Line{}}
}

func planOf(pv *app.HandoffPreview) HandoffPlan {
	return HandoffPlan{Ready: true, Busy: busyCheck(pv.Checks), Checks: handoffChecks(pv.Checks), Ignored: sanList(pv.Ignored),
		Project: san(pv.Project), Root: san(pv.Root),
		Tool: string(pv.Tool), Chat: san(pv.Chat), Title: san(pv.Title), Snapshot: pv.Snapshot, History: pv.History, Changes: pv.Changes,
		Files: sanList(pv.Files), Auth: pv.Auth, RemoteAccount: san(pv.Account), WorkDir: "~/" + san(domain.WorkDir(pv.Work)),
		Lines: lines(present.HandoffPreviewWith(pv, desktopOpts)), Warnings: lines(present.HubWarnings(pv.Warnings))}
}

func attachOf(argv []string) (string, []string) {
	clean := sanList(argv)
	return text.QuoteArgvSh(clean), clean
}

func startedOf(r *app.HandoffResult) *HandoffStarted {
	rec := r.Record
	line, argv := attachOf(r.Attach)
	return &HandoffStarted{ID: rec.ID, Server: san(rec.Server), Project: san(rec.Project), Title: san(rec.Title),
		WorkDir: san(rec.WorkDir), Auth: rec.Auth, Attach: line, AttachArgv: argv}
}

func entryOf(l app.HandoffLine, now time.Time) HandoffEntry {
	r, live := l.Record, l.Live
	code := -1
	if live.ExitCode != nil {
		code = *live.ExitCode
	}
	line, argv := attachOf(l.Attach)
	return HandoffEntry{ID: r.ID, Server: san(r.Server), Project: san(r.Project), Root: san(r.Root), Tool: string(r.Tool),
		Chat: san(r.Chat), Title: san(r.Title), State: live.State, StateLabel: present.HandoffLiveText(l, now), ExitCode: code,
		StartedAt: rfc3339(r.StartedAt), LastActivity: rfc3339(live.LastActivity), Changes: live.Changes,
		ChatSize: live.ChatSize, Auth: r.Auth, Snapshot: r.Snapshot.Kind, Attach: line, AttachArgv: argv,
		Returned: r.Returned, Kept: r.Kept, Error: san(l.Err)}
}

func returnOf(r *app.HandoffBackResult) *HandoffReturn {
	rec, m := r.Record, r.Merge
	return &HandoffReturn{ID: rec.ID, Server: san(rec.Server), Project: san(rec.Project), Root: san(rec.Root),
		Snapshot: rec.Snapshot.Kind, Applied: m.Applied, Conflicts: sanList(m.Conflicts), Branch: san(m.Branch),
		Backup: san(m.Backup), Written: san(m.Written), Chat: r.Chat, ForkID: san(r.ForkID), Cleaned: r.Cleaned,
		Held: sanList(m.Held), HeldDir: san(m.HeldDir), SensitiveRef: san(m.SensitiveRef), Kept: r.Kept,
		KeepAuth: r.Cleaned && r.Preview != nil && r.Preview.KeepAuth, Memory: r.Memory,
		Warnings: lines(present.HubWarnings(r.Warnings))}
}

// sanList son los textos saneados (nunca nil).
func sanList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, v := range in {
		out = append(out, san(v))
	}
	return out
}

// confirmDetails añade a la pregunta lo que la pantalla necesita para
// explicarla: con memory, lo que traería la memoria del proyecto (está en
// la vista previa de la vuelta, que se rellena justo antes de preguntar).
func confirmDetails(ev *ConfirmEvent, q domain.Confirmation, reviewed app.Preview) {
	pv, ok := reviewed.(*app.HandoffBackPreview)
	if q.ID != domain.ConfirmMemory || !ok || pv.Memory == nil {
		return
	}
	m := pv.Memory
	ev.Memory = &HandoffMemory{Dir: san(m.Dir), Lines: m.Lines, Files: sanList(m.Files)}
}

// handoffFailure son las líneas que acompañan a un fallo al pasar el
// trabajo: si la comprobación falló, lo que pide algo (sin pistas de la CLI).
func handoffFailure(err error) present.Lines {
	var cf *app.CheckFailed
	if errors.As(err, &cf) {
		return present.CheckProblems(cf.Checks)
	}
	return nil
}

// busyHint es lo que hacer con el traspaso de ese proyecto que ya está allí.
const busyHint = "Ya hay un trabajo de este proyecto en el servidor: tráelo de vuelta (Inicio → En el servidor) o marca " +
	"«Reemplazar el trabajo que hay allí»"

// handoffError cambia las pistas de la terminal de los errores de pasar el
// trabajo por las de la app; sigue envolviendo el original (errors.Is). Con
// varios fallos, dice el primero y, si también está ya allí, eso.
func handoffError(err error) error {
	var cf *app.CheckFailed
	if !errors.As(err, &cf) {
		return err
	}
	if !errors.Is(cf, app.ErrEnvIncomplete) {
		return &hintedError{err: err, msg: busyHint}
	}
	msg := "Al servidor le falta algo para seguir el trabajo: " + present.WithoutCLIFlags(san(cf.First))
	if cf.Busy {
		msg += ". " + busyHint
	}
	return &hintedError{err: err, msg: msg}
}

// backError: el trabajo ya volvió pero el servidor no quedó limpio (en la
// CLI, repetir handoff back), o, sin «Cerrar el agente», un agente que sigue
// trabajando no deja volver (en la CLI, --stop).
func backError(err error, stop bool) error {
	var nc *app.HandoffNotCleaned
	switch {
	case errors.As(err, &nc) && nc.Busy:
		return &hintedError{err: err, msg: "El trabajo ya está aquí, pero el agente siguió trabajando en " + san(nc.Server) +
			" después, así que allí no se borró nada: tráelo de vuelta otra vez (Inicio → En el servidor) para traer lo " +
			"nuevo y limpiarlo"}
	case errors.As(err, &nc):
		return &hintedError{err: err, msg: "El trabajo ya está aquí, pero no se pudo limpiar " + san(nc.Server) + ": " +
			"vuelve a pulsar «Traer de vuelta» en Inicio → En el servidor para terminar de limpiarlo (" +
			present.WithoutCLIFlags(san(nc.Err.Error())) + ")"}
	case !stop && errors.Is(err, app.ErrHubLocked):
		return &hintedError{err: err, msg: "El agente sigue trabajando en el servidor: espera a que termine su respuesta " +
			"y ciérralo (Copiar comando para verlo), o marca «Cerrar el agente si sigue trabajando»"}
	}
	return err
}
