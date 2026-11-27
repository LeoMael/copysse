package gitsnap

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"copysse/internal/domain"
)

// La vuelta con el árbol entero (auditoría A2 de la fase 3): las claves del
// manifiesto de vuelta vienen del servidor, así que, antes de planificar
// nada, se comprueba todo lo que dice y que lo que se va a escribir aquí no
// pase por un enlace (lo que pasaría por uno se retiene: tree_merge.go).

var sha256Re = regexp.MustCompile(`^[0-9a-f]{64}$`)

// checkBack valida la cabecera de la vuelta y el tar que llegó (seen, ya
// sacado en got), y devuelve las rutas que cambian respecto a la foto:
//   - cada clave es una ruta válida (domain.ValidRelPath, con los nombres
//     que Windows y macOS normalizan), no un --with-file, con un sha256 bien
//     formado (un servidor honrado nunca manda otras). Los sensibles sí
//     pueden venir (los creó el agente), pero nunca se escriben aquí;
//   - el tar no trae nada que no esté en el manifiesto;
//   - cada ruta que cambia y sigue en el servidor viene en el tar, con el
//     sha256 que dice el manifiesto.
func checkBack(snap domain.Snapshot, back domain.HandoffBackInfo, seen map[string]string, got string) ([]string, error) {
	if err := checkBackNames(snap, back, seen); err != nil {
		return nil, err
	}
	todo := changed(snap.Manifest, back.Manifest)
	for _, rel := range todo {
		sum := back.Manifest[rel]
		if sum == "" {
			continue // se borró allí
		}
		if _, ok := seen[rel]; !ok {
			return nil, fmt.Errorf("%w: falta %q en la vuelta", errIntegrity, rel)
		}
		if have, err := fileSHA(filepath.Join(got, filepath.FromSlash(rel))); err != nil || have != sum {
			return nil, fmt.Errorf("%w: %q no es lo que dice el manifiesto de la vuelta", errIntegrity, rel)
		}
	}
	return todo, nil
}

// checkBackNames comprueba las claves del manifiesto de vuelta y que el tar
// no traiga nada fuera de él.
func checkBackNames(snap domain.Snapshot, back domain.HandoffBackInfo, seen map[string]string) error {
	for rel, sum := range back.Manifest {
		if domain.ValidRelPath(rel, false) != nil || contains(snap.WithFiles, rel) || !sha256Re.MatchString(sum) {
			return fmt.Errorf("%w: la vuelta trae una ruta que no puede traer: %q", errIntegrity, rel)
		}
	}
	for rel := range seen {
		if _, ok := back.Manifest[rel]; !ok {
			return fmt.Errorf("%w: la vuelta trae %q, que no está en su manifiesto", errIntegrity, rel)
		}
	}
	return nil
}

// errBehindLink: aquí, una carpeta de por medio no es una carpeta de
// verdad (¿un enlace?) o la ruta no es un archivo normal. Esa ruta no se
// escribe: se retiene (auditoría B-1).
var errBehindLink = errors.New("detrás de un enlace o de algo que no es un archivo normal")

// localSHA es el sha256 de root/rel ("" si no existe), comprobando antes
// que se puede escribir allí sin seguir un enlace: cada carpeta de por
// medio es una carpeta de verdad (o no existe) y rel, si existe, es un
// archivo normal. Si no, errBehindLink.
func localSHA(root, rel string) (string, error) {
	cur := root
	parts := strings.Split(rel, "/")
	for i, part := range parts {
		cur = filepath.Join(cur, part)
		fi, err := os.Lstat(cur)
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		last := i == len(parts)-1
		if !last && !fi.IsDir() || last && !fi.Mode().IsRegular() {
			return "", errBehindLink
		}
	}
	return fileSHA(cur)
}
