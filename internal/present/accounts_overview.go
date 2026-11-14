package present

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"copysse/internal/app"
)

// AccountsOverview dibuja `account list`: cuentas de una o de todas las
// herramientas con el email y el estado de inicio de sesión y su número de
// sesiones. Nunca muestra secretos.
func AccountsOverview(rows []app.OverviewRow) Lines {
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "HERRAMIENTA\tNOMBRE\tCOMANDO\tEMAIL\tCARPETA\tAUTH\tSESIONES")
	active := false
	for _, r := range rows {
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
	if active {
		out = out.add(KindInfo, "(activa = el comando de la herramienta a secas abre esa cuenta; se cambia con copysse account use)")
	}
	return out
}

func overviewEmail(r app.OverviewRow) string {
	if r.Status == nil || r.StatusErr != nil {
		return "-"
	}
	return Dash(r.Status.Email)
}

// OverviewAuth es la etiqueta de inicio de sesión de una fila del resumen de
// cuentas (CLI, TUI y escritorio): "sin carpeta" si una cuenta que no es la
// principal ya no tiene carpeta y, si no, AuthLabel.
func OverviewAuth(r app.OverviewRow) string {
	if !r.HomeExists && !r.Account.IsMain() {
		return "sin carpeta"
	}
	return AuthLabel(r.Status, r.StatusErr)
}

func sessionCount(n int) string {
	if n < 0 {
		return "?"
	}
	return fmt.Sprint(n)
}
