package domain

import (
	"sort"
	"time"
)

// HubIndexFormat es la versión del índice cifrado de un espacio.
const HubIndexFormat = 1

// Límites de lo que guarda el índice (docs/SERVIDOR.md §2.3).
const (
	KeepChatRevs   = 5  // versiones por chat
	KeepIndexRevs  = 10 // índices en el servidor
	KeepDeliveries = 50 // registro de entregas de cuenta
)

// HubIndex es el índice de un espacio: viaja cifrado (index/<rev>.age) y
// solo lo leen quienes tienen la identidad del espacio.
type HubIndex struct {
	Format   int                 `json:"format"`
	Rev      int                 `json:"rev"`
	Space    string              `json:"space"`
	Chats    map[string]*HubChat `json:"chats"`
	Members  []Member            `json:"members"`
	Accounts []*HubDelivery      `json:"accounts,omitempty"`
}

// Member es una persona y su equipo, declarados (no es una firma).
type Member struct {
	Name     string    `json:"name"`
	Device   string    `json:"device"`
	JoinedAt time.Time `json:"joined_at,omitempty"`
}

// Label es "nombre@equipo".
func (m Member) Label() string { return m.Name + "@" + m.Device }

// HubProject identifica un proyecto sin rutas absolutas ni credenciales.
type HubProject struct {
	Name   string `json:"name"`
	Remote string `json:"remote,omitempty"`
	Subdir string `json:"subdir,omitempty"`
}

// ChatParent es de qué chat y versión sale una rama.
type ChatParent struct {
	ID  string `json:"id"`
	Rev int    `json:"rev"`
}

// HubChat es una conversación del espacio con sus últimas versiones.
type HubChat struct {
	Tool    ToolID       `json:"tool"`
	ID      string       `json:"id"`
	Title   string       `json:"title"`
	Project HubProject   `json:"project"`
	Author  Member       `json:"author"`
	Parent  *ChatParent  `json:"parent"`
	Revs    []HubChatRev `json:"revs"`
}

// HubChatRev es una versión subida de un chat.
type HubChatRev struct {
	N           int       `json:"n"`
	Object      string    `json:"object"`
	Size        int64     `json:"size"`
	LogSize     int64     `json:"log_size"`
	LogSHA      string    `json:"log_sha"`
	By          Member    `json:"by"`
	PushedAt    time.Time `json:"pushed_at"`
	ToolVersion string    `json:"tool_version,omitempty"`
	WithMemory  bool      `json:"with_memory"`
}

// ChatKey es la clave de un chat en el índice: "<herramienta>:<id>".
func ChatKey(tool ToolID, id string) string { return string(tool) + ":" + id }

// Head es la última versión del chat (nil si no tiene).
func (c *HubChat) Head() *HubChatRev {
	if c == nil || len(c.Revs) == 0 {
		return nil
	}
	return &c.Revs[len(c.Revs)-1]
}

// AddRev añade una versión y conserva solo las KeepChatRevs últimas.
// Devuelve los objetos que dejan de estar referenciados por este chat.
func (c *HubChat) AddRev(r HubChatRev) []string {
	c.Revs = append(c.Revs, r)
	var dropped []string
	for len(c.Revs) > KeepChatRevs {
		dropped = append(dropped, c.Revs[0].Object)
		c.Revs = c.Revs[1:]
	}
	return dropped
}

// Objects son todos los objetos que referencia el índice.
func (x *HubIndex) Objects() map[string]bool {
	out := map[string]bool{}
	for _, c := range x.Chats {
		for _, r := range c.Revs {
			out[r.Object] = true
		}
	}
	return out
}

// HasMember dice si m ya está en la lista (mismo nombre y equipo).
func (x *HubIndex) HasMember(m Member) bool {
	for _, o := range x.Members {
		if o.Name == m.Name && o.Device == m.Device {
			return true
		}
	}
	return false
}

// SortedKeys son las claves de los chats en orden estable.
func (x *HubIndex) SortedKeys() []string {
	keys := make([]string, 0, len(x.Chats))
	for k := range x.Chats {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Estados de una entrega de cuenta.
const (
	DeliveryPending  = "pending"
	DeliveryConsumed = "consumed"
	DeliveryExpired  = "expired"
)

// HubDelivery es una entrega de cuenta en el registro del índice. Nunca
// lleva el secreto: solo el nombre del objeto cifrado y quién la usó.
type HubDelivery struct {
	ID        string        `json:"id"`
	Tool      ToolID        `json:"tool"`
	Account   string        `json:"account"`
	Mode      AuthMode      `json:"mode"`
	Object    string        `json:"object"`
	From      Member        `json:"from"`
	CreatedAt time.Time     `json:"created_at"`
	ExpiresAt time.Time     `json:"expires_at"`
	Keep      bool          `json:"keep"`
	Uses      []DeliveryUse `json:"uses,omitempty"`
	Consumed  bool          `json:"consumed"`
}

// DeliveryUse es un equipo que instaló la entrega.
type DeliveryUse struct {
	By Member    `json:"by"`
	At time.Time `json:"at"`
}

// State es pending, consumed o expired en el instante now.
func (d *HubDelivery) State(now time.Time) string {
	switch {
	case d.Consumed:
		return DeliveryConsumed
	case !now.Before(d.ExpiresAt):
		return DeliveryExpired
	}
	return DeliveryPending
}

// SyncState es lo que este equipo vio de un espacio (estado local, §2.4).
type SyncState struct {
	MaxRev int                  `json:"max_rev"`
	Chats  map[string]*SyncBase `json:"chats"`
	// Team es el consentimiento para compartir con el grupo (nil en el
	// espacio personal, o si aún no se dio: push al grupo falla).
	Team *TeamConsent `json:"team,omitempty"`
}

// SyncBase es la última versión sincronizada de un chat, medida en este
// equipo (tamaño y sha256 del registro principal tal como quedó aquí).
type SyncBase struct {
	Rev     int         `json:"rev"`
	LogSize int64       `json:"log_size"`
	LogSHA  string      `json:"log_sha"`
	Parent  *ChatParent `json:"parent,omitempty"`
	// Mine: la versión Rev la subió este equipo. Es lo único que dice que
	// un chat es propio: el autor del índice es declarado y otro miembro
	// puede poner el de cualquiera (auditoría B5 de la fase 2).
	Mine bool `json:"mine,omitempty"`
}
