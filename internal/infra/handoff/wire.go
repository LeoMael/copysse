// Package handoff es la infraestructura de «pasar el trabajo»
// (docs/SERVIDOR.md §5): lo que viaja por ssh entre los dos copysse (wire),
// el cliente de este equipo (Link), el lado del servidor (Space, Tmux) y
// los traspasos guardados aquí (Records).
package handoff

import (
	"archive/tar"
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Nombres de las piezas.
const (
	headerName = "handoff.json"
	maxHeader  = 4 << 20
	// maxNoise es lo que se descarta como mucho antes de la marca.
	maxNoise = 64 << 10
)

// Wire es app.HandoffWire: tras la marca, un tar plano con la cabecera
// primero y después las piezas. Al leer solo valen archivos normales con
// los nombres permitidos, sin repetir y con su tope.
type Wire struct{}

var _ app.HandoffWire = Wire{}

// errWire: lo que llegó no tiene la forma esperada.
var errWire = errors.New("lo que llegó del otro copysse no es válido")

// Write escribe la marca, la cabecera y las piezas.
func (Wire) Write(w io.Writer, header any, parts []app.WirePart) error {
	if _, err := io.WriteString(w, domain.HandoffMark+"\n"); err != nil {
		return err
	}
	head, err := json.Marshal(header)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(w)
	if err := writeEntry(tw, headerName, bytes.NewReader(head), int64(len(head))); err != nil {
		return err
	}
	for _, p := range parts {
		if err := writePart(tw, p); err != nil {
			return fmt.Errorf("enviar %s: %w", p.Name, err)
		}
	}
	return tw.Close()
}

func writePart(tw *tar.Writer, p app.WirePart) error {
	if p.Path == "" {
		return writeEntry(tw, p.Name, bytes.NewReader(p.Data), int64(len(p.Data)))
	}
	f, err := os.Open(p.Path)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("%s no es un archivo normal", filepath.Base(p.Path))
	}
	return writeEntry(tw, p.Name, f, fi.Size())
}

func writeEntry(tw *tar.Writer, name string, r io.Reader, size int64) error {
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: size, Typeflag: tar.TypeReg}); err != nil {
		return err
	}
	_, err := io.CopyN(tw, r, size)
	return err
}

// Read salta hasta la marca, lee la cabecera en header y deja las piezas
// en dir (0600). allowed da el tope de cada nombre (0 = no se admite).
func (Wire) Read(r io.Reader, dir string, header any, allowed func(string) int64) (map[string]string, error) {
	br := bufio.NewReader(r)
	if err := SkipToMark(br); err != nil {
		return nil, err
	}
	return readParts(br, dir, header, allowed)
}

// readParts lee el tar que sigue a la marca.
func readParts(br *bufio.Reader, dir string, header any, allowed func(string) int64) (map[string]string, error) {
	tr := tar.NewReader(br)
	if err := readHeader(tr, header); err != nil {
		return nil, err
	}
	got := map[string]string{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return got, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %v", errWire, err)
		}
		max := allowed(h.Name)
		if h.Typeflag != tar.TypeReg || max <= 0 || h.Size > max || got[h.Name] != "" {
			return nil, fmt.Errorf("%w: pieza %q", errWire, h.Name)
		}
		p := filepath.Join(dir, fmt.Sprintf("part-%d", len(got)))
		if err := savePart(tr, p, h.Size); err != nil {
			return nil, err
		}
		got[h.Name] = p
	}
}

func readHeader(tr *tar.Reader, header any) error {
	h, err := tr.Next()
	if err != nil || h.Name != headerName || h.Typeflag != tar.TypeReg || h.Size > maxHeader {
		return fmt.Errorf("%w: sin cabecera", errWire)
	}
	dec := json.NewDecoder(io.LimitReader(tr, h.Size))
	dec.DisallowUnknownFields()
	if err := dec.Decode(header); err != nil {
		return fmt.Errorf("%w: cabecera: %v", errWire, err)
	}
	return nil
}

func savePart(r io.Reader, p string, size int64) (err error) {
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	if _, err := io.CopyN(f, r, size); err != nil {
		return fmt.Errorf("%w: pieza cortada", errWire)
	}
	return nil
}

// SkipToMark descarta lo que haya antes de la línea de la marca (como mucho
// maxNoise bytes).
func SkipToMark(br *bufio.Reader) error {
	read := 0
	for read < maxNoise {
		line, err := br.ReadString('\n')
		read += len(line)
		if line == domain.HandoffMark+"\n" {
			return nil
		}
		if err != nil {
			break
		}
	}
	return fmt.Errorf("%w: el copysse del servidor no respondió (¿está instalado y es de la misma versión?)", errWire)
}
