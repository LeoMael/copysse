//go:build (desktop || dev || bindings) && linux

package main

/*
#cgo pkg-config: glib-2.0
#include <glib.h>
#include <stdlib.h>
*/
import "C"

import "unsafe"

// setProgramName fija el nombre del programa de GLib (g_set_prgname) antes
// de que Wails inicie GTK. De él salen la clase de ventana de X11 (WM_CLASS,
// que GTK lee al iniciar y al crear la ventana) y el app_id de Wayland. Wails
// lo vuelve a fijar con linux.Options.ProgramName, pero después de crear la
// ventana: en X11 llega tarde y la clase quedaría con el nombre con que se
// lanzó el programa (en la AppImage, «AppRun»).
func setProgramName(name string) {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	C.g_set_prgname(cname)
}
