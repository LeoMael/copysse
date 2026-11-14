//go:build windows

package sys

import (
	"os/exec"
	"syscall"
)

// createNoWindow es CREATE_NO_WINDOW: el programa de consola corre sin
// ventana de consola propia.
const createNoWindow = 0x08000000

// HideConsole hace que cmd (un subproceso no interactivo: claude auth
// status, powershell, icacls, git…) no abra una ventana de consola. Sin
// esto, la app de escritorio (sin consola propia) muestra una ventana
// negra por cada subproceso. Nunca se usa con lo interactivo
// (RunInteractive, los lanzadores claude2.exe) ni con la pseudoterminal
// (ConPTY ya no tiene ventana, y CREATE_NO_WINDOW le quitaría la consola
// que le da la pseudoterminal).
func HideConsole(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags |= createNoWindow
}
