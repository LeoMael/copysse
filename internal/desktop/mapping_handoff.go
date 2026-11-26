package desktop

import (
	"errors"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
	"copysse/internal/present"
)

// Conversión de los resultados de «Pasar el trabajo» a los DTOs del puente.
// Las comprobaciones del motor traen pistas de la CLI (--install-copysse,
// --replace, --with-file): aquí se cambian por lo que hay que pulsar.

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
		if d, ok := checkDetails[c.Kind]; ok && out[i].Detail != "" {
			out[i].Detail = d
		}
		if c.Kind == "copysse" && c.Level == app.CheckFail {
			out[i].FixID, out[i].FixLabel = fixInstallCopysse, "Subir copysse"
		}
	}
	return out
}

// ignoredPrefix empieza la comprobación «ignored» de los archivos que no
// viajan (app.ignoredChecks): «no se llevan: .env, .env.local».
const ignoredPrefix = "no se llevan: "

// ignoredFiles son los archivos de esa comprobación (nunca nil).
func ignoredFiles(checks []app.DoctorCheck) []string {
	out := []string{}
	for _, c := range checks {
		if rest, ok := strings.CutPrefix(c.Msg, ignoredPrefix); ok && c.Kind == "ignored" {
			for _, f := range strings.Split(rest, ", ") {
				out = append(out, san(f))
			}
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

// busyCheck: ya hay un traspaso de ese proyecto allí (con fallo o, al
// reemplazarlo, con aviso). CheckFailed.Busy solo mira el primer fallo.
func busyCheck(checks []app.DoctorCheck) bool {
	for _, c := range checks {
		if c.Kind == "busy" {
			return true
		}
	}
	return false
}

// failedPlan es la vista previa de una comprobación con fallos: solo las
// comprobaciones.
func failedPlan(cf *app.CheckFailed) HandoffPlan {
	return HandoffPlan{Busy: cf.Busy || busyCheck(cf.Checks), NeedsCopysse: needsCopysse(cf.Checks), Checks: handoffChecks(cf.Checks),
		Ignored: ignoredFiles(cf.Checks), Files: []string{}, Lines: []Line{}, Warnings: []Line{}}
}

func planOf(pv *app.HandoffPreview) HandoffPlan {
	files := make([]string, 0, len(pv.Files))
	for _, f := range pv.Files {
		files = append(files, san(f))
	}
	return HandoffPlan{Ready: true, Busy: busyCheck(pv.Checks), Checks: handoffChecks(pv.Checks), Ignored: ignoredFiles(pv.Checks),
		Project: san(pv.Project), Root: san(pv.Root),
		Tool: string(pv.Tool), Chat: san(pv.Chat), Title: san(pv.Title), Snapshot: pv.Snapshot, Changes: pv.Changes,
		Files: files, Auth: pv.Auth, RemoteAccount: san(pv.Account), WorkDir: "~/" + san(domain.WorkDir(pv.Work)),
		Lines: lines(present.HandoffPreviewWith(pv, desktopOpts)), Warnings: lines(present.HubWarnings(pv.Warnings))}
}

func attachOf(argv []string) (string, []string) {
	clean := make([]string, 0, len(argv))
	for _, a := range argv {
		clean = append(clean, san(a))
	}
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
		Returned: r.Returned, Error: san(l.Err)}
}

func returnOf(r *app.HandoffBackResult) *HandoffReturn {
	rec, m := r.Record, r.Merge
	conflicts := make([]string, 0, len(m.Conflicts))
	for _, c := range m.Conflicts {
		conflicts = append(conflicts, san(c))
	}
	return &HandoffReturn{ID: rec.ID, Server: san(rec.Server), Project: san(rec.Project), Root: san(rec.Root),
		Snapshot: rec.Snapshot.Kind, Applied: m.Applied, Conflicts: conflicts, Branch: san(m.Branch), Backup: san(m.Backup),
		Chat: r.Chat, ForkID: san(r.ForkID), Cleaned: r.Cleaned}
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

// handoffError cambia las pistas de la terminal de los errores de pasar el
// trabajo por las de la app; sigue envolviendo el original (errors.Is).
func handoffError(err error) error {
	var cf *app.CheckFailed
	switch {
	case errors.As(err, &cf) && cf.Busy:
		return &hintedError{err: err, msg: "Ya hay un trabajo de este proyecto en el servidor: tráelo de vuelta (Inicio → " +
			"En el servidor) o marca «Reemplazar el trabajo que hay allí»"}
	case errors.As(err, &cf):
		return &hintedError{err: err, msg: "Al servidor le falta algo para seguir el trabajo: " +
			present.WithoutCLIFlags(cf.First)}
	}
	return err
}

// backError: sin «Cerrar el agente», un agente que sigue trabajando no deja
// volver (en la CLI, --stop).
func backError(err error, stop bool) error {
	if !stop && errors.Is(err, app.ErrHubLocked) {
		return &hintedError{err: err, msg: "El agente sigue trabajando en el servidor: espera a que termine su respuesta " +
			"y ciérralo (Copiar comando para verlo), o marca «Cerrar el agente si sigue trabajando»"}
	}
	return err
}
