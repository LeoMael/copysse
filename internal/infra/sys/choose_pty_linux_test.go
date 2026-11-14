//go:build linux

package sys

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"copysse/internal/domain"
)

// ptyPair abre una pseudoterminal: lo que se escribe en master llega como
// entrada de la terminal slave.
func ptyPair(t *testing.T) (master, slave *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		t.Skipf("sin pseudoterminales: %v", err)
	}
	t.Cleanup(func() { master.Close() })
	fd := int(master.Fd())
	if err := unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0); err != nil {
		t.Fatalf("desbloquear pty: %v", err)
	}
	n, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
	if err != nil {
		t.Fatalf("número de pty: %v", err)
	}
	slave, err = os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		t.Fatalf("abrir pty: %v", err)
	}
	t.Cleanup(func() { slave.Close() })
	return master, slave
}

func TestTerminalChooserPTY(t *testing.T) {
	master, slave := ptyPair(t)
	var out bytes.Buffer
	ch := TerminalChooser{In: slave, Out: &out}
	_, _ = master.Write([]byte("x\n7\n3\n"))
	if i, err := ch.Choose(context.Background(), "Elige:", 3, 1); err != nil || i != 2 {
		t.Fatalf("elegida = %d, %v\n%s", i, err, out.String())
	}
	if strings.Count(out.String(), "del 1 al 3") != 2 {
		t.Errorf("salida: %q", out.String())
	}
	_, _ = master.Write([]byte("\n"))
	if i, err := ch.Choose(context.Background(), "Elige:", 3, 2); err != nil || i != 1 {
		t.Fatalf("Intro = %d, %v", i, err)
	}
	_, _ = master.Write([]byte("a\nb\nc\n"))
	if _, err := ch.Choose(context.Background(), "Elige:", 3, 1); !errors.Is(err, ErrNoChoice) {
		t.Fatalf("tres respuestas no válidas: %v", err)
	}
	// Ctrl+D (fin de la entrada) no elige la opción por defecto.
	_, _ = master.Write([]byte{4})
	if _, err := ch.Choose(context.Background(), "Elige:", 3, 1); !errors.Is(err, ErrNoChoice) {
		t.Fatalf("Ctrl+D: %v", err)
	}
	// TerminalConfirmer sigue leyendo bien con la lectura compartida.
	_, _ = master.Write([]byte("s\n"))
	if ok, err := (TerminalConfirmer{In: slave, Out: &out}).Confirm(context.Background(), domain.Confirmation{Text: "¿Sí?"}); err != nil || !ok {
		t.Fatalf("confirmar: %v %v", ok, err)
	}
	// Al final: la lectura abandonada al cancelar se quedaría con lo que
	// se escriba después.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if _, err := ch.Choose(ctx, "Elige:", 3, 1); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("cancelado: %v", err)
	}
}

func TestFilesExists(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a")
	if ok, err := (Files{}).Exists(context.Background(), p); err != nil || ok {
		t.Errorf("no existe: %v %v", ok, err)
	}
	_ = os.WriteFile(p, nil, 0o600)
	if ok, err := (Files{}).Exists(context.Background(), p); err != nil || !ok {
		t.Errorf("existe: %v %v", ok, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (Files{}).Exists(ctx, p); err == nil {
		t.Error("ctx cancelado sin error")
	}
}
