package gitsnap

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// Escribir la vuelta git en el árbol de trabajo (auditorías M2, N-1, N-6 y
// B-1 de la fase 3). Lo que no saldría en `git status` o no es un archivo
// normal no se escribe sin más: se queda solo en la rama de vuelta y se
// nombra (Held):
//   - lo que aquí está ignorado (node_modules/.bin/…, .venv, build/) o
//     detrás de algo que aquí no es una carpeta (un enlace);
//   - los .gitignore: uno nuevo escondería de `git status` lo que se
//     escribe a su lado, y sin escribirlos las reglas de aquí no cambian;
//   - los archivos sensibles que no estaban seguidos aquí y los --with-file;
//   - los enlaces simbólicos (120000), sea cual sea su destino, también
//     los de aquí que el servidor cambia o borra, y los submódulos (160000);
//   - los nombres reservados (domain.ReservedPathPart) o fuera de la raíz.

// Modos de git que nunca se escriben al volver.
const (
	modeLink      = "120000"
	modeSubmodule = "160000"
)

// change es una línea de `git diff-tree -r -z` (formato raw).
type change struct {
	src, dst       string // modos de L y de T
	srcSHA, dstSHA string
	status         string // A, M, D o T
	path           string
}

// apply escribe en el árbol de trabajo lo que cambia de L a T (añadidos,
// cambios y borrados) con un índice temporal: HEAD y el índice del usuario
// no se mueven. Devuelve lo que escribió o borró (done) y lo que dejó solo
// en la rama (held).
func (r repo) apply(l, tree string, withFiles []string, t tracked) (done []change, heldList []string, err error) {
	out, err := r.raw(sys.GitCmd{Args: []string{"diff-tree", "-r", "-z", "--no-renames", l, tree}})
	if err != nil {
		return nil, nil, err
	}
	changes := parseRaw(out)
	held, err := r.holdBack(changes, withFiles, t)
	if err != nil {
		return nil, nil, err
	}
	var write, remove []string
	for _, c := range changes {
		switch {
		case held[c.path]:
			heldList = append(heldList, c.path)
			continue
		case c.status == "D":
			remove = append(remove, c.path)
		default:
			write = append(write, c.path)
		}
		done = append(done, c)
	}
	if err := r.checkout(tree, write); err != nil {
		return nil, nil, err
	}
	for _, p := range remove {
		if err := removeInside(r.git.Dir(), p); err != nil {
			return nil, nil, err
		}
	}
	return done, heldList, nil
}

// parseRaw lee la salida -z de diff-tree en formato raw:
// «:<modo L> <modo T> <sha L> <sha T> <estado>» NUL «<ruta>» NUL.
func parseRaw(out string) []change {
	f := strings.Split(strings.TrimRight(out, "\x00"), "\x00")
	var list []change
	for i := 0; i+1 < len(f); i += 2 {
		meta := strings.Fields(strings.TrimPrefix(f[i], ":"))
		if len(meta) != 5 {
			continue
		}
		list = append(list, change{src: meta[0], dst: meta[1], srcSHA: meta[2], dstSHA: meta[3], status: meta[4][:1],
			path: f[i+1]})
	}
	return list
}

// holdBack decide qué cambios no se escriben (ver arriba). Lo sensible
// solo cuenta si no estaba seguido aquí (t: tracked.secret).
func (r repo) holdBack(changes []change, withFiles []string, t tracked) (map[string]bool, error) {
	held := map[string]bool{}
	var ask []string
	for _, c := range changes {
		switch {
		case !safePath(c.path), t.secret(c.path), isGitignore(c.path), contains(withFiles, c.path),
			c.dst == modeLink, c.src == modeLink, c.dst == modeSubmodule, c.src == modeSubmodule:
			held[c.path] = true
		case c.status != "D":
			ask = append(ask, c.path)
		case behindLink(r.git.Dir(), c.path):
			held[c.path] = true // un borrado detrás de un enlace: nunca se borra nada a través de él
		}
	}
	hidden, err := r.hiddenHere(ask)
	for _, p := range hidden {
		held[p] = true
	}
	return held, err
}

// isGitignore dice si p es un .gitignore (sin distinguir mayúsculas: en
// macOS y Windows, «.GITIGNORE» es el mismo archivo).
func isGitignore(p string) bool { return strings.EqualFold(path.Base(p), ".gitignore") }

// hiddenHere son las rutas de paths que aquí no se verían o no se pueden
// escribir sin riesgo (existan o no): las ignoradas, las que están dentro
// de un submódulo de aquí y las que tienen por medio algo que no es una
// carpeta (un enlace). Con estas dos últimas, check-ignore fallaría entero
// (auditorías B-1 y R2-6). check-ignore no admite GIT_LITERAL_PATHSPECS,
// así que una ruta que git leería como pathspec mágico («:!x», «:(top)x»)
// cuenta como ignorada sin preguntar.
func (r repo) hiddenHere(paths []string) ([]string, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	links, err := r.gitlinks()
	if err != nil {
		return nil, err
	}
	var out, ask []string
	for _, p := range paths {
		if strings.HasPrefix(p, ":") || behindLink(r.git.Dir(), p) || underAny(p, links) {
			out = append(out, p)
		} else {
			ask = append(ask, p)
		}
	}
	if len(ask) == 0 {
		return out, nil
	}
	res, err := r.raw(sys.GitCmd{Args: []string{"check-ignore", "-z", "--stdin"}, Env: []string{"GIT_LITERAL_PATHSPECS=0"},
		Stdin: strings.NewReader(strings.Join(ask, "\x00") + "\x00"), OK: []int{1}})
	if err != nil {
		return nil, fmt.Errorf("mirar qué está ignorado aquí: %w", err)
	}
	for _, p := range strings.Split(res, "\x00") {
		if p != "" {
			out = append(out, p)
		}
	}
	return out, nil
}

// gitlinks son las rutas de los submódulos del índice de aquí (modo
// 160000). Sin índice (el repositorio vacío temporal de ignoreRepo) no hay
// ninguno.
func (r repo) gitlinks() ([]string, error) {
	out, err := r.raw(sys.GitCmd{Args: []string{"ls-files", "-z", "--stage"}, Timeout: timeoutBig})
	if err != nil {
		return nil, fmt.Errorf("leer los submódulos: %w", err)
	}
	var links []string
	for _, l := range strings.Split(out, "\x00") {
		if meta, p, ok := strings.Cut(l, "\t"); ok && strings.HasPrefix(meta, modeSubmodule+" ") {
			links = append(links, p)
		}
	}
	return links, nil
}

// underAny dice si p es una de dirs o está dentro de una.
func underAny(p string, dirs []string) bool {
	for _, d := range dirs {
		if p == d || strings.HasPrefix(p, d+"/") {
			return true
		}
	}
	return false
}

// checkout escribe paths de tree en el árbol de trabajo.
func (r repo) checkout(tree string, paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	idx, done, err := r.tempIndex()
	if err != nil {
		return err
	}
	defer done()
	env := []string{"GIT_INDEX_FILE=" + idx}
	if _, err := r.run(sys.GitCmd{Args: []string{"read-tree", tree}, Env: env}); err != nil {
		return err
	}
	in := strings.NewReader(strings.Join(paths, "\x00") + "\x00")
	if _, err := r.run(sys.GitCmd{Args: []string{"checkout-index", "-f", "-z", "--stdin"}, Env: env, Stdin: in,
		Timeout: timeoutBig}); err != nil {
		return fmt.Errorf("escribir los cambios: %w", err)
	}
	return nil
}

// behindLink dice si alguna carpeta de por medio de root/rel existe y no es
// una carpeta de verdad (un enlace o un archivo).
func behindLink(root, rel string) bool {
	parts := strings.Split(rel, "/")
	cur := root
	for _, part := range parts[:len(parts)-1] {
		cur = filepath.Join(cur, part)
		fi, err := os.Lstat(cur)
		if err != nil {
			return false
		}
		if !fi.IsDir() {
			return true
		}
	}
	return false
}

// removeInside borra root/rel sin seguir enlaces de las carpetas de por
// medio (un enlace se borra como enlace, nunca lo que apunta).
func removeInside(root, rel string) error {
	if !safePath(rel) {
		return fmt.Errorf("ruta no válida: %q", rel)
	}
	cur := root
	parts := strings.Split(rel, "/")
	for _, part := range parts[:len(parts)-1] {
		cur = filepath.Join(cur, part)
		fi, err := os.Lstat(cur)
		if err != nil || !fi.IsDir() {
			return nil // ya no está o no es una carpeta: no hay nada que borrar
		}
	}
	err := os.Remove(filepath.Join(cur, parts[len(parts)-1]))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// safePath: una ruta relativa con «/» que no sale de su raíz y sin
// componentes reservados (domain.ReservedPathPart, la misma lista que
// domain.ValidRelPath). En Unix los nombres pueden llevar «:» o «\», que en
// un árbol de git son válidos; en Windows no (son separadores o flujos).
func safePath(p string) bool {
	if p == "" || strings.ContainsRune(p, 0) || strings.HasPrefix(p, "/") {
		return false
	}
	if runtime.GOOS == "windows" && strings.ContainsAny(p, "\\:") {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if domain.ReservedPathPart(part) {
			return false
		}
	}
	return true
}
