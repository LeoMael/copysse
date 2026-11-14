package present

// Kind clasifica una línea para que quien la muestra elija el estilo (la
// TUI pone color; la CLI la imprime tal cual) sin adivinarlo por su texto.
type Kind int

// Tipos de línea.
const (
	KindInfo   Kind = iota // texto normal
	KindOK                 // algo terminó bien (Listo, Importado, ✓)
	KindWarn               // aviso
	KindDanger             // pide atención antes de confirmar (destino del paquete, datos sensibles)
	KindError              // fallo
)

// Line es una línea ya saneada y su tipo.
type Line struct {
	Kind Kind
	Text string
}

// Lines es la salida de un renderizador.
type Lines []Line

// Strings devuelve solo los textos (para la CLI). nil si no hay líneas.
func (l Lines) Strings() []string {
	if l == nil {
		return nil
	}
	out := make([]string, len(l))
	for i, x := range l {
		out[i] = x.Text
	}
	return out
}

// add añade textos (ya saneados) de un tipo.
func (l Lines) add(k Kind, ss ...string) Lines {
	for _, s := range ss {
		l = append(l, Line{Kind: k, Text: s})
	}
	return l
}

// info crea líneas normales.
func info(ss ...string) Lines { return Lines(nil).add(KindInfo, ss...) }

// infoLines convierte líneas de texto normales (p. ej. una tabla).
func infoLines(ss []string) Lines { return info(ss...) }

// Check es una línea del diagnóstico (doctor): ✓, ! o ✗ según el tipo.
func Check(k Kind, msg string) Line {
	sym := "✓"
	switch k {
	case KindWarn, KindDanger:
		sym = "!"
	case KindError:
		sym = "✗"
	}
	return Line{Kind: k, Text: sym + " " + san(msg)}
}
