package domain

import (
	"regexp"
	"strings"
)

// Lo que sale de este equipo hacia un grupo (docs/SERVIDOR.md §4.3 y
// auditoría A1 y M1 de la fase 2).

// ExtraAccountUUID es la clave de Session.Extra con la cuenta de la
// herramienta que escribió la sesión. Nunca viaja a un grupo.
const ExtraAccountUUID = "account_uuid"

// ShareMarker es lo que queda en un registro en lugar del contenido que no
// sale hacia otra persona, en un grupo o en un archivo (instrucciones,
// memoria, datos de la cuenta…).
const ShareMarker = "[omitido al compartir]"

// oldShareMarker es el de las conversaciones compartidas antes: sigue en
// los grupos y en lo que ya se bajó de ellos.
const oldShareMarker = "[omitido al compartir con el grupo]"

// IsShareMarker dice si s es algo que ya se tapó al compartir (con el texto
// de ahora o con el antiguo): no se vuelve a tapar ni a contar.
func IsShareMarker(s string) bool { return s == ShareMarker || s == oldShareMarker }

// personalNames son los archivos de instrucciones y de memoria de las
// herramientas, por su nombre exacto (docs/agents.md es un documento).
var personalNames = map[string]bool{"CLAUDE.md": true, "CLAUDE.local.md": true, "AGENTS.md": true,
	"AGENTS.local.md": true, "AGENTS.override.md": true, "MEMORY.md": true}

// personalDirs son las carpetas de memoria y de reglas de las herramientas,
// en cualquier cuenta: projects/<proyecto>/memory y session-memory (el
// nombre del proyecto es la ruta con guiones, «-home-…» o «C--…»),
// .claude*/rules, .claude*/agent-memory y .codex*/memories. Una carpeta
// «memory» cualquiera de un repo no lo es.
var personalDirs = regexp.MustCompile(`(?:^|/)(?:projects/(?:-|[A-Za-z]--)[^/]*/(?:[^/]+/)?(?:session-)?memory|` +
	`\.claude[^/]*/(?:rules|memory|agent-memory(?:-local)?)|\.codex[^/]*/(?:memories|memory))/`)

// IsPersonalPath dice si la ruta p (Unix o Windows) es de un archivo de
// instrucciones o de memoria de una herramienta.
func IsPersonalPath(p string) bool {
	if p == "" || len(p) > 4096 || strings.ContainsAny(p, "\n\r") {
		return false
	}
	p = strings.ReplaceAll(p, `\`, "/")
	return personalNames[p[strings.LastIndexByte(p, '/')+1:]] || personalDirs.MatchString(p)
}

// SecretsGrew son los tipos de los que hay más posibles secretos en now que
// en before (por tipo: que bajen los de otro no lo compensa).
func SecretsGrew(before, now []SecretCount) []string {
	seen := map[string]int{}
	for _, c := range before {
		seen[c.Kind] += c.Count
	}
	var out []string
	for _, c := range now {
		if c.Count > seen[c.Kind] {
			out = append(out, c.Kind)
		}
	}
	return out
}

// Avisos de lo que sale hacia un grupo.
const (
	// WarnTeamScrub: lo que se tapó en los registros (o lo que no se pudo
	// revisar) antes de subir al grupo.
	WarnTeamScrub = "team_scrub"
	// WarnTeamIDClash: el grupo ya tiene una conversación con el id de una
	// de este equipo que no subió este equipo.
	WarnTeamIDClash = "team_id_clash"
	// WarnForeignChat: lo que se baja lo escribió otra persona del grupo.
	WarnForeignChat = "foreign_chat"
)

// ConfirmTeamRepair: confirmar un índice vacío encima de uno ilegible.
const ConfirmTeamRepair = "team_repair"

// Avisos de un archivo para otra persona (session export --share).
const (
	// WarnShare: lo que podrá leer quien reciba el archivo.
	WarnShare = "share"
	// WarnShareScrub: lo que se tapó o no se pudo revisar.
	WarnShareScrub = "share_scrub"
)
