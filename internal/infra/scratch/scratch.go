// Package scratch da las carpetas temporales privadas de copysse (paquetes en
// claro mientras se cifran, se instalan o se leen) y barre las que dejó un
// proceso que no pudo borrarlas (SIGKILL, un corte de luz).
//
// Cada carpeta lleva dentro una marca (que la creó copysse: sin ella no se
// borra) y un candado que su proceso tiene cogido mientras la usa
// (infra/lockfile: el sistema lo suelta cuando el proceso muere). Así se sabe
// al momento, sin esperar y sin fiarse del pid, si alguien la usa.
package scratch

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"copysse/internal/infra/lockfile"
)

const (
	// lockName es el candado, markName la marca y workName la carpeta que se
	// entrega: así quien la usa no los ve.
	lockName = ".copysse-lock"
	markName = ".copysse-scratch"
	workName = "d"
	// lockWait es la espera a un barrido que mira la carpeta recién creada.
	lockWait = time.Second
	// retries: un barrido puede llevarse la carpeta entre crear el candado y
	// cogerlo.
	retries = 5
)

// New crea una carpeta privada (0700) bajo parent ("" = la temporal del
// sistema) y devuelve su ruta y cómo borrarla (se puede llamar varias veces).
func New(parent, prefix string) (string, func() error, error) {
	for try := 0; ; try++ {
		outer, err := os.MkdirTemp(parent, prefix)
		if err != nil {
			return "", nil, err
		}
		mark := markText(filepath.Base(outer))
		if err := os.WriteFile(filepath.Join(outer, markName), []byte(mark), 0o600); err != nil {
			return "", nil, errors.Join(err, os.RemoveAll(outer))
		}
		l, err := hold(outer)
		if err != nil && try < retries {
			_ = os.RemoveAll(outer)
			continue
		}
		dir := filepath.Join(outer, workName)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			l.Release()
			return "", nil, errors.Join(err, os.RemoveAll(outer))
		}
		live.Add(1)
		var once sync.Once
		return dir, func() error {
			err := remove(outer, l, os.RemoveAll, os.RemoveAll)
			once.Do(func() { live.Add(-1) })
			return err
		}, nil
	}
}

// markText es la marca de una carpeta que se llama name.
func markText(name string) string { return "copysse: carpeta temporal " + name + "\n" }

// live son las carpetas de New de este proceso aún sin borrar.
var live atomic.Int64

// Live es cuántas carpetas de New tiene este proceso sin borrar: quien va a
// salir espera a que sean 0.
func Live() int { return int(live.Load()) }

// Outer es la carpeta que creó New (la que lleva el prefijo) de dir.
func Outer(dir string) string { return filepath.Dir(dir) }

// errSwept: un barrido se llevó la carpeta antes de coger su candado.
var errSwept = errors.New("un barrido se llevó la carpeta temporal")

// hold coge el candado de outer. En un sistema de archivos sin candados no
// hay (nil): esa carpeta se barre por su antigüedad.
func hold(outer string) (*lockfile.Lock, error) {
	path := filepath.Join(outer, lockName)
	l, err := lockfile.Acquire(context.Background(), path, lockWait)
	switch {
	case errors.Is(err, lockfile.ErrBusy):
		return nil, errSwept
	case err != nil:
		_ = os.Remove(path)
		return nil, nil
	case !l.Holds(path):
		l.Release()
		return nil, errSwept
	}
	return l, nil
}

// remove borra outer con l cogido: primero lo de dentro y al final la carpeta
// vacía, con last. Si cortan el proceso a mitad o algo no se deja borrar, la
// marca sigue ahí y el siguiente barrido acaba. En Windows no se puede borrar
// un archivo abierto: se suelta antes (y si un barrido lo abre justo entonces,
// se espera).
func remove(outer string, l *lockfile.Lock, rm, last func(string) error) error {
	defer l.Release()
	if err := rm(filepath.Join(outer, workName)); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		return removeShell(outer, last)
	}
	l.Release()
	err := removeShell(outer, last)
	for i := 0; i < retries && err != nil; i++ {
		time.Sleep(50 * time.Millisecond)
		err = removeShell(outer, last)
	}
	return err
}

// removeShell borra el candado, la marca y la carpeta.
func removeShell(outer string, last func(string) error) error {
	for _, name := range []string{lockName, markName} {
		if err := os.Remove(filepath.Join(outer, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if err := last(outer); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
