package app

// ShareScrubber es opcional: lo implementa un adaptador cuyos registros de
// conversación guardan contexto personal que la herramienta inyecta sola
// (instrucciones globales, memoria del proyecto, el email o la cuenta). Antes
// de que un chat salga hacia un grupo, o en un archivo para otra persona
// (ExportRequest.Share), app pone en cada entrada del paquete
// el filtro que devuelve (auditoría A1 de la fase 2, docs/SERVIDOR.md §4.3).
//
// El filtro es una lista blanca: los tipos de registro y de adjunto que el
// adaptador conoce viajan (sin los campos de identidad); el contenido de los
// demás se cambia por domain.ShareMarker, contando su tipo en
// ShareStats.Other. Nunca quita un registro (no rompe la cadena de la
// conversación) ni deja de ser JSON válido; una línea que no es un registro,
// que la herramienta no lee y en la que no se sabe qué tapar, se quita y se
// cuenta en ShareStats.Invalid.
type ShareScrubber interface {
	// ShareFilter es el filtro de la entrada dst (ruta dentro del paquete),
	// o nil si esa entrada no lo necesita.
	ShareFilter(dst string, r ShareRules) func(line []byte) []byte
}

// ShareRules son las reglas de un filtro de compartir.
type ShareRules struct {
	// WithMemory: las instrucciones y la memoria viajan (lo pide team_memory).
	WithMemory bool
	// Redact tapa los posibles secretos de un título (nil = tal cual).
	Redact func(title string) string
	// Stats es donde se anota lo que se tapó.
	Stats *ShareStats
}

// Title es el título s sin posibles secretos.
func (r ShareRules) Title(s string) string {
	if r.Redact == nil {
		return s
	}
	return r.Redact(s)
}

// Memory decide qué hacer con un texto de instrucciones o memoria: con
// WithMemory viaja (y se cuenta); si no, false: hay que taparlo.
func (r ShareRules) Memory() (keep bool) {
	if r.WithMemory {
		r.Stats.KeptMemory++
	} else {
		r.Stats.Memory++
	}
	return r.WithMemory
}

// ShareStats cuenta lo que el filtro de compartir tapó (o dejó) en los
// registros de una conversación. Se llena al recorrerlos.
type ShareStats struct {
	// Memory son los registros con instrucciones o memoria que se taparon.
	Memory int
	// KeptMemory son los que viajan porque se pidió --with-memory.
	KeptMemory int
	// Identity son los datos de la cuenta que se quitaron (email,
	// identificadores de cuenta u organización, credenciales del remoto).
	Identity int
	// Other son los demás registros que la lista blanca no deja pasar, por
	// tipo: contexto que la herramienta añade sola (su configuración, sus
	// herramientas, el prompt de sistema) o tipos que copysse no conoce. Su
	// contenido se tapó.
	Other map[string]int
	// Invalid son las líneas que no son un registro (cortadas, u otro JSON):
	// se quitan.
	Invalid int
	// Unchecked: la herramienta no sabe revisar sus registros (no es
	// ShareScrubber); viajan tal cual.
	Unchecked bool
}

// AddOther cuenta un registro tapado de tipo kind.
func (s *ShareStats) AddOther(kind string) {
	if s.Other == nil {
		s.Other = map[string]int{}
	}
	s.Other[kind]++
}

// Empty dice si no se tapó ni se dejó nada que contar.
func (s *ShareStats) Empty() bool {
	return s == nil || (s.Memory == 0 && s.KeptMemory == 0 && s.Identity == 0 && s.Invalid == 0 && len(s.Other) == 0 &&
		!s.Unchecked)
}
