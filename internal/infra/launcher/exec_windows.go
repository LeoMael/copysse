//go:build windows

package launcher

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"

	"copysse/internal/infra/text"
)

// execTool ejecuta la herramienta como hija con la consola heredada (en
// Windows no hay exec). Ctrl+C llega a las dos: este proceso lo ignora y
// deja que la herramienta decida; al terminar, sale con su código.
func execTool(bin string, argv, env []string) int {
	signal.Ignore(os.Interrupt)
	cmd := exec.Command(bin, argv[1:]...)
	cmd.Env = env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	var ee *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &ee):
		return ee.ExitCode()
	}
	fmt.Fprintln(os.Stderr, "copysse: no se pudo ejecutar", text.Sanitize(bin)+":", text.Sanitize(err.Error()))
	return exitCannot
}
