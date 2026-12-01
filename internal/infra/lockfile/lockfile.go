// Package lockfile da un candado exclusivo entre procesos (y entre partes de
// un mismo proceso) sobre un archivo: flock en Unix y LockFileEx en Windows.
// El sistema lo suelta solo cuando el proceso termina, así que nunca queda
// un candado muerto. El archivo se queda en el disco, vacío: borrarlo
// permitiría que dos procesos bloquearan archivos distintos.
package lockfile

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ErrBusy: otro tiene el candado y no lo soltó a tiempo.
var ErrBusy = errors.New("otra orden de copysse lo está usando ahora")

// DefaultWait es la espera normal a que otro termine.
const DefaultWait = 5 * time.Second

// poll es cada cuánto se vuelve a probar.
const poll = 20 * time.Millisecond

// Lock es un candado cogido. Hay que soltarlo con Release.
type Lock struct {
	once sync.Once
	f    *os.File
}

// Acquire coge el candado de path y espera como mucho wait a que esté libre
// (0 = un solo intento); pasado ese tiempo es ErrBusy. Crea el archivo
// (0600) y su carpeta (0700). No sigue un enlace en path.
func Acquire(ctx context.Context, path string, wait time.Duration) (*Lock, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("crear la carpeta del candado: %w", err)
	}
	f, err := open(path, os.O_CREATE)
	if err != nil {
		return nil, fmt.Errorf("abrir el candado: %w", err)
	}
	if err := take(ctx, f, time.Now().Add(wait)); err != nil {
		_ = f.Close()
		return nil, err
	}
	return &Lock{f: f}, nil
}

// TryExisting coge el candado de path sin crear nada y sin esperar: si otro lo
// tiene es ErrBusy y, si no está, fs.ErrNotExist.
func TryExisting(path string) (*Lock, error) {
	f, err := open(path, 0)
	if err != nil {
		return nil, fmt.Errorf("abrir el candado: %w", err)
	}
	if err := take(context.Background(), f, time.Now()); err != nil {
		_ = f.Close()
		return nil, err
	}
	return &Lock{f: f}, nil
}

// Holds dice si el archivo que hay ahora en path es el de este candado (otro
// pudo borrarlo mientras se esperaba).
func (l *Lock) Holds(path string) bool {
	mine, err := l.f.Stat()
	if err != nil {
		return false
	}
	now, err := os.Lstat(path)
	return err == nil && os.SameFile(mine, now)
}

// open abre path, que tiene que ser un archivo normal.
func open(path string, create int) (*os.File, error) {
	if fi, err := os.Lstat(path); err == nil && !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%s no es un archivo normal (¿un enlace?): no lo uso", path)
	}
	return os.OpenFile(path, os.O_RDWR|create|noFollow, 0o600)
}

func take(ctx context.Context, f *os.File, until time.Time) error {
	for {
		err := tryLock(f)
		if err == nil {
			return nil
		}
		if !errors.Is(err, ErrBusy) {
			return fmt.Errorf("bloquear %s: %w", f.Name(), err)
		}
		if !time.Now().Before(until) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(poll):
		}
	}
}

// Release suelta el candado. Se puede llamar varias veces, o sobre nil.
func (l *Lock) Release() {
	if l == nil {
		return
	}
	l.once.Do(func() {
		_ = unlock(l.f)
		_ = l.f.Close()
	})
}
