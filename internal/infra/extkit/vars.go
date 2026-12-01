package extkit

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"copysse/internal/domain"
)

// refPattern reconoce ${NOMBRE} y ${NOMBRE:-valor}; el grupo 1 es el nombre.
var refPattern = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(?::-[^}]*)?\}`)

// pureRefPattern reconoce un valor que es solo ${NOMBRE}, sin texto
// alrededor ni valor por defecto (el valor por defecto sería un literal que
// podría ser un secreto).
var pureRefPattern = regexp.MustCompile(`^\$\{[A-Za-z_][A-Za-z0-9_]*\}$`)

// IsEnvRef indica si s es exactamente una referencia ${NOMBRE}.
func IsEnvRef(s string) bool { return pureRefPattern.MatchString(s) }

// ExtractRefs devuelve los nombres de las variables ${NOMBRE} (con o sin
// valor por defecto) que aparecen en s, sin repetir y en orden de aparición.
func ExtractRefs(s string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range refPattern.FindAllStringSubmatch(s, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}

// EnvName convierte una clave (p. ej. "x-api-key") en un nombre de variable
// de entorno válido ("X_API_KEY"). Una clave sin letras ni dígitos da "VALUE".
func EnvName(key string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(key) {
		switch {
		case r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	name := strings.Trim(b.String(), "_")
	if name == "" {
		return "VALUE"
	}
	if name[0] >= '0' && name[0] <= '9' {
		return "_" + name
	}
	return name
}

// Redact sustituye cada valor de values que no sea ya una referencia
// ${NOMBRE} por ${NOMBRE}, donde NOMBRE sale de la clave (EnvName; si dos
// claves dan el mismo nombre, la segunda lleva _2, _3…). No modifica values.
// Devuelve el mapa saneado y qué se sustituyó (nombre y valor original, por
// nombre): quien lo llama decide si el valor viaja (--with-secrets) o se
// descarta. Los valores vacíos se dejan como están.
func Redact(values map[string]string) (map[string]string, []domain.SecretRef) {
	out := make(map[string]string, len(values))
	var replaced []domain.SecretRef
	used := map[string]bool{}
	for _, k := range sortedKeys(values) {
		v := values[k]
		if v == "" || IsEnvRef(v) {
			out[k] = v
			continue
		}
		name := uniqueName(EnvName(k), used)
		out[k] = "${" + name + "}"
		replaced = append(replaced, domain.SecretRef{Name: name, Value: v})
	}
	sort.Slice(replaced, func(i, j int) bool { return replaced[i].Name < replaced[j].Name })
	return out, replaced
}

// uniqueName devuelve base o base_2, base_3… el primero que no esté en used,
// y lo marca como usado.
func uniqueName(base string, used map[string]bool) string {
	name := base
	for i := 2; used[name]; i++ {
		name = base + "_" + strconv.Itoa(i)
	}
	used[name] = true
	return name
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
