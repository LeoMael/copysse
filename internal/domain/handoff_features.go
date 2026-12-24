package domain

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Lo que sabe hacer el copysse de un servidor. Va compilado en el código y lo
// dice `handoff inspect`: no es la versión declarada, que se fija al compilar
// y puede faltar o no decir nada (una compilación de desarrollo).
const (
	// FeatureAudit3: lleva las correcciones de la auditoría de la fase 3.
	FeatureAudit3 = "audit3"
	// FeatureFrom: la cabecera de un traspaso puede llevar su origen.
	FeatureFrom = "from"
	// FeatureSessions: `handoff list` y `handoff stop-proc`.
	FeatureSessions = "sessions"
)

// HandoffFeatures son las de este copysse.
func HandoffFeatures() []string { return []string{FeatureAudit3, FeatureFrom, FeatureSessions} }

// MinHandoffVersion es el copysse más antiguo del servidor con el que se pasa
// el trabajo: el primero publicado que sabe hacerlo, y ya con las correcciones
// de la auditoría de la fase 3 (antes solo hubo compilaciones de desarrollo).
const MinHandoffVersion = "v0.3.1"

// WarnCopysseOutdated: el copysse del servidor es más antiguo que el de aquí,
// o no se sabe.
const WarnCopysseOutdated = "copysse_outdated"

// maxOrigin es lo más largo que puede ser el origen de un traspaso.
const maxOrigin = 200

// ValidOrigin: el origen declarado de un traspaso (nombre@equipo) es un texto
// corto de una línea. "" vale: el de un copysse anterior, que no lo decía.
func ValidOrigin(s string) error {
	if len(s) > maxOrigin || !utf8.ValidString(s) || strings.ContainsFunc(s, unicode.IsControl) {
		return errors.New("origen del traspaso no válido")
	}
	return nil
}

// Features es lo que sabe hacer este copysse, para otro programa que lo ejecuta
// (`version --json`): una lista que solo crece.
func Features() []string {
	return []string{"handoff", "server_run", "workspaces", "askpass", "loose"}
}
