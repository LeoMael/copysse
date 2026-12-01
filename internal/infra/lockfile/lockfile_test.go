package lockfile

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Con helperEnv, este binario coge el candado, lo dice y espera a morir.
const helperEnv = "COPYSSE_LOCK_HELPER"

func TestMain(m *testing.M) {
	if p := os.Getenv(helperEnv); p != "" {
		if _, err := Acquire(context.Background(), p, time.Second); err != nil {
			os.Exit(3)
		}
		_, _ = os.Stdout.WriteString("listo\n")
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestExclusive(t *testing.T) {
	ctx, p := context.Background(), filepath.Join(t.TempDir(), "config", "x.lock")
	a, err := Acquire(ctx, p, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Acquire(ctx, p, 50*time.Millisecond); !errors.Is(err, ErrBusy) {
		t.Errorf("dos a la vez: %v", err)
	}
	time.AfterFunc(50*time.Millisecond, a.Release)
	b, err := Acquire(ctx, p, 5*time.Second)
	if err != nil {
		t.Fatalf("no esperó: %v", err)
	}
	gone, cancel := context.WithTimeout(ctx, 30*time.Millisecond)
	defer cancel()
	if _, err := Acquire(gone, p, time.Minute); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("cancelado: %v", err)
	}
	b.Release()
	b.Release() // dos veces no hace nada
	(*Lock)(nil).Release()
	if runtime.GOOS == "windows" {
		return
	}
	link := p + ".enlace"
	if err := os.Symlink(p, link); err != nil {
		t.Fatal(err)
	}
	if _, err := Acquire(ctx, link, 0); err == nil {
		t.Error("siguió un enlace")
	}
}

// En uso, cancelado o con un archivo que no vale: ni descriptores ni gorutinas.
func TestNoLeaks(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	p := filepath.Join(dir, "x.lock")
	busy, err := Acquire(ctx, p, 0)
	if err != nil {
		t.Fatal(err)
	}
	gone, cancel := context.WithCancel(ctx)
	cancel()
	files, routines := openFDs(t), runtime.NumGoroutine()
	for range 50 {
		_, err1 := Acquire(ctx, p, 0)
		_, err2 := Acquire(gone, p, time.Minute)
		_, err3 := Acquire(ctx, dir, 0) // una carpeta
		late, stop := context.WithTimeout(ctx, time.Millisecond)
		_, err4 := Acquire(late, p, time.Minute)
		stop()
		if err1 == nil || err2 == nil || err3 == nil || err4 == nil {
			t.Fatal(err1, err2, err3, err4)
		}
	}
	busy.Release()
	for range 50 {
		l, err := Acquire(ctx, p, 0)
		if err != nil {
			t.Fatal(err)
		}
		l.Release()
	}
	if n := openFDs(t); n >= files && files > 0 { // busy ya se cerró
		t.Errorf("descriptores: %d antes, %d después", files, n)
	}
	if n := runtime.NumGoroutine(); n > routines {
		t.Errorf("gorutinas: %d antes, %d después", routines, n)
	}
}

// openFDs son los descriptores abiertos de este proceso (0 = no se sabe).
func openFDs(t *testing.T) int {
	t.Helper()
	ents, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		return 0
	}
	return len(ents)
}

// Otro proceso lo tiene y muere sin soltarlo: queda libre.
func TestDeadOwner(t *testing.T) {
	ctx, p := context.Background(), filepath.Join(t.TempDir(), "x.lock")
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), helperEnv+"="+p)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	if line, err := bufio.NewReader(out).ReadString('\n'); err != nil {
		t.Fatal(line, err)
	}
	if _, err := Acquire(ctx, p, 0); !errors.Is(err, ErrBusy) {
		t.Errorf("lo tiene otro proceso: %v", err)
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	l, err := Acquire(ctx, p, 5*time.Second)
	if err != nil {
		t.Fatalf("candado muerto: %v", err)
	}
	l.Release()
}
