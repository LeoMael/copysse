// Package launcher mantiene los lanzadores de las cuentas extra de copysse
// en la carpeta de comandos del usuario (~/.local/bin; en Windows
// %USERPROFILE%\.local\bin) y los ejecuta (ARQUITECTURA.md §6.7).
//
// Un lanzador es un comando con el nombre de la cuenta (`claude2`) que abre
// la herramienta con esa cuenta desde cualquier terminal o IDE, sin depender
// de que el shell cargue las funciones de copysse:
//   - Windows: claude2.exe es un enlace duro a copysse.exe (o una copia si el
//     enlace no se puede crear, p. ej. en otra unidad). copysse mira con qué
//     nombre se le llamó (multi-call).
//   - Unix: claude2 es un script sh (0755) con una línea de marca que ejecuta
//     `copysse launch claude2 -- "$@"`.
//
// Lo que necesita cada lanzador sale de launchers.json (sin secretos: la
// carpeta de la cuenta, sus variables y la ruta del archivo del token, que se
// lee al lanzar). Nunca se crea un lanzador con el nombre de la herramienta
// a secas: la llave de la principal y `copysse account use` siguen siendo
// cosa de las funciones de shell.
package launcher

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/infra/fsx"
	"copysse/internal/infra/sys"
)

// ManifestName es el archivo de los lanzadores dentro de sys.ConfigDir().
const ManifestName = "launchers.json"

// manifestVersion es la versión del formato de launchers.json.
const manifestVersion = 1

// maxManifest limita lo que se lee de launchers.json.
const maxManifest = 1 << 20

// Entry es un lanzador: el comando, la cuenta que abre y cómo abrirla.
// Nunca lleva secretos (TokenFile es la ruta del token, que se lee al lanzar).
type Entry struct {
	Launch    app.LaunchConfig `json:"launch,omitempty"`
	Command   string           `json:"command"`
	Tool      string           `json:"tool"`
	Account   string           `json:"account"`
	Home      string           `json:"home"`
	EnvVar    string           `json:"envVar,omitempty"`
	TokenVar  string           `json:"tokenVar,omitempty"`
	TokenFile string           `json:"tokenFile,omitempty"`
	Path      string           `json:"path"`             // archivo del lanzador
	SHA256    string           `json:"sha256,omitempty"` // Windows: contenido que escribió copysse
	// Removed: la cuenta ya no existe, pero el archivo no se pudo quitar (en
	// uso); se reintenta en la próxima pasada y no lanza nada.
	Removed bool `json:"removed,omitempty"`
}

// Manifest es launchers.json.
type Manifest struct {
	Version   int     `json:"version"`
	BinDir    string  `json:"binDir"`
	Target    string  `json:"target"` // copysse al que apuntan los lanzadores
	Launchers []Entry `json:"launchers"`
}

// find busca el lanzador de cmd.
func (m *Manifest) find(cmd string) (Entry, bool) {
	if m == nil {
		return Entry{}, false
	}
	for _, e := range m.Launchers {
		if e.Command == cmd {
			return e, true
		}
	}
	return Entry{}, false
}

// manifestPath es path o, si está vacío, sys.ConfigDir()/launchers.json.
func manifestPath(path string) (string, error) {
	if path != "" {
		return path, nil
	}
	d, err := sys.ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, ManifestName), nil
}

// readManifest lee launchers.json; si no existe devuelve uno vacío (ok =
// false).
func readManifest(path string) (*Manifest, bool, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &Manifest{Version: manifestVersion}, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("leer %s: %w", path, err)
	}
	defer f.Close()
	var m Manifest
	dec := json.NewDecoder(&limitReader{f: f, n: maxManifest})
	if err := dec.Decode(&m); err != nil {
		return nil, false, fmt.Errorf("%s no es válido: %w", path, err)
	}
	if m.Version != manifestVersion {
		return nil, false, fmt.Errorf("%s tiene una versión desconocida (%d)", path, m.Version)
	}
	return &m, true, nil
}

// writeManifest escribe launchers.json de forma atómica (0600; la carpeta
// de configuración queda 0700).
func writeManifest(path string, m *Manifest) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("crear %s: %w", dir, err)
	}
	return fsx.WriteAtomic(path, append(b, '\n'), 0o600)
}

// limitReader corta la lectura tras n bytes (un launchers.json enorme no es
// nuestro).
type limitReader struct {
	f *os.File
	n int64
}

func (l *limitReader) Read(p []byte) (int, error) {
	if l.n <= 0 {
		return 0, errors.New("archivo demasiado grande")
	}
	if int64(len(p)) > l.n {
		p = p[:l.n]
	}
	n, err := l.f.Read(p)
	l.n -= int64(n)
	return n, err
}
