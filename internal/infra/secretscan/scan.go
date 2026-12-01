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
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secretname"
)

// segment es el trozo más largo que se mira de una vez: una línea más larga
// (la salida entera de un comando en un .jsonl) se mira por trozos, que
// cuentan como la misma línea.
const segment = 1 << 20

// Scanner es app.SecretScanner.
type Scanner struct {
	// SkipExamples no cuenta los ejemplos evidentes («API_KEY=tu-clave-aqui»).
	SkipExamples bool
}

var _ app.SecretScanner = Scanner{}

// ScanSecrets cuenta, por tipo, las líneas con posibles secretos de las
// entradas de una exportación: los archivos y carpetas de origen y el
// contenido en línea, cada línea después de su filtro. Mira lo mismo que
// empaqueta infra/bundle (B2 de la fase 2): una entrada que es un enlace a
// un archivo se sigue, y dentro de una carpeta los enlaces se saltan. Nunca
// devuelve el texto.
func (s Scanner) ScanSecrets(ctx context.Context, entries []app.ExportEntry) ([]domain.SecretCount, error) {
	c := counter{lines: map[string]int{}, skip: s.SkipExamples}
	for _, e := range entries {
		c.named = secretname.Sensitive(e.Dst)
		if err := c.entry(ctx, e); err != nil {
			return nil, err
		}
	}
	return c.result(), nil
}

func (c counter) entry(ctx context.Context, e app.ExportEntry) error {
	if e.Src == "" {
		return c.read(ctx, bytes.NewReader(e.Data), e.Filter)
	}
	fi, err := os.Stat(e.Src)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("buscar secretos en %s: %w", e.Src, err)
	}
	if !fi.IsDir() {
		return c.file(ctx, e.Src, e.Filter)
	}
	return c.walk(ctx, e.Src, e.Filter)
}

// Redact (app.SecretScanner) tapa los posibles secretos de un texto.
func (Scanner) Redact(s string) string { return Redact(s) }

// counter suma las líneas de cada tipo. named: lo que se mira tiene nombre de
// llevar secretos.
type counter struct {
	lines map[string]int
	skip  bool
	named bool
}

// look apunta en line los tipos que hay en text.
func (c counter) look(text []byte, line map[string]bool) {
	add := func(k string) { line[k] = true }
	kinds(text, c.skip, add)
	if c.named {
		namedKinds(text, c.skip, add)
	}
}

// walk mira los archivos normales de root; filter solo se aplica a los
// *.jsonl, como al empaquetar.
func (c counter) walk(ctx context.Context, root string, filter func([]byte) []byte) error {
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
		f := filter
		if !strings.HasSuffix(p, ".jsonl") {
			f = nil
		}
		return c.file(ctx, p, f)
	})
}

func (c counter) file(ctx context.Context, p string, filter func([]byte) []byte) error {
	f, err := os.Open(p)
	if err != nil {
		return fmt.Errorf("buscar secretos en %s: %w", p, err)
	}
	defer f.Close()
	return c.read(ctx, f, filter)
}

// read mira r línea a línea (las muy largas, por trozos). Con filter, cada
// línea se lee entera y se mira después de filtrarla.
func (c counter) read(ctx context.Context, r io.Reader, filter func([]byte) []byte) error {
	if filter != nil {
		return c.readFiltered(ctx, r, filter)
	}
	br := bufio.NewReaderSize(r, segment)
	line := map[string]bool{}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		chunk, err := br.ReadSlice('\n')
		c.look(chunk, line)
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

// readFiltered lee cada línea entera, sin su salto, y mira lo que deja el
// filtro.
func (c counter) readFiltered(ctx context.Context, r io.Reader, filter func([]byte) []byte) error {
	br := bufio.NewReaderSize(r, segment)
	line := map[string]bool{}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		raw, err := br.ReadBytes('\n')
		if len(raw) > 0 {
			c.look(filter(bytes.TrimRight(raw, "\r\n")), line)
			c.close(line)
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// close cuenta la línea que acaba de terminar y la deja vacía.
func (c counter) close(line map[string]bool) {
	for k := range line {
		c.lines[k]++
		delete(line, k)
	}
}

func (c counter) result() []domain.SecretCount {
	out := make([]domain.SecretCount, 0, len(c.lines))
	for k, n := range c.lines {
		out = append(out, domain.SecretCount{Kind: k, Count: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Kind < out[j].Kind })
	return out
}
