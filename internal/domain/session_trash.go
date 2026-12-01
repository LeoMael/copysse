package domain

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// TrashTTL es cuánto se guarda una conversación en la papelera.
const TrashTTL = 30 * 24 * time.Hour

// Confirmaciones de la gestión de conversaciones. trash_empty es de peligro.
const (
	ConfirmSessionRm  = "session_rm"
	ConfirmTrashEmpty = "trash_empty"
)

// Avisos de la papelera.
const (
	// WarnServerCopyKept: la copia del servidor no se toca.
	WarnServerCopyKept = "server_copy_kept"
	// WarnLeftBehind: algo de la conversación no se movió (está tras un enlace).
	WarnLeftBehind = "left_behind"
	// WarnTrashHeld: pasaron su fecha en la papelera y no se borran solas.
	WarnTrashHeld = "trash_held"
)

var trashIDRe = regexp.MustCompile(`^t-[0-9]{8}-[0-9]{6}-[0-9a-f]{8}$`)

// NewTrashID es t-AAAAMMDD-HHMMSS-xxxxxxxx.
func NewTrashID(now time.Time, rnd string) string {
	return "t-" + now.UTC().Format(trashIDTime) + "-" + rnd
}

// ValidTrashID comprueba la forma de un id de papelera.
func ValidTrashID(id string) error {
	if !trashIDRe.MatchString(id) {
		return fmt.Errorf("id de papelera no válido: %q", id)
	}
	return nil
}

// TrashFormat es la versión del manifiesto de la papelera.
const TrashFormat = 1

// TrashEntry es una conversación en la papelera (su manifiesto). Los textos
// no son confiables.
type TrashEntry struct {
	Format  int       `json:"format"`
	ID      string    `json:"id"`
	At      time.Time `json:"at"`
	Tool    ToolID    `json:"tool"`
	Account string    `json:"account"`
	// Base es la carpeta de la cuenta de la que salió.
	Base     string    `json:"base"`
	Chat     string    `json:"chat"`
	Title    string    `json:"title"`
	Cwd      string    `json:"cwd"`
	LastUsed time.Time `json:"last_used"`
	Size     int64     `json:"size"`
	// Files son lo movido, con su ruta relativa a Base y con '/'.
	Files []TrashFile `json:"files"`
	// Lines son las líneas que se quitaron de registros compartidos.
	Lines []TrashLines `json:"lines,omitempty"`
	// Stamp es la fecha del archivo del manifiesto y Check, cómo está lo
	// suyo: se miran al leerlo.
	Stamp time.Time  `json:"-"`
	Check TrashCheck `json:"-"`
}

// TrashCheck dice qué no cuadra en una entrada. Las rutas, como en TrashFile.
type TrashCheck struct {
	InPlace   []string // sigue (o ya volvió) en la cuenta, no en la papelera
	Missing   []string // no está en ningún sitio
	Conflicts []string // está en la papelera y en la cuenta hay otra cosa
}

// Estados de una entrada de la papelera.
const (
	TrashOK         = "ok"
	TrashIncomplete = "incomplete" // se quedó a medias o le falta algo
	TrashClash      = "conflict"   // hay algo en el sitio de lo suyo
)

// State resume Check.
func (e TrashEntry) State() string {
	switch {
	case len(e.Check.Conflicts) > 0:
		return TrashClash
	case len(e.Check.InPlace)+len(e.Check.Missing) > 0:
		return TrashIncomplete
	}
	return TrashOK
}

// TrashFile es un archivo o una carpeta en la papelera.
type TrashFile struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
	Dir  bool   `json:"dir,omitempty"`
}

// TrashLines son las líneas (sin salto, en base64) que se quitaron del JSONL
// Path (relativa a Base y con '/').
type TrashLines struct {
	Path  string   `json:"path"`
	Lines [][]byte `json:"lines"`
}

// Since es desde cuándo está en la papelera: la más tardía de las fechas del
// manifiesto, de su archivo y de su id. Cero = no se sabe.
func (e TrashEntry) Since() time.Time {
	if e.At.IsZero() {
		return time.Time{}
	}
	out := e.At
	if e.Stamp.After(out) {
		out = e.Stamp
	}
	if id, err := time.Parse(trashIDTime, trashIDDate(e.ID)); err == nil && id.After(out) {
		out = id
	}
	return out
}

// Expires es cuándo caduca (cero = nunca: no tiene fecha).
func (e TrashEntry) Expires() time.Time {
	since := e.Since()
	if since.IsZero() {
		return since
	}
	return since.Add(TrashTTL)
}

// Expired dice si ya pasó su fecha.
func (e TrashEntry) Expired(now time.Time) bool {
	at := e.Expires()
	return !at.IsZero() && !at.After(now)
}

// TrashBroken es una entrada de la papelera (de conversaciones o de
// extensiones) que no se puede leer: no se sabe de dónde salió, así que ni se
// restaura ni caduca; se puede borrar al vaciar.
type TrashBroken struct {
	ID    string
	Path  string // dónde está, para recuperarla a mano
	Why   string
	Size  int64
	Stamp time.Time // la última vez que cambió
}

// Since es desde cuándo está, como mucho: la más tardía de las fechas de su
// carpeta y de su id.
func (b TrashBroken) Since() time.Time {
	if len(b.ID) > len("t-")+len(trashIDTime) {
		if at, err := time.Parse(trashIDTime, b.ID[len("t-"):len("t-")+len(trashIDTime)]); err == nil && at.After(b.Stamp) {
			return at
		}
	}
	return b.Stamp
}

// trashIDTime es la fecha dentro de un id de papelera.
const trashIDTime = "20060102-150405"

func trashIDDate(id string) string {
	if ValidTrashID(id) != nil {
		return ""
	}
	return id[len("t-") : len("t-")+len(trashIDTime)]
}

// TrashGrace es cuánto se espera desde que se ve caducada una entrada hasta
// borrarla: un reloj mal puesto durante un rato no vacía la papelera.
const TrashGrace = 24 * time.Hour

// maxAgeHours es la antigüedad más grande que se admite (100 años).
const maxAgeHours = 24 * 365 * 100

// ParseAge lee una antigüedad: un número y h (horas), d (días) o w
// (semanas). Los minutos no valen: «3m» se tomaría por meses.
func ParseAge(s string) (time.Duration, error) {
	units := map[string]int{"h": 1, "d": 24, "w": 24 * 7}
	i := strings.IndexFunc(s, func(r rune) bool { return r < '0' || r > '9' })
	if i > 0 {
		n, err := strconv.Atoi(s[:i])
		if u, ok := units[s[i:]]; ok && err == nil && n > 0 && n <= maxAgeHours/u {
			return time.Duration(n*u) * time.Hour, nil
		}
	}
	return 0, fmt.Errorf("antigüedad no válida %q: usa un número y h, d o w (por ejemplo 90d)", s)
}
