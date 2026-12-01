package codex

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"copysse/internal/ids"
)

// Carpetas y archivos dentro de CODEX_HOME.
const (
	SessionsDir = "sessions"            // rollouts activos: YYYY/MM/DD/rollout-*.jsonl
	ArchivedDir = "archived_sessions"   // rollouts archivados
	IndexFile   = "session_index.jsonl" // nombres de hilo: {"id","thread_name","updated_at"}
)

// Límites para buscar el primer mensaje del usuario sin leer el rollout entero.
const (
	maxScanLines = 400
	maxScanBytes = 16 << 20
)

// rolloutRe: rollout-2026-11-07T12-47-02-<uuid>.jsonl
var rolloutRe = regexp.MustCompile(`^rollout-(\d{4})-(\d{2})-(\d{2})T\d{2}-\d{2}-\d{2}-([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})\.jsonl$`)

// IsSessionID indica si s tiene forma de UUID (los IDs de Codex son UUID v7).
func IsSessionID(s string) bool { return ids.ValidUUID(s) }

// ParseRolloutName devuelve el ID y la ruta relativa "YYYY/MM/DD/<name>"
// (con '/') que corresponde a un nombre de rollout.
func ParseRolloutName(name string) (id, rel string, ok bool) {
	m := rolloutRe.FindStringSubmatch(name)
	if m == nil {
		return "", "", false
	}
	return m[4], m[1] + "/" + m[2] + "/" + m[3] + "/" + name, true
}

// rollout resume un rollout leído del disco. Los textos vienen tal cual (no
// son confiables).
type rollout struct {
	ID       string // del nombre del archivo (lo que busca `codex resume`)
	Path     string // ruta absoluta del .jsonl
	RelPath  string // relativa a sessions/ con '/'
	Archived bool

	Title       string // thread_name de session_index.jsonl
	FirstPrompt string

	// De la línea session_meta.
	MetaID, Cwd, CLIVersion, Originator, Source, ParentID string
	StartedAt                                             time.Time

	Size     int64
	ModTime  time.Time
	BadLines int
}

// isSubagent indica si el rollout es un hilo lanzado por otro.
func (r *rollout) isSubagent() bool { return r.ParentID != "" }

// readRollout lee la cabecera session_meta y busca el primer mensaje del
// usuario en las primeras líneas. Title queda vacío (sale del índice).
func readRollout(path string) (*rollout, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("ruta de %s: %w", path, err)
	}
	id, rel, ok := ParseRolloutName(filepath.Base(abs))
	if !ok {
		return nil, errors.New("no es un rollout de Codex: " + filepath.Base(abs))
	}
	f, err := os.Open(abs)
	if err != nil {
		return nil, fmt.Errorf("abrir el rollout: %w", err)
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("leer %s: %w", abs, err)
	}
	r := &rollout{ID: id, Path: abs, RelPath: rel, Size: st.Size(), ModTime: st.ModTime()}
	if err := r.scan(f); err != nil {
		return nil, fmt.Errorf("leer %s: %w", abs, err)
	}
	return r, nil
}

// scan recorre las primeras líneas hasta tener cabecera y primer mensaje.
func (r *rollout) scan(f io.Reader) error {
	br := bufio.NewReaderSize(f, 64<<10)
	var read int64
	for n := 0; n < maxScanLines && read < maxScanBytes; n++ {
		b, rerr := br.ReadBytes('\n')
		read += int64(len(b))
		if len(bytes.TrimSpace(b)) > 0 && r.scanLine(n, b) {
			return nil
		}
		if rerr == io.EOF {
			return nil
		}
		if rerr != nil {
			return rerr
		}
	}
	return nil
}

// scanLine incorpora una línea; true cuando ya no hace falta leer más.
func (r *rollout) scanLine(n int, b []byte) bool {
	if n == 0 {
		return r.scanMeta(b)
	}
	return r.scanPrompt(b)
}
