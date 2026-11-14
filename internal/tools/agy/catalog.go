package agy

// Catálogo de conversaciones: listar y medir sin abrir SQLite (solo lectura).

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"copysse/internal/domain"
)

// conversation describe una conversación guardada, obtenida sin abrir la base
// SQLite: nombres, tamaños y fechas de archivos, más el espacio de trabajo y
// el título de las cachés JSON de agy si están.
type conversation struct {
	id          string
	size        int64     // base (+ -wal, -shm), brain y anotaciones
	modTime     time.Time // la más reciente de la base y su -wal
	hasWAL      bool      // hay <id>.db-wal: agy puede estar usándola
	workspace   string
	title       string
	annotations []string // nombres de annotations/<id>*
}

// list devuelve las conversaciones de conversations/<uuid>.db, de la más
// reciente a la más antigua, y avisos de lo que no se pudo leer (una
// conversación que no se puede medir se omite con aviso; una caché ilegible
// deja sin título ni espacio de trabajo, también con aviso). No escribe nada.
func (s store) list(ctx context.Context) ([]conversation, []domain.Warning, error) {
	ents, err := os.ReadDir(s.conversationsDir())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, s.checkDir()
	}
	if err != nil {
		return nil, nil, fmt.Errorf("leer las conversaciones de agy: %w", err)
	}
	k, warns, err := s.loadCaches()
	if err != nil {
		return nil, nil, err
	}
	var res []conversation
	for _, e := range ents {
		if err := ctx.Err(); err != nil {
			return nil, nil, fmt.Errorf("listar conversaciones de agy: %w", err)
		}
		id, ok := strings.CutSuffix(e.Name(), ".db")
		if !ok || !ValidID(id) || !e.Type().IsRegular() {
			continue
		}
		c, err := s.stat(ctx, id)
		if errors.Is(err, fs.ErrNotExist) {
			continue // borrada entre ReadDir y Lstat
		}
		if err != nil {
			warns = append(warns, domain.Warning{Code: domain.WarnPartial,
				Text: fmt.Sprintf("se omite la conversación de agy %s: %v", id, err)})
			continue
		}
		s.enrich(c, k)
		res = append(res, *c)
	}
	sortConversations(res)
	return res, warns, nil
}

func sortConversations(res []conversation) {
	sort.SliceStable(res, func(i, j int) bool {
		if !res[i].modTime.Equal(res[j].modTime) {
			return res[i].modTime.After(res[j].modTime)
		}
		return res[i].id < res[j].id
	})
}

// enrich añade a c sus anotaciones (y su tamaño), el título y el espacio de
// trabajo. last_conversations.json manda sobre conversation_metadata.json.
// El tamaño es orientativo: una anotación que no se puede medir no suma.
func (s store) enrich(c *conversation, k caches) {
	c.annotations = k.annots[c.id]
	for _, a := range c.annotations {
		if fi, err := os.Lstat(s.annotation(a)); err == nil {
			c.size += fi.Size()
		}
	}
	if m, ok := k.meta[c.id]; ok {
		c.title, c.workspace = m.title, m.workspace
	}
	if w, ok := k.workspaces[c.id]; ok {
		c.workspace = w
	}
}

// stat mide la base, su -wal/-shm y la carpeta brain de id. Un -wal o -shm
// que existe pero no se puede leer es un error: sin saber si hay -wal no se
// puede exportar una copia coherente.
func (s store) stat(ctx context.Context, id string) (*conversation, error) {
	db := s.dbPath(id)
	fi, err := os.Lstat(db)
	if err != nil {
		return nil, err
	}
	c := &conversation{id: id, size: fi.Size(), modTime: fi.ModTime()}
	for _, suf := range []string{"-wal", "-shm"} {
		wi, err := os.Lstat(db + suf)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("comprobar %s%s: %w", filepath.Base(db), suf, err)
		}
		if !wi.Mode().IsRegular() {
			continue
		}
		c.size += wi.Size()
		if suf == "-wal" {
			c.hasWAL = true
			if wi.ModTime().After(c.modTime) {
				c.modTime = wi.ModTime()
			}
		}
	}
	c.size += treeSize(ctx, s.brainDir(id))
	return c, nil
}

// treeSize suma los archivos normales bajo dir (0 si no existe). Es solo
// orientativo (Session.Size): lo que no se puede medir no suma, y se corta si
// ctx se cancela.
func treeSize(ctx context.Context, dir string) int64 {
	var n int64
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return filepath.SkipAll
		}
		if err != nil {
			return nil
		}
		if d.Type().IsRegular() {
			if i, err := d.Info(); err == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return n
}
