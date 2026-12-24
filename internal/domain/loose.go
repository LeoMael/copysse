package domain

import (
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// LooseIndexFormat es la versión del índice de lo suelto.
const LooseIndexFormat = 1

// Tipos y modos de algo suelto.
const (
	LooseChat    = "chat"
	LooseSkill   = "skill"
	LooseAccount = "account"

	LoosePass  = "passphrase"
	LoosePlain = "plain"
)

// MaxLooseLabel es lo más largo que puede ser el nombre de algo suelto.
const MaxLooseLabel = 80

// LooseIndex es el índice de lo suelto. Va sin cifrar y sin autenticar: de lo
// que lleva frase solo dice lo que el usuario quiso poner en su nombre.
type LooseIndex struct {
	Format int                   `json:"format"`
	Rev    int                   `json:"rev"`
	Space  string                `json:"space"` // LooseSpace
	Items  map[string]*LooseItem `json:"items"`
}

// LooseItem es algo subido fuera de un workspace.
type LooseItem struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Mode  string `json:"mode"`
	Label string `json:"label"`
	// Object es <sha256>.age, <sha256>.copysse o, en una cuenta,
	// <caducidad>-<sha256>.age.
	Object    string     `json:"object"`
	Size      int64      `json:"size"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"` // cuentas
	Keep      bool       `json:"keep,omitempty"`       // cuentas: no se borra al instalarla
	// Solo con LoosePlain: con frase, todo esto va dentro de lo cifrado.
	Tool    ToolID      `json:"tool,omitempty"`
	Title   string      `json:"title,omitempty"`
	Project *HubProject `json:"project,omitempty"`
	By      string      `json:"by,omitempty"`
	ChatID  string      `json:"chat_id,omitempty"`
	ExtKey  string      `json:"ext,omitempty"` // «tipo:nombre»
}

var (
	looseIDRe  = regexp.MustCompile(`^l-[0-9a-f]{12}$`)
	looseObjRe = regexp.MustCompile(`^[0-9a-f]{64}\.(age|copysse)$`)
)

// ValidLooseID dice si s es el id de algo suelto.
func ValidLooseID(s string) bool { return looseIDRe.MatchString(s) }

// NewLooseID es un id nuevo a partir de un UUID.
func NewLooseID(uuid string) string {
	hex := strings.ReplaceAll(strings.ToLower(uuid), "-", "")
	return "l-" + hex[:min(12, len(hex))]
}

// Valid dice si x tiene la forma que debe: viene de un índice sin autenticar.
func (x *LooseItem) Valid(id string) bool {
	if x == nil || x.ID != id || !ValidLooseID(id) || x.Size <= 0 {
		return false
	}
	switch x.Kind {
	case LooseAccount:
		return x.Mode == LoosePass && ValidCredObject(x.Object) && x.ExpiresAt != nil
	case LooseChat, LooseSkill:
		ext, ok := looseExt[x.Mode]
		return ok && looseObjRe.MatchString(x.Object) && strings.HasSuffix(x.Object, ext)
	}
	return false
}

// looseExt es la extensión del objeto según cómo va.
var looseExt = map[string]string{LoosePass: ".age", LoosePlain: ".copysse"}

// Expired: es una cuenta y ya caducó.
func (x *LooseItem) Expired(now time.Time) bool {
	return x.ExpiresAt != nil && !now.Before(*x.ExpiresAt)
}

// Sorted son las cosas sueltas, la más nueva primero.
func (x *LooseIndex) Sorted() []*LooseItem {
	out := make([]*LooseItem, 0, len(x.Items))
	for _, it := range x.Items {
		out = append(out, it)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// ValidLooseLabel: una línea corta que se pueda enseñar.
func ValidLooseLabel(s string) bool {
	if utf8.RuneCountInString(s) > MaxLooseLabel || !utf8.ValidString(s) || strings.TrimSpace(s) != s {
		return false
	}
	return !strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) })
}
