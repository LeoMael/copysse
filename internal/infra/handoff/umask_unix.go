//go:build !windows

package handoff

import "syscall"

// PrivateUmask deja la máscara en 077: lo que creen las órdenes del
// servidor (y el agente que arranca en tmux) es solo del usuario (§10).
func PrivateUmask() { syscall.Umask(0o077) }
