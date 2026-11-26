package present

import "copysse/internal/app"

// ServerKeyResult dibuja `server key`: la llave pública en una línea sola,
// tal cual, para copiarla, y a quién se le pasa. Sin órdenes de la CLI: la
// app usa el mismo texto.
func ServerKeyResult(r *app.ServerKeyResult) Lines {
	var out Lines
	if r.Created {
		out = out.add(KindOK, "✓ Llave creada: "+san(r.Key.Path))
	}
	return out.add(KindInfo, san(r.Key.Public),
		"Es tu llave pública ("+san(r.Key.Path)+"): pásasela a quien administra el servidor del grupo para que te "+
			"añada. La privada, sin .pub, no sale nunca de este equipo.")
}

// ServerKeyPreview dibuja lo que hará `server key --create`.
func ServerKeyPreview() Lines {
	return info("Crear en este equipo la llave ssh dedicada ~/.ssh/copysse_ed25519 (ed25519, sin frase).",
		"  La privada se queda en este equipo; la pública es la que se pasa a quien administra el servidor.")
}
