//go:build !linux

package main

import (
	"os/exec"
	"testing"
	"time"
)

// runInPTY solo está implementado en Linux; en el resto la prueba con
// tuberías cubre el tiempo y la ausencia de secuencias de escape.
func runInPTY(t *testing.T, _ *exec.Cmd) (time.Duration, []byte) {
	t.Helper()
	t.Skip("pseudoterminal solo en Linux")
	return 0, nil
}
