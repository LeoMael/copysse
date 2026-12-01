package domain

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Device es la identidad fija de este equipo (docs/DISENO_v0.4.0.md §7): el
// nombre con el que se declara y un id aleatorio, guardados la primera vez.
type Device struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Aliases son los nombres con los que este equipo se declaró antes.
	// Solo se apuntan aquí, nunca salen de lo que diga un servidor, y sirven
	// para reconocer «lo mío»: no dan permiso para nada.
	Aliases   []string  `json:"aliases,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	// Problem (nunca se guarda): por qué no se pudo leer la identidad y se usa
	// el nombre de red ("" = se leyó).
	Problem string `json:"-"`
}

// WarnDevice: la identidad de este equipo no se puede leer, así que se declara
// con su nombre de red y sus nombres anteriores no cuentan.
const WarnDevice = "device_unreadable"

// MaxDeviceName y MaxDeviceAliases son los topes de un nombre de equipo y de
// los anteriores que se recuerdan (los más antiguos se olvidan).
const (
	MaxDeviceName    = 64
	MaxDeviceAliases = 32
)

// ValidDeviceName: de 1 a 64 letras, dígitos, espacios, '.', '_' o '-', sin
// blancos en los extremos. Sin «@»: una etiqueta es nombre@equipo.
func ValidDeviceName(s string) error {
	bad := s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > MaxDeviceName || strings.TrimSpace(s) != s
	for _, r := range s {
		bad = bad || !memberRune(r)
	}
	if bad {
		return fmt.Errorf("nombre de equipo no válido %q: de 1 a %d letras, dígitos, espacios, '.', '_' o '-'", s, MaxDeviceName)
	}
	return nil
}

// CleanDeviceName deja s con la forma de un nombre de equipo ("" si no queda
// nada): lo que no vale pasa a '-'.
func CleanDeviceName(s string) string {
	out := strings.Map(func(r rune) rune {
		if r == utf8.RuneError || unicode.IsControl(r) || !memberRune(r) {
			return '-'
		}
		return r
	}, strings.TrimSpace(s))
	if rs := []rune(out); len(rs) > MaxDeviceName {
		out = string(rs[:MaxDeviceName])
	}
	return strings.Trim(out, " -._")
}

// genericName son los nombres de red que ponen los instaladores, los mismos en
// muchos equipos: no dicen cuál es.
var genericName = regexp.MustCompile(`(?i)^(localhost|localhost-live|\(none\)|unknown|host|pc|computer|linux|fedora|ubuntu|debian|` +
	`raspberrypi|raspbian|arch|archlinux|centos|rocky|almalinux|rhel|opensuse|suse|mint|linuxmint|manjaro|kali|pop-os|nixos|alpine|` +
	`gentoo|void|endeavouros|elementary|zorin|vagrant|docker-desktop|mac|macbook|macbook-pro|macbook-air|imac|mac-mini|` +
	`(desktop|laptop|win|ip)-.*)(\.[a-z0-9.-]*)?$`)

// GenericDeviceName dice si name es un nombre de fábrica, que otro equipo
// puede tener igual.
func GenericDeviceName(name string) bool { return genericName.MatchString(strings.TrimSpace(name)) }

// Known dice si name es el nombre de este equipo o uno de los anteriores.
func (d Device) Known(name string) bool {
	return name != "" && (name == d.Name || slices.Contains(d.Aliases, name))
}

// FactoryName es el nombre de fábrica del que salió el de d («fedora» de
// «fedora-1a2b», con el trozo de su id), también si ya es un alias: con él se
// declaraban las versiones anteriores. "" si ninguno.
func (d Device) FactoryName() string {
	if len(d.ID) < deviceTail {
		return ""
	}
	for _, n := range append([]string{d.Name}, d.Aliases...) {
		if base, ok := strings.CutSuffix(n, "-"+d.ID[:deviceTail]); ok && GenericDeviceName(base) {
			return base
		}
	}
	return ""
}

// deviceTail son las letras del id que lleva detrás un nombre de fábrica.
const deviceTail = 4

// FromFactory es name, de fábrica, con el trozo del id detrás.
func (d Device) FromFactory(name string) string {
	rs := []rune(name)
	return string(rs[:min(len(rs), MaxDeviceName-deviceTail-1)]) + "-" + d.ID[:deviceTail]
}

// Renamed es d con el nombre nuevo; el de ahora pasa a ser un alias, salvo que
// sea de fábrica (GenericDeviceName).
func (d Device) Renamed(name string) Device {
	if name == d.Name {
		return d
	}
	old := d.Name
	if d.Name = name; GenericDeviceName(old) {
		return d.WithAliases()
	}
	return d.WithAliases(old)
}

// WithAliases es d con estos alias además de los suyos: sin vacíos, sin
// repetir, sin su nombre y como mucho MaxDeviceAliases (los últimos).
func (d Device) WithAliases(more ...string) Device {
	var out []string
	for _, a := range append(slices.Clone(d.Aliases), more...) {
		if ValidDeviceName(a) == nil && a != d.Name && !slices.Contains(out, a) {
			out = append(out, a)
		}
	}
	if extra := len(out) - MaxDeviceAliases; extra > 0 {
		out = out[extra:]
	}
	d.Aliases = out
	return d
}

// Own dice si m, que es lo declarado en un servidor, coincide con me: el mismo
// nombre en este equipo, con el de ahora o con uno de antes.
func (d Device) Own(me, m Member) bool {
	return m.Name == me.Name && (m.Device == me.Device || d.Known(m.Device))
}
