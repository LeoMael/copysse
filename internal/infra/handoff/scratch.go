package handoff

import (
	"os"
	"sync"
	"time"
)

// touchEvery es cada cuánto se toca una carpeta temporal en uso: mucho
// menos que la hora tras la que Sweep barre las que nadie toca.
const touchEvery = 5 * time.Minute

// Scratch es una carpeta privada para lo que llega, dentro del almacén.
// Mientras no se llame a la función de borrarla, se toca cada poco: así
// el Sweep de otra orden no la barre aunque un pack o un accept lento
// lleve más de una hora (auditoría B-4); la de una orden muerta deja de
// tocarse y se barre.
func (s Space) Scratch(hubDir, id string) (string, func(), error) {
	dir, err := s.states(hubDir)
	if err != nil {
		return "", nil, err
	}
	tmp, err := os.MkdirTemp(dir, "in-"+id+"-")
	if err != nil {
		return "", nil, err
	}
	every := s.touch
	if every <= 0 {
		every = touchEvery
	}
	stop := keepFresh(tmp, every)
	return tmp, func() { stop(); _ = os.RemoveAll(tmp) }, nil
}

// keepFresh toca dir cada every hasta que se llame a la función que
// devuelve (que espera a que pare).
func keepFresh(dir string, every time.Duration) func() {
	quit, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-quit:
				return
			case <-t.C:
				now := time.Now()
				_ = os.Chtimes(dir, now, now)
			}
		}
	}()
	var once sync.Once
	return func() { once.Do(func() { close(quit); <-done }) }
}
