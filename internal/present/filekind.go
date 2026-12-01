package present

import (
	"fmt"

	"copysse/internal/app"
	"copysse/internal/infra/text"
)

// FileDetection explica qué contiene un archivo (app.FileDetector), en
// lenguaje llano.
func FileDetection(d *app.FileDetection) Lines {
	if d == nil {
		return nil
	}
	switch d.Kind {
	case app.FileConversations:
		return conversationsFile(d)
	case app.FileExtensions:
		return extensionsFile(d)
	case app.FileAccount:
		return info("Archivo de cuenta cifrado: trae un inicio de sesión.",
			"Hace falta la frase de paso con la que se guardó para ver de qué cuenta es e instalarlo.")
	}
	why := ""
	if d.Reason != "" {
		why = " (" + san(d.Reason) + ")"
	}
	return Lines{{KindWarn, "Este archivo no es de copysse" + why + "."},
		{KindInfo, "copysse abre paquetes de conversaciones y de extensiones (.copysse) y archivos de cuenta (.copysse-auth)."}}
}

func conversationsFile(d *app.FileDetection) Lines {
	m := d.Manifest
	if m == nil {
		return info("Paquete de conversaciones.")
	}
	n := len(m.Sessions)
	out := info(fmt.Sprintf("Paquete de conversaciones de %s: %s.", san(string(m.Tool)),
		text.Pluralf(n, "%d conversación", "%d conversaciones")))
	if src := san(m.Source.Hostname); src != "" {
		out = out.add(KindInfo, fmt.Sprintf("Creado en %s el %s.", src, m.CreatedAt.Local().Format("2006-01-02 15:04")))
	}
	if m.Project.Cwd != "" {
		out = out.add(KindInfo, "Proyecto: "+san(m.Project.Cwd))
	}
	return append(out, Warnings(d.Warnings)...)
}

func extensionsFile(d *app.FileDetection) Lines {
	m := d.Manifest
	if m == nil {
		return info("Paquete de extensiones.")
	}
	out := info(fmt.Sprintf("Paquete de extensiones de %s (skills, commands, agents o reglas).", san(string(m.Tool))))
	if src := san(m.Source.Hostname); src != "" {
		out = out.add(KindInfo, fmt.Sprintf("Creado en %s el %s.", src, m.CreatedAt.Local().Format("2006-01-02 15:04")))
	}
	out = out.add(KindInfo, "Se instala con: copysse ext import")
	return append(out, Warnings(d.Warnings)...)
}
