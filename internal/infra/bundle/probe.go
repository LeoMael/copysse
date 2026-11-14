package bundle

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"copysse/internal/app"
)

// ErrNotBundle: el contenido es gzip pero no un paquete de copysse (no es
// un tar o no trae un manifest.json de copysse).
var ErrNotBundle = errors.New("no es un paquete de copysse")

// IsGzip dice si head empieza por la firma de gzip.
func IsGzip(head []byte) bool {
	return len(head) >= 2 && head[0] == 0x1f && head[1] == 0x8b
}

// ProbeManifest recorre el gzip+tar de r sin escribir nada en disco hasta
// encontrar manifest.json y lo devuelve leído pero sin verificar (Extract
// es quien comprueba los sha256). Con los mismos límites que la extracción
// (entradas y tamaño declarado) y mirando ctx en cada entrada. Si no es un
// paquete de copysse devuelve un error que envuelve ErrNotBundle.
func ProbeManifest(ctx context.Context, r io.Reader) (*app.Manifest, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("%w: el gzip está dañado", ErrNotBundle)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var total int64
	for n := 0; n < DefaultMaxEntries; n++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil, fmt.Errorf("%w: no trae %s", ErrNotBundle, ManifestName)
		}
		if err != nil {
			return nil, fmt.Errorf("%w: no es un tar válido", ErrNotBundle)
		}
		if total += hdr.Size; hdr.Size < 0 || total > DefaultMaxBytes {
			return nil, fmt.Errorf("%w: demasiado grande", ErrNotBundle)
		}
		if hdr.Name == ManifestName && hdr.Typeflag == tar.TypeReg {
			return parseProbed(tr)
		}
	}
	return nil, fmt.Errorf("%w: demasiadas entradas", ErrNotBundle)
}

// parseProbed lee el manifiesto y exige la forma de copysse (formato y
// herramienta).
func parseProbed(r io.Reader) (*app.Manifest, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxManifestSize))
	if err != nil {
		return nil, fmt.Errorf("%w: no se pudo leer %s", ErrNotBundle, ManifestName)
	}
	var d diskManifest
	if err := json.Unmarshal(data, &d); err != nil || d.Format < 1 || d.Tool == "" {
		return nil, fmt.Errorf("%w: %s no es el de copysse", ErrNotBundle, ManifestName)
	}
	m := fromDisk(d)
	return &m, nil
}
