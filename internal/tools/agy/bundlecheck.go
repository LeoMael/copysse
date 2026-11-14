package agy

// Validación de un paquete ya extraído: solo se admiten las rutas que crea
// PlanExport y solo de las conversaciones del manifiesto.

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"copysse/internal/app"
	"copysse/internal/infra/text"
)

// convFiles son los archivos de una conversación dentro del paquete.
type convFiles struct {
	id     string
	hasDB  bool
	hasWAL bool
	brain  bool     // hay archivos bajo agy/brain/<id>/
	annots []string // nombres bajo agy/annotations/
}

// manifestIDs comprueba los IDs del manifiesto (la herramienta ya la
// comprobó app).
func manifestIDs(m app.Manifest) ([]string, error) {
	var ids []string
	seen := map[string]bool{}
	for _, se := range m.Sessions {
		if !ValidID(se.ID) {
			return nil, fmt.Errorf("ID de conversación no válido en el paquete: %q", text.Sanitize(se.ID))
		}
		if !seen[se.ID] {
			seen[se.ID] = true
			ids = append(ids, se.ID)
		}
	}
	if len(ids) == 0 {
		return nil, errors.New("el paquete no tiene conversaciones de agy")
	}
	return ids, nil
}

// bundleFiles clasifica los archivos del paquete por conversación y exige la
// base de cada una.
func bundleFiles(m app.Manifest, ids []string) (map[string]*convFiles, error) {
	byID := map[string]*convFiles{}
	for _, id := range ids {
		byID[id] = &convFiles{id: id}
	}
	for _, f := range m.Files {
		rest, ok := strings.CutPrefix(f.Path, bundlePrefix+"/")
		if !ok || !classify(rest, byID) {
			return nil, fmt.Errorf("archivo inesperado en el paquete: %s", text.Sanitize(f.Path))
		}
	}
	for _, id := range ids {
		if !byID[id].hasDB {
			return nil, fmt.Errorf("al paquete le falta conversations/%s.db", id)
		}
	}
	return byID, nil
}

// classify reconoce rest (ruta tras "agy/") y lo anota en su conversación.
// Devuelve false si la ruta no es de las admitidas.
func classify(rest string, byID map[string]*convFiles) bool {
	dir, name, _ := strings.Cut(rest, "/")
	switch dir {
	case "conversations":
		return classifyDB(name, byID)
	case "brain":
		id, sub, ok := strings.Cut(name, "/")
		if ok && cleanRel(sub) && byID[id] != nil {
			byID[id].brain = true
			return true
		}
	case "annotations":
		if len(name) >= 36 && !strings.ContainsAny(name, `/\`) && byID[name[:36]] != nil {
			c := byID[name[:36]]
			c.annots = append(c.annots, name)
			return true
		}
	}
	return false
}

// classifyDB reconoce <id>.db y <id>.db-wal (el -shm no se admite).
func classifyDB(name string, byID map[string]*convFiles) bool {
	if base, ok := strings.CutSuffix(name, ".db-wal"); ok && byID[base] != nil {
		byID[base].hasWAL = true
		return true
	}
	if base, ok := strings.CutSuffix(name, ".db"); ok && byID[base] != nil {
		byID[base].hasDB = true
		return true
	}
	return false
}

// cleanRel exige una ruta relativa limpia, con '/', sin "..".
func cleanRel(p string) bool {
	return p != "" && path.Clean(p) == p && !path.IsAbs(p) && !strings.Contains(p, `\`) &&
		p != ".." && !strings.HasPrefix(p, "../")
}
