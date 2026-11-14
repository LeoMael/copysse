//go:build !windows

package sys

import (
	"os"
	"sync"
	"syscall"
)

// procTree detiene un programa con todos sus descendientes (los que tienen
// por padre, directa o indirectamente, al programa). No se usa el grupo de
// procesos: un navegador que el programa abrió y que ya cambió de padre
// sigue en el grupo y no hay que cerrarlo.
type procTree struct {
	mu     sync.Mutex
	pid    int
	killed bool // se pidió detenerlo (quizá antes de attach)
}

func newProcTree() *procTree { return &procTree{} }

// attach registra el proceso recién arrancado; si ya se pidió detenerlo, lo
// detiene.
func (t *procTree) attach(p *os.Process) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.pid = p.Pid
	if t.killed {
		t.killLocked()
	}
}

// kill detiene el programa y sus descendientes. Nunca falla: si ya
// terminaron, no hay nada que hacer.
func (t *procTree) kill() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.killed = true
	if t.pid > 0 {
		t.killLocked()
	}
	return nil
}

func (t *procTree) killLocked() {
	kids := descendants(t.pid)
	_ = syscall.Kill(t.pid, syscall.SIGKILL)
	for _, pid := range kids {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
}

func (t *procTree) close() {}

// descendantsOf recorre el árbol padre → hijos desde root (sin root).
func descendantsOf(root int, parent map[int]int) []int {
	children := map[int][]int{}
	for pid, ppid := range parent {
		children[ppid] = append(children[ppid], pid)
	}
	var out []int
	queue := []int{root}
	seen := map[int]bool{root: true}
	for len(queue) > 0 {
		pid := queue[0]
		queue = queue[1:]
		for _, k := range children[pid] {
			if !seen[k] {
				seen[k] = true
				out = append(out, k)
				queue = append(queue, k)
			}
		}
	}
	return out
}
