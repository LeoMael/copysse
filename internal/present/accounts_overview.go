package present

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// AccountsOverview dibuja `account list`: cuentas de una o de todas las
// herramientas con el email y el estado de inicio de sesión y su número de
// sesiones. Nunca muestra secretos.
func AccountsOverview(rows []app.OverviewRow) Lines {
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "HERRAMIENTA\tNOMBRE\tCOMANDO\tEMAIL\tCARPETA\tAUTH\tSESIONES")
	active, closed := false, false
	for _, r := range rows {
		closed = closed || r.SessionClosed()
		a := r.Account
		name := san(a.Name)
		if a.IsMain() {
			name += " *"
		}
		cmd := san(a.Launcher())
		if a.Active {
			cmd += ", " + san(string(a.Tool)) + " (activa)"
			active = true
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", san(string(a.Tool)), name, cmd, overviewEmail(r),
			Dash(a.Home), OverviewAuth(r), sessionCount(r.Sessions))
	}
	_ = tw.Flush()
	out := infoLines(splitLines(b.String())).add(KindInfo, "(* = cuenta principal)")
	if closed {
		out = out.add(KindInfo, "("+SessionClosedLabel+" = la sesión copiada se cerró en este equipo; vuelve a "+
			"copiarla: copysse auth export en el otro equipo y copysse auth import aquí)")
	}
	if active {
		out = out.add(KindInfo, "(activa = el comando de la herramienta a secas abre esa cuenta; se cambia con copysse account use)")
	}
	return out
}

func overviewEmail(r app.OverviewRow) string {
	if r.Status == nil || r.StatusErr != nil {
		return "-"
	}
	return Dash(EmailLabel(*r.Status))
}

// ViaTokenHint es lo que se añade al email de una cuenta que inicia sesión
// con el token de copysse cuando el email no sale de ese token.
const ViaTokenHint = "(vía llave de acceso)"

// EmailLabel es el email de un estado para mostrarlo (saneado; "" si no
// hay): con ViaTokenHint detrás si sale de la sesión guardada o del último
// conocido y no del token que usa la cuenta.
func EmailLabel(st domain.AuthStatus) string {
	if st.Email == "" {
		return ""
	}
	if EmailViaToken(st) {
		return san(st.Email) + " " + ViaTokenHint
	}
	return san(st.Email)
}

// EmailViaToken indica que el email de st no lo dio el token con el que la
// cuenta inicia sesión, sino la sesión guardada o el registro de cuentas.
func EmailViaToken(st domain.AuthStatus) bool {
	return st.Email != "" && (st.EmailSource == domain.EmailFromStored || st.EmailSource == domain.EmailFromRemembered)
}

// SessionClosedLabel es la etiqueta de AUTH de una cuenta cuya sesión
// copiada se cerró en este equipo (app.OverviewRow.SessionClosed).
const SessionClosedLabel = "sesión cerrada"

// OverviewAuth es la etiqueta de inicio de sesión de una fila del resumen de
// cuentas (CLI, TUI y escritorio): "sin carpeta" si una cuenta que no es la
// principal ya no tiene carpeta, SessionClosedLabel si su sesión copiada se
// cerró aquí y, si no, AuthLabel.
func OverviewAuth(r app.OverviewRow) string {
	if !r.HomeExists && !r.Account.IsMain() {
		return "sin carpeta"
	}
	if r.SessionClosed() {
		return SessionClosedLabel
	}
	return AuthLabel(r.Status, r.StatusErr)
}

func sessionCount(n int) string {
	if n < 0 {
		return "?"
	}
	return fmt.Sprint(n)
}
