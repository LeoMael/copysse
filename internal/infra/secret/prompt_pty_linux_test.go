//go:build linux

package secret

import (
	"bytes"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// openPTY abre un par maestro/esclavo de pseudoterminal.
func openPTY(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	m, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Skipf("sin pty: %v", err)
	}
	t.Cleanup(func() { m.Close() })
	if err := unix.IoctlSetPointerInt(int(m.Fd()), unix.TIOCSPTLCK, 0); err != nil {
		t.Skipf("unlockpt: %v", err)
	}
	n, err := unix.IoctlGetInt(int(m.Fd()), unix.TIOCGPTN)
	if err != nil {
		t.Skipf("ptsname: %v", err)
	}
	s, err := os.OpenFile("/dev/pts/"+strconv.Itoa(n), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("abrir el esclavo: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return m, s
}

func echoOn(t *testing.T, f *os.File) bool {
	t.Helper()
	tio, err := unix.IoctlGetTermios(int(f.Fd()), unix.TCGETS)
	if err != nil {
		t.Fatal(err)
	}
	return tio.Lflag&unix.ECHO != 0
}

// Con una pty de verdad: Ctrl+C durante la lectura sin eco deja el eco como
// estaba (la señal se inyecta para no enviar SIGINT al proceso de pruebas).
func TestReadHiddenInterruptPTY(t *testing.T) {
	_, slave := openPTY(t)
	if !echoOn(t, slave) {
		t.Skip("la pty empieza sin eco")
	}
	notify, sig, _ := fakeSignals()
	p := &Prompt{In: slave, Out: &bytes.Buffer{}, notify: notify}
	res := make(chan error, 1)
	go func() {
		_, err := p.ReadHidden("Frase de paso: ")
		res <- err
	}()
	deadline := time.Now().Add(5 * time.Second)
	for echoOn(t, slave) {
		if time.Now().After(deadline) {
			t.Fatal("ReadHidden no quitó el eco")
		}
		time.Sleep(5 * time.Millisecond)
	}
	sig <- os.Interrupt
	select {
	case err := <-res:
		if !errors.Is(err, ErrInterrupted) {
			t.Fatalf("err = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ReadHidden no volvió")
	}
	if !echoOn(t, slave) {
		t.Fatal("la terminal quedó sin eco")
	}
}
