package desktop

import "context"

// SweepTrash barre, al abrir la app y sin bloquearla, lo que ya caducó de las
// papeleras, con sus salvaguardas (el candado, un día de gracia y nada
// incompleto). Que falle no impide nada: se intentará la próxima vez. Es una
// función y no un método para que Wails no la publique; Shutdown la espera.
func SweepTrash(a *API) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return
	}
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		for _, sweep := range []func(context.Context) (int, error){a.d.Manage.Chats.SweepTrash, a.d.Manage.Skills.SweepTrash} {
			_, _ = sweep(a.base)
		}
	}()
}
