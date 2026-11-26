package present

import (
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/infra/text"
)

// cutNote es lo que se añade cuando se cortaron las sesiones abiertas del
// usuario del grupo (si no se pudo, lo dice un aviso).
func cutNote(f *app.ProvisionFacts) string {
	if f.Uncut {
		return ""
	}
	return " (se cortaron las sesiones abiertas)"
}

// forgottenLines dice a quién se quitó de la lista de miembros del índice.
func forgottenLines(names []string) Lines {
	if len(names) == 0 {
		return nil
	}
	safe := make([]string, 0, len(names))
	for _, n := range names {
		safe = append(safe, san(n))
	}
	return info("✓ Quitado de la lista de miembros del grupo: " + strings.Join(safe, ", ") + ".")
}

// TeamMembers dibuja `server setup --team G --list-members`: las llaves del
// usuario del grupo, con los nombres con los que se quita a alguien.
func TeamMembers(r *app.TeamMembersResult) Lines {
	k := r.Keys
	var out Lines
	if len(k.Members) == 0 {
		out = info(fmt.Sprintf("El grupo %s (%s) no tiene ninguna llave.", san(r.Team), san(r.Target)))
	} else {
		out = info(fmt.Sprintf("Llaves del grupo %s (%s), %s:", san(r.Team), san(r.Target),
			text.Pluralf(len(k.Members), "%d miembro", "%d miembros")))
		for _, m := range k.Members {
			out = out.add(KindInfo, "  • "+san(m))
		}
	}
	if k.Others > 0 {
		out = out.add(KindWarn, "! "+text.Pluralf(k.Others, "%d línea", "%d líneas")+" de authorized_keys no pasan por "+
			"la puerta del grupo: la próxima preparación las quitará.")
	}
	if k.Keys2 {
		out = out.add(KindWarn, "! Hay un ~/.ssh/authorized_keys2, que sshd también lee: la próxima preparación lo apartará.")
	}
	return out.add(KindInfo, "Tope del almacén: "+maxStoreText(k.MaxStore)+".")
}

// TeamMembersCLI es TeamMembers con la orden para quitar a alguien (la app
// de escritorio lo hace con su botón).
func TeamMembersCLI(r *app.TeamMembersResult) Lines {
	out := TeamMembers(r)
	if len(r.Keys.Members) == 0 {
		return out
	}
	return out.add(KindInfo, fmt.Sprintf("Para quitar a alguien: «copysse server setup %s --team %s --remove-member NOMBRE».",
		san(r.Admin), san(r.Team)))
}

func maxStoreText(n int64) string {
	switch {
	case n < 0:
		return "ninguno puesto (la próxima preparación pondrá el de por defecto)"
	case n == 0:
		return "sin tope"
	}
	return text.HumanSize(n)
}
