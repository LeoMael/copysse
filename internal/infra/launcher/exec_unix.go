//go:build !windows

package launcher

import (
	"fmt"
	"os"
	"syscall"

	"copysse/internal/infra/text"
)

// execTool reemplaza este proceso por la herramienta (syscall.Exec): las
// señales, la terminal y el código de salida son los suyos. Solo vuelve si
// no se pudo ejecutar.
func execTool(bin string, argv, env []string) int {
	err := syscall.Exec(bin, argv, env)
	fmt.Fprintln(os.Stderr, "copysse: no se pudo ejecutar", text.Sanitize(bin)+":", text.Sanitize(err.Error()))
	return exitCannot
}
