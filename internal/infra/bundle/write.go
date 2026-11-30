package bundle

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"time"

	"copysse/internal/app"
)

// Write crea dst (0600, sin pisar) con las entradas y el manifiesto m.
// Completa Format, CopysseVersion, Source, CreatedAt (si es cero) y Files.
// Una entrada cuyo Src es una carpeta se añade entera bajo Dst (sin enlaces
// ni archivos especiales; los *.jsonl con la última línea a medias se
// cortan). Si algo falla, borra el paquete a medio escribir.
func (b IO) Write(ctx context.Context, dst string, m app.Manifest, entries []app.ExportEntry) (*app.BundleInfo, error) {
	m.Format = FormatVersion
	m.CopysseVersion = b.Version
	m.Source = app.SourceHost{OS: runtime.GOOS}
	if !m.Anonymous {
		m.Source.Hostname, m.Source.Home = b.hostname(), b.manifestHome()
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	w, err := createWriter(dst)
	if err != nil {
		return nil, fmt.Errorf("crear el paquete %s: %w", dst, err)
	}
	disk := toDisk(m)
	if err := addEntries(ctx, w, entries); err != nil {
		return nil, errors.Join(err, w.abort())
	}
	if err := w.close(&disk); err != nil {
		return nil, fmt.Errorf("cerrar el paquete %s: %w", dst, err)
	}
	fi, err := os.Stat(dst)
	if err != nil {
		return nil, fmt.Errorf("leer el paquete %s: %w", dst, err)
	}
	m.Files = filesFromDisk(disk.Files)
	return &app.BundleInfo{Path: dst, Size: fi.Size(), Manifest: m, Warnings: w.skipped}, nil
}

func addEntries(ctx context.Context, w *tarWriter, entries []app.ExportEntry) error {
	for _, e := range entries {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("empaquetado cancelado: %w", err)
		}
		if err := addEntry(w, e); err != nil {
			return fmt.Errorf("añadir %s al paquete: %w", e.Dst, err)
		}
	}
	return nil
}

// addEntry añade una entrada: en línea (Data, permisos 0600) o desde el
// disco (Src, archivo o carpeta). Exactamente uno de los dos.
func addEntry(w *tarWriter, e app.ExportEntry) error {
	if err := e.Validate(); err != nil {
		return err
	}
	if e.Data != nil {
		data := e.Data
		if e.CutPartialLine {
			data = cutPartialLine(data)
		}
		return w.addBytes(e.Dst, filterLines(data, e.Filter), 0o600)
	}
	fi, err := os.Stat(e.Src)
	if err != nil {
		return err
	}
	if fi.IsDir() {
		if err := checkName(e.Dst); err != nil {
			return err
		}
		return w.addTree(e.Dst, e.Src, e.Filter)
	}
	return w.addFile(e.Dst, e.Src, e.CutPartialLine, e.Filter)
}
