package bundle

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/infra/scratch"
)

// Extract descomprime src en una carpeta temporal nueva (0700), con límites
// y verificación de sha256. Si falla, borra esa carpeta. Close la borra.
func (b IO) Extract(ctx context.Context, src string) (app.ExtractedBundle, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("extracción cancelada: %w", err)
	}
	dir, done, err := scratch.New(b.TempDir, "copysse-import-")
	if err != nil {
		return nil, fmt.Errorf("crear la carpeta temporal: %w", err)
	}
	maxBytes, maxEntries := b.limits()
	m, err := extractInto(ctx, src, dir, maxBytes, maxEntries)
	if err != nil {
		_ = done()
		return nil, fmt.Errorf("extraer %s: %w", src, err)
	}
	return &extracted{root: dir, done: done, m: fromDisk(*m)}, nil
}

// extracted es un paquete ya extraído y verificado en una carpeta temporal.
type extracted struct {
	root string
	done func() error
	m    app.Manifest
}

var _ app.ExtractedBundle = (*extracted)(nil)

func (e *extracted) Manifest() app.Manifest { return e.m }
func (e *extracted) Root() string           { return e.root }

// Open abre un archivo por su ruta interna ('/' como separador). Rechaza
// rutas que saldrían de la carpeta y el manifiesto (no se extrae).
func (e *extracted) Open(p string) (io.ReadCloser, error) {
	if err := checkName(p); err != nil {
		return nil, err
	}
	f, err := os.Open(filepath.Join(e.root, filepath.FromSlash(p)))
	if err != nil {
		return nil, fmt.Errorf("abrir %s del paquete: %w", p, err)
	}
	return f, nil
}

// Close borra la carpeta temporal.
func (e *extracted) Close() error {
	if err := e.done(); err != nil {
		return fmt.Errorf("borrar la carpeta temporal %s: %w", e.root, err)
	}
	return nil
}
