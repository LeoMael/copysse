package jsonlog

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
)

// MaxLine es lo más larga que puede ser una línea para leerla.
const MaxLine = 32 << 20

// ErrStop, devuelto por la función de Each, para sin error.
var ErrStop = errors.New("basta")

// ctxEvery es cada cuántas líneas se mira si se canceló.
const ctxEvery = 256

// Each pasa a fn cada línea no vacía de r (sin el salto; solo vale durante
// la llamada) y dice cuántas se saltó por pasar de max bytes.
func Each(ctx context.Context, r io.Reader, max int, fn func(line []byte) error) (skipped int, err error) {
	br := bufio.NewReaderSize(r, 256<<10)
	var buf []byte
	for n := 0; ; n++ {
		if n%ctxEvery == 0 && ctx.Err() != nil {
			return skipped, ctx.Err()
		}
		line, long, rerr := readLine(br, buf[:0], max)
		buf = line
		if long {
			skipped++
		} else if b := bytes.TrimSpace(line); len(b) > 0 {
			if err := fn(b); errors.Is(err, ErrStop) {
				return skipped, nil
			} else if err != nil {
				return skipped, err
			}
		}
		if rerr == io.EOF {
			return skipped, nil
		}
		if rerr != nil {
			return skipped, rerr
		}
	}
}

// readLine lee una línea en buf; long dice que pasaba de max y se descartó.
func readLine(br *bufio.Reader, buf []byte, max int) (line []byte, long bool, err error) {
	for {
		part, err := br.ReadSlice('\n')
		if !long && len(buf)+len(part) > max {
			buf, long = buf[:0], true
		}
		if !long {
			buf = append(buf, part...)
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			return buf, long, err
		}
	}
}

// Decode lee el objeto JSON b en v; false si no es JSON. Un campo con un tipo
// inesperado se deja vacío: los demás valen.
func Decode(b []byte, v any) bool {
	err := json.Unmarshal(b, v)
	var typ *json.UnmarshalTypeError
	return err == nil || errors.As(err, &typ)
}
