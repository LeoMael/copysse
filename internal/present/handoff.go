package present

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// HandoffPreview dibuja lo que va a hacer `copysse handoff` (§5): qué se
// lleva, qué no, la cuenta y lo que dijo la comprobación del servidor.
func HandoffPreview(pv *app.HandoffPreview) Lines { return HandoffPreviewWith(pv, PlanOptions{}) }

// HandoffPreviewWith es HandoffPreview con opciones. Con NoCLIHints (la app)
// solo van las comprobaciones que piden algo y sin sus pistas de opciones:
// la pantalla ya enseña la lista entera con lo que hacer en cada una.
func HandoffPreviewWith(pv *app.HandoffPreview, o PlanOptions) Lines {
	head, project := "Pasar el trabajo a %s (%s):", fmt.Sprintf("  Proyecto %s (%s), con %s", san(pv.Project), san(pv.Root), snapshotText(pv))
	if pv.Run {
		head = "Usar en %s (%s) una conversación guardada" + originText(pv.Origin) + ":"
	}
	if pv.NoProject {
		project = "  Sin proyecto: trabaja en una carpeta propia; lo que haga vuelve a " + san(pv.Root)
	}
	out := info(fmt.Sprintf(head, san(pv.Server.Name), san(pv.Server.Target)))
	out = out.add(KindInfo, project,
		fmt.Sprintf("  La conversación %s «%s» (%s)", shortID(pv.Chat), text.Trunc(san(pv.Title), 60), san(string(pv.Tool))),
		"  Allí: ~/"+san(domain.WorkDir(pv.Work))+", sesión tmux "+san(pv.Tmux)+", cuenta "+san(pv.Account))
	if len(pv.Files) > 0 {
		out = out.add(KindDanger, "! Se llevan también (suelen tener secretos): "+san(strings.Join(pv.Files, ", ")))
	}
	out = out.add(authKind(pv.Auth), "  "+authText(pv.Auth))
	if o.NoCLIHints {
		out = append(out, CheckProblems(pv.Checks)...)
	} else {
		out = append(out, ServerChecks(&app.ServerCheckResult{Checks: pv.Checks})...)
	}
	return append(out, HubWarnings(pv.Warnings)...)
}

// originText es de qué workspace y versión sale una conversación guardada.
func originText(o *domain.HandoffOrigin) string {
	if o == nil {
		return " (suelta)"
	}
	return fmt.Sprintf(" (%s, versión %d)", strings.ReplaceAll(san(o.Space), "%", ""), o.Rev)
}

// CheckProblems son las comprobaciones con aviso o fallo, sin pistas de la
// CLI (la app de escritorio).
func CheckProblems(checks []app.DoctorCheck) Lines {
	var out Lines
	for _, c := range checks {
		if c.Level == app.CheckOK {
			continue
		}
		k := doctorKinds[c.Level]
		if c.Danger {
			k = KindDanger
		}
		out = append(out, Check(k, WithoutCLIFlags(san(c.Msg))))
	}
	return out
}

// cliFlagNote es una nota entre paréntesis que nombra una opción de la CLI:
// « (--install-copysse)», « (--accept replace)».
var cliFlagNote = regexp.MustCompile(` ?\((?:--|copysse )[^)]*\)`)

// WithoutCLIFlags quita de un texto del motor las notas entre paréntesis
// que nombran opciones u órdenes de la CLI (la app de escritorio no las
// tiene: tiene botones).
func WithoutCLIFlags(s string) string { return cliFlagNote.ReplaceAllString(s, "") }

func snapshotText(pv *app.HandoffPreview) string {
	if pv.Snapshot == domain.SnapshotRsync {
		return "el árbol entero (sin .git, lo ignorado ni los archivos que suelen llevar secretos: .env, llaves, " +
			"credenciales…)"
	}
	return gitSnapshotText(pv.Changes, pv.History)
}

// gitSnapshotText dice qué lleva la foto git: el árbol de ahora y, solo con
// --history, la historia de la rama.
func gitSnapshotText(changes int, history bool) string {
	what := "el estado actual sin historia"
	if history {
		what = "la historia de la rama"
	}
	return fmt.Sprintf("%s y lo que no tiene commit (%s; no los ignorados)", what,
		text.Pluralf(changes, "%d archivo", "%d archivos"))
}

func authKind(auth string) Kind {
	if auth == domain.HandoffAuthToken {
		return KindDanger
	}
	return KindInfo
}

func authText(auth string) string {
	switch auth {
	case domain.HandoffAuthToken:
		return "Va tu llave de acceso: quedará en el servidor (0600) hasta que vuelvas, y entonces se borra."
	case domain.HandoffAuthLogin:
		return "No va ninguna cuenta: el agente te pedirá iniciar sesión allí, en su terminal."
	}
	return "No va ninguna cuenta: se usa la sesión que tenga la cuenta del servidor."
}

// HandoffResult dibuja el traspaso hecho y cómo verlo.
func HandoffResult(r *app.HandoffResult) Lines { return HandoffResultWith(r, PlanOptions{}) }

// HandoffResultWith es HandoffResult con opciones (NoCLIHints: traerlo de
// vuelta se dice con las pantallas de la app).
func HandoffResultWith(r *app.HandoffResult, o PlanOptions) Lines {
	if r.DryRun {
		return info("(simulación: no se pasó nada)")
	}
	rec := r.Record
	back := "  Para traerlo de vuelta: copysse handoff back --id " + rec.ID
	if o.NoCLIHints {
		back = "  Para traerlo de vuelta: Servidor → Sesiones → Traer de vuelta"
	}
	return Lines{}.add(KindOK, fmt.Sprintf("✓ El trabajo sigue en %s (traspaso %s).", san(rec.Server), rec.ID)).
		add(KindInfo, "  Carpeta allí: "+san(rec.WorkDir),
			"  Para verlo: "+text.QuoteArgvSh(r.Attach), back)
}

// HandoffStatus dibuja los traspasos en marcha.
func HandoffStatus(ls []app.HandoffLine, now time.Time) Lines {
	if len(ls) == 0 {
		return info("No hay ningún traspaso en marcha.")
	}
	var out Lines
	for _, l := range ls {
		r := l.Record
		out = out.add(KindInfo, fmt.Sprintf("%s  %s en %s · %s · %s", r.ID, san(r.Project), san(r.Server), san(string(r.Tool)),
			HandoffLiveText(l, now)))
		if r.Kept {
			out = out.add(KindWarn, "  ! Ya lo trajiste, pero el servidor se quedó como estaba (carpeta y conversación "+
				"en claro): tráelo de vuelta otra vez para traer lo nuevo y limpiarlo.")
		}
		if l.Err != "" {
			out = out.add(KindWarn, "  ! No se pudo preguntar al servidor: "+san(l.Err))
			continue
		}
		out = out.add(KindInfo, "  Para verlo: "+text.QuoteArgvSh(l.Attach))
	}
	return out
}

// HandoffLiveText es el estado de un traspaso en pocas palabras: «en marcha
// desde hace 2 h · 5 archivos cambiados».
func HandoffLiveText(l app.HandoffLine, now time.Time) string {
	changes := text.Pluralf(l.Live.Changes, "%d archivo cambiado", "%d archivos cambiados")
	switch l.Live.State {
	case domain.HandoffRunning:
		return fmt.Sprintf("en marcha desde hace %s · %s", since(l.Record.StartedAt, now), changes)
	case domain.HandoffStopped:
		code := 0
		if l.Live.ExitCode != nil {
			code = *l.Live.ExitCode
		}
		return fmt.Sprintf("el agente terminó (código %d) · %s", code, changes)
	}
	return "sin sesión en el servidor · " + changes
}

func since(t, now time.Time) string {
	d := now.Sub(t).Round(time.Minute)
	if d < time.Hour {
		return fmt.Sprintf("%d min", int(d.Minutes()))
	}
	return fmt.Sprintf("%d h", int(d.Hours()))
}

// HandoffBackPreview dibuja lo que va a hacer `handoff back`.
func HandoffBackPreview(pv *app.HandoffBackPreview) Lines {
	return HandoffBackPreviewWith(pv, PlanOptions{})
}

// HandoffBackPreviewWith es HandoffBackPreview con opciones (NoCLIHints: sin
// nombrar las opciones de la CLI).
func HandoffBackPreviewWith(pv *app.HandoffBackPreview, o PlanOptions) Lines {
	r := pv.Record
	out := info(fmt.Sprintf("Traer de vuelta el trabajo de %s (traspaso %s):", san(pv.Server.Name), r.ID),
		fmt.Sprintf("  Se traen %s y la conversación «%s». Lo que cambiaste aquí se conserva; si los dos tocasteis lo "+
			"mismo, se marca para que elijas.", text.Pluralf(pv.Live.Changes, "%d cambio", "%d cambios"), text.Trunc(san(r.Title), 60)))
	if r.Kept {
		out = out.add(KindInfo, "  Ya lo trajiste antes: se trae lo que haya cambiado allí desde entonces.")
	}
	if pv.Stop {
		out = out.add(KindWarn, "! El agente sigue trabajando en "+san(pv.Server.Name)+": se cerrará cuando termine su "+
			"respuesta (cuando lleve un rato sin actividad), antes de traer nada. Hasta que confirmes, sigue trabajando.")
	}
	out = append(out, handoffMemoryLines(pv.Memory)...)
	switch {
	case pv.Clean && pv.KeepAuth:
		out = out.add(KindInfo, "  Después se borran del servidor la carpeta de trabajo y la conversación.")
		if r.KeepAuth {
			out = out.add(KindInfo, "  Dejar la llave allí ya lo aceptaste en la vuelta que se quedó a medias, y puede estar "+
				"ya instalada: se deja también ahora.")
		}
		return out.add(KindDanger, "! Tu llave de acceso se queda instalada en la cuenta "+san(r.RemoteAccount)+
			" del servidor (dura un año): quien entre en esa cuenta podrá usarla hasta que la quites allí.")
	case pv.Clean:
		return out.add(KindInfo, "  Después se borran del servidor la carpeta de trabajo, la conversación y la llave.")
	}
	return out.add(KindWarn, cliHint(o, "! El servidor se queda como está (--keep-remote): la carpeta de trabajo y la "+
		"conversación siguen allí en claro. «copysse handoff status» lo enseña y otro «copysse handoff back» trae lo "+
		"nuevo y lo limpia.", "! El servidor se queda como está: la carpeta de trabajo y la conversación siguen allí. "+
		"Tráelo de vuelta otra vez para limpiarlo."))
}

// handoffMemoryLines: lo nuevo que trae la memoria del proyecto (se pide
// aparte, como confirmación de peligro).
func handoffMemoryLines(m *app.HandoffMemory) Lines {
	if m == nil {
		return nil
	}
	var what []string
	if m.Lines > 0 {
		what = append(what, text.Pluralf(m.Lines, "%d línea nueva", "%d líneas nuevas"))
	}
	if len(m.Files) > 0 {
		what = append(what, text.Pluralf(len(m.Files), "%d archivo nuevo", "%d archivos nuevos")+" ("+
			text.Trunc(san(strings.Join(m.Files, ", ")), 160)+")")
	}
	return Lines{}.add(KindDanger, "! La memoria del proyecto cambió en el servidor: "+strings.Join(what, " y ")+
		". Se cargará en todas tus conversaciones de este proyecto aquí ("+san(m.Dir)+").")
}

// HandoffBackResult dibuja la vuelta.
func HandoffBackResult(r *app.HandoffBackResult) Lines {
	return HandoffBackResultWith(r, PlanOptions{})
}

// HandoffBackResultWith es HandoffBackResult con opciones (NoCLIHints: cómo
// quitar la llave o seguir con un traspaso que se quedó allí, sin órdenes
// de la CLI).
func HandoffBackResultWith(r *app.HandoffBackResult, o PlanOptions) Lines {
	m := r.Merge
	review := ""
	if m.Branch != "" {
		review = "; revísalos con " + handoffReview(m, o)
	}
	out := Lines{}.add(KindOK, fmt.Sprintf("✓ De vuelta: %s (sin commit%s).",
		text.Pluralf(m.Applied, "%d archivo", "%d archivos"), review))
	out = append(out, handoffHeldLines(m)...)
	if m.Branch != "" {
		out = out.add(KindInfo, "  Historia del servidor en la rama "+san(m.Branch)+"; lo de aquí antes de volver, en "+san(m.Backup))
	} else if m.Backup != "" {
		out = out.add(KindInfo, "  Lo que se reemplazó aquí está en "+san(m.Backup))
	}
	for _, c := range m.Conflicts {
		out = out.add(KindWarn, "! Conflicto: "+san(c))
	}
	switch r.Chat {
	case app.ChatForked:
		out = out.add(KindWarn, "! La conversación también cambió aquí: lo de aquí sigue entero como "+r.ForkID)
	case app.ChatReplaced, app.ChatInstalled:
		out = out.add(KindOK, "✓ Conversación traída.")
	}
	if o := r.Saved; o != nil {
		out = out.add(KindOK, fmt.Sprintf("✓ Guardada en el workspace %s (versión %d).", san(o.Space), o.Rev))
	}
	switch r.Memory {
	case domain.MemoryInstalled:
		out = out.add(KindWarn, "! Se trajo la memoria nueva del proyecto: revísala.")
	case domain.MemorySkipped:
		out = out.add(KindInfo, "  La memoria nueva del servidor no se trajo.")
	}
	out = append(out, handoffCleanLines(r, o)...)
	return append(out, HubWarnings(r.Warnings)...)
}

// handoffReview es la orden de git que enseña lo que escribió una vuelta
// git: `git diff --stat L W` (también los archivos nuevos, que `git diff L`
// no enseña); en la app, sin opciones, `git diff L W`. Sin W (una vuelta de
// una versión anterior), `git diff L`.
func handoffReview(m domain.MergeResult, o PlanOptions) string {
	before := san(strings.TrimPrefix(m.Backup, "refs/"))
	if m.Written == "" {
		return "git diff " + before
	}
	stat := "--stat "
	if o.NoCLIHints {
		stat = ""
	}
	return "git diff " + stat + before + " " + san(strings.TrimPrefix(m.Written, "refs/"))
}

// handoffHeldLines: lo que el servidor trajo y no se escribió aquí, y
// dónde está (handoffHeldWhere).
func handoffHeldLines(m domain.MergeResult) Lines {
	if len(m.Held) == 0 {
		return nil
	}
	return Lines{}.add(KindWarn, fmt.Sprintf("! No se escribieron aquí (ignorados aquí, .gitignore, con secretos, enlaces, "+
		"detrás de un enlace o submódulos; %s): %s", handoffHeldWhere(m), text.Trunc(san(strings.Join(m.Held, ", ")), 400)))
}

// handoffHeldWhere es dónde está lo retenido: con git, la rama de vuelta,
// salvo lo sensible que el servidor dejó sin commit (solo en
// refs/copysse/sensibles/<id>, para que un push o un merge de la rama no lo
// publique); con rsync, la carpeta de retenidos, que nadie borra por el
// usuario.
func handoffHeldWhere(m domain.MergeResult) string {
	switch {
	case m.Branch != "" && m.SensitiveRef != "":
		return "solo están en la rama " + san(m.Branch) + ", y los que suelen llevar secretos, solo en " + san(m.SensitiveRef)
	case m.Branch != "":
		return "solo están en la rama " + san(m.Branch)
	case m.HeldDir != "":
		return "los del servidor están en " + san(m.HeldDir) + "; bórrala cuando los hayas revisado"
	}
	return "el servidor los borró y aquí siguen como estaban"
}

// handoffCleanLines dice cómo quedó el servidor.
func handoffCleanLines(r *app.HandoffBackResult, o PlanOptions) Lines {
	keepAuth := r.Preview != nil && r.Preview.KeepAuth
	switch {
	case r.Cleaned && keepAuth:
		key := "! Tu llave sigue instalada en la cuenta " + san(r.Record.RemoteAccount) + " del servidor"
		return Lines{}.add(KindOK, "✓ Servidor limpio: sin carpeta de trabajo ni conversación.").
			add(KindWarn, cliHint(o, key+" (quítala con «copysse auth forget» allí).",
				key+": quien entre en esa cuenta puede usarla hasta que la quites de ella en el servidor."))
	case r.Cleaned:
		return Lines{}.add(KindOK, "✓ Servidor limpio: sin carpeta de trabajo, sin conversación y sin llave.")
	case r.Kept:
		return Lines{}.add(KindWarn, cliHint(o, "! El servidor se quedó como estaba: el traspaso sigue en «copysse handoff status».",
			"! El servidor se quedó como estaba: el trabajo sigue en Servidor → Sesiones; tráelo de vuelta otra vez para "+
				"traer lo nuevo y limpiarlo."))
	}
	return nil
}
