//go:build windows

package handoff

// PrivateUmask no hace nada en Windows (no hay servidor de traspasos).
func PrivateUmask() {}
