//go:build !windows

package sys

import "os/exec"

// HideConsole no hace nada fuera de Windows (no hay ventanas de consola).
func HideConsole(*exec.Cmd) {}
