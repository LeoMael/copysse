//go:build !windows

package sys

import (
	"errors"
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
	proc   *os.Process
	killed bool // se pidió detenerlo (quizá antes de attach)
}

func newProcTree() *procTree { return &procTree{} }

// attach registra el proceso recién arrancado; si ya se pidió detenerlo, lo
// detiene.
func (t *procTree) attach(p *os.Process) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.proc = p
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
	if t.proc != nil {
		t.killLocked()
	}
	return nil
}

// killLocked no usa el pid a secas para el programa: os.Process sabe si ya se
// recogió (y entonces ese pid, y lo que descienda de él, puede ser de otro).
func (t *procTree) killLocked() {
	kids := descendants(t.proc.Pid)
	if errors.Is(t.proc.Kill(), os.ErrProcessDone) {
		return
	}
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
