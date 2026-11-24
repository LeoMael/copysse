package extfs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// Errores de ReadTree.
var (
	// ErrTreeTooLarge: la carpeta pasa de los límites de tamaño.
	ErrTreeTooLarge = errors.New("la carpeta es demasiado grande")
	// ErrTreeTooMany: la carpeta tiene más archivos de los permitidos.
	ErrTreeTooMany = errors.New("la carpeta tiene demasiados archivos")
	// ErrNotDir: la raíz no es una carpeta.
	ErrNotDir = errors.New("no es una carpeta")
)

// Limits acota lo que ReadTree acepta leer. Cero = el valor de DefaultLimits.
type Limits struct {
	MaxFiles     int   // número de archivos
	MaxFileBytes int64 // tamaño de un archivo
	MaxBytes     int64 // tamaño total
}

// DefaultLimits son los límites por defecto: de sobra para una skill.
var DefaultLimits = Limits{MaxFiles: extkit.DefaultMaxFiles, MaxFileBytes: extkit.DefaultMaxFileBytes, MaxBytes: extkit.DefaultMaxTreeBytes}

func (l Limits) withDefaults() Limits {
	if l.MaxFiles <= 0 {
		l.MaxFiles = DefaultLimits.MaxFiles
	}
	if l.MaxFileBytes <= 0 {
		l.MaxFileBytes = DefaultLimits.MaxFileBytes
	}
	if l.MaxBytes <= 0 {
		l.MaxBytes = DefaultLimits.MaxBytes
	}
	return l
}

// maxListedSkipped limita los nombres de archivos temporales que el aviso
// enumera.
const maxListedSkipped = 5

// treeReader acumula el recorrido de ReadTree.
type treeReader struct {
	root     string   // raíz con los enlaces ya resueltos
	rt       *os.Root // la misma raíz: abrir por aquí no puede salir de ella
	lim      Limits
	files    []domain.PayloadFile
	warnings []domain.Warning
	skipped  []string // archivos temporales omitidos (los que merece la pena avisar)
	total    int64
}

// ReadTree lee todos los archivos de la carpeta root en forma canónica
// (rutas relativas con '/', en orden). No sigue enlaces simbólicos que salgan
// de root: los omite con un aviso. Un enlace a un archivo dentro de root se
// lee como archivo; un enlace a una carpeta se omite con aviso. Se saltan los
// archivos efímeros (extkit.IsEphemeral) y los que no son normales (sockets,
// dispositivos); de los efímeros se avisa con un solo WarnNotIncluded, salvo
// de .DS_Store y .git, que son basura del sistema y del control de versiones
// que nadie espera encontrar en una extensión. Falla si se pasa de lim. Solo
// lee: no escribe nada.
//
// Los archivos se abren a través de un os.Root: aunque alguien cambie un
// archivo por un enlace entre el recorrido y la lectura, no se puede salir de
// la raíz.
func ReadTree(root string, lim Limits) ([]domain.PayloadFile, []domain.Warning, error) {
	resolved, err := resolveRoot(root)
	if err != nil {
		return nil, nil, err
	}
	rt, err := os.OpenRoot(resolved)
	if err != nil {
		return nil, nil, fmt.Errorf("abrir %s: %w", root, err)
	}
	defer rt.Close()
	r := &treeReader{root: resolved, rt: rt, lim: lim.withDefaults()}
	if err := filepath.WalkDir(resolved, r.visit); err != nil {
		return nil, nil, fmt.Errorf("leer %s: %w", root, err)
	}
	r.warnSkipped()
	return r.files, r.warnings, nil
}

func resolveRoot(root string) (string, error) {
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("resolver %s: %w", root, err)
	}
	fi, err := os.Stat(resolved)
	if err != nil {
		return "", fmt.Errorf("leer %s: %w", root, err)
	}
	if !fi.IsDir() {
		return "", fmt.Errorf("%s: %w", root, ErrNotDir)
	}
	return resolved, nil
}

func (r *treeReader) visit(p string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}
	if p == r.root {
		return nil
	}
	rel, err := r.relPath(p)
	if err != nil {
		return err
	}
	if extkit.IsEphemeral(rel) {
		r.noteEphemeral(rel)
		return skipEntry(d)
	}
	switch {
	case d.IsDir():
		return nil
	case d.Type()&fs.ModeSymlink != 0:
		return r.addSymlink(p, rel)
	case d.Type().IsRegular():
		return r.addFile(rel, rel)
	}
	r.warn("%s no es un archivo normal y se omite", rel)
	return nil
}

// noteEphemeral anota un archivo temporal omitido, salvo la basura trivial.
func (r *treeReader) noteEphemeral(rel string) {
	if !extkit.IsTrivialEphemeral(rel) {
		r.skipped = append(r.skipped, rel)
	}
}

// warnSkipped resume en un solo aviso los archivos temporales omitidos.
func (r *treeReader) warnSkipped() {
	n := len(r.skipped)
	if n == 0 {
		return
	}
	list, more := r.skipped, ""
	if n > maxListedSkipped {
		list, more = list[:maxListedSkipped], fmt.Sprintf(" y %d más", n-maxListedSkipped)
	}
	what := "archivos temporales"
	if n == 1 {
		what = "archivo temporal"
	}
	r.warn("se omitieron %d %s (no se copian): %s%s", n, what, strings.Join(list, ", "), more)
}

func skipEntry(d fs.DirEntry) error {
	if d.IsDir() {
		return fs.SkipDir
	}
	return nil
}

// relPath devuelve la ruta de p relativa a la raíz, con '/', y rechaza lo que
// quede fuera.
func (r *treeReader) relPath(p string) (string, error) {
	rel, err := filepath.Rel(r.root, p)
	if err != nil {
		return "", fmt.Errorf("ruta %s fuera de %s: %w", p, r.root, err)
	}
	rel = filepath.ToSlash(rel)
	if rel == ".." || strings.HasPrefix(rel, "../") || filepath.IsAbs(rel) {
		return "", fmt.Errorf("ruta %s fuera de %s: %w", p, r.root, extkit.ErrInvalidName)
	}
	return rel, nil
}

// addSymlink lee el destino de un enlace si es un archivo normal dentro de la
// raíz; si no, lo omite con aviso.
func (r *treeReader) addSymlink(p, rel string) error {
	target, err := filepath.EvalSymlinks(p)
	if err != nil {
		r.warn("el enlace %s está roto y se omite", rel)
		return nil
	}
	if !IsUnder(r.root, target) {
		r.warn("el enlace %s apunta fuera de la carpeta y se omite", rel)
		return nil
	}
	fi, err := os.Stat(target)
	if err != nil || !fi.Mode().IsRegular() {
		r.warn("el enlace %s no apunta a un archivo y se omite", rel)
		return nil
	}
	inside, err := filepath.Rel(r.root, target)
	if err != nil {
		r.warn("el enlace %s no se puede leer y se omite", rel)
		return nil
	}
	return r.addFile(inside, rel)
}

// addFile lee un archivo normal respetando los límites. src es su ruta dentro
// de la raíz (la del propio archivo, o la de aquello a lo que apunta un
// enlace) y rel el nombre con que viaja.
func (r *treeReader) addFile(src, rel string) error {
	if len(r.files) >= r.lim.MaxFiles {
		return fmt.Errorf("más de %d archivos: %w", r.lim.MaxFiles, ErrTreeTooMany)
	}
	data, mode, err := r.readInside(src)
	if err != nil {
		return fmt.Errorf("leer %s: %w", rel, err)
	}
	if r.total += int64(len(data)); r.total > r.lim.MaxBytes {
		return fmt.Errorf("más de %d MiB en total: %w", r.lim.MaxBytes>>20, ErrTreeTooLarge)
	}
	r.files = append(r.files, domain.PayloadFile{Path: rel, Mode: uint32(mode), Data: data})
	return nil
}

// readInside lee src a través de la raíz: si en ese momento se ha convertido
// en un enlace que sale de ella, falla en lugar de seguirlo.
func (r *treeReader) readInside(src string) ([]byte, fs.FileMode, error) {
	f, err := r.rt.Open(src)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	return readOpen(f, r.lim.MaxFileBytes)
}

func (r *treeReader) warn(format string, args ...any) {
	r.warnings = append(r.warnings, domain.Warning{Code: domain.WarnNotIncluded, Text: fmt.Sprintf(format, args...)})
}
