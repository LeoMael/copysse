//go:build !windows

package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"
)

// importing es un `session import` en otro proceso, parado en la pregunta del
// destino con el paquete ya extraído en claro en la carpeta temporal.
type importing struct {
	*exec.Cmd
	in  *os.File // extremo de escritura de su entrada
	out *os.File // extremo de lectura de su salida
	// wait es Cmd.Wait una sola vez, también si lo piden dos a la vez.
	wait func() error
}

// sighup: si la batería se lanzó con nohup, SIGHUP llega ignorada y aquí no
// corta nada (TestNohup).
func sighup() bool { return !signal.Ignored(syscall.SIGHUP) }

func startImport(t *testing.T, pkg string) *importing {
	t.Helper()
	return startImportWith(t, exec.Command(os.Args[0], "session", "import", pkg))
}

func startImportWith(t *testing.T, cmd *exec.Cmd) *importing {
	t.Helper()
	inR, inW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	p := &importing{Cmd: cmd, in: inW, out: outR, wait: sync.OnceValue(cmd.Wait)}
	p.Env = append(os.Environ(), asCLIEnv+"=1")
	p.Stdin, p.Stdout, p.Stderr = inR, outW, outW
	if err := p.Start(); err != nil {
		t.Fatal(err)
	}
	_, _ = inR.Close(), outW.Close()
	t.Cleanup(func() { _ = p.Process.Kill(); _ = p.wait(); _ = p.in.Close(); _ = p.out.Close() })
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if left := tempLeft(t); len(left) > 0 {
			if plain, _ := filepath.Glob(filepath.Join(os.Getenv("TMPDIR"), "*", "*", "*", "*", "claude", "session", "*")); len(plain) > 0 {
				return p
			}
		}
		if time.Now().After(end) {
			t.Fatal("no llegó a extraer el paquete")
		}
	}
}

func tempLeft(t *testing.T) []string {
	t.Helper()
	left, err := filepath.Glob(filepath.Join(os.Getenv("TMPDIR"), "copysse-*"))
	if err != nil {
		t.Fatal(err)
	}
	return left
}

// Con cualquier salida que no sea SIGKILL (una señal, la terminal que se
// cierra, quien lo lanzó que muere), el paquete en claro se borra; lo que deja
// un SIGKILL lo borra el siguiente copysse nada más arrancar.
func TestSignalsCleanTemp(t *testing.T) {
	home := sessEnv(t)
	pkg := filepath.Join(home, "p.copysse")
	hostileBundle(t, pkg, filepath.Join(home, "repo"), "")
	sig := func(s syscall.Signal) func(*importing) { return func(p *importing) { _ = p.Process.Signal(s) } }
	for name, end := range map[string]func(*importing){
		"SIGINT": sig(syscall.SIGINT), "SIGTERM": sig(syscall.SIGTERM), "SIGHUP": sig(syscall.SIGHUP), "SIGQUIT": sig(syscall.SIGQUIT),
		"dos señales seguidas": func(p *importing) { sig(syscall.SIGTERM)(p); sig(syscall.SIGINT)(p) },
		"SIGPIPE y fin":        func(p *importing) { sig(syscall.SIGPIPE)(p); _ = p.out.Close(); _ = p.in.Close() },
		"sin padre":            func(p *importing) { _ = p.in.Close(); _ = p.out.Close() },
		"responde no":          func(p *importing) { _, _ = io.WriteString(p.in, "n\n") },
	} {
		t.Run(name, func(t *testing.T) {
			if name == "SIGHUP" && !sighup() {
				t.Skip("SIGHUP llega ignorada (nohup)")
			}
			p := startImport(t, pkg)
			end(p)
			done := make(chan error, 1)
			go func() { done <- p.wait() }()
			select {
			case err := <-done:
				var ee *exec.ExitError
				if errors.As(err, &ee) && !ee.Exited() {
					t.Errorf("no salió por su pie: %v", err)
				}
			case <-time.After(15 * time.Second):
				t.Fatal("no terminó")
			}
			if left := tempLeft(t); len(left) != 0 {
				t.Errorf("quedaron %v", left)
			}
		})
	}
	p := startImport(t, pkg)
	_ = p.Process.Kill()
	_ = p.wait()
	if len(tempLeft(t)) == 0 {
		t.Fatal("SIGKILL no dejó nada: la prueba no prueba nada")
	}
	cmd := exec.Command(os.Args[0], "version")
	cmd.Env = append(os.Environ(), asCLIEnv+"=1")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if left := tempLeft(t); len(left) != 0 {
		t.Errorf("el siguiente copysse no barrió %v", left)
	}
}

// Con nohup, cerrar la terminal no corta la orden (signal.Notify volvería a
// activar una señal que llegó ignorada).
func TestNohup(t *testing.T) {
	home := sessEnv(t)
	pkg := filepath.Join(home, "p.copysse")
	hostileBundle(t, pkg, filepath.Join(home, "repo"), "")
	p := startImportWith(t, exec.Command("/bin/sh", "-c", `trap "" HUP; exec "$0" session import "$1"`, os.Args[0], pkg))
	_ = p.Process.Signal(syscall.SIGHUP)
	time.Sleep(200 * time.Millisecond)
	if len(tempLeft(t)) == 0 {
		t.Error("SIGHUP cortó una orden lanzada con nohup")
	}
	_, _ = io.WriteString(p.in, "n\n")
	_ = p.wait()
	if left := tempLeft(t); len(left) != 0 {
		t.Errorf("quedaron %v", left)
	}
}
