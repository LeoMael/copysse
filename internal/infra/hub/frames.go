package hub

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"copysse/internal/app"
)

// frameWriter recibe la salida de `fetch`: por cada objeto, una línea
// "<sha> <tamaño>" y sus bytes. Solo acepta los objetos pedidos, una vez y
// con el tamaño exacto que fija el índice (want: nombre → tamaño), escribe
// cada uno en un temporal 0600 y solo lo deja con su nombre si el sha256
// coincide. Tras un error descarta el resto (sin bloquear a ssh) y close lo
// devuelve.
type frameWriter struct {
	dir  string
	want map[string]int64
	// plain son los que no van cifrados (cambia la extensión con la que quedan).
	plain map[string]bool
	done  map[string]bool

	head []byte
	cur  string
	left int64
	f    *os.File
	h    hash.Hash
	err  error
}

func (w *frameWriter) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 && w.err == nil {
		if w.f == nil {
			p = w.header(p)
			continue
		}
		p = w.body(p)
	}
	return n, nil
}

// header acumula la línea de cabecera y abre el temporal del objeto.
func (w *frameWriter) header(p []byte) []byte {
	i := bytes.IndexByte(p, '\n')
	if i < 0 {
		w.head = append(w.head, p...)
		if len(w.head) > 200 {
			w.err = fmt.Errorf("%w: cabecera de objeto no válida", app.ErrIntegrity)
		}
		return nil
	}
	line := string(append(w.head, p[:i]...))
	w.head = nil
	w.err = w.open(line)
	return p[i+1:]
}

func (w *frameWriter) open(line string) error {
	sha, sizeText, _ := strings.Cut(line, " ")
	size, err := strconv.ParseInt(sizeText, 10, 64)
	want, asked := w.want[sha]
	if err != nil || !asked || w.done[sha] {
		return fmt.Errorf("%w: el servidor envió un objeto que no se pidió", app.ErrIntegrity)
	}
	if size != want {
		return fmt.Errorf("%w: el objeto %s… llega con %d bytes y el índice dice %d", app.ErrIntegrity, sha[:12], size, want)
	}
	f, err := os.OpenFile(filepath.Join(w.dir, sha+".age.part"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("guardar el objeto descargado: %w", err)
	}
	w.cur, w.left, w.f, w.h = sha, size, f, sha256.New()
	if size == 0 {
		w.err = w.finish()
	}
	return nil
}

// body escribe los bytes del objeto actual.
func (w *frameWriter) body(p []byte) []byte {
	k := int64(len(p))
	if k > w.left {
		k = w.left
	}
	chunk := p[:k]
	w.h.Write(chunk)
	if _, err := w.f.Write(chunk); err != nil {
		w.err = fmt.Errorf("guardar el objeto descargado: %w", err)
		return nil
	}
	w.left -= k
	if w.left == 0 {
		w.err = w.finish()
	}
	return p[k:]
}

// finish cierra el temporal y, si el sha256 coincide, le da su nombre.
func (w *frameWriter) finish() error {
	part := w.f.Name()
	err := w.f.Close()
	w.f = nil
	if err != nil {
		return err
	}
	if got := hex.EncodeToString(w.h.Sum(nil)); got != w.cur {
		_ = os.Remove(part)
		return fmt.Errorf("%w: el objeto %s… no coincide con su sha256", app.ErrIntegrity, w.cur[:12])
	}
	if err := os.Rename(part, filepath.Join(w.dir, objectFile(w.cur, w.plain[w.cur]))); err != nil {
		return err
	}
	if w.done == nil {
		w.done = map[string]bool{}
	}
	w.done[w.cur] = true
	return nil
}

// close termina: un objeto a medias es un error y su temporal se borra.
func (w *frameWriter) close() error {
	if w.f != nil {
		name := w.f.Name()
		_ = w.f.Close()
		_ = os.Remove(name)
		w.f = nil
		if w.err == nil {
			w.err = fmt.Errorf("%w: un objeto llegó incompleto", app.ErrIntegrity)
		}
	}
	return w.err
}
