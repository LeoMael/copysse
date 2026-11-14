package codex

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/infra/text"
)

// maxIndexLine limita cada línea del índice que trae un paquete.
const maxIndexLine = 64 << 10

// readBundleIndex lee codex/session_index.jsonl del paquete: cada línea debe
// ser una entrada de una sesión del paquete. Devuelve la última de cada ID
// (en minúsculas), con los textos saneados.
func readBundleIndex(src app.BundleView, want map[string]bool) (map[string]indexEntry, error) {
	rc, err := src.Open(bundleIndex)
	if err != nil {
		return nil, fmt.Errorf("abrir el índice del paquete: %w", err)
	}
	defer rc.Close()
	out := map[string]indexEntry{}
	sc := bufio.NewScanner(rc)
	sc.Buffer(make([]byte, 0, 4096), maxIndexLine)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		e, err := parseIndexLine(line, want)
		if err != nil {
			return nil, err
		}
		out[e.ID] = e
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("leer el índice del paquete: %w", err)
	}
	return out, nil
}

func parseIndexLine(line []byte, want map[string]bool) (indexEntry, error) {
	var e indexEntry
	if err := json.Unmarshal(line, &e); err != nil {
		return indexEntry{}, errors.New("el índice de sesiones del paquete está dañado")
	}
	e.ID = strings.ToLower(e.ID)
	if !want[e.ID] {
		return indexEntry{}, fmt.Errorf("el índice del paquete nombra una sesión que no trae: %q", text.Sanitize(e.ID))
	}
	return e.sanitized(), nil
}

// importIndex son las líneas de índice que se añaden en el destino: las del
// paquete o, para las sesiones que no tienen, una con el título del
// manifiesto (fechada con la sesión o con el paquete).
func importIndex(m app.Manifest, fromBundle map[string]indexEntry) ([]byte, error) {
	var entries []indexEntry
	for _, s := range m.Sessions {
		id := strings.ToLower(s.ID)
		if e, ok := fromBundle[id]; ok {
			entries = append(entries, e)
			continue
		}
		at := s.ModTime
		if at.IsZero() {
			at = m.CreatedAt
		}
		if s.Title == "" || at.IsZero() {
			continue
		}
		entries = append(entries, indexEntry{ID: id, ThreadName: s.Title, UpdatedAt: at.UTC().Format(time.RFC3339)})
	}
	return indexLines(entries)
}
