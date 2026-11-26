package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Grupos (docs/SERVIDOR.md §4 y §14): un espacio "team" que vive en su propio
// usuario Unix del servidor, "copysse-<grupo>", al que cada miembro entra con
// su llave limitada a las órdenes del almacén de ese grupo.

// TeamUserPrefix es el prefijo del usuario Unix de un grupo.
const TeamUserPrefix = "copysse-"

// MaxTeamName: "copysse-" y el grupo caben en los 32 caracteres de un
// usuario Unix.
const MaxTeamName = 32 - len(TeamUserPrefix)

// TeamUser es el usuario Unix del grupo en el servidor.
func TeamUser(team string) string { return TeamUserPrefix + team }

// ValidTeamName es la forma de un grupo: la de un espacio, que no sea el
// personal y que quepa en el nombre de su usuario Unix.
func ValidTeamName(s string) error {
	if !spaceNameRe.MatchString(s) || len(s) > MaxTeamName {
		return fmt.Errorf("nombre de grupo no válido %q: usa minúsculas, dígitos y '-' (máx. %d)", s, MaxTeamName)
	}
	if s == PersonalSpace {
		return errors.New("«personal» es tu espacio, no un grupo: elige otro nombre")
	}
	return nil
}

var keyLabelRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// ValidKeyLabel es la etiqueta de la llave de un miembro en el servidor
// (el comentario "copysse:<etiqueta>" de su línea de authorized_keys).
func ValidKeyLabel(s string) error {
	if !keyLabelRe.MatchString(s) {
		return fmt.Errorf("nombre de miembro no válido %q: usa minúsculas, dígitos y '-' (máx. 32)", s)
	}
	return nil
}

// ValidMemberName es el nombre declarado de un miembro (--name): de 1 a 32
// letras, dígitos, espacios, '.', '_' o '-', sin empezar ni acabar en blanco.
func ValidMemberName(s string) error {
	bad := s == "" || utf8.RuneCountInString(s) > 32 || !utf8.ValidString(s) || s[0] == ' ' || s[len(s)-1] == ' '
	for _, r := range s {
		bad = bad || !memberRune(r)
	}
	if bad {
		return fmt.Errorf("nombre no válido %q: de 1 a 32 letras, dígitos, espacios, '.', '_' o '-'", s)
	}
	return nil
}

func memberRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune(" ._-", r)
}

// TeamConsent es el consentimiento de este equipo para compartir con el
// grupo (§4.3), guardado en el estado local del espacio, y el miembro con el
// que se declara en sus subidas.
type TeamConsent struct {
	Member    Member    `json:"member"`
	ConsentAt time.Time `json:"consent_at"`
}

// Confirmaciones del grupo (las dos de peligro: solo con --accept).
const (
	// ConfirmTeamShare: compartir conversaciones con el grupo (team init y join).
	ConfirmTeamShare = "team_share"
	// ConfirmTeamMemory: subir al grupo la memoria personal del proyecto.
	ConfirmTeamMemory = "team_memory"
	// ConfirmTeamNew: compartir con el grupo, por primera vez, conversaciones
	// que no se eligieron por su id (push --team sin ID).
	ConfirmTeamNew = "team_new"
)

// TeamShareText es el texto de la confirmación de peligro team_share.
const TeamShareText = "Las personas del grupo podrán leer las conversaciones completas, incluidas las " +
	"salidas de comandos y los archivos que el agente leyó"

// WarnTeamShare: lo que viaja al grupo además del texto (rutas de este
// equipo, el identificador de la cuenta).
const WarnTeamShare = "team_share"

// Same dice si m y o son la misma persona en el mismo equipo.
func (m Member) Same(o Member) bool { return m.Name == o.Name && m.Device == o.Device }
