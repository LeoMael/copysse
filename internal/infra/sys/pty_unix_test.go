//go:build !windows

package sys

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// ptyScript escribe un programa de shell ejecutable en una carpeta temporal.
func ptyScript(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "prog")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body), 0o700); err != nil {
		t.Fatal(err)
	}
	return p
}

// collector guarda la salida que recibe el handler.
type collector struct {
	mu  sync.Mutex
	out strings.Builder
}

func (c *collector) add(s string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.out.WriteString(s)
	return c.out.String()
}

func (c *collector) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.out.String()
}

func TestRunPTYDialog(t *testing.T) {
	bin := ptyScript(t, `printf '\033[1mPregunta\033[0m: '; read x; echo "dijiste [$x] TERM=$TERM"; exit 0`)
	var got collector
	answered := false
	err := Runner{}.RunPTY(context.Background(), Cmd{Bin: bin, Env: []string{"TERM=dumb"}, Timeout: 20 * time.Second},
		func(chunk string, in io.Writer) error {
			all := got.add(chunk)
			if !answered && strings.Contains(all, "Pregunta: ") {
				answered = true
				_, err := in.Write([]byte("hola\r"))
				return err
			}
			return nil
		})
	if err != nil {
		t.Fatalf("RunPTY: %v\n%s", err, got.String())
	}
	if s := got.String(); !strings.Contains(s, "dijiste [hola] TERM=dumb") || strings.Contains(s, "\x1b") {
		t.Errorf("salida: %q", s)
	}
}

func TestRunPTYExitCode(t *testing.T) {
	bin := ptyScript(t, "echo adiós; exit 3")
	err := Runner{}.RunPTY(context.Background(), Cmd{Bin: bin}, func(string, io.Writer) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "código 3") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunPTYNotInstalled(t *testing.T) {
	err := Runner{}.RunPTY(context.Background(), Cmd{Bin: "copysse-no-existe-xyz"}, nil)
	if !errors.Is(err, ErrNotInstalled) {
		t.Fatalf("err = %v", err)
	}
}

// pidfile lee el PID que el programa dejó en path.
func pidfile(t *testing.T, path string) int {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if b, err := os.ReadFile(path); err == nil && strings.HasSuffix(string(b), "\n") {
			pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
			if err == nil {
				return pid
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("el programa no dejó su PID")
	return 0
}

func gone(pid int) bool {
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
			return true
		}
		// Un zombi aún responde: mira su estado.
		if b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat"); err == nil && strings.Contains(string(b), ") Z ") {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

// TestRunPTYCancelKillsTree: al cancelar se detienen el programa y su nieto.
func TestRunPTYCancelKillsTree(t *testing.T) {
	pf := filepath.Join(t.TempDir(), "nieto.pid")
	bin := ptyScript(t, `sh -c 'sleep 60 & echo $! > `+pf+`; wait' & echo listo; wait`)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errc := make(chan error, 1)
	go func() {
		errc <- Runner{}.RunPTY(ctx, Cmd{Bin: bin}, func(string, io.Writer) error { return nil })
	}()
	pid := pidfile(t, pf)
	cancel()
	select {
	case err := <-errc:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("RunPTY no volvió tras cancelar")
	}
	if !gone(pid) {
		_ = syscall.Kill(pid, syscall.SIGKILL)
		t.Error("el nieto sigue vivo")
	}
}

func TestRunPTYTimeout(t *testing.T) {
	bin := ptyScript(t, "sleep 30")
	err := Runner{}.RunPTY(context.Background(), Cmd{Bin: bin, Timeout: 300 * time.Millisecond},
		func(string, io.Writer) error { return nil })
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("err = %v", err)
	}
}

// TestRunPTYDone: tras ErrPTYDone, un programa que no termina se detiene y
// RunPTY no falla.
func TestRunPTYDone(t *testing.T) {
	if testing.Short() {
		t.Skip("espera ptyDoneGrace")
	}
	bin := ptyScript(t, "echo ya; sleep 60")
	start := time.Now()
	err := Runner{}.RunPTY(context.Background(), Cmd{Bin: bin, Timeout: time.Minute}, func(chunk string, _ io.Writer) error {
		if strings.Contains(chunk, "ya") {
			return ErrPTYDone
		}
		return nil
	})
	if err != nil || time.Since(start) > 30*time.Second {
		t.Fatalf("err = %v tras %s", err, time.Since(start))
	}
}

func TestRunPTYHandlerError(t *testing.T) {
	boom := errors.New("boom")
	bin := ptyScript(t, "echo hola; sleep 60")
	err := Runner{}.RunPTY(context.Background(), Cmd{Bin: bin}, func(string, io.Writer) error { return boom })
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
}

func TestRunPTYOutputLimit(t *testing.T) {
	bin := ptyScript(t, "while :; do echo xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx; done")
	err := Runner{}.RunPTY(context.Background(), Cmd{Bin: bin, MaxOutput: 64 << 10, Timeout: 20 * time.Second},
		func(string, io.Writer) error { return nil })
	if !errors.Is(err, ErrOutputTooLarge) {
		t.Fatalf("err = %v", err)
	}
}

func TestDescendantsOf(t *testing.T) {
	parent := map[int]int{2: 1, 3: 2, 4: 3, 5: 1, 6: 99}
	got := descendantsOf(2, parent)
	if len(got) != 2 || got[0] != 3 || got[1] != 4 {
		t.Errorf("descendientes de 2 = %v", got)
	}
}
