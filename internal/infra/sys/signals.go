package sys

import (
	"os"
	"os/signal"
)

// NotIgnored son las señales de sigs que este proceso no recibió ya ignoradas.
// Quien lanzó el programa con una ignorada (nohup: SIGHUP) no quiere que lo
// cierre, y signal.Notify la volvería a activar.
func NotIgnored(sigs ...os.Signal) []os.Signal {
	var out []os.Signal
	for _, s := range sigs {
		if !signal.Ignored(s) {
			out = append(out, s)
		}
	}
	return out
}
