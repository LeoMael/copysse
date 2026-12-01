package handoff

import (
	"os"
	"syscall"

	"copysse/internal/app"
)

// Procs es app.ProcessHolder. En Linux, os.FindProcess coge el proceso con un
// pidfd: aunque termine, la señal nunca llega a otro que reciba su pid.
type Procs struct{}

var _ app.ProcessHolder = Procs{}

// Hold coge el proceso pid.
func (Procs) Hold(pid int) (app.HeldProcess, error) {
	p, err := os.FindProcess(pid)
	if err != nil {
		return nil, err
	}
	h := heldProc{p}
	if !h.Alive() {
		h.Release()
		return nil, os.ErrProcessDone
	}
	return h, nil
}

type heldProc struct{ p *os.Process }

func (h heldProc) Terminate() error { return h.p.Signal(syscall.SIGTERM) }
func (h heldProc) Alive() bool      { return h.p.Signal(syscall.Signal(0)) == nil }
func (h heldProc) Release()         { _ = h.p.Release() }
