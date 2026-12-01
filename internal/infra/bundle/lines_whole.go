package bundle

import (
	"bytes"
	"encoding/json"
	"io"
)

// tailChunk es de cuánto en cuánto se busca hacia atrás el último salto.
const tailChunk = 64 << 10

// wholeLines es cuánto de r (size bytes de JSONL) va en el paquete: el tramo
// tras el último '\n' (o todo, si no hay ninguno) se conserva solo si es JSON
// válido. Así se descarta una línea a medio escribir de una sesión abierta,
// pero no una última línea completa a la que solo le falta el salto final.
func wholeLines(r io.ReaderAt, size int64) (int64, error) {
	end, err := lastNewline(r, size)
	if err != nil || end == size {
		return size, err
	}
	tail := make([]byte, size-end)
	if _, err := io.ReadFull(io.NewSectionReader(r, end, size-end), tail); err != nil {
		return 0, err
	}
	if json.Valid(tail) {
		return size, nil
	}
	return end, nil
}

// lastNewline es la posición siguiente al último '\n' (0 si no hay).
func lastNewline(r io.ReaderAt, size int64) (int64, error) {
	buf := make([]byte, tailChunk)
	for end := size; end > 0; {
		start := max(end-tailChunk, 0)
		part := buf[:end-start]
		if _, err := io.ReadFull(io.NewSectionReader(r, start, end-start), part); err != nil {
			return 0, err
		}
		if i := bytes.LastIndexByte(part, '\n'); i >= 0 {
			return start + int64(i) + 1, nil
		}
		end = start
	}
	return 0, nil
}

// cutPartialLine es wholeLines de data.
func cutPartialLine(data []byte) []byte {
	n, _ := wholeLines(bytes.NewReader(data), int64(len(data))) // leer de la memoria no falla
	return data[:n]
}
