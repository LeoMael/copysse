//go:build windows

package handoff

import (
	"errors"

	"copysse/internal/app"
)

// Exec es app.AgentExec. En Windows no hay servidor de traspasos (§5.4: el
// servidor es Linux o macOS).
type Exec struct{}

var _ app.AgentExec = Exec{}

// Exec siempre falla en Windows.
func (Exec) Exec(string, []string, []string) error {
	return errors.New("pasar el trabajo necesita un servidor Linux o macOS")
}
