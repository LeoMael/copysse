//go:build (desktop || dev || bindings) && !linux

package main

// setProgramName solo hace falta en Linux (clase de ventana de X11 y app_id
// de Wayland); en Windows y macOS no hace nada.
func setProgramName(string) {}
