package gitsnap

import (
	"fmt"
	"sort"
	"strings"

	"copysse/internal/infra/sys"
)

// Lo sensible que el agente deja sin commit en la carpeta de trabajo
// (auditorías N-6 y R2-2 de la fase 3) llega en B para que este equipo lo
// retenga, pero no puede quedar en una rama normal: un `git push --all` o
// un `git merge` de copysse/vuelta-<id> lo publicaría. Por eso:
//   - la rama de vuelta, refs/copysse/back/<id> y la base de la próxima
//     vuelta apuntan a B sin esos archivos (con los mismos padres que B);
//   - B entero queda solo en refs/copysse/sensibles/<id>, que es lo que se
//     nombra para lo retenido con secretos (MergeResult.SensitiveRef).
//
// Lo que el agente hizo commit es su historia y sigue en la rama. Y un
// archivo que ya estaba seguido aquí (en HEAD o en la base S) no cuenta
// como sensible al volver: ya viajó y está en la historia, así que
// retenerlo no protege nada y solo esconde trabajo (tracked).

// refSensitive es donde queda B con los archivos sensibles.
const refSensitive = "refs/copysse/sensibles/"

// tracked son las rutas seguidas aquí: las de HEAD y las de la base de la
// vuelta.
type tracked map[string]bool

// secret dice si p cuenta como sensible al volver: por su nombre, y solo
// si no estaba seguido.
func (t tracked) secret(p string) bool { return sensitive(p) && !t[p] }

// trackedHere son las rutas de HEAD (si lo hay) y de base.
func (r repo) trackedHere(base string) (tracked, error) {
	revs := []string{base}
	if r.hasHead() {
		revs = append(revs, "HEAD")
	}
	t := tracked{}
	for _, rev := range revs {
		out, err := r.raw(sys.GitCmd{Args: []string{"ls-tree", "-r", "-z", "--name-only", rev}, Timeout: timeoutBig})
		if err != nil {
			return nil, fmt.Errorf("leer lo seguido aquí: %w", err)
		}
		for _, p := range strings.Split(out, "\x00") {
			if p != "" {
				t[p] = true
			}
		}
	}
	return t, nil
}

// split es lo que splitBack apartó de B: la referencia con B entero ("" si
// no había nada sensible sin commit) y esas rutas.
type split struct {
	ref   string
	paths []string
}

// splitBack deja la rama de vuelta en B sin los sensibles sin commit (que
// no estaban seguidos: t) y devuelve ese commit y lo apartado.
func (r repo) splitBack(id, b string, t tracked) (string, split, error) {
	clean, paths, err := r.withoutSensitive(id, b, t)
	if err != nil {
		return "", split{}, err
	}
	out := split{paths: paths}
	if clean != b {
		out.ref = refSensitive + id
		if _, err := r.out("update-ref", out.ref, b); err != nil {
			return "", split{}, err
		}
		if _, err := r.out("update-ref", refBack+id, clean); err != nil {
			return "", split{}, err
		}
	}
	if _, err := r.out("branch", "-f", branchBack+id, clean); err != nil {
		return "", split{}, err
	}
	return clean, out, nil
}

// heldSecrets añade a held lo sensible sin commit que B trae distinto de
// aquí (L): la fusión usa B sin ello, así que apply no lo ve, pero solo
// está en refs/copysse/sensibles y hay que nombrarlo. Ordenado y sin
// repetir.
func (r repo) heldSecrets(held []string, l, b string, paths []string) ([]string, error) {
	if len(paths) == 0 {
		return held, nil
	}
	args := append([]string{"diff-tree", "-r", "-z", "--no-renames", "--name-only", l, b, "--"}, paths...)
	out, err := r.raw(sys.GitCmd{Args: args})
	if err != nil {
		return nil, err
	}
	for _, p := range strings.Split(out, "\x00") {
		if p != "" && !contains(held, p) {
			held = append(held, p)
		}
	}
	sort.Strings(held)
	return held, nil
}

// withoutSensitive es b con cada archivo sensible que cambia respecto a su
// primer padre (lo que estaba sin commit) devuelto a como estaba en él, con
// los mismos padres y mensaje (b si no hay ninguno), y esas rutas.
func (r repo) withoutSensitive(id, b string, t tracked) (string, []string, error) {
	parents, err := r.out("rev-list", "--parents", "-n1", b)
	if err != nil {
		return "", nil, err
	}
	parents = strings.TrimSpace(strings.TrimPrefix(parents, b))
	args := []string{"diff-tree", "-r", "-z", "--no-renames", "--no-commit-id", "--root", b}
	if first, _, _ := strings.Cut(parents, " "); first != "" {
		args = []string{"diff-tree", "-r", "-z", "--no-renames", first, b}
	}
	out, err := r.raw(sys.GitCmd{Args: args})
	if err != nil {
		return "", nil, err
	}
	revert := revertSensitive(parseRaw(out), t)
	if len(revert) == 0 {
		return b, nil, nil
	}
	tree, err := r.treeWith(b, revert)
	if err != nil {
		return "", nil, err
	}
	commit := []string{"commit-tree", tree, "-m", "copysse: vuelta del traspaso " + id + " (sin los archivos con secretos)"}
	for _, p := range strings.Fields(parents) {
		commit = append(commit, "-p", p)
	}
	clean, err := r.run(sys.GitCmd{Args: commit, Env: identity})
	paths := make([]string, 0, len(revert))
	for _, c := range revert {
		paths = append(paths, c.path)
	}
	return clean, paths, err
}

// revertSensitive son los cambios que deshacen los de changes con un
// nombre sensible que no estaba seguido (t): lo añadido se quita y lo demás vuelve a su versión de
// antes (en el formato de indexInfo).
func revertSensitive(changes []change, t tracked) []change {
	var out []change
	for _, c := range changes {
		switch {
		case !t.secret(c.path):
		case c.status == "A":
			out = append(out, change{status: "D", srcSHA: c.srcSHA, path: c.path})
		default:
			out = append(out, change{status: "M", dst: c.src, dstSHA: c.srcSHA, path: c.path})
		}
	}
	return out
}

// treeWith es el árbol de commit con los cambios de done aplicados, con un
// índice temporal.
func (r repo) treeWith(commit string, done []change) (string, error) {
	idx, cleanup, err := r.tempIndex()
	if err != nil {
		return "", err
	}
	defer cleanup()
	env := []string{"GIT_INDEX_FILE=" + idx}
	if _, err := r.run(sys.GitCmd{Args: []string{"read-tree", commit}, Env: env}); err != nil {
		return "", err
	}
	if len(done) > 0 {
		if _, err := r.run(sys.GitCmd{Args: []string{"update-index", "-z", "--index-info"}, Env: env,
			Stdin: strings.NewReader(indexInfo(done))}); err != nil {
			return "", err
		}
	}
	return r.run(sys.GitCmd{Args: []string{"write-tree"}, Env: env})
}
