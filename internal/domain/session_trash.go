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
)

var trashIDRe = regexp.MustCompile(`^t-[0-9]{8}-[0-9]{6}-[0-9a-f]{8}$`)

// NewTrashID es t-AAAAMMDD-HHMMSS-xxxxxxxx.
func NewTrashID(now time.Time, rnd string) string {
	return "t-" + now.UTC().Format("20060102-150405") + "-" + rnd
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

// Expires es cuándo caduca.
func (e TrashEntry) Expires() time.Time { return e.At.Add(TrashTTL) }

// Expired dice si ya caducó.
func (e TrashEntry) Expired(now time.Time) bool { return !e.Expires().After(now) }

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
