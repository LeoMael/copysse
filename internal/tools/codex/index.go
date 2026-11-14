package codex

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"copysse/internal/infra/text"
)

// indexEntry es una línea de session_index.jsonl.
type indexEntry struct {
	ID         string `json:"id"`
	ThreadName string `json:"thread_name"`
	UpdatedAt  string `json:"updated_at"`
}

// readIndex lee <home>/session_index.jsonl y devuelve la última entrada de
// cada ID (el archivo solo crece: un renombrado añade otra línea). Las
// líneas ilegibles se saltan. Si el archivo no existe, mapa vacío.
func readIndex(home string) (map[string]indexEntry, error) {
	f, err := os.Open(filepath.Join(home, IndexFile))
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]indexEntry{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("abrir el índice de sesiones: %w", err)
	}
	defer f.Close()
	return parseIndex(f)
}

func parseIndex(rd io.Reader) (map[string]indexEntry, error) {
	res := map[string]indexEntry{}
	r := bufio.NewReaderSize(rd, 1<<16)
	for {
		b, rerr := r.ReadBytes('\n')
		var e indexEntry
		if len(bytes.TrimSpace(b)) > 0 && json.Unmarshal(b, &e) == nil && e.ID != "" {
			res[e.ID] = e
		}
		if rerr == io.EOF {
			return res, nil
		}
		if rerr != nil {
			return nil, fmt.Errorf("leer el índice de sesiones: %w", rerr)
		}
	}
}

// sanitized devuelve e con los textos saneados (vienen del disco o de un
// paquete y acaban en el índice de Codex).
func (e indexEntry) sanitized() indexEntry {
	e.ThreadName, e.UpdatedAt = text.Sanitize(e.ThreadName), text.Sanitize(e.UpdatedAt)
	return e
}

// marshalIndex codifica una entrada del índice como una línea JSONL (igual
// que la escribe Codex, sin escapar HTML).
func marshalIndex(e indexEntry) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(e); err != nil {
		return nil, fmt.Errorf("codificar el índice: %w", err)
	}
	return b.Bytes(), nil
}

// indexLines codifica las entradas en orden, una por línea.
func indexLines(entries []indexEntry) ([]byte, error) {
	var buf bytes.Buffer
	for _, e := range entries {
		line, err := marshalIndex(e.sanitized())
		if err != nil {
			return nil, err
		}
		buf.Write(line)
	}
	return buf.Bytes(), nil
}

// exportIndex son las líneas del índice de las sesiones de files (la última
// de cada una), para viajar en el paquete.
func exportIndex(home string, files []*rollout) ([]byte, error) {
	index, err := readIndex(home)
	if err != nil {
		return nil, err
	}
	var entries []indexEntry
	for _, r := range files {
		if e, ok := index[r.ID]; ok {
			entries = append(entries, e)
		}
	}
	return indexLines(entries)
}
