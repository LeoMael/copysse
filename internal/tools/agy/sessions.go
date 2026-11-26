package agy

// app.SessionCatalog sobre la carpeta de datos (solo lectura, sin SQLite).

import (
	"context"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// ListSessions lista las conversaciones de la cuenta, de la más reciente a la
// más antigua. Sin q.All solo las del espacio de trabajo q.Cwd (las que no
// tienen espacio de trabajo conocido solo salen con All). Los avisos son lo
// que no se pudo leer (conversaciones que se omiten o cachés ilegibles).
func (t *Tool) ListSessions(ctx context.Context, acc domain.Account, q app.SessionQuery) ([]domain.Session, []domain.Warning, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, fmt.Errorf("listar conversaciones de agy: %w", err)
	}
	s, err := t.storeFor(acc)
	if err != nil {
		return nil, nil, err
	}
	all, warns, err := s.list(ctx)
	if err != nil {
		return nil, nil, err
	}
	var out []domain.Session
	for _, c := range all {
		if q.All || (c.workspace != "" && samePath(c.workspace, q.Cwd)) {
			out = append(out, c.session())
		}
	}
	return out, warns, nil
}

// FindSession devuelve la conversación id (una como mucho).
func (t *Tool) FindSession(ctx context.Context, acc domain.Account, id string) ([]domain.Session, error) {
	if !ValidID(id) {
		return nil, nil
	}
	all, _, err := t.ListSessions(ctx, acc, app.SessionQuery{All: true})
	if err != nil {
		return nil, err
	}
	for _, s := range all {
		if s.ID == id {
			return []domain.Session{s}, nil
		}
	}
	return nil, nil
}

// session convierte la conversación en domain.Session. Un -wal no prueba
// que agy la tenga abierta: se anota en Extra y se avisa al exportar.
func (c conversation) session() domain.Session {
	s := domain.Session{Tool: domain.ToolAgy, ID: c.id, Title: c.title, Cwd: c.workspace,
		Size: c.size, ModTime: c.modTime}
	if c.hasWAL {
		s.Extra = map[string]string{"wal": "true"}
	}
	return s
}

// SessionLog (app.SessionLogger) es la base de la conversación
// (conversations/<id>.db). No solo crece como un .jsonl, pero el servidor
// compara tamaño y sha256 del archivo entero, así que basta para saber si
// cambió (docs/SERVIDOR.md §15).
func (t *Tool) SessionLog(ctx context.Context, acc domain.Account, id string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if !ValidID(id) {
		return "", fmt.Errorf("id de conversación de agy no válido: %q", id)
	}
	s, err := t.storeFor(acc)
	if err != nil {
		return "", err
	}
	p := s.dbPath(id)
	ok, err := regularFile(p)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("no encontré la conversación %s de agy", id)
	}
	return p, nil
}
