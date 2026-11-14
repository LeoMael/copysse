package agy

// La carpeta de datos de agy, sus rutas y la forma de sus IDs.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"copysse/internal/ids"
)

// ErrNoDir indica que la carpeta de datos de agy no existe (agy no se ha
// usado nunca en este equipo, o usa otra carpeta).
var ErrNoDir = errors.New("no existe la carpeta de datos de agy (~/.gemini/antigravity-cli): ejecuta agy e inicia sesión primero")

// ErrExists indica que todas las conversaciones del paquete ya existen y no
// se pidió reemplazarlas.
var ErrExists = errors.New("la conversación ya existe en este equipo")

// ValidID indica si id es un UUID en minúsculas, la forma de los IDs de
// conversación de agy. Se exige antes de construir cualquier ruta con él.
func ValidID(id string) bool { return ids.ValidLowerUUID(id) }

// DefaultDir devuelve ~/.gemini/antigravity-cli ([LOCAL] en Linux; en macOS y
// Windows se supone la misma ruta bajo el perfil del usuario, sin verificar).
func DefaultDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("carpeta personal: %w", err)
	}
	return filepath.Join(home, ".gemini", "antigravity-cli"), nil
}

// store es la carpeta de datos de agy. El adaptador solo la lee.
type store struct{ dir string }

func (s store) conversationsDir() string   { return filepath.Join(s.dir, "conversations") }
func (s store) dbPath(id string) string    { return filepath.Join(s.conversationsDir(), id+".db") }
func (s store) brainDir(id string) string  { return filepath.Join(s.dir, "brain", id) }
func (s store) annotationsDir() string     { return filepath.Join(s.dir, "annotations") }
func (s store) annotation(n string) string { return filepath.Join(s.annotationsDir(), n) }

// checkDir exige que la carpeta de datos exista. Un error que no sea "no
// existe" (p. ej. sin permiso) se devuelve tal cual, no como ErrNoDir.
func (s store) checkDir() error {
	fi, err := os.Stat(s.dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return ErrNoDir
	case err != nil:
		return fmt.Errorf("leer la carpeta de datos de agy: %w", err)
	case !fi.IsDir():
		return ErrNoDir
	}
	return nil
}

// exists indica si hay algo en p. Solo "no existe" es un no: cualquier otro
// error se devuelve, para no tomar por nuevo lo que no se pudo leer.
func exists(p string) (bool, error) {
	_, err := os.Lstat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("comprobar %s: %w", p, err)
	}
	return true, nil
}

// samePath compara dos carpetas (sin distinguir mayúsculas en Windows).
func samePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}
