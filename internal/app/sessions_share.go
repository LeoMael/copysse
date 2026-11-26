package app

import (
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
)

// manifestEntryName es la ruta con la que el texto del manifiesto pasa por
// el detector de secretos (no es un archivo del paquete).
const manifestEntryName = "manifest.json"

// shareFilters prepara el plan para un grupo (A1 de la fase 2): cada entrada
// lleva el filtro del adaptador y las sesiones van sin la cuenta. Si la
// herramienta no sabe revisar sus registros, viajan tal cual y se dice.
func shareFilters(tool Tool, plan *ExportPlan, withMemory bool) *ShareStats {
	st := &ShareStats{}
	plan.Sessions = teamSessions(plan.Sessions)
	sc, ok := As[ShareScrubber](tool)
	if !ok {
		st.Unchecked = true
		return st
	}
	for i := range plan.Entries {
		plan.Entries[i].Filter = sc.ShareFilter(plan.Entries[i].Dst, withMemory, st)
	}
	return st
}

// teamSessions son las sesiones sin lo que identifica la cuenta que las
// escribió (el manifiesto lo leen todas las personas del grupo).
func teamSessions(ss []domain.Session) []domain.Session {
	out := make([]domain.Session, len(ss))
	for i, s := range ss {
		if _, ok := s.Extra[domain.ExtraAccountUUID]; ok {
			s.Extra = maps.Clone(s.Extra)
			delete(s.Extra, domain.ExtraAccountUUID)
		}
		out[i] = s
	}
	return out
}

// manifestEntry es el texto del manifiesto que puede traer un secreto (el
// remoto git, las carpetas, los títulos y los primeros mensajes), para el
// detector: el manifiesto viaja en el paquete, pero no es una entrada (M1).
func manifestEntry(m Manifest) ExportEntry {
	var b strings.Builder
	line := func(s string) {
		if s != "" {
			b.WriteString(strings.ReplaceAll(s, "\n", " ") + "\n")
		}
	}
	line(m.Project.Cwd)
	line(m.Project.Root)
	if m.Project.Git != nil {
		line(m.Project.Git.Remote)
	}
	for _, s := range m.Sessions {
		line(s.Title)
		line(s.FirstPrompt)
		line(s.Cwd)
	}
	return ExportEntry{Data: []byte(b.String()), Dst: manifestEntryName}
}

// ScanBundle extrae el paquete path (con los límites de siempre) y pasa a
// visit sus archivos y el texto de su manifiesto: justo lo que se va a
// cifrar y subir (B2 de la fase 2). Borra lo extraído al terminar.
func (s *Sessions) ScanBundle(ctx context.Context, path string, visit func([]ExportEntry) error) (err error) {
	eb, err := s.d.Bundles.Extract(ctx, path)
	if err != nil {
		return fmt.Errorf("revisar el paquete: %w", err)
	}
	defer func() {
		if cerr := eb.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("borrar el paquete revisado: %w", cerr)
		}
	}()
	m := eb.Manifest()
	es := []ExportEntry{manifestEntry(m)}
	for _, f := range m.Files {
		es = append(es, ExportEntry{Src: filepath.Join(eb.Root(), filepath.FromSlash(f.Path)), Dst: f.Path})
	}
	return visit(es)
}
