package bundle

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// extractor descomprime un paquete en dir comprobando límites y rutas.
type extractor struct {
	dir        string
	maxBytes   int64
	maxEntries int
	// created son las entradas de primer nivel creadas en dir (empezó
	// vacía), para borrarlas si algo falla.
	created map[string]bool
	sums    map[string]string
	manData []byte
	total   int64
	entries int
}

// extractInto descomprime el paquete src en dir (que debe existir y estar
// vacía), comprueba cada archivo contra el manifiesto y lo devuelve. Rechaza
// enlaces, rutas fuera de dir y archivos no listados. Si falla, borra todo lo
// que escribió dentro de dir (dir queda vacía), para no dejar archivos a medias.
// Comprueba ctx antes de cada entrada: una cancelación (Ctrl-C) para la
// extracción y deja dir vacía; quien la creó la borra después, sin carreras.
func extractInto(ctx context.Context, src, dir string, maxBytes int64, maxEntries int) (*diskManifest, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("directorio de destino no válido: %w", err)
	}
	if len(ents) > 0 {
		return nil, fmt.Errorf("el directorio de destino no está vacío: %s", dir)
	}
	x := &extractor{dir: dir, maxBytes: maxBytes, maxEntries: maxEntries,
		created: map[string]bool{}, sums: map[string]string{}}
	m, err := x.run(ctx, src)
	if err != nil {
		for top := range x.created {
			_ = os.RemoveAll(filepath.Join(dir, top))
		}
		return nil, err
	}
	return m, nil
}

func (x *extractor) run(ctx context.Context, src string) (*diskManifest, error) {
	f, err := os.Open(src)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("no es un paquete copysse válido: %w", err)
	}
	tr := tar.NewReader(gz)
	for {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("extracción cancelada: %w", err)
		}
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("leer el paquete: %w", err)
		}
		if err := x.entry(tr, hdr); err != nil {
			return nil, err
		}
	}
	return x.manifest()
}

// entry valida una entrada del tar y la extrae (o guarda el manifiesto).
func (x *extractor) entry(tr io.Reader, hdr *tar.Header) error {
	x.entries++
	if x.entries > x.maxEntries {
		return fmt.Errorf("el paquete tiene demasiadas entradas (más de %d): no lo extraigo", x.maxEntries)
	}
	if hdr.Typeflag != tar.TypeReg {
		return fmt.Errorf("entrada no permitida en el paquete: %s", hdr.Name)
	}
	if err := checkName(hdr.Name); err != nil {
		return err
	}
	if hdr.Size < 0 || hdr.Size > maxFileSize {
		return fmt.Errorf("archivo demasiado grande en el paquete: %s", hdr.Name)
	}
	// Se comprueba con el tamaño declarado ANTES de escribir nada.
	if x.total += hdr.Size; x.total > x.maxBytes {
		return fmt.Errorf("el paquete ocupa más de %d MiB descomprimido: no lo extraigo (¿paquete malicioso?)", x.maxBytes>>20)
	}
	if hdr.Name == ManifestName {
		return x.readManifest(tr)
	}
	return x.writeFile(tr, hdr)
}

func (x *extractor) readManifest(tr io.Reader) error {
	// Un segundo manifiesto reemplazaría al primero en silencio.
	if x.manData != nil {
		return errors.New("el paquete tiene más de un manifest.json")
	}
	data, err := io.ReadAll(io.LimitReader(tr, maxManifestSize))
	if err != nil {
		return fmt.Errorf("leer manifest.json: %w", err)
	}
	x.manData = data
	return nil
}

func (x *extractor) writeFile(tr io.Reader, hdr *tar.Header) error {
	dst := filepath.Join(x.dir, filepath.FromSlash(hdr.Name))
	top, _, _ := strings.Cut(hdr.Name, "/")
	x.created[top] = true
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(out, h), io.LimitReader(tr, hdr.Size))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("extraer %s: %w", hdr.Name, err)
	}
	x.sums[hdr.Name] = hex.EncodeToString(h.Sum(nil))
	return nil
}

// manifest interpreta el manifiesto y lo compara con lo extraído.
func (x *extractor) manifest() (*diskManifest, error) {
	if x.manData == nil {
		return nil, errors.New("el paquete no tiene manifest.json")
	}
	var m diskManifest
	if err := json.Unmarshal(x.manData, &m); err != nil {
		return nil, fmt.Errorf("manifest.json dañado: %w", err)
	}
	if m.Format != FormatVersion {
		return nil, fmt.Errorf("formato de paquete %d no soportado (esta versión entiende %d)", m.Format, FormatVersion)
	}
	listed := map[string]bool{}
	for _, fe := range m.Files {
		listed[fe.Path] = true
		got, ok := x.sums[fe.Path]
		if !ok {
			return nil, fmt.Errorf("falta en el paquete: %s", fe.Path)
		}
		if got != fe.SHA256 {
			return nil, fmt.Errorf("el archivo %s está dañado (sha256 no coincide)", fe.Path)
		}
	}
	for name := range x.sums {
		if !listed[name] {
			return nil, fmt.Errorf("archivo no listado en el manifiesto: %s", name)
		}
	}
	return &m, nil
}
