//go:build windows

package sys

import (
	"errors"
	"syscall"
)

const (
	processQueryLimitedInformation = 0x1000
	stillActive                    = 259 // STILL_ACTIVE
)

// ProcessAlive indica si existe un proceso con ese PID y sigue en marcha. En
// Windows un proceso que ya terminó se puede seguir abriendo mientras alguien
// tenga un handle suyo (os.FindProcess daría true), así que se mira además su
// código de salida.
func ProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	h, err := syscall.OpenProcess(processQueryLimitedInformation, false, uint32(pid))
	if err != nil {
		// Existe pero es de otro usuario o protegido.
		return errors.Is(err, syscall.ERROR_ACCESS_DENIED)
	}
	defer syscall.CloseHandle(h)
	var code uint32
	if err := syscall.GetExitCodeProcess(h, &code); err != nil {
		return true
	}
	return code == stillActive
}
