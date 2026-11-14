package present

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// AccountsTable dibuja las cuentas de una herramienta.
func AccountsTable(accs []domain.Account) Lines {
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "CUENTA\tHERRAMIENTA\tCOMANDO\tMODO\tCARPETA")
	for _, a := range accs {
		name := san(a.Name)
		if a.IsMain() {
			name += " *"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", name, san(string(a.Tool)), san(a.Launcher()),
			Dash(string(a.AuthMode)), san(a.Home))
	}
	_ = tw.Flush()
	return infoLines(splitLines(b.String())).add(KindInfo, "(* = cuenta principal)")
}

// AccountPreview dibuja la creación o la retirada de una cuenta.
func AccountPreview(pv *app.AccountPreview) Lines {
	if pv == nil {
		return nil
	}
	var out Lines
	if pv.Action == app.AccountRemove {
		out = removeLines(pv)
	} else {
		out = addLines(pv)
	}
	return append(out, Warnings(pv.Warnings)...)
}

func addLines(pv *app.AccountPreview) Lines {
	a := pv.Account
	out := info(
		"Cuenta nueva: "+san(a.Name)+" ("+san(string(a.Tool))+")",
		"  carpeta: "+san(a.Home)+" (permisos 700)",
		"  comando: "+san(a.Launcher()),
	)
	p := pv.Provision
	if p != nil {
		for _, n := range p.Seeded {
			out = out.add(KindInfo, "  se crea: "+san(n))
		}
	}
	if p == nil || len(p.Items)+len(p.Missing) == 0 {
		return out.add(KindInfo, "  no se copia nada de otra cuenta", neverCopied)
	}
	if pv.From != nil {
		out = out.add(KindInfo, fmt.Sprintf("  se copia de la cuenta %s (%s):", san(pv.From.Name), san(pv.From.Home)))
	}
	for _, it := range p.Items {
		out = out.add(KindInfo, "    • "+san(it))
	}
	for _, it := range p.Missing {
		out = out.add(KindInfo, "    - "+san(it)+" (no existe en el origen: se omite)")
	}
	return out.add(KindInfo, neverCopied)
}

// neverCopied recuerda lo que nunca se copia al crear una cuenta.
const neverCopied = "  nunca se copian credenciales, tokens, proyectos, sesiones ni historial"

func removeLines(pv *app.AccountPreview) Lines {
	a := pv.Account
	out := info("Quitar la cuenta " + san(a.Name) + " de " + san(string(a.Tool)) + ":")
	if pv.Logout {
		out = out.add(KindInfo, "  • se cierra la sesión de la herramienta en esa cuenta")
	}
	if pv.HomeExists {
		out = out.add(KindInfo, "  • "+san(a.Home)+" se mueve a la carpeta de respaldos de copysse (no se borra)")
	}
	if pv.HasToken {
		out = out.add(KindInfo, "  • se borra el token guardado")
	}
	if pv.Registered {
		return out.add(KindInfo, "  • se quita del registro y la función "+san(a.Launcher())+" deja de existir")
	}
	return out.add(KindInfo, "  (no estaba registrada en copysse)")
}

// AddAccountResult dibuja la cuenta creada y los siguientes pasos.
func AddAccountResult(r *app.AddAccountResult) Lines {
	if r == nil || r.Preview == nil {
		return nil
	}
	a := r.Preview.Account
	out := info("").add(KindOK, "Creada "+san(a.Home)).add(KindInfo, fmt.Sprintf("Cuenta %s: se abre con `%s`.", san(a.Name), san(a.Launcher())))
	out = append(out, provisionStats(r)...)
	if len(r.ShellFiles) > 0 {
		out = out.add(KindInfo, "Funciones de shell actualizadas: "+sanJoin(r.ShellFiles))
	}
	out = out.add(KindInfo, "", "Siguientes pasos:")
	if r.Access != nil {
		out = append(out, accessLine(r.Access, "  1. "))
	} else {
		out = out.add(KindInfo, "  1. Una sola vez, para cargar las funciones en tu shell:",
			"       copysse shell-init --install   (y abre una terminal nueva)")
	}
	out = append(out, loginStep(r.LoginGuide, a)...)
	return out.add(KindInfo, "",
		"Esta cuenta no ve las sesiones ni la memoria de las otras. Para llevar una sesión:",
		"  copysse session export ... && copysse session import ARCHIVO"+accountCLIFlags(a))
}

// AddAccountFailure explica dónde quedó la carpeta nueva si la copia de la
// configuración falló (nil si se borró o no hubo fallo).
func AddAccountFailure(r *app.AddAccountResult) Lines {
	if r == nil || r.Discarded == "" {
		return nil
	}
	return Lines{{KindWarn, "La carpeta a medias de la cuenta se movió a " + san(r.Discarded)}}
}

// provisionStats cuenta las rutas reescritas al copiar la configuración.
func provisionStats(r *app.AddAccountResult) Lines {
	if r.Install == nil || r.Install.Stats.Changed == 0 {
		return nil
	}
	return info(fmt.Sprintf("  rutas reescritas en la configuración copiada: %d", r.Install.Stats.Changed))
}

func loginStep(guide string, a domain.Account) Lines {
	if guide == "" {
		return info("  2. Inicia sesión en la cuenta nueva con `" + san(a.Launcher()) + "`.")
	}
	out := info("  2. Inicia sesión en la cuenta nueva:")
	for _, l := range splitLines(guide) {
		out = out.add(KindInfo, "     "+san(l))
	}
	return out
}

// RemoveAccountResult dibuja lo que se hizo al quitar una cuenta.
func RemoveAccountResult(r *app.RemoveAccountResult) Lines {
	if r == nil || r.Preview == nil {
		return nil
	}
	a := r.Preview.Account
	var out Lines
	if r.LoggedOut {
		out = out.add(KindOK, "  sesión cerrada")
	}
	if r.BackupDir != "" {
		out = out.add(KindOK, "  "+san(a.Home)+" movida a "+san(r.BackupDir))
	}
	if r.TokenDeleted {
		out = out.add(KindOK, "  token borrado")
	}
	if len(r.ShellFiles) > 0 {
		out = out.add(KindInfo, "  funciones de shell actualizadas: "+sanJoin(r.ShellFiles))
	}
	out = append(out, Warnings(r.Warnings)...)
	return out.add(KindInfo, "", fmt.Sprintf("En las terminales ya abiertas la función %s sigue definida hasta que las cierres.",
		san(a.Launcher())))
}

// UseHint dice cómo abrir la herramienta con la cuenta y, si se cambió la
// cuenta activa, qué abre ahora el comando de la herramienta a secas.
func UseHint(r *app.UseResult) Lines {
	if r == nil {
		return nil
	}
	out := switchLines(r)
	out = out.add(KindInfo, "Para usar la cuenta "+san(r.Account.Name)+": "+san(r.Launcher))
	if !r.ShellReady && !r.Account.IsMain() {
		out = out.add(KindWarn, "  (la función aún no se carga en tu shell: copysse shell-init --install)")
	}
	if r.EnvVar == "" || r.Home == "" {
		return out
	}
	line := "export " + r.EnvVar + "=" + text.QuoteSh(r.Home)
	if r.Shell.IsPowerShell() {
		line = "$env:" + r.EnvVar + " = " + text.QuotePS(r.Home)
	}
	return out.add(KindInfo, "O, solo en esta terminal:", "  "+san(line))
}

// switchLines explica el cambio de cuenta activa y cómo recargar el shell.
func switchLines(r *app.UseResult) Lines {
	if !r.Switched {
		return nil
	}
	cmd := san(r.ToolCmd)
	var out Lines
	if r.Account.Active {
		out = out.add(KindOK, "`"+cmd+"` a secas abre ahora la cuenta "+san(r.Account.Name)+
			" (vuelve a la principal con: copysse account use default"+toolFlag(r.Account.Tool)+").")
	} else {
		out = out.add(KindOK, "`"+cmd+"` a secas vuelve a abrir la cuenta principal.")
	}
	if len(r.ShellFiles) > 0 {
		out = out.add(KindInfo, "Funciones de shell actualizadas: "+sanJoin(r.ShellFiles))
	}
	reload := "Recarga el shell para verlo en esta terminal: exec $SHELL (o abre una terminal nueva)."
	if r.Shell.IsPowerShell() {
		reload = "Recarga el perfil para verlo en esta terminal: . $PROFILE (o abre una terminal nueva)."
	}
	if !r.ShellReady {
		reload = "Las funciones aún no se cargan en tu shell: copysse shell-init --install (y abre una terminal nueva)."
	}
	return out.add(KindInfo, reload, "")
}

// CredentialsTable dibuja las credenciales nativas de una cuenta (sin secretos).
func CredentialsTable(l *app.CredentialList) Lines {
	if l == nil {
		return nil
	}
	if len(l.Credentials) == 0 {
		return info("La cuenta " + san(l.Account.Name) + " no tiene credenciales guardadas.")
	}
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "PROVEEDOR\tID\tNOMBRE\tMÉTODO\tACTIVA")
	for _, c := range l.Credentials {
		active := ""
		if c.Active {
			active = "*"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", san(c.Provider), san(c.ID), Dash(c.Label),
			Dash(c.Method), active)
	}
	_ = tw.Flush()
	return append(info("Credenciales de la cuenta "+san(l.Account.Name)+":"), infoLines(splitLines(b.String()))...)
}

// CredentialDone confirma un cambio en una credencial nativa ("Activada",
// "Sesión cerrada en"…).
func CredentialDone(what, provider, id string) Lines {
	return Lines{{KindOK, what + " " + san(provider) + "/" + san(id) + "."}}
}
