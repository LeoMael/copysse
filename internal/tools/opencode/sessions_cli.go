package opencode

// Comandos nativos de sesiones: listar, exportar e importar.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"copysse/internal/infra/text"
)

// Session es una sesión según `opencode session list --format json`.
type Session struct {
	ID        string
	Title     string // vacío si no tiene título
	Created   time.Time
	Updated   time.Time
	ProjectID string
	Directory string // carpeta donde se abrió (no confiable)
}

type rawSession struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Created   int64  `json:"created"` // milisegundos Unix
	Updated   int64  `json:"updated"`
	ProjectID string `json:"projectId"`
	Directory string `json:"directory"`
}

// ListSessions devuelve las sesiones de primer nivel del proyecto que
// contiene dir ("" = la carpeta actual), tal como las ordena opencode.
// opencode solo lista las del proyecto actual: por eso se ejecuta en dir.
// max limita el número (0 = el límite de opencode, 100).
func (c *Client) ListSessions(ctx context.Context, dir string, max int) ([]Session, error) {
	args := []string{"session", "list", "--format", "json"}
	if max > 0 {
		args = append(args, "--max-count", strconv.Itoa(max))
	}
	out, err := c.output(ctx, dir, c.subcmd(args...)...)
	if err != nil {
		return nil, err
	}
	return parseSessions(out)
}

func parseSessions(out string) ([]Session, error) {
	var raw []rawSession
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &raw); err != nil {
		return nil, fmt.Errorf("salida inesperada de `opencode session list`: %w", err)
	}
	ss := make([]Session, 0, len(raw))
	for _, r := range raw {
		if !ValidSessionID(r.ID) {
			continue
		}
		ss = append(ss, Session{
			ID: r.ID, Title: text.Sanitize(r.Title),
			Created: msTime(r.Created), Updated: msTime(r.Updated),
			ProjectID: text.Sanitize(r.ProjectID), Directory: r.Directory,
		})
	}
	return ss, nil
}

func msTime(ms int64) time.Time {
	if ms <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}

// ExportSessionTo escribe en w la salida de `opencode session export
// [--sanitize] ID` (JSON {info, messages} con la conversación completa). Con
// sanitize, opencode redacta el contenido.
func (c *Client) ExportSessionTo(ctx context.Context, id string, w io.Writer, sanitize bool) error {
	if !ValidSessionID(id) {
		return fmt.Errorf("ID de sesión de opencode no válido: %q", text.Sanitize(id))
	}
	args := []string{"session", "export"}
	if sanitize {
		args = append(args, "--sanitize")
	}
	_, _, err := c.run(ctx, call{stdout: w, args: c.subcmd(append(args, id)...)})
	return err
}

// SessionImport es el resultado de ImportSession.
type SessionImport struct {
	ID            string // ID importado ("" si opencode no lo dijo)
	AlreadyExists bool   // opencode no hizo nada: la sesión ya existía
	Message       string // salida de opencode, limpia
}

var importedSessionRe = regexp.MustCompile(`Imported session:\s*(ses_[A-Za-z0-9]+)`)

// ImportSession ejecuta `opencode session import [--directory DIR] FILE`.
// directory es la carpeta del proyecto en este equipo ("" = la del
// archivo). opencode no pisa una sesión que ya existe: lo indica
// AlreadyExists.
func (c *Client) ImportSession(ctx context.Context, file, directory string) (*SessionImport, error) {
	if err := checkFile(file); err != nil {
		return nil, err
	}
	args := []string{"session", "import"}
	if directory != "" {
		if err := checkArg("directorio", directory); err != nil {
			return nil, err
		}
		args = append(args, "--directory", directory)
	}
	out, err := c.message(ctx, nil, c.subcmd(append(args, file)...)...)
	if err != nil {
		return nil, err
	}
	r := &SessionImport{Message: Clean(out), AlreadyExists: strings.Contains(out, "already exists")}
	if m := importedSessionRe.FindStringSubmatch(out); m != nil {
		r.ID = m[1]
	}
	return r, nil
}
