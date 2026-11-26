//go:build !windows

package handoff

import (
	"errors"
	"os"
	"syscall"

	"copysse/internal/app"
)

// Exec es app.AgentExec: reemplaza este proceso (el panel de tmux) por el
// agente, en dir, con la shell de login para que su PATH sea el de
// siempre. argv nunca pasa por una shell: «exec "$@"» los recibe tal cual.
type Exec struct{}

var _ app.AgentExec = Exec{}

// Exec no vuelve si sale bien.
func (Exec) Exec(dir string, argv, env []string) error {
	if len(argv) == 0 {
		return errors.New("no hay orden que ejecutar")
	}
	if err := os.Chdir(dir); err != nil {
		return err
	}
	sh := loginShell()
	full := append([]string{sh, "-lc", `exec "$@"`, "copysse-agent"}, argv...)
	return syscall.Exec(sh, full, mergeEnv(os.Environ(), env))
}
