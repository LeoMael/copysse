package claude

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"copysse/internal/infra/secretwrite"
)

// CredentialsFile es el nombre del archivo de credenciales de Claude Code.
const CredentialsFile = ".credentials.json"

// credentialsPath es <configDir>/.credentials.json.
func credentialsPath(configDir string) string { return filepath.Join(configDir, CredentialsFile) }

// credStore es un lugar donde Claude Code guarda sus credenciales: el
// archivo o, en macOS, el Llavero. Trabaja con el JSON completo; quedarse
// con claudeAiOauth y fusionar se hace fuera (creds_rw.go).
type credStore interface {
	location() Location
	// load devuelve el JSON completo guardado, o errNoCreds si no hay nada.
	load(ctx context.Context) ([]byte, error)
	// replace sustituye el contenido completo por data con w. Si había
	// contenido (old, tal como lo devolvió load), antes lo respalda y
	// devuelve la ruta del respaldo.
	replace(ctx context.Context, w secretwrite.Writer, old, data []byte) (backup string, err error)
}

// errNoCreds indica que el almacén no tiene credenciales.
var errNoCreds = errors.New("no hay credenciales")

// Tipos de Location.
const (
	KindFile     = "file"
	KindKeychain = "keychain"
)

// Location dice dónde están (o dónde se escribirían) unas credenciales.
// Nunca lleva secretos.
type Location struct {
	Kind    string // KindFile o KindKeychain
	Path    string // archivo .credentials.json (KindFile)
	Service string // servicio del Llavero (KindKeychain)
	Account string // cuenta del Llavero (KindKeychain; puede estar vacía)
	Source  string // cómo se eligió el servicio (KindKeychain)
	Exists  bool   // si ya hay credenciales ahí
}

// String describe la ubicación en castellano, sin secretos.
func (l Location) String() string {
	if l.Kind != KindKeychain {
		return l.Path
	}
	s := fmt.Sprintf("Llavero de macOS, servicio %q", l.Service)
	if l.Account != "" {
		s += fmt.Sprintf(", cuenta %q", l.Account)
	}
	if l.Source != "" {
		s += "; " + l.Source
	}
	if !l.Exists {
		s += "; aún sin entrada"
	}
	return s + " [EXPERIMENTAL]"
}

// fileStore es <configDir>/.credentials.json (0600, escritura atómica; no
// toca los permisos de una carpeta que ya existe).
type fileStore struct {
	dir string
}

func (f fileStore) location() Location {
	p := credentialsPath(f.dir)
	_, err := os.Stat(p)
	return Location{Kind: KindFile, Path: p, Exists: err == nil}
}

func (f fileStore) load(context.Context) ([]byte, error) {
	b, err := os.ReadFile(credentialsPath(f.dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errNoCreds
	}
	return b, err
}

// replace sustituye el archivo con respaldo del anterior (secretwrite lo
// relee del disco, así que old no hace falta).
func (f fileStore) replace(_ context.Context, w secretwrite.Writer, _, data []byte) (string, error) {
	return w.ReplaceWithBackup(credentialsPath(f.dir), data)
}

// safeBase es el último componente de dir apto como nombre de archivo.
func safeBase(dir string) string {
	return secretwrite.SafeName(filepath.Base(filepath.Clean(dir)))
}
