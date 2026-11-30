package app

// Carpeta de destino de una importación: se valida y se resuelve una sola
// vez, aquí, antes de pedir el plan al adaptador (ARQUITECTURA §1). Así el
// adaptador nunca examina (git) una carpeta que el usuario no confirmó.

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

var errCrossOSDest = errors.New("el paquete viene de otro sistema operativo: indica la carpeta de destino con --cwd")

// importDest resuelve req.DestCwd para un ProjectImporter: valida las rutas
// del manifiesto, toma --cwd o la carpeta del paquete con el $HOME de este
// equipo (ruta física) y, si salió del paquete, pide ConfirmDestCwd. Para
// los demás importadores devuelve req sin tocar.
func (s *Sessions) importDest(ctx context.Context, tool Tool, m Manifest, req ImportRequest, c Confirmer) (ImportRequest, error) {
	req.DestFromManifest = false
	if _, ok := As[ProjectImporter](tool); !ok {
		return req, nil
	}
	if err := validateManifestProject(m); err != nil {
		return req, err
	}
	host := s.d.Host
	cwd := req.DestCwd
	if cwd == "" {
		var err error
		if cwd, err = manifestDest(m, host); err != nil {
			return req, err
		}
		req.DestFromManifest = true
	}
	real, err := host.RealPath(cwd)
	if err != nil {
		return req, fmt.Errorf("resolver la carpeta de destino %q: %w", cwd, err)
	}
	req.DestCwd = real
	if req.DestFromManifest {
		if err := confirmAll(ctx, c, destQuestion(m, real)); err != nil {
			return req, err
		}
	}
	return req, nil
}

// destQuestion pregunta por un destino que decidió el paquete. Se hace antes
// de ver el plan, así que lleva todo lo necesario para decidir.
func destQuestion(m Manifest, dest string) domain.Confirmation {
	return domain.Confirmation{ID: domain.ConfirmDestCwd, Danger: true, Text: fmt.Sprintf(
		"No indicaste --cwd: la carpeta de destino la decide el paquete (de %s, proyecto original %s). ¿Usar %s como carpeta del proyecto?",
		cmp.Or(m.Source.Hostname, "otro equipo"), m.Project.Cwd, dest)}
}

// manifestDest es la carpeta del paquete con la carpeta personal de origen
// cambiada por la de este equipo. Entre Windows y Unix no se adivina.
func manifestDest(m Manifest, host LocalHost) (string, error) {
	src := m.Project.Cwd
	if isWindowsAbs(src) != (runtime.GOOS == "windows") {
		return "", errCrossOSDest
	}
	home, err := host.HostHome()
	from := m.Source.Home
	if from == "" { // un paquete de otra persona o de un grupo no lo lleva
		from = usualHome(src)
	}
	if err != nil || home == "" || from == "" {
		return src, nil
	}
	if rest, ok := homeRest(src, from); ok {
		return filepath.Join(home, rest), nil
	}
	return src, nil
}

// usualHomes son las carpetas personales habituales al principio de una ruta.
var usualHomes = regexp.MustCompile(`^(?:/(?:var/)?home/[^/]+|/Users/[^/]+|/root|[A-Za-z]:[/\\]Users[/\\][^/\\]+)(?:[/\\]|$)`)

// usualHome es la carpeta personal en la que está cwd, por su forma ("" si
// no es ninguna de las habituales).
func usualHome(cwd string) string {
	return strings.TrimRight(usualHomes.FindString(cwd), `/\`)
}

// homeRest devuelve lo que sigue a la carpeta personal home en cwd. Si el
// $HOME de origen era un enlace simbólico (Fedora Atomic: /home →
// /var/home; macOS: /private) una de las dos rutas puede llevar un primer
// tramo de más: los paquetes antiguos guardaban el $HOME sin resolver y el
// cwd ya resuelto. Se admite exactamente un tramo de más en cualquiera de
// las dos.
func homeRest(cwd, home string) (string, bool) {
	if rest, ok := cutPathPrefix(cwd, home); ok {
		return rest, true
	}
	if h, ok := dropFirst(home); ok {
		if rest, ok := cutPathPrefix(cwd, h); ok {
			return rest, true
		}
	}
	if c, ok := dropFirst(cwd); ok {
		return cutPathPrefix(c, home)
	}
	return "", false
}

// cutPathPrefix quita root de p si p es root o está dentro (por tramos).
func cutPathPrefix(p, root string) (string, bool) {
	root = strings.TrimRight(root, `/\`)
	switch {
	case root == "":
		return "", false
	case p == root:
		return "", true
	case strings.HasPrefix(p, root+"/") || strings.HasPrefix(p, root+`\`):
		return p[len(root):], true
	}
	return "", false
}

// dropFirst quita el primer tramo de una ruta Unix ("/var/home/u" →
// "/home/u"); falla si no queda al menos otro tramo.
func dropFirst(p string) (string, bool) {
	if !strings.HasPrefix(p, "/") {
		return "", false
	}
	i := strings.IndexByte(p[1:], '/')
	if i < 0 || strings.Trim(p[i+1:], "/") == "" {
		return "", false
	}
	return p[i+1:], true
}

// validateManifestProject valida las rutas del manifiesto (no confiable):
// la carpeta del proyecto es obligatoria; la raíz y el $HOME de origen, si
// vienen.
func validateManifestProject(m Manifest) error {
	if err := checkManifestPath("cwd", m.Project.Cwd); err != nil {
		return err
	}
	if m.Project.Root != "" {
		if err := checkManifestPath("root", m.Project.Root); err != nil {
			return err
		}
	}
	if m.Source.Home != "" {
		return checkManifestPath("home", m.Source.Home)
	}
	return nil
}

// checkManifestPath exige una ruta absoluta (Unix o Windows), sin '.' ni
// '..' y sin caracteres de control ni de control bidireccional. El error la
// muestra con %q (escapada).
func checkManifestPath(field, p string) error {
	switch {
	case p == "":
		return fmt.Errorf("el paquete no indica %s", field)
	case text.Sanitize(p) != p:
		return fmt.Errorf("el paquete trae un %s con caracteres de control: %q", field, p)
	case !strings.HasPrefix(p, "/") && !isWindowsAbs(p):
		return fmt.Errorf("el paquete trae un %s que no es una ruta absoluta: %q", field, p)
	}
	for _, comp := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
		if comp == "." || comp == ".." {
			return fmt.Errorf("el paquete trae un %s con '.' o '..': %q", field, p)
		}
	}
	return nil
}

// isWindowsAbs indica si p tiene forma de ruta absoluta de Windows (C:\...).
func isWindowsAbs(p string) bool {
	return len(p) >= 3 && p[1] == ':' && (p[2] == '\\' || p[2] == '/') &&
		(p[0] >= 'A' && p[0] <= 'Z' || p[0] >= 'a' && p[0] <= 'z')
}
