package present

import (
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

var connLabels = map[domain.ConnState]string{
	domain.ConnConnected: "conectado", domain.ConnClosed: "sin conexión", domain.ConnUnknown: "",
}

// ConnLabel es el estado de la conexión en una palabra ("" si no se sabe).
func ConnLabel(s domain.ConnState) string { return connLabels[s] }

// connectedLines es `server add` de un servidor personal.
func connectedLines(r *app.ServerAddResult) Lines {
	out := Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ Conectado con %s (%s).", san(r.Server.Name), san(r.Server.Target))}}
	switch {
	case r.Created:
		return out.add(KindOK, "✓ Creado tu workspace «"+san(r.Space)+"».").
			add(KindInfo, "La frase de paso no se guarda: la necesitarás en cada equipo nuevo.")
	case r.Space != "":
		return out.add(KindOK, "✓ Abierto tu workspace «"+san(r.Space)+"».")
	}
	return out
}

// ServerAddNext son los pasos siguientes de `server add` en la terminal.
func ServerAddNext(r *app.ServerAddResult) Lines {
	if r.Server.Team != "" || r.Space != "" {
		return nil
	}
	var out Lines
	if r.Auth == app.AuthByPassword {
		out = out.add(KindInfo, fmt.Sprintf("Para no volver a escribir la contraseña: «copysse server install-key %s».", san(r.Server.Name)))
	}
	return out.add(KindInfo, "Mira lo que hay con «copysse space ls», o crea un workspace con «copysse space new NOMBRE --encrypted».")
}

// ServerUseResult dibuja `server use`.
func ServerUseResult(r *app.ServerUseResult) Lines {
	what := "Se usará"
	if r.Conn == domain.ConnConnected {
		what = "Conectado con"
	}
	out := Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ %s %s (%s).", what, san(r.Server.Name), san(r.Server.Target))}}
	if r.Pinned != "" {
		out = append(out, Warnings([]domain.Warning{PinnedWarning(r)})...)
	}
	return out
}

// PinnedWarning avisa de que otro servidor sigue fijado.
func PinnedWarning(r *app.ServerUseResult) domain.Warning {
	return domain.Warning{Code: domain.WarnDefaultPinned, Text: fmt.Sprintf("%s sigue fijado como el de por defecto: sin --server se "+
		"usará ese. Para quitarle la marca: «copysse server use %s --no-default»", r.Pinned, r.Server.Name)}
}

// ServerDisconnectResult dibuja `server disconnect`.
func ServerDisconnectResult(r *app.ServerDisconnectResult) Lines {
	if !r.WasConnected {
		return info(san(r.Name) + " no tenía ninguna conexión abierta.")
	}
	return Lines{{Kind: KindOK, Text: "✓ Desconectado de " + san(r.Name) + ". Sigue en la lista."}}
}

// ServerForgetResult dibuja `server forget`.
func ServerForgetResult(r *app.ServerForgetResult) Lines {
	out := Lines{{Kind: KindOK, Text: "✓ " + san(r.Name) + " olvidado en este equipo. Lo del servidor sigue igual."}}
	if r.LocalKeys == 0 {
		return out
	}
	if r.Keys == app.ForgetKeysRemove {
		return out.add(KindInfo, text.Pluralf(r.LocalKeys, "%d llave borrada", "%d llaves borradas")+": para volver a abrirlo hará falta su frase.")
	}
	return out.add(KindInfo, text.Pluralf(r.LocalKeys, "%d llave conservada", "%d llaves conservadas")+" en este equipo.")
}

// LocalKeys dibuja `server keys`.
func LocalKeys(r *app.LocalKeysResult) Lines {
	if len(r.Keys) == 0 {
		return info("No hay llaves ssh en " + san(r.Dir) + ".")
	}
	var out Lines
	for _, k := range r.Keys {
		mark := ""
		if k.Dedicated {
			mark = "  (la de copysse)"
		}
		out = out.add(KindInfo, fmt.Sprintf("%s  %s  %s%s", san(k.Path), Dash(san(k.Type)), Dash(san(k.Fingerprint)), mark))
	}
	return out
}

// SSHHosts dibuja `server ssh-hosts`.
func SSHHosts(list []app.SSHHostLine) Lines {
	if len(list) == 0 {
		return info("No hay ningún alias en ~/.ssh/config.")
	}
	var out Lines
	for _, l := range list {
		line := fmt.Sprintf("%s  %s", san(l.Host.Alias), HostTarget(l.Host))
		if l.Host.ProxyJump != "" {
			line += "  por " + san(l.Host.ProxyJump)
		}
		if l.Registered != "" {
			line += "  (ya conectado como " + san(l.Registered) + ")"
		}
		out = out.add(KindInfo, line)
	}
	return out
}

// HostTarget es usuario@equipo[:puerto] de un alias, con lo que se sepa.
func HostTarget(h domain.SSHHost) string {
	s := h.HostName
	if s == "" {
		s = h.Alias
	}
	if h.User != "" {
		s = h.User + "@" + s
	}
	if h.Port != 0 && h.Port != 22 {
		s += fmt.Sprintf(":%d", h.Port)
	}
	return san(s)
}

// InstallKeyPreview dibuja lo que hará `server install-key`.
func InstallKeyPreview(pv *app.ServerInstallKeyPreview) Lines {
	key := "~/.ssh/copysse_ed25519 (se creará en este equipo)"
	if pv.Key != nil {
		key = san(pv.Key.Path)
	}
	out := info("Entrar en "+san(pv.Server.Target)+" sin contraseña:", "  • llave: "+key,
		"  • se añade una línea a ~/.ssh/authorized_keys del servidor; las que haya no cambian")
	if pv.Restricted {
		out = out.add(KindInfo, "  • va limitada: sin reenvíos de puertos ni del agente")
	}
	return out
}

// InstallKeyResult dibuja `server install-key`.
func InstallKeyResult(r *app.ServerInstallKeyResult) Lines {
	var out Lines
	if r.KeyCreated {
		out = out.add(KindOK, "✓ Llave creada: "+san(r.Key.Path))
	}
	if r.KeyAdded {
		out = out.add(KindOK, "✓ Llave añadida en el servidor.")
	} else {
		out = out.add(KindOK, "✓ La llave ya estaba en el servidor.")
	}
	return out.add(KindOK, "✓ Comprobado: "+san(r.Server.Name)+" ya no pide la contraseña en este equipo.")
}

// HostKeyPreview dibuja la huella de un servidor nuevo.
func HostKeyPreview(pv *app.HostKeyPreview) Lines {
	return Lines{{Kind: KindDanger, Text: fmt.Sprintf("Servidor nuevo: %s", san(pv.Key.Host))},
		{Kind: KindInfo, Text: "  Huella " + san(pv.Key.KeyType) + ": " + san(pv.Key.Fingerprint)}}
}

// connectPreview dibuja las vistas previas de conectar (nil si no es una).
func connectPreview(p app.Preview) Lines {
	switch v := p.(type) {
	case *app.HostKeyPreview:
		return HostKeyPreview(v)
	case *app.ServerInstallKeyPreview:
		return InstallKeyPreview(v)
	}
	return nil
}

// forgetPreview es ServerPreview para `server forget`.
func forgetPreview(pv *app.ServerPreview) Lines {
	keys := "las llaves de sus workspaces se conservan"
	if !pv.KeepKeys {
		keys = "se borran las llaves de sus workspaces guardadas aquí"
	}
	return info(fmt.Sprintf("Se olvidará %s (%s) en este equipo; %s.", san(pv.Server.Name), san(pv.Server.Target), keys),
		"  Lo que hay en el servidor no se toca.")
}

// serverMarks son las marcas de un servidor en `server ls`.
func serverMarks(e app.ServerEntry) string {
	var m []string
	if e.Server.Team != "" {
		m = append(m, "grupo "+san(e.Server.Team))
	}
	if e.Server.Default {
		m = append(m, "por defecto")
	}
	if e.LastUsed {
		m = append(m, "último usado")
	}
	if l := ConnLabel(e.Conn); l != "" {
		m = append(m, l)
	}
	if len(m) == 0 {
		return ""
	}
	return " (" + strings.Join(m, ", ") + ")"
}
