package present

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// LabelWidth es el ancho máximo de la columna de título en las tablas.
const LabelWidth = 70

// SessionLabel es el título o el primer mensaje de la sesión, saneado y recortado.
func SessionLabel(s domain.Session, width int) string {
	return text.Trunc(san(s.Label()), width)
}

// SessionsTable dibuja la tabla de sesiones de ListSessions. Con All, cada
// fila lleva delante la carpeta de trabajo de la sesión.
func SessionsTable(l *app.SessionList) Lines {
	if l == nil {
		return info(NoSessions)
	}
	if len(l.Sessions) == 0 {
		return append(info(NoSessions), Warnings(l.Warnings)...)
	}
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tFECHA\tTAMAÑO\t\tTÍTULO / PRIMER MENSAJE")
	for _, s := range l.Sessions {
		label := SessionLabel(s, LabelWidth)
		if l.Query.All && s.Cwd != "" {
			label = san(s.Cwd) + "  " + label
		}
		mark := ""
		switch {
		case s.Running:
			mark = "abierta"
		case s.Archived:
			mark = "archivada"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", san(s.ID), s.ModTime.Local().Format("2006-01-02 15:04"),
			text.HumanSize(s.Size), mark, label)
	}
	_ = tw.Flush()
	return append(infoLines(splitLines(b.String())), Warnings(l.Warnings)...)
}

// NoSessions es la línea cuando no hay nada que listar.
const NoSessions = "No hay sesiones. Usa --all para ver las de todos los proyectos."

// SessionsHeader es la cabecera de un listado de un proyecto.
func SessionsHeader(cwd string) string {
	return "Sesiones de " + san(cwd)
}

// sessionLine es una sesión en un plan: "  • ID  TAMAÑO  TÍTULO".
func sessionLine(s domain.Session) string {
	return fmt.Sprintf("  • %s  %s  %s", san(s.ID), text.HumanSize(s.Size), SessionLabel(s, 60))
}

func splitLines(s string) []string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}
