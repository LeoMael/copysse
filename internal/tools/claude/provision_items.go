package claude

import (
	"fmt"
	"strings"
)

// provisionItem es algo de la configuración que se puede copiar.
type provisionItem struct {
	Key  string // nombre en --copy
	Path string // relativo a la carpeta de la cuenta
	Dir  bool
}

// provisionItems es la lista cerrada de lo que se puede copiar.
var provisionItems = []provisionItem{
	{"settings", "settings.json", false},
	{"hooks", "hooks", true},
	{"claude-md", "CLAUDE.md", false},
	{"skills", "skills", true},
	{"agents", "agents", true},
	{"commands", "commands", true},
}

// defaultProvision es lo que se copia si no se indica --copy.
var defaultProvision = []string{"settings", "hooks", "claude-md"}

// neverCopy son nombres que no se copian aunque aparezcan dentro de una
// carpeta copiada (defensa extra: no deberían estar ahí).
var neverCopy = map[string]bool{".credentials.json": true, ".claude.json": true}

func provisionItemByKey(key string) (provisionItem, bool) {
	for _, it := range provisionItems {
		if it.Key == key {
			return it, true
		}
	}
	return provisionItem{}, false
}

func unknownItem(k string) error {
	valid := make([]string, 0, len(provisionItems))
	for _, it := range provisionItems {
		valid = append(valid, it.Key)
	}
	return fmt.Errorf("--copy: %q no es válido (opciones: %s)", k, strings.Join(valid, ","))
}

// ProvisionItems son las claves de --copy y las que se copian por defecto
// (app.AccountProvisioner).
func (t *Tool) ProvisionItems() (all, defaults []string) {
	for _, it := range provisionItems {
		all = append(all, it.Key)
	}
	return all, append([]string(nil), defaultProvision...)
}
