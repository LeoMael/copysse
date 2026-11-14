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
}

// New valida las dependencias y construye el puente.
func New(d Deps) (*API, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	base, stop := context.WithCancel(context.Background())
	return &API{d: d, base: base, stop: stop, ops: map[string]*op{}}, nil
}

// Shutdown cancela todas las operaciones y espera a que terminen (las fases
// que la app protege, como instalar una importación, acaban antes). Es una
// función y no un método para que Wails no la publique.
func Shutdown(a *API) {
	a.stop()
	a.wg.Wait()
}
