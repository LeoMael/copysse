package claude

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// settingsJob reescribe settings.json de la cuenta de origen a la nueva.
type settingsJob struct {
	srcDir, dstDir, home string
	items                []string // rutas de los elementos copiados ("hooks", "CLAUDE.md"…)
}

// convert reescribe data. Si el resultado dejaría de ser JSON válido se
// devuelve el original sin cambios. notes son avisos para el usuario.
func (j settingsJob) convert(data []byte) (out []byte, rws []pathRewrite, notes []string) {
	out, rws = rewriteSettings(data, j.srcDir, j.dstDir, j.home, j.items)
	if len(rws) > 0 && !json.Valid(out) {
		return data, nil, []string{"settings.json dejaría de ser JSON válido tras reescribir rutas: se copió sin cambios"}
	}
	if !json.Valid(data) {
		notes = append(notes, "settings.json del origen no es JSON válido; se copió tal cual")
	}
	return out, rws, notes
}

// transform es la fsplan.Transform que instala settings.json reescrito.
func (j settingsJob) transform() fsplan.Transform {
	return func(w io.Writer, r io.Reader) (fsplan.Stats, error) {
		data, err := io.ReadAll(r)
		if err != nil {
			return fsplan.Stats{}, err
		}
		out, rws, _ := j.convert(data)
		if _, err := w.Write(out); err != nil {
			return fsplan.Stats{}, err
		}
		n := 0
		for _, rw := range rws {
			n += rw.Count
		}
		return fsplan.Stats{Changed: n}, nil
	}
}

// warnings explica lo que hará la reescritura: rutas cambiadas, referencias
// que siguen apuntando al origen y la clave "attribution".
func (j settingsJob) warnings(data []byte) []domain.Warning {
	out, rws, notes := j.convert(data)
	var ws []domain.Warning
	for _, n := range notes {
		ws = append(ws, domain.Warning{Code: domain.WarnGeneric, Text: n})
	}
	if len(rws) > 0 {
		parts := make([]string, 0, len(rws))
		for _, rw := range rws {
			parts = append(parts, fmt.Sprintf("%s → %s (%d)", rw.Old, rw.New, rw.Count))
		}
		ws = append(ws, domain.Warning{Code: domain.WarnGeneric,
			Text: "settings.json: se reescriben rutas a la cuenta nueva: " + strings.Join(parts, ", ")})
	}
	for _, left := range leftoverRefs(out, j.srcDir, j.home) {
		veces := "veces"
		if left.Count == 1 {
			veces = "vez"
		}
		ws = append(ws, domain.Warning{Code: domain.WarnPathUnmapped, Text: fmt.Sprintf(
			"settings.json sigue mencionando %s (%d %s): esas rutas apuntan a la cuenta de origen", left.Old, left.Count, veces)})
	}
	var top map[string]json.RawMessage
	if json.Unmarshal(out, &top) == nil {
		if _, ok := top["attribution"]; ok {
			ws = append(ws, domain.Warning{Code: domain.WarnGeneric,
				Text: "settings.json lleva \"attribution\": se mantiene en la cuenta nueva"})
		}
	}
	return ws
}
