//go:build windows

package sys

import (
	"os"
	"sync"

	"golang.org/x/sys/windows"
)

// procTree detiene un programa con todos sus descendientes con un job
// object: los hijos heredan el job. Sin JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
// así que al terminar bien no se cierra nada (p. ej. el navegador que
// abrió el programa); solo kill los detiene.
type procTree struct {
	mu     sync.Mutex
	job    windows.Handle
	proc   *os.Process
	killed bool
}

func newProcTree() *procTree {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		job = 0
	}
	return &procTree{job: job}
}

// attach mete el proceso recién arrancado en el job (los hijos que creara
// antes de esto no quedan dentro); si ya se pidió detenerlo, lo detiene.
func (t *procTree) attach(p *os.Process) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.proc = p
	if t.job != 0 {
		h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(p.Pid))
		if err == nil {
			_ = windows.AssignProcessToJobObject(t.job, h)
			_ = windows.CloseHandle(h)
		}
	}
	if t.killed {
		t.killLocked()
	}
}

// kill detiene el programa y sus descendientes. Nunca falla.
func (t *procTree) kill() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.killed = true
	if t.proc != nil {
		t.killLocked()
	}
	return nil
}

func (t *procTree) killLocked() {
	if t.job != 0 {
		_ = windows.TerminateJobObject(t.job, 1)
	}
	_ = t.proc.Kill()
}

func (t *procTree) close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.job != 0 {
		_ = windows.CloseHandle(t.job)
		t.job = 0
	}
}
