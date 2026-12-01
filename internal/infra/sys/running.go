package sys

import "sync/atomic"

// running son los programas que Runner tiene en marcha en este proceso.
var running atomic.Int64

// Running es cuántos programas tiene Runner en marcha: quien va a salir, tras
// cancelar, espera a que sean 0 (si no, sobrevivirían al proceso).
func Running() int { return int(running.Load()) }

// track cuenta un programa en marcha hasta que se llama a lo que devuelve.
func track() func() {
	running.Add(1)
	return func() { running.Add(-1) }
}
