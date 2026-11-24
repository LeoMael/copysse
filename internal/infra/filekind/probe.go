// Package filekind dice qué contiene un archivo de copysse mirando su
// contenido, no su extensión (app.FileProbe): un paquete de conversaciones
// (gzip+tar con manifiesto de copysse) o un archivo de cuenta (age). No
// extrae ni descifra nada.
package filekind

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"copysse/internal/app"
	"copysse/internal/infra/bundle"
	"copysse/internal/infra/secret"
)

// headSize es lo que se lee del principio del archivo para reconocerlo.
const headSize = 512

// Probe implementa app.FileProbe sobre el sistema de archivos.
type Probe struct{}

var _ app.FileProbe = Probe{}

// Probe abre path y mira su contenido. Solo falla si no se puede abrir o
// leer; lo que no es de copysse es FileUnknown con el motivo.
func (Probe) Probe(ctx context.Context, path string) (app.FileProbeResult, error) {
	if err := ctx.Err(); err != nil {
		return app.FileProbeResult{}, err
	}
	f, err := os.Open(path)
	if err != nil {
		return app.FileProbeResult{}, err
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil {
		return app.FileProbeResult{}, err
	} else if !st.Mode().IsRegular() {
		return unknown("no es un archivo normal (¿una carpeta?)"), nil
	}
	head := make([]byte, headSize)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return app.FileProbeResult{}, err
	}
	return classify(ctx, f, head[:n])
}

// classify decide por la cabecera y, si es gzip, por el manifiesto.
func classify(ctx context.Context, f io.ReadSeeker, head []byte) (app.FileProbeResult, error) {
	switch {
	case len(head) == 0:
		return unknown("el archivo está vacío"), nil
	case secret.LooksSealed(head):
		return app.FileProbeResult{Kind: app.FileAccount}, nil
	case !bundle.IsGzip(head):
		return unknown("no es un paquete de conversaciones ni un archivo de cuenta de copysse"), nil
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return app.FileProbeResult{}, err
	}
	m, err := bundle.ProbeManifest(ctx, f)
	switch {
	case errors.Is(err, bundle.ErrNotBundle):
		return unknown(fmt.Sprintf("es un archivo comprimido, pero %s", err)), nil
	case err != nil:
		return app.FileProbeResult{}, err
	}
	if m.IsExtensions() {
		return app.FileProbeResult{Kind: app.FileExtensions, Manifest: m}, nil
	}
	return app.FileProbeResult{Kind: app.FileConversations, Manifest: m}, nil
}

func unknown(reason string) app.FileProbeResult {
	return app.FileProbeResult{Kind: app.FileUnknown, Reason: reason}
}
