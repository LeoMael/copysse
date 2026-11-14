package pathmap

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"copysse/internal/fsplan"
)

// bufSize es el búfer de lectura y escritura (las líneas pueden ser más
// largas: se leen enteras).
const bufSize = 1 << 20

// JSONL devuelve una transformación para fsx que reescribe línea a línea con
// RewriteLine. Conserva los finales "\n" y "\r\n" y la presencia o ausencia
// del salto final. Las líneas que no son JSON válido se copian tal cual y se
// cuentan en Stats.Invalid; Stats.Changed cuenta las líneas modificadas.
func JSONL(paths []KeyPath, m Mapper) fsplan.Transform {
	t := buildTrie(paths)
	return func(dst io.Writer, src io.Reader) (fsplan.Stats, error) {
		return rewriteStream(dst, src, t, m)
	}
}

func rewriteStream(dst io.Writer, src io.Reader, t *trie, m Mapper) (fsplan.Stats, error) {
	var st fsplan.Stats
	r := bufio.NewReaderSize(src, bufSize)
	w := bufio.NewWriterSize(dst, bufSize)
	for lineNo := 1; ; lineNo++ {
		data, rerr := r.ReadBytes('\n')
		if rerr != nil && rerr != io.EOF {
			return st, fmt.Errorf("leyendo la línea %d: %w", lineNo, rerr)
		}
		if len(data) > 0 {
			if err := rewriteOne(w, data, t, m, &st); err != nil {
				return st, fmt.Errorf("línea %d: %w", lineNo, err)
			}
		}
		if rerr == io.EOF {
			break
		}
	}
	if err := w.Flush(); err != nil {
		return st, fmt.Errorf("escribiendo: %w", err)
	}
	return st, nil
}

func rewriteOne(w io.Writer, data []byte, t *trie, m Mapper, st *fsplan.Stats) error {
	body, ending := splitEnding(data)
	out := body
	if len(bytes.TrimSpace(body)) > 0 && !json.Valid(body) {
		st.Invalid++
	} else {
		var changed bool
		var err error
		if out, changed, err = rewriteLine(body, t, m); err != nil {
			return err
		}
		if changed {
			st.Changed++
		}
	}
	if _, err := w.Write(out); err != nil {
		return err
	}
	_, err := w.Write(ending)
	return err
}

// splitEnding separa "\n" o "\r\n" del final de data.
func splitEnding(data []byte) (body, ending []byte) {
	if bytes.HasSuffix(data, []byte("\r\n")) {
		return data[:len(data)-2], data[len(data)-2:]
	}
	if bytes.HasSuffix(data, []byte("\n")) {
		return data[:len(data)-1], data[len(data)-1:]
	}
	return data, nil
}
