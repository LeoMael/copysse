package jsonlog

import (
	"bytes"
	"io"
)

const (
	// wholeBelow: un registro de hasta este tamaño se lee entero.
	wholeBelow = 1 << 20
	// window es lo que se lee de cada punta de uno mayor…
	window = 256 << 10
	// …y maxWindow, hasta dónde crece si no hay ni una línea entera (p. ej.
	// una imagen pegada).
	maxWindow = 8 << 20
)

// Sample son líneas enteras de un registro: todas o las de sus dos puntas.
type Sample struct {
	Head, Tail [][]byte // sin saltos; Tail, vacía si Whole
	Whole      bool
	// Bytes es lo que ocupan las líneas leídas y Size, el registro.
	Bytes, Size int64
}

// Lines son todas las líneas leídas, en orden.
func (s *Sample) Lines() [][]byte {
	return append(append(make([][]byte, 0, len(s.Head)+len(s.Tail)), s.Head...), s.Tail...)
}

// Scale extrapola n, contado en las líneas leídas, al registro entero.
func (s *Sample) Scale(n int) int {
	if s.Whole || s.Bytes == 0 {
		return n
	}
	return int(float64(n) * float64(s.Size) / float64(s.Bytes))
}

// Read toma la muestra de un registro de size bytes.
func Read(r io.ReaderAt, size int64) (*Sample, error) {
	s := &Sample{Size: size}
	if size <= wholeBelow {
		data, err := readAt(r, 0, size)
		if err != nil {
			return nil, err
		}
		s.Head, s.Bytes, s.Whole = split(data), int64(len(data)), true
		return s, nil
	}
	head, err := headOf(r, size)
	if err != nil {
		return nil, err
	}
	tail, err := tailOf(r, size)
	if err != nil {
		return nil, err
	}
	s.Head, s.Tail, s.Bytes = split(head), split(tail), int64(len(head)+len(tail))
	return s, nil
}

// headOf son las líneas enteras del principio.
func headOf(r io.ReaderAt, size int64) ([]byte, error) {
	for n := int64(window); ; n *= 4 {
		data, err := readAt(r, 0, min(n, size/2))
		if err != nil {
			return nil, err
		}
		if i := bytes.LastIndexByte(data, '\n'); i >= 0 || n >= min(maxWindow, size/2) {
			return data[:i+1], nil
		}
	}
}

// tailOf son las líneas enteras del final.
func tailOf(r io.ReaderAt, size int64) ([]byte, error) {
	for n := int64(window); ; n *= 4 {
		k := min(n, size-size/2)
		data, err := readAt(r, size-k, k)
		if err != nil {
			return nil, err
		}
		if i := bytes.IndexByte(data, '\n'); i >= 0 && i+1 < len(data) {
			return data[i+1:], nil
		}
		if n >= min(maxWindow, size-size/2) {
			return nil, nil
		}
	}
}

// readAt lee n bytes desde off (menos si el registro se acortó).
func readAt(r io.ReaderAt, off, n int64) ([]byte, error) {
	buf := make([]byte, n)
	got, err := r.ReadAt(buf, off)
	if err == io.EOF {
		err = nil
	}
	return buf[:got], err
}

func split(data []byte) [][]byte {
	var out [][]byte
	for _, l := range bytes.Split(data, []byte{'\n'}) {
		if l = bytes.TrimSpace(l); len(l) > 0 {
			out = append(out, l)
		}
	}
	return out
}
