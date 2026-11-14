package contracttest

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

// Outcome es lo que anotó una prueba de contrato ejecutada con Record.
type Outcome struct {
	Errors  []string // fallos (Error, Fatal…)
	Skipped string   // motivo, si se saltó ("" = no)
}

// Failed indica si hubo algún fallo.
func (o Outcome) Failed() bool { return len(o.Errors) > 0 }

// Record ejecuta fn con un testing.TB que anota los fallos y los saltos en
// lugar de suspender o saltar t. Sirve para pruebas de mutación: comprobar
// en el mismo proceso que un adaptador defectuoso hace fallar el contrato.
// TempDir, Setenv, Cleanup, Helper y Log siguen yendo a t.
func Record(t *testing.T, fn func(tb testing.TB)) Outcome {
	t.Helper()
	r := &recorder{T: t}
	r.run(fn)
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.out
}

// recorder anota los fallos en lugar de suspender la prueba real.
type recorder struct {
	*testing.T
	mu  sync.Mutex
	out Outcome
}

// stopRun detiene fn tras un Fatal o un Skip (como runtime.Goexit en testing).
type stopRun struct{}

func (r *recorder) Error(args ...any) { r.add(strings.TrimSuffix(fmt.Sprintln(args...), "\n")) }
func (r *recorder) Errorf(format string, args ...any) {
	r.add(fmt.Sprintf(format, args...))
}
func (r *recorder) Fail()                             { r.add("Fail") }
func (r *recorder) FailNow()                          { r.Fail(); panic(stopRun{}) }
func (r *recorder) Fatal(args ...any)                 { r.Error(args...); panic(stopRun{}) }
func (r *recorder) Fatalf(format string, args ...any) { r.Errorf(format, args...); panic(stopRun{}) }
func (r *recorder) Skip(args ...any)                  { r.skip(strings.TrimSuffix(fmt.Sprintln(args...), "\n")) }
func (r *recorder) Skipf(format string, args ...any)  { r.skip(fmt.Sprintf(format, args...)) }
func (r *recorder) SkipNow()                          { r.skip("SkipNow") }

func (r *recorder) Failed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.out.Failed()
}

func (r *recorder) Skipped() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.out.Skipped != ""
}

func (r *recorder) add(msg string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.out.Errors = append(r.out.Errors, msg)
}

func (r *recorder) skip(msg string) {
	r.mu.Lock()
	r.out.Skipped = msg
	r.mu.Unlock()
	panic(stopRun{})
}

func (r *recorder) run(fn func(testing.TB)) {
	defer func() {
		if v := recover(); v != nil {
			if _, ok := v.(stopRun); !ok {
				panic(v)
			}
		}
	}()
	fn(r)
}
