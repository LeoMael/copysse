package bundle

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"copysse/internal/domain"
)

// tarWriter escribe un paquete: los archivos en streaming y el manifiesto al
// cerrar (siempre la última entrada).
type tarWriter struct {
	f     *os.File
	gz    *gzip.Writer
	tw    *tar.Writer
	files []diskFile
	seen  map[string]bool
	// skipped son los avisos de lo que addTree omitió (BundleInfo.Warnings).
	skipped []domain.Warning
}

// createWriter crea el paquete en dst con permisos 0600 (puede contener
// secretos). Nunca pisa un archivo existente.
func createWriter(dst string) (*tarWriter, error) {
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, err
	}
	gz := gzip.NewWriter(f)
	return &tarWriter{f: f, gz: gz, tw: tar.NewWriter(gz), seen: map[string]bool{}}, nil
}

// addBytes añade un archivo con el contenido dado bajo la ruta interna name
// (siempre con '/').
func (w *tarWriter) addBytes(name string, data []byte, mode fs.FileMode) error {
	if err := checkName(name); err != nil {
		return err
	}
	// El nombre del manifiesto está reservado: close lo escribe al final y un
	// archivo con ese nombre haría el paquete imposible de extraer.
	if name == ManifestName {
		return fmt.Errorf("ruta reservada en el paquete: %s", name)
	}
	if w.seen[name] {
		return fmt.Errorf("ruta duplicada en el paquete: %s", name)
	}
	w.seen[name] = true
	if err := w.writeEntry(name, data, mode.Perm()); err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	w.files = append(w.files, diskFile{Path: name, Size: int64(len(data)),
		SHA256: hex.EncodeToString(sum[:]), Mode: uint32(mode.Perm())})
	return nil
}

func (w *tarWriter) writeEntry(name string, data []byte, perm fs.FileMode) error {
	hdr := &tar.Header{Name: name, Mode: int64(perm), Size: int64(len(data)),
		ModTime: time.Now(), Typeflag: tar.TypeReg}
	if err := w.tw.WriteHeader(hdr); err != nil {
		return fmt.Errorf("escribir %s en el paquete: %w", name, err)
	}
	if _, err := w.tw.Write(data); err != nil {
		return fmt.Errorf("escribir %s en el paquete: %w", name, err)
	}
	return nil
}

// addFile añade un archivo del disco. Con cut (JSONL de una sesión que puede
// estar abierta) descarta una última línea a medio escribir; filter, si no
// es nil, transforma cada línea (app.ExportEntry.Filter).
func (w *tarWriter) addFile(name, src string, cut bool, filter func([]byte) []byte) error {
	fi, err := os.Stat(src)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if cut {
		data = cutPartialLine(data)
	}
	return w.addBytes(name, filterLines(data, filter), fi.Mode())
}

// cutPartialLine trata data como JSONL: el tramo tras el último '\n' (o todo
// el archivo si no tiene ninguno) se conserva solo si es JSON válido. Así se
// descarta una línea a medio escribir de una sesión abierta, pero no una
// última línea completa a la que solo le falta el salto final.
func cutPartialLine(data []byte) []byte {
	i := bytes.LastIndexByte(data, '\n')
	if json.Valid(data[i+1:]) {
		return data
	}
	return data[:i+1]
}

// addTree añade recursivamente la carpeta src bajo el prefijo interno y
// corta los *.jsonl. Omite, con un aviso en w.skipped, los enlaces
// simbólicos, los archivos especiales y lo que desaparece mientras se
// recorre (una sesión abierta puede borrar temporales). filter, si no es
// nil, transforma cada línea de los *.jsonl.
func (w *tarWriter) addTree(prefix, src string, filter func([]byte) []byte) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && p != src {
				w.skip(p, "desapareció mientras se empaquetaba")
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			w.skip(p, "no es un archivo normal (enlace simbólico o especial)")
			return nil
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		jsonl := strings.HasSuffix(p, ".jsonl")
		f := filter
		if !jsonl {
			f = nil
		}
		err = w.addFile(path.Join(prefix, filepath.ToSlash(rel)), p, jsonl, f)
		if errors.Is(err, fs.ErrNotExist) {
			w.skip(p, "desapareció mientras se empaquetaba")
			return nil
		}
		return err
	})
}

// skip anota un archivo omitido de una carpeta.
func (w *tarWriter) skip(p, why string) {
	w.skipped = append(w.skipped, domain.Warning{Code: domain.WarnNotIncluded,
		Text: fmt.Sprintf("se omitió %s: %s", p, why)})
}

// close escribe el manifiesto (con la lista de archivos) y cierra el paquete
// comprobando cada cierre (el de gzip y el del archivo vuelcan lo que
// quedaba). Si algo falla, borra el paquete: nunca queda uno a medias.
func (w *tarWriter) close(m *diskManifest) error {
	m.Files = w.files
	data, err := json.MarshalIndent(m, "", "  ")
	if err == nil {
		err = w.writeEntry(ManifestName, data, 0o600)
	}
	if err != nil {
		return errors.Join(err, w.abort())
	}
	if err := errors.Join(w.tw.Close(), w.gz.Close(), w.f.Close()); err != nil {
		return errors.Join(err, w.remove())
	}
	return nil
}

// abort cierra y borra un paquete a medio escribir. Los errores al cerrar no
// importan (se borra igual); el de borrar sí: quedaría un paquete a medias.
func (w *tarWriter) abort() error {
	_ = w.tw.Close()
	_ = w.gz.Close()
	_ = w.f.Close()
	return w.remove()
}

// remove borra el paquete del disco (si ya no está, no es un error).
func (w *tarWriter) remove() error {
	if err := os.Remove(w.f.Name()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("no pude borrar el paquete a medias %s: %w", w.f.Name(), err)
	}
	return nil
}
