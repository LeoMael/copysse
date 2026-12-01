package desktop

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// asking es una operación parada en una pregunta de cada clase.
func asking(h *harness) map[string]func() string {
	run := func(ask func(context.Context, *op) error) func() string {
		return func() string {
			return h.api.start(func(ctx context.Context, c app.Confirmer) (outcome, error) { return outcome{}, ask(ctx, c.(*op)) })
		}
	}
	return map[string]func() string{
		EventConfirm: run(func(ctx context.Context, o *op) error {
			_, err := o.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmApply, Text: "¿Sí?"})
			return err
		}),
		EventChoose: run(func(ctx context.Context, o *op) error {
			_, err := o.Choose(ctx, domain.Choice{Text: "¿Cuál?", Options: []domain.ChoiceOption{{ID: "a", Label: "A"}}})
			return err
		}),
		EventInput: run(func(ctx context.Context, o *op) error { _, err := o.Input(ctx, "Código", true); return err }),
	}
}

func (h *harness) pending() int {
	h.api.mu.Lock()
	defer h.api.mu.Unlock()
	return len(h.api.ops)
}

// Una pregunta que nadie contesta no deja la operación viva para siempre.
func TestOpsNobodyAnswers(t *testing.T) {
	h := newHarness(t)
	h.api.limit = 30 * time.Millisecond
	for ev, start := range asking(h) {
		start()
		h.ev.next(t, ev)
		e := h.ev.next(t, EventError).payload.(ErrorEvent)
		if e.Canceled || !strings.Contains(jsonOf(t, e.Lines), "nadie contestó") {
			t.Errorf("%s: %+v", ev, e)
		}
	}
	if n := h.pending(); n != 0 {
		t.Errorf("quedan %d operaciones", n)
	}
}

// La ventana se recarga: se cancelan todas, y las nuevas siguen funcionando.
func TestOpsReload(t *testing.T) {
	h := newHarness(t)
	for ev, start := range asking(h) {
		start()
		h.ev.next(t, ev)
	}
	CancelAll(h.api)
	for range 3 {
		if e := h.ev.next(t, EventError).payload.(ErrorEvent); !e.Canceled {
			t.Errorf("%+v", e)
		}
	}
	h.api.start(func(context.Context, app.Confirmer) (outcome, error) { return outcome{}, nil })
	h.ev.next(t, EventDone)
	if n := h.pending(); n != 0 {
		t.Errorf("quedan %d operaciones", n)
	}
}

// Un fallo interno de una operación no cierra la app: acaba en op:error.
func TestOpsPanic(t *testing.T) {
	h := newHarness(t)
	h.api.start(func(context.Context, app.Confirmer) (outcome, error) { panic("sk-ant-secreto") })
	if e := h.ev.next(t, EventError).payload.(ErrorEvent); e.Canceled || strings.Contains(jsonOf(t, e), "secreto") {
		t.Errorf("%+v", e)
	}
}

// Al cerrar la ventana con operaciones a medias, Shutdown no vuelve hasta que
// todas han acabado (y limpiado), y después no empieza ninguna.
func TestOpsShutdownMidway(t *testing.T) {
	h := newHarness(t)
	var mu sync.Mutex
	cleaned := 0
	for range 5 {
		h.api.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
			defer func() { time.Sleep(20 * time.Millisecond); mu.Lock(); cleaned++; mu.Unlock() }()
			_, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmApply, Text: "¿Sí?"})
			return outcome{}, err
		})
	}
	for range 5 {
		h.ev.next(t, EventConfirm)
	}
	if !Shutdown(h.api) {
		t.Error("no esperó a que terminaran")
	}
	if cleaned != 5 || h.pending() != 0 {
		t.Fatalf("limpiaron %d, quedan %d", cleaned, h.pending())
	}
	for range 5 {
		h.ev.next(t, EventError)
	}
	ran := false
	h.api.start(func(context.Context, app.Confirmer) (outcome, error) { ran = true; return outcome{}, nil })
	if e := h.ev.next(t, EventError).payload.(ErrorEvent); !e.Canceled || ran {
		t.Errorf("empezó tras cerrar: %v %+v", ran, e)
	}
}

// F7: una operación colgada que no atiende a la cancelación (un disco de red
// que no contesta) no impide cerrar la app.
func TestShutdownHung(t *testing.T) {
	h := newHarness(t)
	h.api.grace = 30 * time.Millisecond
	started, free := make(chan struct{}), make(chan struct{})
	h.api.start(func(context.Context, app.Confirmer) (outcome, error) {
		close(started)
		<-free
		return outcome{}, nil
	})
	<-started
	closed := make(chan bool, 1)
	go func() { closed <- Shutdown(h.api) }()
	select {
	case ok := <-closed:
		if ok {
			t.Error("dice que terminaron todas")
		}
	case <-time.After(5 * time.Second):
		t.Error("Shutdown no vuelve")
	}
	close(free)
	h.ev.next(t, EventDone)
}

// Cientos de ciclos (terminar bien, fallar, cancelar, dos a la vez, una
// pregunta contestada o no): ni gorutinas ni operaciones de más.
func TestOpsManyCycles(t *testing.T) {
	h := newHarness(t)
	h.ev.ch = make(chan event, 1024)
	base := runtime.NumGoroutine()
	ask := asking(h)
	for i := range 300 {
		a := h.api.start(func(context.Context, app.Confirmer) (outcome, error) { return outcome{}, errors.New("x") })
		b := ask[EventConfirm]()
		c := ask[EventInput]()
		d := ask[EventChoose]()
		for seen := 0; seen < 7; { // 4 finales y 3 preguntas
			e := <-h.ev.ch
			seen++
			switch p := e.payload.(type) {
			case ConfirmEvent:
				_ = h.api.Answer(p.OpID, p.ConfirmID, i%2 == 0)
				_ = h.api.Answer(p.OpID, p.ConfirmID, true) // dos veces
			case InputEvent:
				_ = h.api.Cancel(p.OpID)
			case ChooseEvent:
				_ = h.api.Choose(p.OpID, p.ChooseID, "no-existe")
				_ = h.api.Choose(p.OpID, p.ChooseID, "a")
			}
		}
		for _, id := range []string{a, b, c, d} {
			_ = h.api.Cancel(id)
		}
	}
	if n := h.pending(); n != 0 {
		t.Errorf("quedan %d operaciones", n)
	}
	for end := time.Now().Add(5 * time.Second); runtime.NumGoroutine() > base && time.Now().Before(end); {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > base {
		t.Errorf("gorutinas: %d antes, %d después", base, n)
	}
}
