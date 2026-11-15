package present

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// AuthStatusTable dibuja el estado de autenticación de una o varias cuentas.
func AuthStatusTable(rows []app.AccountAuth) Lines { return AuthStatusTableWith(rows, PlanOptions{}) }

// AuthStatusTableWith es AuthStatusTable con opciones (estilo de las pistas).
func AuthStatusTableWith(rows []app.AccountAuth, o PlanOptions) Lines {
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "CUENTA\tCOMANDO\tMODO\tTOKEN\tESTADO\tCARPETA")
	var errs Lines
	for _, r := range rows {
		a := r.Account
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", san(a.Name), san(a.Launcher()), Dash(string(a.AuthMode)),
			yesNo(r.Status.HasToken), AuthLabel(&r.Status, r.Err), san(a.Home))
		if r.Err != nil {
			errs = errs.add(KindWarn, fmt.Sprintf("Aviso: no se pudo verificar %s: %s", san(a.Name), san(r.Err.Error())))
		}
	}
	_ = tw.Flush()
	out := infoLines(splitLines(b.String()))
	if len(errs) > 0 {
		out = append(out.add(KindInfo, ""), errs...)
	}
	if ws := statusWarnings(rows); len(ws) > 0 {
		out = append(out.add(KindInfo, ""), Warnings(ws)...)
	}
	return append(out, formatOnlyNote(rows, o.Hints)...)
}

// formatOnlyNote avisa de que las cuentas con llave solo se comprobaron por
// su forma (sin el servidor) y de cómo comprobarlas de verdad.
func formatOnlyNote(rows []app.AccountAuth, s HintStyle) Lines {
	how := "añade --live."
	if s == HintDesktop {
		how = uiLiveCheck + "."
	}
	for _, r := range rows {
		if r.Err == nil && r.Status.FormatOnly {
			return info("", "Cuentas con llave de acceso: se acepta el formato; no se comprobó contra el servidor.",
				"Para comprobarlo de verdad (gasta un poco de tu cuota): "+how)
		}
	}
	return nil
}

// statusWarnings junta los avisos de entorno de todas las filas, sin repetir.
func statusWarnings(rows []app.AccountAuth) []domain.Warning {
	seen := map[string]bool{}
	var out []domain.Warning
	for _, r := range rows {
		for _, w := range r.Status.Warnings {
			if !seen[w.Text] {
				seen[w.Text] = true
				out = append(out, w)
			}
		}
	}
	return out
}

// receivedLine es «Credenciales recibidas …» o «Token recibido …», con la
// concordancia de cada modo.
func receivedLine(m domain.AuthMode) (received, created string) {
	if m == domain.AuthCreds {
		return "Credenciales recibidas", "creadas"
	}
	return "Token recibido", "creado"
}

// installedLine es «Credenciales instaladas» o «Token instalado».
func installedLine(m domain.AuthMode) string {
	if m == domain.AuthCreds {
		return "Credenciales instaladas"
	}
	return "Token instalado"
}

// DescribeMode nombra el secreto que viaja en cada modo (creds es «Copiar
// mi sesión»).
func DescribeMode(m domain.AuthMode) string {
	if m == domain.AuthCreds {
		return "tu sesión (Copiar mi sesión)"
	}
	return "el token"
}

// AuthPreview dibuja una exportación, un envío o una instalación de secreto.
func AuthPreview(pv *app.AuthPreview) Lines {
	if pv == nil {
		return nil
	}
	var out Lines
	switch pv.Action {
	case app.AuthExportFile:
		out = authExportLines(pv)
	case app.AuthSend:
		out = authSendLines(pv)
	default:
		out = authInstallLines(pv)
	}
	// Los avisos de cada modo (sesión compartida, llave…) los da
	// el adaptador: cada herramienta sabe qué es verdad para ella.
	return append(out, Warnings(uniqueWarnings(pv.Warnings))...)
}

// uniqueWarnings quita los avisos repetidos (mismo código y texto) y deja
// uno solo por código para los que explican lo mismo con otras palabras
// (WarnCredsShared).
func uniqueWarnings(ws []domain.Warning) []domain.Warning {
	seen := map[domain.Warning]bool{}
	codes := map[string]bool{}
	out := make([]domain.Warning, 0, len(ws))
	for _, w := range ws {
		if seen[w] || (w.Code == domain.WarnCredsShared && codes[w.Code]) {
			continue
		}
		seen[w], codes[w.Code] = true, true
		out = append(out, w)
	}
	return out
}

func authExportLines(pv *app.AuthPreview) Lines {
	return info(
		fmt.Sprintf("Exportar %s de la cuenta %s a %s (cifrado con age y frase de paso).",
			DescribeMode(pv.Payload.Mode), san(pv.Account.Name), san(pv.Dest)),
		"").add(KindDanger,
		"Ojo: este archivo equivale a una contraseña.",
		"  • Nunca lo subas a git ni lo mandes por chat o correo.",
		"  • Pasa la frase de paso por otro canal (o díctala).",
		"  • Bórralo del USB en cuanto lo importes.")
}

func authSendLines(pv *app.AuthPreview) Lines {
	host, remote := "", ""
	if pv.Remote != nil {
		host, remote = pv.Remote.Host, pv.Remote.Account
	}
	return info(
		fmt.Sprintf("Enviar %s de la cuenta %s a %s (cuenta %s allí).",
			DescribeMode(pv.Payload.Mode), san(pv.Account.Name), san(host), san(remote)),
		"Se ejecutará: "+san(pv.Command),
		"El secreto viaja cifrado por ssh, por la entrada estándar: no aparece en la línea de comandos ni en archivos temporales.",
	)
}

func authInstallLines(pv *app.AuthPreview) Lines {
	src := san(pv.Payload.SourceHost)
	if src == "" {
		src = "equipo desconocido"
	}
	received, created := receivedLine(pv.Payload.Mode)
	out := info(fmt.Sprintf("%s de la cuenta %s en %s (%s %s).", received,
		san(pv.Payload.Account), src, created, pv.Payload.CreatedAt.Local().Format("2006-01-02 15:04")))
	if pv.Payload.Email != "" {
		out = out.add(KindInfo, "Cuenta que traes: "+san(pv.Payload.Email))
	}
	return append(out, authDestLines(pv)...)
}

// AuthExportResult dibuja el archivo cifrado recién escrito o el envío hecho.
func AuthExportResult(r *app.AuthExportResult) Lines { return AuthExportResultWith(r, PlanOptions{}) }

// AuthExportResultWith es AuthExportResult con opciones (estilo de las pistas).
func AuthExportResultWith(r *app.AuthExportResult, o PlanOptions) Lines {
	if r == nil || r.Preview == nil {
		return nil
	}
	if r.Preview.Action == app.AuthSend && r.Preview.Remote != nil {
		return info("").add(KindOK, "Enviado a "+san(r.Preview.Remote.Host)+".")
	}
	next := "En el otro equipo: copysse auth import " + san(r.Path) + accountFlag(r.Preview.Account)
	if o.Hints == HintDesktop {
		next = "En el otro equipo: abre copysse, ve a " + uiReceive + " y elige este archivo."
	}
	return Lines{{KindOK, "Listo: " + san(r.Path) + " (permisos 600)."}, {KindInfo, next}}
}

// AuthInstallResult dibuja lo que se escribió al instalar un secreto (y la
// cuenta nueva, si se creó una para instalarlo).
func AuthInstallResult(r *app.AuthInstallResult) Lines {
	return AuthInstallResultWith(r, PlanOptions{})
}

// AuthInstallResultWith es AuthInstallResult con opciones (estilo de las pistas).
func AuthInstallResultWith(r *app.AuthInstallResult, o PlanOptions) Lines {
	if r == nil {
		return nil
	}
	created := newAccountLines(r.NewAccount)
	if r.Result == nil {
		return created
	}
	out := append(created, Line{KindOK, installedLine(r.Result.Mode) + " en la cuenta " + san(r.Preview.Account.Name) + "."})
	for _, w := range r.Result.Written {
		out = out.add(KindInfo, "  escrito: "+san(w)+" (permisos 600)")
	}
	if r.Result.Backup != "" && r.Result.Mode != domain.AuthToken {
		out = out.add(KindWarn, "Aviso: ya había un secreto; el anterior quedó en "+san(r.Result.Backup)+
			" (permisos 600; bórralo cuando ya no lo necesites).")
	}
	if len(r.ShellFiles) > 0 {
		out = out.add(KindInfo, "Funciones de shell actualizadas: "+sanJoin(r.ShellFiles))
	}
	if r.TokenBackup != "" {
		out = out.add(KindOK, "Llave guardada olvidada (copia en "+san(r.TokenBackup)+"): la cuenta usará las credenciales.")
	}
	out = append(out, Warnings(uniqueWarnings(r.Result.Warnings))...)
	if st := r.Status; st != nil && st.Verified && st.LoggedIn {
		out = append(out, verifiedLines(r, st, o.Hints)...)
	}
	out = append(out, bareLines(r)...)
	out = append(out, userEnvLines(r)...)
	out = append(out, accessLines(r)...)
	return append(out, useNewAccount(r)...)
}

// verifiedLines dicen qué se comprobó tras instalar. Si la herramienta solo
// miró la forma de la llave (FormatOnly), nunca dicen "verificado".
func verifiedLines(r *app.AuthInstallResult, st *domain.AuthStatus, s HintStyle) Lines {
	what := san(firstNonEmpty(st.Detail, st.Method))
	if st.FormatOnly {
		where := ""
		if r.Bare != nil {
			where = " (solo desde una terminal con copysse activado)"
		}
		return Lines{{KindOK, FormatOnlyText(r.ToolName) + where + " (" + what + ")."},
			liveHint(r.Preview.Account, s)}
	}
	how := "Verificado: la sesión funciona ("
	if r.Bare != nil {
		how = "Verificado con la llave (solo desde una terminal con copysse activado): la sesión funciona ("
	}
	return Lines{{KindOK, how + what + ")."}}
}

// FormatOnlyText es lo que se puede decir de una sesión que la herramienta
// solo comprobó por su forma.
func FormatOnlyText(toolName string) string {
	if toolName == "" {
		toolName = "La herramienta"
	}
	return san(toolName) + " acepta el formato; no se comprobó contra el servidor"
}

// LiveHint dice cómo comprobar la sesión de verdad.
func LiveHint(acc domain.Account) Line { return liveHint(acc, HintCLI) }

func liveHint(acc domain.Account, s HintStyle) Line {
	if s == HintDesktop {
		return Line{KindInfo, "Para comprobarla de verdad (gasta un poco de tu cuota): " + uiLiveCheck + "."}
	}
	return Line{KindInfo, "Para comprobarla de verdad (gasta un poco de tu cuota): copysse auth status --live" +
		accountCLIFlags(acc)}
}

func yesNo(b bool) string {
	if b {
		return "sí"
	}
	return "no"
}
