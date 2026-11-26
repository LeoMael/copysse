package secretscan

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// segment es el trozo más largo que se mira de una vez: una línea más larga
// (la salida entera de un comando en un .jsonl) se mira por trozos, que
// cuentan como la misma línea.
const segment = 1 << 20

// Scanner es app.SecretScanner.
type Scanner struct{}

var _ app.SecretScanner = Scanner{}

// ScanSecrets cuenta, por tipo, las líneas con posibles secretos de las
// entradas de una exportación: los archivos y carpetas de origen (sin
// seguir enlaces) y el contenido en línea. Nunca devuelve el texto.
func (Scanner) ScanSecrets(ctx context.Context, entries []app.ExportEntry) ([]domain.SecretCount, error) {
	c := counter{}
	for _, e := range entries {
		var err error
		if e.Src == "" {
			err = c.read(ctx, bytes.NewReader(e.Data))
		} else {
			err = c.walk(ctx, e.Src)
		}
		if err != nil {
			return nil, err
		}
	}
	return c.result(), nil
}

// Redact (app.SecretScanner) tapa los posibles secretos de un texto.
func (Scanner) Redact(s string) string { return Redact(s) }

// counter suma las líneas de cada tipo.
type counter map[string]int

func (c counter) walk(ctx context.Context, root string) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return fmt.Errorf("buscar secretos en %s: %w", p, err)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		return c.file(ctx, p)
	})
}

func (c counter) file(ctx context.Context, p string) error {
	f, err := os.Open(p)
	if err != nil {
		return fmt.Errorf("buscar secretos en %s: %w", p, err)
	}
	defer f.Close()
	return c.read(ctx, f)
}

// read mira r línea a línea (las muy largas, por trozos).
func (c counter) read(ctx context.Context, r io.Reader) error {
	br := bufio.NewReaderSize(r, segment)
	line := map[string]bool{}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		chunk, err := br.ReadSlice('\n')
		kinds(chunk, func(k string) { line[k] = true })
		if !errors.Is(err, bufio.ErrBufferFull) {
			c.close(line)
		}
		switch {
		case err == nil, errors.Is(err, bufio.ErrBufferFull):
		case errors.Is(err, io.EOF):
			return nil
		default:
			return err
		}
	}
}

// close cuenta la línea que acaba de terminar y la deja vacía.
func (c counter) close(line map[string]bool) {
	for k := range line {
		c[k]++
		delete(line, k)
	}
}

func (c counter) result() []domain.SecretCount {
	out := make([]domain.SecretCount, 0, len(c))
	for k, n := range c {
		out = append(out, domain.SecretCount{Kind: k, Count: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Kind < out[j].Kind })
	return out
}
