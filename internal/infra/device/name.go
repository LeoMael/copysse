package device

import (
	"os"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

// macLike es un nombre de red transitorio con la forma de una dirección MAC,
// el que algunas redes dan a un equipo sin nombre fijo.
var macLike = regexp.MustCompile(`(?i)^([0-9a-f]{2}[-:_]?){5}[0-9a-f]{2}$`)

// noName son los que no dicen qué equipo es.
var noName = []string{"localhost", "localhost.localdomain", "localhost-live", "(none)"}

// InitialName es el nombre de este equipo la primera vez: el estático si lo
// hay; si no, el de red de ahora, salvo que sea transitorio (una MAC), y si
// no, el que trae el sistema. "" si ninguno sirve.
func InitialName() string {
	host, _ := os.Hostname()
	if runtime.GOOS != "linux" {
		return firstName(host)
	}
	return firstName(staticName(readText("/etc/hostname")), host, osDefault(readText("/etc/os-release")))
}

// firstName es el primero que dice qué equipo es.
func firstName(names ...string) string {
	for _, n := range names {
		if n != "" && !macLike.MatchString(n) && !slices.Contains(noName, strings.ToLower(n)) {
			return n
		}
	}
	return ""
}

func readText(p string) string {
	data, err := os.ReadFile(p)
	if err != nil || len(data) > maxFile {
		return ""
	}
	return string(data)
}

// staticName es el nombre de /etc/hostname: su primera línea con algo.
func staticName(text string) string {
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			return l
		}
	}
	return ""
}

// osDefault es el DEFAULT_HOSTNAME de /etc/os-release.
func osDefault(text string) string {
	for _, l := range strings.Split(text, "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(l), "DEFAULT_HOSTNAME="); ok {
			return strings.Trim(v, `"'`)
		}
	}
	return ""
}
