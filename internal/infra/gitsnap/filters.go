package gitsnap

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"copysse/internal/app"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/text"
)

// Filtros de git en la foto (auditoría A3 de la fase 3). El git endurecido
// no ejecuta ningún filtro (sys.GitRepo), así que la foto lee cada archivo
// tal como está en el disco: con git-crypt o transcrypt, ya descifrado. En
// el servidor, que es ajeno, los filtros siguen anulados; aquí se mira
// antes qué archivos tienen uno:
//   - otro filtro que no sea lfs hace fallar la foto, porque el archivo
//     viajaría en claro (también con el árbol entero);
//   - con lfs, la foto lleva el puntero de HEAD si el archivo no cambió
//     (lfs.go).

// refuseError es una foto que no se puede hacer tal como está el proyecto.
// Es ErrUnsupported y, para la CLI, ErrUsage (código 2), con el texto para
// el usuario.
type refuseError struct{ msg string }

func (e *refuseError) Error() string { return e.msg }

func (e *refuseError) Is(target error) bool {
	return target == app.ErrUnsupported || target == app.ErrUsage
}

func refuse(format string, a ...any) error { return &refuseError{msg: fmt.Sprintf(format, a...)} }

// checkFilters mira el atributo filter de los archivos que entrarían en la
// foto: devuelve los de lfs, o un error si alguno tiene otro filtro.
func (r repo) checkFilters() ([]string, error) {
	lfs, other, err := r.filtered()
	if err != nil {
		return nil, err
	}
	if len(other) > 0 {
		return nil, refuse("este repositorio cifra archivos con un filtro de git (git-crypt, transcrypt…): %s. Aquí "+
			"están descifrados y viajarían en claro al servidor, así que no se puede pasar el trabajo de este proyecto",
			listSome(other))
	}
	return lfs, nil
}

// filterAttr es un «filter=<nombre>» de un archivo de atributos de git.
var filterAttr = regexp.MustCompile(`(?:^|\s)filter=(\S+)`)

// brokenFilters mira los atributos de un repositorio que git no puede leer
// (dirFilters): sus .gitattributes y .git/info/attributes. Si alguno pide
// un filtro que no es lfs, la foto se rechaza como con checkFilters: sus
// archivos podrían estar descifrados.
func brokenFilters(dir string) error {
	var found []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && strings.EqualFold(d.Name(), ".git"):
			found = append(found, attrFilters(filepath.Join(p, "info", "attributes"))...)
			return filepath.SkipDir
		case d.Type().IsRegular() && d.Name() == ".gitattributes":
			found = append(found, attrFilters(p)...)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(found) > 0 {
		return refuse("git no puede leer este repositorio y sus atributos piden un filtro (git-crypt, transcrypt…: %s), "+
			"así que sus archivos podrían estar descifrados y viajar en claro al servidor. Arregla o quita su .git",
			listSome(found))
	}
	return nil
}

// attrFilters son los filtros que no son lfs del archivo de atributos p
// (ninguno si no existe o no es un archivo normal).
func attrFilters(p string) []string {
	if fi, err := os.Lstat(p); err != nil || !fi.Mode().IsRegular() {
		return nil
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	var out []string
	for _, m := range filterAttr.FindAllStringSubmatch(string(data), -1) {
		if m[1] != "lfs" && !contains(out, m[1]) {
			out = append(out, m[1])
		}
	}
	return out
}

// filtered reparte los archivos con filtro (los seguidos y los sin
// seguimiento que no están ignorados) entre los de lfs y los demás.
func (r repo) filtered() (lfs, other []string, err error) {
	files, err := r.raw(sys.GitCmd{Args: []string{"ls-files", "-z", "--cached", "--others", "--exclude-standard"}})
	if err != nil || files == "" {
		return nil, nil, err
	}
	out, err := r.raw(sys.GitCmd{Args: []string{"check-attr", "-z", "--stdin", "filter"},
		Stdin: strings.NewReader(files), Timeout: timeoutBig})
	if err != nil {
		return nil, nil, fmt.Errorf("leer los atributos de git: %w", err)
	}
	f := strings.Split(out, "\x00")
	for i := 0; i+2 < len(f); i += 3 {
		switch v := f[i+2]; v {
		case "unspecified", "unset", "set":
		case "lfs":
			lfs = append(lfs, f[i])
		default:
			other = append(other, f[i])
		}
	}
	return lfs, other, nil
}

// raw ejecuta c y devuelve su salida tal cual (sin recortar los espacios:
// con -z, un nombre puede empezar o acabar por uno).
func (r repo) raw(c sys.GitCmd) (string, error) {
	var b strings.Builder
	c.Stdout = &b
	if _, err := r.run(c); err != nil {
		return "", err
	}
	return b.String(), nil
}

// listSome nombra como mucho tres rutas (saneadas) y cuántas más hay.
func listSome(paths []string) string {
	const max = 3
	var names []string
	for i, p := range paths {
		if i == max {
			break
		}
		names = append(names, text.Sanitize(p))
	}
	s := strings.Join(names, ", ")
	if len(paths) > max {
		s += fmt.Sprintf(" y %d más", len(paths)-max)
	}
	return s
}
