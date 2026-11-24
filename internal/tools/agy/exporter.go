package agy

// app.SessionExporter: qué archivos forman cada conversación. No escribe nada.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// bundlePrefix es la carpeta de los archivos de agy dentro del paquete:
// agy/conversations/<id>.db[-wal], agy/brain/<id>/…, agy/annotations/<id>….
const bundlePrefix = "agy"

// PlanExport describe qué empaquetar: la base y su -wal (no el -shm, que
// SQLite reconstruye), brain/<id>/ archivo a archivo y annotations/<id>*.
// Lo que el catálogo no pudo leer y lo que se omite de brain/ llega como
// aviso.
func (t *Tool) PlanExport(ctx context.Context, acc domain.Account, req app.ExportRequest) (*app.ExportPlan, error) {
	s, err := t.storeFor(acc)
	if err != nil {
		return nil, err
	}
	all, warns, err := s.list(ctx)
	if err != nil {
		return nil, err
	}
	picked, err := pickConversations(all, req)
	if err != nil {
		return nil, err
	}
	plan := &app.ExportPlan{Warnings: append([]domain.Warning{{Code: domain.WarnExperimental,
		Text: "exportar conversaciones de agy es EXPERIMENTAL: se copian archivos internos sin documentar"}}, warns...)}
	for _, c := range picked {
		es, ws, err := s.entriesFor(ctx, c)
		if err != nil {
			return nil, err
		}
		plan.Warnings = append(plan.Warnings, ws...)
		plan.Entries = append(plan.Entries, es...)
		plan.Sessions = append(plan.Sessions, c.session())
		if c.hasWAL {
			plan.Warnings = append(plan.Warnings, domain.Warning{Code: domain.WarnSessionRunning, Text: fmt.Sprintf(
				"la conversación %s tiene un -wal: puede que agy la esté usando; ciérralo para una copia coherente", c.id)})
		}
	}
	plan.Project = domain.Project{Cwd: commonWorkspace(picked, req.ProjectCwd)}
	return plan, nil
}

// pickConversations elige las pedidas (sin repetir) o la más reciente del
// proyecto. Un ID inexistente o con forma rara es un error.
func pickConversations(all []conversation, req app.ExportRequest) ([]conversation, error) {
	if req.Latest {
		for _, c := range all {
			if c.workspace != "" && samePath(c.workspace, req.ProjectCwd) {
				return []conversation{c}, nil
			}
		}
		return nil, fmt.Errorf("no hay conversaciones de agy en %s: %w", text.Sanitize(req.ProjectCwd), app.ErrNoSessions)
	}
	byID := map[string]conversation{}
	for _, c := range all {
		byID[c.id] = c
	}
	var out []conversation
	seen := map[string]bool{}
	for _, id := range req.IDs {
		if !ValidID(id) {
			return nil, fmt.Errorf("ID de conversación de agy no válido: %q", text.Sanitize(id))
		}
		c, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("no encuentro la conversación de agy %s", id)
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no se indicó ninguna conversación: %w", app.ErrNoSessions)
	}
	return out, nil
}

// entriesFor lista los archivos de la conversación c y avisa de lo que de
// brain/ no se copia (enlaces y archivos especiales).
func (s store) entriesFor(ctx context.Context, c conversation) ([]app.ExportEntry, []domain.Warning, error) {
	var es []app.ExportEntry
	add := func(rel string) {
		es = append(es, app.ExportEntry{Src: filepath.Join(s.dir, rel),
			Dst: path.Join(bundlePrefix, filepath.ToSlash(rel))})
	}
	db := filepath.Join("conversations", c.id+".db")
	if fi, err := os.Lstat(filepath.Join(s.dir, db)); err != nil || !fi.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("no encuentro conversations/%s.db como archivo normal", c.id)
	}
	add(db)
	wal, err := regularFile(filepath.Join(s.dir, db+"-wal"))
	if err != nil {
		return nil, nil, err
	}
	if wal {
		add(db + "-wal")
	}
	skipped, err := s.walkBrain(ctx, c.id, add)
	if err != nil {
		return nil, nil, fmt.Errorf("leer brain/%s: %w", c.id, err)
	}
	for _, a := range c.annotations {
		add(filepath.Join("annotations", a))
	}
	var warns []domain.Warning
	if skipped > 0 {
		warns = append(warns, domain.Warning{Code: domain.WarnPartial, Text: fmt.Sprintf(text.Plural(skipped,
			"brain/%s tiene %d enlace o archivo especial que no se copia", "brain/%s tiene %d enlaces o archivos especiales que no se copian"), c.id, skipped)})
	}
	return es, warns, nil
}

// regularFile indica si p es un archivo normal. "No existe" es false sin
// error; otro error de lectura, o algo que no es un archivo normal, es un
// error (copiar la base sin su -wal daría una copia incoherente).
func regularFile(p string) (bool, error) {
	fi, err := os.Lstat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("comprobar %s: %w", filepath.Base(p), err)
	}
	if !fi.Mode().IsRegular() {
		return false, fmt.Errorf("%s no es un archivo normal", filepath.Base(p))
	}
	return true, nil
}

// walkBrain llama a add con la ruta relativa de cada archivo normal de
// brain/<id>/ y devuelve cuántos enlaces o archivos especiales se saltó
// (las carpetas se recorren). Si brain/<id> no existe no hay nada que
// añadir; si existe pero no es una carpeta, o no se puede leer, es un error.
func (s store) walkBrain(ctx context.Context, id string, add func(rel string)) (skipped int, err error) {
	brain := s.brainDir(id)
	bi, err := os.Lstat(brain)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if !bi.IsDir() {
		return 0, fmt.Errorf("brain/%s no es una carpeta", id)
	}
	err = filepath.WalkDir(brain, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if cerr := ctx.Err(); cerr != nil {
			return cerr
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			skipped++
			return nil
		}
		rel, err := filepath.Rel(s.dir, p)
		if err == nil {
			add(rel)
		}
		return err
	})
	return skipped, err
}

// commonWorkspace es el espacio de trabajo común o, si no lo hay, fallback.
func commonWorkspace(cs []conversation, fallback string) string {
	ws := ""
	for i, c := range cs {
		if c.workspace == "" || (i > 0 && !samePath(c.workspace, ws)) {
			return fallback
		}
		ws = c.workspace
	}
	if ws == "" {
		return fallback
	}
	return ws
}
