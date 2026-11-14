//go:build !windows

package sys

import "syscall"

// ProcessAlive indica si existe un proceso con ese PID.
func ProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}
