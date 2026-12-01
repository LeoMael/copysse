package domain

import (
	"sort"
	"time"
)

// Extensiones (skills, commands, agents y reglas) en el espacio personal del
// servidor. Viven en un espacio propio (ExtSpace), al lado del personal y con
// su misma llave: un copysse anterior a ellas, que no conoce su índice,
// borraría sus objetos por huérfanos en cada subida de conversaciones.

// ExtSpace es ese espacio. Tiene más caracteres que el nombre de grupo más
// largo (MaxTeamName), así que ningún grupo puede llamarse igual.
const ExtSpace = "personal-copysse-extensions"

// HubExt es una extensión del servidor con sus últimas versiones.
type HubExt struct {
	Tool        ToolID      `json:"tool"`
	Kind        ExtKind     `json:"kind"`
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	Author      Member      `json:"author"`
	Revs        []HubExtRev `json:"revs"`
	// Born es la revisión del índice en la que entró (como HubChat.Born).
	Born int `json:"born,omitempty"`
}

// HubExtRev es una versión subida. N la identifica, como en HubChatRev.
type HubExtRev struct {
	N      int    `json:"n"`
	Object string `json:"object"`
	Size   int64  `json:"size"` // del objeto cifrado
	// Hash es el del contenido (Extension.Hash) y Bytes y Files lo que ocupa.
	Hash        string    `json:"hash"`
	Bytes       int64     `json:"bytes"`
	Files       int       `json:"files"`
	RunsCode    bool      `json:"runs_code,omitempty"`
	Plugin      bool      `json:"plugin,omitempty"`
	WithSecrets bool      `json:"with_secrets,omitempty"`
	By          Member    `json:"by"`
	PushedAt    time.Time `json:"pushed_at"`
	ToolVersion string    `json:"tool_version,omitempty"`
}

// HubExtKey es la clave en el índice: "<herramienta>:<tipo>:<nombre>".
func HubExtKey(tool ToolID, kind ExtKind, name string) string {
	return string(tool) + ":" + ExtKey(kind, name)
}

// Key es la clave de la extensión en el índice.
func (x *HubExt) Key() string { return HubExtKey(x.Tool, x.Kind, x.Name) }

// Head es la última versión (nil si no tiene).
func (x *HubExt) Head() *HubExtRev {
	if x == nil || len(x.Revs) == 0 {
		return nil
	}
	return &x.Revs[len(x.Revs)-1]
}

// Rev es la versión n (nil si ya no se guarda o nunca estuvo).
func (x *HubExt) Rev(n int) *HubExtRev {
	if x == nil {
		return nil
	}
	for i := range x.Revs {
		if x.Revs[i].N == n {
			return &x.Revs[i]
		}
	}
	return nil
}

// StoredSize es lo que ocupan en el servidor las versiones guardadas.
func (x *HubExt) StoredSize() int64 {
	seen, n := map[string]bool{}, int64(0)
	for _, r := range x.Revs {
		if !seen[r.Object] {
			seen[r.Object] = true
			n += r.Size
		}
	}
	return n
}

// AddRev añade una versión y conserva solo las KeepChatRevs últimas.
func (x *HubExt) AddRev(r HubExtRev) {
	x.Revs = append(x.Revs, r)
	if n := len(x.Revs) - KeepChatRevs; n > 0 {
		x.Revs = x.Revs[n:]
	}
}

// Continues dice si la versión sincronizada b es de la línea que hay ahora
// en el servidor (como HubChat.Continues); seen es la revisión del índice más
// alta que vio este equipo.
func (x *HubExt) Continues(b *ExtBase, seen int) bool {
	head := x.Head()
	if head == nil || b.Rev > head.N {
		return false
	}
	if r := x.Rev(b.Rev); r != nil {
		return r.Object == b.Object
	}
	if len(x.Revs) < KeepChatRevs && b.Rev < x.Revs[0].N {
		return false // se guardan todas las de la línea y esa no está
	}
	return x.Born <= seen
}

// SortedExts son las extensiones del índice en orden estable.
func (x *HubIndex) SortedExts() []*HubExt {
	keys := make([]string, 0, len(x.Exts))
	for k := range x.Exts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]*HubExt, 0, len(keys))
	for _, k := range keys {
		if x.Exts[k].Head() != nil {
			out = append(out, x.Exts[k])
		}
	}
	return out
}

// ExtBase es la última versión sincronizada de una extensión en un sitio de
// este equipo (una cuenta, o lo compartido de una herramienta): Hash es el de
// lo que quedó aquí.
type ExtBase struct {
	Rev    int    `json:"rev"`
	Object string `json:"object"`
	Hash   string `json:"hash"`
}

// Confirmaciones de las extensiones del servidor y de la papelera.
const (
	ConfirmExtPush = "ext_push" // subir extensiones
	ConfirmExtPull = "ext_pull" // instalar extensiones bajadas
	// ConfirmServerExtRm: borrar extensiones del servidor (peligro).
	ConfirmServerExtRm = "server_ext_rm"
)

// WarnExtKept: está aquí y en el servidor con otro contenido y no se pidió
// reemplazarla: no se tocó.
const WarnExtKept = "ext_kept"

// WarnExtOtherScope: está en la cuenta y en el equipo, y una de las dos no va.
const WarnExtOtherScope = "ext_other_scope"

// WarnExtSkipped: no se puede subir o instalar; se siguió con las demás.
const WarnExtSkipped = "ext_skipped"
