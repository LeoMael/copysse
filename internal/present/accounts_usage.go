package present

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"text/tabwriter"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// AccountsUsage dibuja `account usage`: lo que le queda a cada cuenta en
// cada límite y cuándo se renueva, según lo último que apuntó la herramienta.
func AccountsUsage(rows []app.UsageRow, now time.Time) Lines {
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "HERRAMIENTA\tNOMBRE\tCOMANDO\tLÍMITES\tAPUNTADO")
	for _, r := range rows {
		a := r.Account
		name := san(a.Name)
		if a.IsMain() {
			name += " *"
		}
		limits, read := usageCells(r, now)
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", san(string(a.Tool)), name, san(a.Launcher()), limits, read)
	}
	_ = tw.Flush()
	out := infoLines(splitLines(b.String())).add(KindInfo, "(* = cuenta principal. Es lo que apuntó la herramienta la "+
		"última vez que habló con su servidor: se pone al día al usar la cuenta o, para saber lo real, con --live)")
	for _, r := range rows {
		if r.Live && r.Usage != nil {
			return out.add(KindInfo, "(ahora = preguntado en vivo a la herramienta: sin gastar turnos ni dejar nada en la cuenta)")
		}
	}
	return out
}

func usageCells(r app.UsageRow, now time.Time) (limits, read string) {
	switch {
	case !r.Supported && !r.Live:
		return "no lo apunta en disco", "-"
	case r.Err != nil && r.Live:
		return "no se pudo preguntar: " + san(innerErr(r.Err).Error()), "-"
	case r.Err != nil:
		return "no se pudo leer", "-"
	case r.Usage == nil && r.Live:
		return "se pregunta en vivo: copysse account usage --live", "-"
	case r.Usage == nil:
		return "sin dato todavía", "-"
	}
	parts := make([]string, 0, len(r.Usage.Windows))
	for _, w := range r.Usage.Windows {
		parts = append(parts, UsageWindowLabel(w)+": "+UsageLeftText(w, now))
	}
	read = "-"
	switch {
	case r.Live:
		read = "ahora"
	case !r.Usage.ReadAt.IsZero():
		read = "hace " + sinceLong(r.Usage.ReadAt, now)
	}
	return strings.Join(parts, " · "), read
}

// UsageWindowLabel es el nombre de un límite: «5 h», «semana» o «semana (Opus)».
func UsageWindowLabel(w domain.UsageWindow) string {
	label := "límite"
	switch {
	case w.Kind == domain.UsageFiveHours:
		label = "5 h"
	case w.Kind == domain.UsageWeek:
		label = "semana"
	case w.Minutes > 0:
		label = fmt.Sprintf("%d min", w.Minutes)
	}
	if w.Scope != "" {
		label += " (" + san(w.Scope) + ")"
	}
	return label
}

// UsageLeftText es lo que queda de un límite y cuándo se renueva:
// «queda 52 %, se renueva el lun 15 a las 22:59» o «se renovó».
func UsageLeftText(w domain.UsageWindow, now time.Time) string {
	if w.Renewed(now) {
		return "se renovó"
	}
	out := fmt.Sprintf("queda %d %%", int(math.Floor(w.LeftPercent())))
	if !w.ResetsAt.IsZero() {
		out += ", se renueva " + resetWhen(w.ResetsAt, now)
	}
	return out
}

var weekdays = [...]string{"dom", "lun", "mar", "mié", "jue", "vie", "sáb"}

// resetWhen es «a las 18:29» si es hoy y «el lun 15 a las 22:59» si no.
func resetWhen(at, now time.Time) string {
	at, now = at.Local(), now.Local()
	hm := at.Format("15:04")
	if at.YearDay() == now.YearDay() && at.Year() == now.Year() {
		return "a las " + hm
	}
	return fmt.Sprintf("el %s %d a las %s", weekdays[at.Weekday()], at.Day(), hm)
}

// sinceLong es «3 min», «5 h» o «2 días».
func sinceLong(t, now time.Time) string {
	if d := now.Sub(t); d >= 48*time.Hour {
		return fmt.Sprintf("%d días", int(d.Hours()/24))
	}
	if now.Before(t) {
		return "0 min"
	}
	return since(t, now)
}

// innerErr es el error sin el contexto «lo que queda en NOMBRE» (ya está en la fila).
func innerErr(err error) error {
	if in := errors.Unwrap(err); in != nil {
		return in
	}
	return err
}
