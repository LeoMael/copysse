//go:build !windows

package sys

import (
	"errors"

	"copysse/internal/app"
)

// UserEnv fuera de Windows no hace nada (Supported = false): ahí bastan las
// funciones de shell y los lanzadores.
type UserEnv struct{}

var _ app.UserEnv = UserEnv{}

var errNoUserEnv = errors.New("las variables persistentes del usuario solo se gestionan en Windows")

// Supported es false.
func (UserEnv) Supported() bool { return false }

// Lookup no encuentra nada.
func (UserEnv) Lookup(string) (string, bool, error) { return "", false, nil }

// Set no está disponible.
func (UserEnv) Set(string, string) (string, error) { return "", errNoUserEnv }

// Unset no está disponible.
func (UserEnv) Unset(string) (string, error) { return "", errNoUserEnv }
