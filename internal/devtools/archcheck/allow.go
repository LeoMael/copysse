package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
)

// allowEntry es una excepción explícita de allow.txt.
type allowEntry struct {
	rule, path, reason string
	line               int
	used               bool
}

// loadAllow lee el allowlist; si no existe y no se pidió explícitamente,
// devuelve una lista vacía.
func loadAllow(name string, required bool) ([]*allowEntry, error) {
	f, err := os.Open(name)
	if errors.Is(err, fs.ErrNotExist) && !required {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("allowlist: %w", err)
	}
	defer f.Close()
	var out []*allowEntry
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		e, err := parseAllowLine(sc.Text(), n)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", name, n, err)
		}
		if e != nil {
			out = append(out, e)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("allowlist %s: %w", name, err)
	}
	return out, nil
}

func parseAllowLine(text string, n int) (*allowEntry, error) {
	text = strings.TrimSpace(text)
	if text == "" || strings.HasPrefix(text, "#") {
		return nil, nil
	}
	f := strings.Fields(text)
	if len(f) < 3 {
		return nil, errors.New("formato esperado: <regla> <ruta> <motivo>")
	}
	if !knownRule(f[0]) {
		return nil, fmt.Errorf("regla desconocida %q", f[0])
	}
	if _, err := path.Match(f[1], ""); err != nil {
		return nil, fmt.Errorf("patrón inválido %q: %w", f[1], err)
	}
	return &allowEntry{rule: f[0], path: f[1], reason: strings.Join(f[2:], " "), line: n}, nil
}

func (e *allowEntry) matches(v Violation) bool {
	if e.rule != v.Rule {
		return false
	}
	if strings.HasSuffix(e.path, "/") {
		return strings.HasPrefix(v.File, e.path)
	}
	ok, _ := path.Match(e.path, v.File)
	return ok
}

// applyAllow descarta las violaciones cubiertas y cuenta cuántas fueron.
func applyAllow(vs []Violation, entries []*allowEntry) ([]Violation, int) {
	kept := make([]Violation, 0, len(vs))
	allowed := 0
	for _, v := range vs {
		if allowedBy(v, entries) {
			allowed++
			continue
		}
		kept = append(kept, v)
	}
	return kept, allowed
}

func allowedBy(v Violation, entries []*allowEntry) bool {
	for _, e := range entries {
		if e.matches(v) {
			e.used = true
			return true
		}
	}
	return false
}

func unusedAllow(entries []*allowEntry) []string {
	var out []string
	for _, e := range entries {
		if !e.used {
			out = append(out, fmt.Sprintf("línea %d: %s %s", e.line, e.rule, e.path))
		}
	}
	return out
}
