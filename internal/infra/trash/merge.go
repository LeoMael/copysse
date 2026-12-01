package trash

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"copysse/internal/domain"
)

// mergeMode es qué hacer con lo que choca al devolver algo a la cuenta.
type mergeMode int

const (
	strict mergeMode = iota // nada se mueve: es un conflicto
	keep                    // se queda en la papelera
	beside                  // va al lado, con otro nombre
)

// step es un movimiento de la papelera a la cuenta.
type step struct{ src, dst string }

// plan es cómo devolver una entrada. No pisa nada: lo que ya está igual en la
// cuenta (una copia entre discos que no llegó a borrar el original) sobra en
// la papelera.
type plan struct {
	m     *mover
	mode  mergeMode
	moves []step
	same  []string // copias en la papelera de lo que está igual en la cuenta
	aside []string // dónde quedará lo que choca (beside)
}

// plan mira todos los archivos de la entrada antes de mover nada. Con keep,
// lo que no se puede mirar se queda y se sigue con lo demás.
func (m *mover) plan(mode mergeMode) (*plan, error) {
	p := &plan{m: m, mode: mode}
	var errs []error
	for _, f := range m.e.Files {
		if err := p.file(f); err != nil && mode != keep {
			return nil, err
		} else if err != nil {
			errs = append(errs, err)
		}
	}
	return p, errors.Join(errs...)
}

func (p *plan) file(f domain.TrashFile) error {
	src, dst := p.m.stored(f), p.m.live(f)
	if !there(src) {
		if p.mode == strict && !there(dst) {
			return fmt.Errorf("a la papelera le falta %s: %w", f.Path, fs.ErrNotExist)
		}
		return nil
	}
	if err := p.m.reachable(f); err != nil {
		return err
	}
	return p.add(src, dst)
}

func (p *plan) add(src, dst string) error {
	d, err := os.Lstat(dst)
	if errors.Is(err, fs.ErrNotExist) {
		p.moves = append(p.moves, step{src, dst})
		return nil
	}
	if err != nil {
		return err
	}
	s, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if s.IsDir() && d.IsDir() {
		return p.addDir(src, dst)
	}
	equal, err := sameContent(src, s, dst, d)
	if err != nil {
		return err
	}
	if equal {
		p.same = append(p.same, src)
		return nil
	}
	return p.clash(src, dst)
}

func (p *plan) clash(src, dst string) error {
	switch p.mode {
	case strict:
		return conflict(dst)
	case keep:
		return nil
	}
	aside := dst + ".copysse-" + p.m.e.ID
	if there(aside) {
		return conflict(aside)
	}
	p.moves, p.aside = append(p.moves, step{src, aside}), append(p.aside, aside)
	return nil
}

// addDir mezcla la carpeta src con dst. Estrictamente solo vale si dst es
// parte de src (lo que quedó de un original a medio borrar).
func (p *plan) addDir(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := p.add(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
			return err
		}
	}
	if p.mode != strict {
		return nil
	}
	if entries, err = os.ReadDir(dst); err != nil {
		return err
	}
	for _, e := range entries {
		if !there(filepath.Join(src, e.Name())) {
			return conflict(dst)
		}
	}
	return nil
}

// sameContent dice si son el mismo archivo (contenido) o el mismo enlace.
func sameContent(a string, ai fs.FileInfo, b string, bi fs.FileInfo) (bool, error) {
	if ai.Mode().Type() != bi.Mode().Type() {
		return false, nil
	}
	if ai.Mode()&fs.ModeSymlink != 0 {
		x, err1 := os.Readlink(a)
		y, err2 := os.Readlink(b)
		return x == y, errors.Join(err1, err2)
	}
	if !ai.Mode().IsRegular() || ai.Size() != bi.Size() {
		return false, nil
	}
	return sameBytes(a, b)
}

func sameBytes(a, b string) (bool, error) {
	fa, err := os.Open(a)
	if err != nil {
		return false, err
	}
	defer fa.Close()
	fb, err := os.Open(b)
	if err != nil {
		return false, err
	}
	defer fb.Close()
	x, y := make([]byte, 64<<10), make([]byte, 64<<10)
	for {
		n, err1 := io.ReadFull(fa, x)
		k, err2 := io.ReadFull(fb, y)
		if !bytes.Equal(x[:n], y[:k]) {
			return false, nil
		}
		end1, end2 := isEnd(err1), isEnd(err2)
		if err1 != nil && !end1 || err2 != nil && !end2 {
			return false, errors.Join(err1, err2)
		}
		if end1 || end2 {
			return end1 && end2, nil
		}
	}
}

func isEnd(err error) bool { return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) }

// apply hace los movimientos; si uno falla, deshace los anteriores (con keep
// no: sigue con los demás).
func (p *plan) apply() error {
	var errs []error
	for i, s := range p.moves {
		err := p.m.back(s.src, s.dst)
		if err != nil && p.mode != keep {
			return errors.Join(fmt.Errorf("restaurar: %w", err), p.undo(p.moves[:i+1]))
		}
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// undo vuelve a meter en la papelera lo que se movió, lo último primero. Lo
// que está en los dos sitios se deja: no se pierde nada.
func (p *plan) undo(moves []step) error {
	var errs []error
	for i := len(moves) - 1; i >= 0; i-- {
		s := moves[i]
		if !there(s.dst) || there(s.src) {
			continue // no se movió, o sigue entero en la papelera
		}
		_, err := p.m.mv.MoveAside(s.dst, filepath.Dir(s.src), filepath.Base(s.src))
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// finish quita de la papelera las copias que sobran.
func (p *plan) finish() error {
	var errs []error
	for _, src := range p.same {
		errs = append(errs, os.Remove(src))
	}
	return errors.Join(errs...)
}
