//go:build !windows

package sys

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// Al cancelar Run se detienen el programa y sus nietos, y no se espera a que
// suelten la salida; con KeepChildren, solo el programa.
func TestRunCancelKillsTree(t *testing.T) {
	for _, keep := range []bool{false, true} {
		pf := filepath.Join(t.TempDir(), "nieto.pid")
		out := "" // el nieto tiene abierta la salida: sin matarlo se esperaría por ella
		if keep {
			out = " >/dev/null 2>&1"
		}
		bin := script(t, `sh -c 'sleep 60 & echo $! > `+pf+`; wait'`+out+` & wait`)
		ctx, cancel := context.WithCancel(context.Background())
		errc := make(chan error, 1)
		go func() {
			_, err := Runner{}.Run(ctx, Cmd{Bin: bin, KeepChildren: keep})
			errc <- err
		}()
		pid := pidfile(t, pf)
		start := time.Now()
		cancel()
		if err := <-errc; !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v", err)
		}
		if took := time.Since(start); !keep && took > waitDelay/2 {
			t.Errorf("tardó %s en volver", took)
		}
		if keep {
			if syscall.Kill(pid, 0) != nil {
				t.Error("con KeepChildren el nieto tenía que seguir")
			}
			_ = syscall.Kill(pid, syscall.SIGKILL)
		} else if !gone(pid) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Error("el nieto sigue vivo")
		}
	}
}

// F6: si el programa ya terminó y se recogió, su pid puede ser de otro: no se
// mata nada con él.
func TestKillTreeDone(t *testing.T) {
	pf := filepath.Join(t.TempDir(), "hijo.pid")
	other := exec.Command(script(t, "sleep 60 & echo $! > "+pf+"; wait"))
	if err := other.Start(); err != nil {
		t.Fatal(err)
	}
	kid := pidfile(t, pf)
	done := exec.Command(script(t, "exit 0"))
	if err := done.Run(); err != nil {
		t.Fatal(err)
	}
	done.Process.Pid = other.Process.Pid // el sistema lo reutilizó
	tree := newProcTree()
	tree.attach(done.Process)
	_ = tree.kill()
	if syscall.Kill(kid, 0) != nil || other.Process.Signal(syscall.Signal(0)) != nil || exited(other) {
		t.Error("mató lo de otro")
	}
	_ = syscall.Kill(kid, syscall.SIGKILL)
	_ = other.Process.Kill()
	_ = other.Wait()
}

// exited dice si cmd ya terminó, sin recogerlo con Wait.
func exited(cmd *exec.Cmd) bool {
	time.Sleep(100 * time.Millisecond)
	var st syscall.WaitStatus
	pid, err := syscall.Wait4(cmd.Process.Pid, &st, syscall.WNOHANG, nil)
	return err != nil || pid != 0
}

// Cancelada, sin tiempo, fallida o con la salida grande: ni gorutinas ni
// descriptores.
func TestRunNoLeaks(t *testing.T) {
	slow, big, bad := script(t, "exec sleep 60"), script(t, "while :; do echo xxxxxxxxxxxxxxxx; done"), script(t, "exit 3")
	base := leakBase(t)
	for range 15 {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		_, err1 := Runner{}.Run(ctx, Cmd{Bin: slow})
		cancel()
		_, err2 := Runner{Timeout: 20 * time.Millisecond}.Run(context.Background(), Cmd{Bin: slow})
		_, err3 := Runner{MaxOutput: 100}.Run(context.Background(), Cmd{Bin: big})
		_, err4 := Runner{}.Run(context.Background(), Cmd{Bin: "no-existe-copysse"})
		out, err5 := Runner{}.Run(context.Background(), Cmd{Bin: bad})
		if err1 == nil || err2 == nil || err3 == nil || err4 == nil || err5 != nil || out.ExitCode != 3 {
			t.Fatal(err1, err2, err3, err4, err5)
		}
	}
	base.check(t)
}
