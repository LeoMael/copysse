// Package desktop es el puente fino entre la app de escritorio (Wails) y
// internal/app: implementa docs/DESKTOP_BRIDGE.md. Los métodos exportados de
// API son exactamente los del contrato (Wails publica todos en
// window.go.desktop.API); entran DTOs, se llama al caso de uso y salen DTOs
// con las líneas de present. No hay lógica de negocio ni se guarda ningún
// secreto: el token y las frases de paso pasan directos al caso de uso.
//
// El paquete no importa Wails: los eventos y los diálogos llegan por las
// interfaces Events y Dialogs (las implementa desktop/main.go con el runtime
// de Wails; en las pruebas, fakes).
package desktop

import (
	"context"
	"sync"
	"time"
)

// API es la estructura que Wails enlaza. Se construye con New.
type API struct {
	d      Deps
	base   context.Context // se cancela con Shutdown
	stop   context.CancelFunc
	wg     sync.WaitGroup
	mu     sync.Mutex
	ops    map[string]*op
	nextOp int
	closed bool          // Shutdown: no empieza ninguna operación más
	limit  time.Duration // answerLimit (otro en las pruebas)
	grace  time.Duration // closeLimit (otro en las pruebas)
}

// closeLimit es lo que Shutdown espera a que terminen las operaciones. Las
// protegidas tardan segundos; una colgada (un disco de red que no contesta) no
// puede impedir que la app se cierre.
const closeLimit = time.Minute

// New valida las dependencias y construye el puente.
func New(d Deps) (*API, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	base, stop := context.WithCancel(context.Background())
	return &API{d: d, base: base, stop: stop, ops: map[string]*op{}, limit: answerLimit, grace: closeLimit}, nil
}

// Shutdown cancela todas las operaciones y espera a que terminen (las fases
// que la app protege, como instalar una importación, acaban antes), como mucho
// closeLimit: devuelve si terminaron todas. Es una función y no un método para
// que Wails no la publique.
func Shutdown(a *API) bool {
	a.mu.Lock()
	a.closed = true
	a.mu.Unlock()
	a.stop()
	done := make(chan struct{})
	go func() { a.wg.Wait(); close(done) }()
	t := time.NewTimer(a.grace)
	defer t.Stop()
	select {
	case <-done:
		return true
	case <-t.C:
		return false
	}
}
