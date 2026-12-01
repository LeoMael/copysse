package bundle

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	if err := w.reserve(name); err != nil {
		return err
	}
	if err := w.writeEntry(name, data, mode.Perm()); err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	w.record(name, int64(len(data)), sum[:], mode)
	return nil
}

// addStream es addBytes con size bytes de r, sin tenerlos todos en memoria
// (un registro puede ocupar cientos de MB).
func (w *tarWriter) addStream(name string, r io.Reader, size int64, mode fs.FileMode) error {
	if err := w.reserve(name); err != nil {
		return err
	}
	if err := w.writeHeader(name, size, mode.Perm()); err != nil {
		return err
	}
	h := sha256.New()
	if _, err := io.CopyN(io.MultiWriter(w.tw, h), r, size); err != nil {
		return fmt.Errorf("escribir %s en el paquete: %w", name, err)
	}
	w.record(name, size, h.Sum(nil), mode)
	return nil
}

// record anota un archivo ya escrito para el manifiesto.
func (w *tarWriter) record(name string, size int64, sum []byte, mode fs.FileMode) {
	w.files = append(w.files, diskFile{Path: name, Size: size, SHA256: hex.EncodeToString(sum), Mode: uint32(mode.Perm())})
}

// reserve comprueba la ruta interna name y que no se repita.
func (w *tarWriter) reserve(name string) error {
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
	return nil
}

func (w *tarWriter) writeEntry(name string, data []byte, perm fs.FileMode) error {
	if err := w.writeHeader(name, int64(len(data)), perm); err != nil {
		return err
	}
	if _, err := w.tw.Write(data); err != nil {
		return fmt.Errorf("escribir %s en el paquete: %w", name, err)
	}
	return nil
}

func (w *tarWriter) writeHeader(name string, size int64, perm fs.FileMode) error {
	hdr := &tar.Header{Name: name, Mode: int64(perm), Size: size, ModTime: time.Now(), Typeflag: tar.TypeReg}
	if err := w.tw.WriteHeader(hdr); err != nil {
		return fmt.Errorf("escribir %s en el paquete: %w", name, err)
	}
	return nil
}

// addFile añade un archivo del disco. Con cut (JSONL de una sesión que puede
// estar abierta) descarta una última línea a medio escribir; filter, si no
// es nil, transforma cada línea (app.ExportEntry.Filter).
func (w *tarWriter) addFile(name, src string, cut bool, filter func([]byte) []byte) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	size := fi.Size()
	if cut {
		if size, err = wholeLines(f, size); err != nil {
			return err
		}
	}
	body := io.NewSectionReader(f, 0, size)
	if filter == nil {
		return w.addStream(name, body, size, fi.Mode())
	}
	data, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	return w.addBytes(name, filterLines(data, filter), fi.Mode())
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
