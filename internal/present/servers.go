package present

import (
	"fmt"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// teamKeyStays es lo que queda al salir de un grupo: la llave ssh en el
// servidor, que solo quita quien lo administra.
const teamKeyStays = "Tu llave ssh sigue en el servidor del grupo hasta que quien lo administra la quite: pídeselo."

// ServerAddResult dibuja `server add`. El servidor de un grupo no tiene
// espacio personal: se dice el grupo y cómo unirse (la app no usa este
// texto para un grupo: se une en la misma operación).
func ServerAddResult(r *app.ServerAddResult) Lines {
	if t := r.Server.Team; t != "" {
		return Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ Registrado el servidor del grupo %s: %s (%s).", san(t),
			san(r.Server.Name), san(r.Server.Target))},
			{Kind: KindInfo, Text: fmt.Sprintf("Únete con «copysse team join %s --accept %s» (te pedirá la frase del grupo).",
				san(t), domain.ConfirmTeamShare)}}
	}
	what := "Conectado a tu espacio en"
	if r.Created {
		what = "Creado tu espacio en"
	}
	out := Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ %s %s (%s).", what, san(r.Server.Name), san(r.Server.Target))}}
	if r.Created {
		out = out.add(KindInfo, "La frase de paso no se guarda: la necesitarás en cada equipo nuevo.")
	}
	return out
}

// ServerList dibuja `server ls`.
func ServerList(list []app.ServerEntry) Lines {
	if len(list) == 0 {
		return info("No hay servidores. Conecta uno con «copysse server add NOMBRE usuario@host» (un usuario que " +
			"ya tienes) o con «copysse server setup ADMIN@HOST» (crea uno dedicado; pide administrador).")
	}
	var out Lines
	for _, e := range list {
		def := ""
		if e.Server.Default {
			def = " (por defecto)"
		}
		if e.Server.Team != "" {
			def = " (grupo " + san(e.Server.Team) + ")"
		}
		out = out.add(KindInfo, fmt.Sprintf("%s%s  %s  %s  espacios: %s", san(e.Server.Name), def, san(e.Server.Target),
			san(e.Server.Hub()), Dash(strings.Join(e.Spaces, ", "))))
	}
	return out
}

// ServerRemoveResult dibuja `server rm`.
func ServerRemoveResult(r *app.ServerRemoveResult) Lines {
	if r.Team != "" {
		return Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ Saliste del grupo %s en este equipo: %s olvidado (%s).", san(r.Team),
			san(r.Name), text.Pluralf(r.KeysFound, "%d llave borrada", "%d llaves borradas"))},
			{Kind: KindInfo, Text: teamKeyStays}}
	}
	out := Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ Servidor %s quitado de este equipo (%s).", san(r.Name),
		text.Pluralf(r.KeysFound, "%d llave borrada", "%d llaves borradas"))}}
	if r.Purged {
		out = out.add(KindOK, "✓ Almacén borrado del servidor.")
	}
	return out
}

// ServerChecks dibuja `server check` (las de peligro, destacadas).
func ServerChecks(r *app.ServerCheckResult) Lines {
	var out Lines
	for _, c := range r.Checks {
		k := doctorKinds[c.Level]
		if c.Danger {
			k = KindDanger
		}
		out = append(out, Check(k, c.Msg))
		if d := c.TerminalDetail(); d != "" && c.Level != app.CheckOK {
			out = out.add(KindInfo, "    "+san(d))
		}
	}
	if r.Fixed {
		out = out.add(KindOK, "✓ Permisos del almacén corregidos.")
	}
	if r.Installed != "" {
		out = out.add(KindOK, "✓ copysse subido al servidor: "+san(r.Installed))
	}
	return out
}

// ServerPreview dibuja lo que se hará con el servidor.
func ServerPreview(pv *app.ServerPreview) Lines {
	if pv.Checks != nil {
		return ServerChecks(&app.ServerCheckResult{Checks: pv.Checks})
	}
	if t := pv.Server.Team; t != "" {
		return info(fmt.Sprintf("Saldrás del grupo %s en este equipo: se olvida su servidor %s (%s) y se borran la llave "+
			"del grupo y tu consentimiento.", san(t), san(pv.Server.Name), san(pv.Server.Target)),
			"  Las conversaciones que ya trajiste del grupo se quedan en este equipo.", "  "+teamKeyStays)
	}
	out := info(fmt.Sprintf("Se olvidará %s (%s) en este equipo: su registro y las llaves de sus espacios.",
		san(pv.Server.Name), san(pv.Server.Target)))
	if pv.Purge {
		out = out.add(KindDanger, fmt.Sprintf("Y se BORRARÁ %s del servidor, con todo lo que hay dentro.", san(pv.Server.Hub())))
	}
	return out
}

// ServerSetupPreview dibuja lo que hará `server setup` como root.
func ServerSetupPreview(pv *app.ServerSetupPreview) Lines {
	if pv.Team != "" {
		return teamSetupPreview(pv)
	}
	out := info(fmt.Sprintf("Preparar %s para copysse, conectando una vez como %s:", san(pv.Target), san(pv.Admin)),
		fmt.Sprintf("  • crear (o revisar) el usuario %s: sin contraseña, sin sudo, carpeta 0700", san(pv.User)),
		"  • poner tu llave ssh en ~/.ssh/authorized_keys (0600) y crear el almacén (0700)",
		"  • activar «loginctl enable-linger» si el sistema lo tiene")
	if pv.CreateKey {
		out = out.add(KindInfo, "  • antes, crear en este equipo la llave dedicada ~/.ssh/copysse_ed25519")
	} else if pv.Key != nil {
		out = out.add(KindInfo, "  • llave de este equipo: "+san(pv.Key.Path))
	}
	if pv.Sudo == app.SudoPassword {
		out = out.add(KindInfo, "  La contraseña de sudo se pide aquí y viaja por la entrada de ssh: nunca en la línea de órdenes.")
	}
	return out.add(KindDanger, "Orden como root: "+san(pv.Command))
}

// ServerSetupResult dibuja el resumen de `server setup`.
func ServerSetupResult(r *app.ServerSetupResult) Lines {
	return ServerSetupResultWith(r, PlanOptions{})
}

// ServerSetupResultWith es ServerSetupResult con opciones (NoCLIHints: en
// un grupo, los pasos siguientes sin órdenes de la CLI).
func ServerSetupResultWith(r *app.ServerSetupResult, o PlanOptions) Lines {
	if r.Preview != nil && r.Preview.Team != "" && r.Facts != nil {
		return append(keyCreatedLines(r), teamSetupResult(r, o)...)
	}
	out := keyCreatedLines(r)
	if f := r.Facts; f != nil {
		out = out.add(KindOK, setupUserLine(r.Preview.User, f))
		if f.KeyAdded {
			out = out.add(KindOK, "✓ Llave añadida a authorized_keys")
		} else {
			out = out.add(KindOK, "✓ La llave ya estaba en authorized_keys")
		}
	}
	out = append(out, Warnings(r.Warnings)...)
	switch {
	case r.Registered != nil:
		out = append(out, ServerAddResult(r.Registered)...)
	case r.Existing:
		out = out.add(KindOK, fmt.Sprintf("✓ %s ya estaba registrado con %s.", san(r.Server.Name), san(r.Server.Target)))
	}
	return out.add(KindInfo, fmt.Sprintf("Desde ahora copysse entra como %s; nunca como el administrador.", san(r.Server.Target)))
}

func keyCreatedLines(r *app.ServerSetupResult) Lines {
	if r.KeyCreated {
		return Lines{{Kind: KindOK, Text: "✓ Llave creada: " + san(r.Key.Path)}}
	}
	return nil
}

func setupUserLine(user string, f *app.ProvisionFacts) string {
	if f.Created {
		return fmt.Sprintf("✓ Usuario %s creado (%s, carpeta %s)", san(user), san(f.Shell), san(f.Home))
	}
	return fmt.Sprintf("✓ Usuario %s ya existía: permisos y llave revisados", san(user))
}

// HubAccountPreview dibuja una entrega de cuenta antes de confirmarla.
func HubAccountPreview(pv *app.HubAccountPreview) Lines {
	d := pv.Delivery
	if pv.Action == app.AuthHubRemove {
		return info("Servidor "+san(pv.Server.Name)+", se borra la entrega de cuenta:", deliveryLine(app.DeliveryLine{Delivery: *d}))
	}
	var out Lines
	if pv.Action == app.AuthHubPush {
		out = info(fmt.Sprintf("Dejar la sesión de %s (cuenta %s, %s) en %s.", pv.Payload.Tool, san(pv.Account.Name),
			DescribeMode(pv.Payload.Mode), san(pv.Server.Name)))
	} else {
		out = info(fmt.Sprintf("Instalar la sesión de %s que dejó %s (cuenta %s, %s).", d.Tool, san(d.From.Label()),
			san(d.Account), DescribeMode(d.Mode)))
	}
	if d != nil && d.NoPassphrase() {
		out = out.add(KindDanger, "  Va SIN frase de entrega: cifrada solo con la llave del espacio.")
	} else {
		out = out.add(KindInfo, "  Va cifrada dos veces: con la llave del espacio y con una frase de entrega que no se guarda.")
	}
	if d != nil {
		use := "se borra del servidor en cuanto se instale en otro equipo"
		if d.Keep {
			use = "NO se borra al instalarla (--keep): vale para varios equipos"
		}
		out = out.add(KindInfo, fmt.Sprintf("  Caduca el %s; %s.", d.ExpiresAt.Local().Format("2006-01-02 15:04"), use))
	}
	return append(out, Warnings(pv.Warnings)...)
}

// AccountPushResult dibuja `push --account`.
func AccountPushResult(r *app.AccountPushResult) Lines {
	how := ": copysse pull --account (te pedirá la misma frase de entrega)"
	if r.Delivery.NoPassphrase() {
		how = ", instálala sin frase con copysse v0.4.0 o posterior (copysse pull --account --no-delivery-passphrase --delivery " +
			san(r.Delivery.ID) + ")"
	}
	return Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ Sesión de %s guardada en %s (entrega %s, caduca en %s).",
		r.Delivery.Tool, san(r.Server), r.Delivery.ID, time.Until(r.Delivery.ExpiresAt).Round(time.Minute))},
		{Kind: KindInfo, Text: "En el otro equipo" + how + "."}}
}

// AccountPullResult dibuja `pull --account`.
func AccountPullResult(r *app.AccountPullResult) Lines {
	out := AuthInstallResult(r.Install)
	if r.Delivery.Keep {
		return out.add(KindInfo, "La entrega sigue en el servidor (--keep) hasta que caduque.")
	}
	return out.add(KindOK, "✓ La entrega se borró del servidor.")
}

// Deliveries dibuja `server ls --accounts`.
func Deliveries(server string, list []app.DeliveryLine) Lines {
	if len(list) == 0 {
		return info("No hay entregas de cuenta en " + san(server) + ".")
	}
	out := info("Entregas de cuenta en " + san(server) + ":")
	for _, l := range list {
		out = out.add(KindInfo, deliveryLine(l))
	}
	return out
}

// deliveryLine es una entrega del registro.
func deliveryLine(l app.DeliveryLine) string {
	d := l.Delivery
	line := fmt.Sprintf("  %s  %s/%s  de %s  %s  %s", san(d.ID), d.Tool, san(d.Account), san(d.From.Label()), when(d.CreatedAt),
		deliveryState(l.State))
	if d.NoPassphrase() {
		line += " · sin frase de entrega"
	}
	for _, u := range d.Uses {
		line += fmt.Sprintf(" · usada por %s el %s", san(u.By.Label()), when(u.At))
	}
	return line
}

// AccountRemoveResult dibuja `server account rm`.
func AccountRemoveResult(r *app.AccountRemoveResult) Lines {
	if r.DryRun {
		return info("(simulación: no se borró nada)")
	}
	return Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ Borrada de %s la entrega %s.", san(r.Server), san(r.Delivery.Delivery.ID))}}
}

func deliveryState(s string) string {
	switch s {
	case domain.DeliveryPending:
		return "pendiente"
	case domain.DeliveryConsumed:
		return "usada"
	}
	return "caducada"
}
