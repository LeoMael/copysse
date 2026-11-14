package opencode

// app.SessionExporter sobre `opencode session export`.

import (
	"context"
	"fmt"
	"path"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// bundleDir es la carpeta de las sesiones de opencode dentro del paquete:
// opencode/sessions/<id>.json (salida de `opencode session export`).
const bundleDir = "opencode/sessions"

// maxSessionSize limita lo que se acepta de cada `opencode session export`.
const maxSessionSize = 256 << 20

// PlanExport describe qué empaquetar sin escribir nada: como opencode no deja
// leer una sesión sin su CLI, ejecuta `opencode session export ID` y guarda
// la salida en memoria (app.ExportEntry.Data, como mucho maxSessionSize por
// sesión), que BundleIO escribe en el paquete.
func (t *Tool) PlanExport(ctx context.Context, _ domain.Account, req app.ExportRequest) (*app.ExportPlan, error) {
	known, listWarn, err := t.knownSessions(ctx, req)
	if err != nil {
		return nil, err
	}
	ids, err := exportIDs(req, known)
	if err != nil {
		return nil, err
	}
	plan, err := t.exportAll(ctx, ids, known)
	if err != nil {
		return nil, err
	}
	plan.Project = domain.Project{Cwd: commonCwd(plan.Sessions, req.ProjectCwd)}
	plan.Warnings = append([]domain.Warning{{Code: domain.WarnSensitive,
		Text: "el paquete lleva la conversación completa de opencode: puede incluir secretos o contenido de archivos"}},
		listWarn...)
	return plan, nil
}

// knownSessions lista las sesiones del proyecto (para Latest y para los
// metadatos). Con IDs explícitos un fallo del listado no es grave (la
// exportación de cada ID dirá si existe), pero se avisa: los metadatos
// saldrán solo de la cabecera de cada exportación.
func (t *Tool) knownSessions(ctx context.Context, req app.ExportRequest) ([]domain.Session, []domain.Warning, error) {
	list, _, err := t.ListSessions(ctx, domain.Account{}, app.SessionQuery{Cwd: req.ProjectCwd})
	switch {
	case err == nil:
		return list, nil, nil
	case req.Latest || ctx.Err() != nil:
		return nil, nil, fmt.Errorf("listar las sesiones de opencode: %w", err)
	}
	return nil, []domain.Warning{{Code: domain.WarnPartial, Text: fmt.Sprintf(
		"no pude listar las sesiones de opencode (los títulos y carpetas salen de cada exportación): %v", err)}}, nil
}

// exportIDs devuelve los IDs pedidos (sin repetir) o el más reciente.
func exportIDs(req app.ExportRequest, known []domain.Session) ([]string, error) {
	if req.Latest {
		if len(known) == 0 {
			return nil, fmt.Errorf("no hay sesiones de opencode en %s: %w", text.Sanitize(req.ProjectCwd), app.ErrNoSessions)
		}
		return []string{known[0].ID}, nil
	}
	if len(req.IDs) == 0 {
		return nil, fmt.Errorf("no se indicó ninguna sesión: %w", app.ErrNoSessions)
	}
	var ids []string
	seen := map[string]bool{}
	for _, id := range req.IDs {
		if !ValidSessionID(id) {
			return nil, fmt.Errorf("ID de sesión de opencode no válido: %q", text.Sanitize(id))
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// exportAll exporta cada sesión a memoria y arma el plan.
func (t *Tool) exportAll(ctx context.Context, ids []string, known []domain.Session) (*app.ExportPlan, error) {
	byID := map[string]domain.Session{}
	for _, s := range known {
		byID[s.ID] = s
	}
	plan := &app.ExportPlan{}
	for _, id := range ids {
		data, err := t.exportSession(ctx, id)
		if err != nil {
			return nil, err
		}
		s, ok := byID[id]
		if !ok {
			s = sessionFromInfo(readInfo(data), id)
		}
		s.Size = int64(len(data))
		plan.Sessions = append(plan.Sessions, s)
		plan.Entries = append(plan.Entries, app.ExportEntry{Data: data, Dst: path.Join(bundleDir, id+".json")})
	}
	return plan, nil
}

// exportSession captura `opencode session export ID` con límite.
func (t *Tool) exportSession(ctx context.Context, id string) ([]byte, error) {
	w := &capWriter{max: maxSessionSize}
	err := t.Client.ExportSessionTo(ctx, id, w, false)
	if w.over {
		return nil, fmt.Errorf("exportar la sesión %s: %w", id, errTooBig)
	}
	if err != nil {
		return nil, fmt.Errorf("exportar la sesión %s: %w", id, err)
	}
	if w.buf.Len() == 0 {
		return nil, fmt.Errorf("exportar la sesión %s: opencode no devolvió nada", id)
	}
	return w.buf.Bytes(), nil
}

// commonCwd es la carpeta común de las sesiones o, si hay varias, fallback.
func commonCwd(ss []domain.Session, fallback string) string {
	cwd := ""
	for i, s := range ss {
		if i > 0 && s.Cwd != cwd {
			return fallback
		}
		cwd = s.Cwd
	}
	if cwd == "" {
		return fallback
	}
	return cwd
}
