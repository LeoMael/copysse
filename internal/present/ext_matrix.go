package present

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// ExtCellLabel es lo que se ve en una celda de la matriz.
func ExtCellLabel(s app.ExtCellState) string {
	switch s {
	case app.CellSame:
		return "igual"
	case app.CellDiffers:
		return "distinta"
	case app.CellMissing:
		return "falta"
	case app.CellInfo:
		return "info"
	}
	return san(string(s))
}

// ExtMatrixLegend explica los estados de la matriz.
const ExtMatrixLegend = "(igual = mismo contenido; distinta = existe con otro contenido; falta = no está; info = solo se muestra, no se compara)"

// ExtMatrix dibuja la comparación de extensiones entre cuentas: una fila
// por extensión y una columna por cuenta (lo del equipo, en una sola
// columna por herramienta con la nota fija ExtSharedNote).
func ExtMatrix(m *app.ExtMatrix) Lines {
	if m == nil || len(m.Rows) == 0 {
		var ws []domain.Warning
		if m != nil {
			ws = m.Warnings
		}
		return append(info(NoExtensions), ExtWarnings(ws)...)
	}
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	head := []string{"EXTENSIÓN"}
	shared := false
	for _, c := range m.Columns {
		head = append(head, extColumnLabel(c))
		shared = shared || c.Scope == domain.ScopeMachine
	}
	fmt.Fprintln(tw, strings.Join(head, "\t"))
	for _, r := range m.Rows {
		cells := []string{matrixRowLabel(r)}
		for _, c := range r.Cells {
			cells = append(cells, ExtCellLabel(c.State))
		}
		fmt.Fprintln(tw, strings.Join(cells, "\t"))
	}
	_ = tw.Flush()
	out := infoLines(splitLines(b.String())).add(KindInfo, ExtMatrixLegend)
	if shared {
		out = out.add(KindInfo, ExtSharedNote)
	}
	return append(out, ExtWarnings(m.Warnings)...)
}

// matrixRowLabel es la clave de la extensión, con su origen si no es tuya y
// su proyecto si es de uno.
func matrixRowLabel(r app.ExtMatrixRow) string {
	label := text.Trunc(san(r.Key), LabelWidth)
	if r.Origin != domain.OriginUser {
		label += " [" + ExtOriginLabel(r.Origin) + "]"
	}
	if r.Project != "" {
		label += " (" + san(baseName(r.Project)) + ")"
	}
	return label
}
