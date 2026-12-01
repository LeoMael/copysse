package sys

import (
	"os"
	"runtime"
	"testing"
	"time"
)

// leaks son las gorutinas y los descriptores de antes de una prueba.
type leaks struct{ routines, fds int }

func leakBase(t *testing.T) leaks {
	t.Helper()
	return leaks{runtime.NumGoroutine(), countFDs()}
}

func countFDs() int {
	ents, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		return 0
	}
	return len(ents)
}

// check falla si hay más que antes (da un momento a lo que está acabando).
func (b leaks) check(t *testing.T) {
	t.Helper()
	var now leaks
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if now = (leaks{runtime.NumGoroutine(), countFDs()}); now.routines <= b.routines && now.fds <= b.fds {
			return
		}
	}
	buf := make([]byte, 64<<10)
	t.Errorf("antes %+v, después %+v\n%s", b, now, buf[:runtime.Stack(buf, true)])
}
