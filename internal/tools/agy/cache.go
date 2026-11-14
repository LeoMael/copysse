package agy

// Lectura de las cachés JSON de agy (espacio de trabajo, título, anotaciones).

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sort"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// caches agrupa lo leído de las cachés de agy para enriquecer el listado.
type caches struct {
	workspaces map[string]string
	meta       map[string]metaEntry
	annots     map[string][]string
}

type metaEntry struct{ title, workspace string }

// loadCaches lee las cachés. Una caché JSON ausente no es nada; una ilegible
// o con otro formato es un aviso (el listado queda sin títulos o espacios de
// trabajo). No poder leer annotations/ es un error: exportar sin las
// anotaciones las perdería sin decir nada.
func (s store) loadCaches() (caches, []domain.Warning, error) {
	annots, err := s.annotationsByID()
	if err != nil {
		return caches{}, nil, err
	}
	ws, werr := s.workspaceByID()
	meta, merr := s.metadata()
	var warns []domain.Warning
	for _, err := range []error{werr, merr} {
		if err != nil {
			warns = append(warns, domain.Warning{Code: domain.WarnPartial,
				Text: fmt.Sprintf("no pude leer una caché de agy (faltarán títulos o espacios de trabajo): %v", err)})
		}
	}
	return caches{workspaces: ws, meta: meta, annots: annots}, warns, nil
}

// annotationsByID agrupa annotations/<id>* por ID (vacío si la carpeta no
// existe).
func (s store) annotationsByID() (map[string][]string, error) {
	m := map[string][]string{}
	ents, err := os.ReadDir(s.annotationsDir())
	if errors.Is(err, fs.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leer las anotaciones de agy: %w", err)
	}
	for _, e := range ents {
		if !e.Type().IsRegular() || len(e.Name()) < 36 {
			continue
		}
		if id := e.Name()[:36]; ValidID(id) {
			m[id] = append(m[id], e.Name())
		}
	}
	return m, nil
}

// workspaceByID invierte cache/last_conversations.json ({"/ruta": "uuid"},
// documentado como "última conversación de cada espacio de trabajo"). Si un
// ID aparece en varias rutas se queda la primera en orden alfabético. Si la
// caché no existe no es un error.
func (s store) workspaceByID() (map[string]string, error) {
	res := map[string]string{}
	var m map[string]string
	if err := readCache(filepath.Join(s.dir, "cache", "last_conversations.json"), 16<<20, &m); err != nil {
		return res, err
	}
	paths := make([]string, 0, len(m))
	for p := range m {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		id := m[p]
		if _, ok := res[id]; !ok && ValidID(id) {
			res[id] = text.Sanitize(p)
		}
	}
	return res, nil
}

// metadata lee cache/conversation_metadata.json ([LOCAL], sin documentar):
// {"conversations": {"<uuid>": {"summary": {"Title", "WorkspaceURIs": [...]}}}}.
// Si el formato cambia no hay títulos (con un error que se avisa).
func (s store) metadata() (map[string]metaEntry, error) {
	res := map[string]metaEntry{}
	var m struct {
		Conversations map[string]struct {
			Summary struct {
				Title         string   `json:"Title"`
				WorkspaceURIs []string `json:"WorkspaceURIs"`
			} `json:"summary"`
		} `json:"conversations"`
	}
	if err := readCache(filepath.Join(s.dir, "cache", "conversation_metadata.json"), 64<<20, &m); err != nil {
		return res, err
	}
	for id, c := range m.Conversations {
		if !ValidID(id) {
			continue
		}
		e := metaEntry{title: text.Sanitize(c.Summary.Title)}
		if len(c.Summary.WorkspaceURIs) > 0 {
			e.workspace = text.Sanitize(uriPath(c.Summary.WorkspaceURIs[0]))
		}
		res[id] = e
	}
	return res, nil
}

// uriPath convierte "file:///ruta%20x" en "/ruta x" (y "file:///C:/x" en
// "C:\x" en Windows); otras URI se dejan igual.
func uriPath(u string) string {
	p, err := url.Parse(u)
	if err != nil || p.Scheme != "file" || p.Path == "" {
		return u
	}
	path := p.Path
	if len(path) >= 3 && path[0] == '/' && path[2] == ':' {
		path = path[1:]
	}
	return filepath.FromSlash(path)
}

// readCache es readJSON sin error si el archivo no existe (v queda vacío).
func readCache(path string, max int64, v any) error {
	err := readJSON(path, max, v)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return nil
}

// readJSON decodifica un archivo pequeño (como mucho max bytes).
func readJSON(path string, max int64, v any) error {
	fi, err := os.Stat(path)
	if err != nil {
		return err
	}
	if fi.Size() > max {
		return errors.New("archivo demasiado grande: " + path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
