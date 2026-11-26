package present

import (
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// secretLabels son los tipos de posible secreto con las palabras del usuario.
var secretLabels = map[string]string{
	domain.SecretAnthropic:  "llave de Anthropic (sk-ant-)",
	domain.SecretOpenAI:     "llave de OpenAI (sk-)",
	domain.SecretGitHub:     "token de GitHub (ghp_)",
	domain.SecretAWS:        "llave de AWS (AKIA)",
	domain.SecretPrivateKey: "llave privada (-----BEGIN)",
	domain.SecretSlack:      "token de Slack (xoxb-/xoxp-)",
	domain.SecretAssignment: "asignación *_TOKEN= o *_KEY=",
	domain.SecretDotEnv:     "lectura de un .env",
}

// SecretLabel es un tipo de posible secreto en palabras del usuario.
func SecretLabel(kind string) string {
	if l, ok := secretLabels[kind]; ok {
		return l
	}
	return san(kind)
}

// SecretCounts es «3 llave de AWS (AKIA), 1 lectura de un .env»: solo el
// recuento y el tipo, nunca el valor.
func SecretCounts(cs []domain.SecretCount) string {
	parts := make([]string, 0, len(cs))
	for _, c := range cs {
		parts = append(parts, fmt.Sprintf("%d %s", c.Count, SecretLabel(c.Kind)))
	}
	return strings.Join(parts, ", ")
}

// shareLines es el detalle de cada conversación que va a un grupo (§4.3):
// fecha, primer mensaje recortado y posibles secretos.
func shareLines(ls []app.HubChatLine) Lines {
	var out Lines
	for _, l := range ls {
		out = append(out, chatLines([]app.HubChatLine{l})...)
		detail := "      modificada " + l.Modified.Local().Format("2006-01-02 15:04")
		if p := san(l.FirstPrompt); p != "" {
			detail += " · empieza: «" + text.Trunc(p, 120) + "»"
		}
		out = out.add(KindInfo, detail)
		if len(l.Secrets) > 0 {
			out = out.add(KindDanger, "      ! posibles secretos: "+SecretCounts(l.Secrets))
		}
	}
	return out
}

// HubWarnings dibuja los avisos de una vista previa del servidor: lo que
// verá un grupo y los posibles secretos, de peligro; lo demás, avisos. Lo
// usa también la vista previa estructurada de la app de escritorio.
func HubWarnings(ws []domain.Warning) Lines {
	var out Lines
	for _, w := range ws {
		k := KindWarn
		if w.Code == domain.WarnTeamShare || w.Code == domain.WarnSecrets {
			k = KindDanger
		}
		out = out.add(k, "! "+san(w.Text))
	}
	return out
}

// TeamPreview dibuja lo que se va a hacer al crear un grupo o unirse.
func TeamPreview(pv *app.TeamPreview) Lines {
	what := "Unirte al grupo %s en %s (%s) como %s."
	if pv.Action == app.TeamActionInit {
		what = "Crear el grupo %s en %s (%s), con %s como primer miembro."
	}
	return info(fmt.Sprintf(what, san(pv.Team), san(pv.Server.Name), san(pv.Server.Target), san(pv.Member.Label())),
		"  La frase del grupo da acceso a todo lo que hay en él: compártela solo con sus miembros.",
		"  Lo que subas con «copysse push --team "+san(pv.Team)+"» lo leerán todos; antes de cada subida verás qué va.")
}

// TeamResult dibuja `team init` y `team join`.
func TeamResult(r *app.TeamResult) Lines {
	out := Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ Estás en el grupo %s (%s) como %s: %s y %s.", san(r.Team),
		san(r.Server.Name), san(r.Member.Label()), text.Pluralf(r.Members, "%d miembro", "%d miembros"),
		text.Pluralf(r.Chats, "%d conversación", "%d conversaciones"))}}
	if r.Created {
		out = out.add(KindInfo, "La frase del grupo no se guarda: dásela a cada miembro por un canal seguro.")
	}
	return out.add(KindInfo, fmt.Sprintf("Sube con «copysse push --team %s» y baja con «copysse pull --team %s».",
		san(r.Team), san(r.Team)))
}

// TeamList dibuja `team ls`.
func TeamList(list []app.TeamEntry) Lines {
	if len(list) == 0 {
		return info("No hay grupos. Prepara uno con «copysse server setup ADMIN@HOST --team NOMBRE».")
	}
	var out Lines
	for _, e := range list {
		if !e.Joined {
			out = out.add(KindInfo, fmt.Sprintf("%s  en %s  (aún no te has unido: «copysse team join %s»)",
				san(e.Team), san(e.Server), san(e.Team)))
			continue
		}
		consent := "consentimiento dado"
		if !e.Consent {
			consent = "sin consentimiento: no puedes subir"
		}
		out = out.add(KindInfo, fmt.Sprintf("%s  en %s  miembros: %s  %s  %s", san(e.Team), san(e.Server),
			Dash(san(strings.Join(e.Members, ", "))), text.Pluralf(e.Chats, "%d conversación", "%d conversaciones"), consent))
	}
	return out
}

// teamSetupPreview dibuja lo que hará `server setup --team` como root.
func teamSetupPreview(pv *app.ServerSetupPreview) Lines {
	out := info(fmt.Sprintf("Preparar el usuario del grupo %s (%s), conectando una vez como %s:", san(pv.Team),
		san(pv.Target), san(pv.Admin)),
		fmt.Sprintf("  • crear (o revisar) el usuario %s: sin contraseña, sin sudo, shell /bin/sh, carpeta 0700", san(pv.User)),
		"  • instalar la puerta del grupo: cada miembro solo podrá usar el almacén de este grupo (sin shell, pty ni reenvíos)")
	switch {
	case pv.Remove:
		out = out.add(KindInfo, fmt.Sprintf("  • QUITAR la llave del miembro %s y cortar las sesiones abiertas del usuario", san(pv.Member)))
	case pv.Key != nil:
		out = out.add(KindInfo, fmt.Sprintf("  • añadir la llave de %s (%s), limitada a la puerta", san(pv.Member), san(pv.Key.Path)))
	default:
		out = out.add(KindInfo, fmt.Sprintf("  • crear en este equipo ~/.ssh/copysse_ed25519 y añadirla como %s", san(pv.Member)))
	}
	if pv.Sudo == app.SudoPassword {
		out = out.add(KindInfo, "  La contraseña de sudo se pide aquí y viaja por la entrada de ssh: nunca en la línea de órdenes.")
	}
	return out.add(KindDanger, "Orden como root: "+san(pv.Command))
}

// teamSetupResult dibuja el resumen de `server setup --team`.
func teamSetupResult(r *app.ServerSetupResult) Lines {
	pv, f := r.Preview, r.Facts
	out := Lines{{Kind: KindOK, Text: setupUserLine(pv.User, f)}}
	switch {
	case pv.Remove && f.Removed:
		out = out.add(KindOK, fmt.Sprintf("✓ %s ya no puede entrar (se cortaron las sesiones abiertas)", san(pv.Member)))
	case pv.Remove:
		out = out.add(KindOK, fmt.Sprintf("✓ %s no tenía llave en el grupo", san(pv.Member)))
	case f.KeyAdded:
		out = out.add(KindOK, fmt.Sprintf("✓ Llave de %s añadida, limitada a la puerta del grupo", san(pv.Member)))
	default:
		out = out.add(KindOK, fmt.Sprintf("✓ La llave de %s ya estaba", san(pv.Member)))
	}
	out = out.add(KindInfo, fmt.Sprintf("El grupo tiene %s con acceso.", text.Pluralf(f.Members, "%d llave", "%d llaves")))
	out = append(out, Warnings(r.Warnings)...)
	if r.Registered != nil || r.Existing {
		return out.add(KindInfo, fmt.Sprintf("Registrado como %s (%s). Crea el grupo con «copysse team init %s --accept %s» "+
			"o únete con «copysse team join %s --accept %s».", san(r.Server.Name), san(r.Server.Target), san(pv.Team),
			domain.ConfirmTeamShare, san(pv.Team), domain.ConfirmTeamShare))
	}
	if !pv.Remove {
		out = out.add(KindInfo, fmt.Sprintf("En el equipo de %s: «copysse server add NOMBRE %s --team %s» y después "+
			"«copysse team join %s --accept %s».", san(pv.Member), san(pv.Target), san(pv.Team), san(pv.Team), domain.ConfirmTeamShare))
	}
	return out
}
