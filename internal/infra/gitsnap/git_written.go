package gitsnap

import (
	"fmt"
	"path"
	"strconv"
	"strings"

	"copysse/internal/infra/sys"
)

// Cada vuelta deja dos referencias propias, numeradas (auditorías N-1 y
// N-4 de la fase 3), para que otra vuelta del mismo traspaso (tras
// --keep-remote) no pise la anterior:
//   - refs/copysse/antes-de-volver/<id>/<n>: L, lo de aquí justo antes;
//   - refs/copysse/escrito/<id>/<n>: W, el árbol de L con lo que la vuelta
//     escribió de verdad (sin lo retenido). `git diff --stat L W` lo enseña
//     todo, también los archivos nuevos, que `git diff L` no enseña. W
//     tiene como padres L y B, así que B, la base de la próxima vuelta,
//     sigue en el repositorio aunque refs/copysse/back/<id> pase a otra.

// backRef es la referencia de la vuelta n de id bajo prefix.
func backRef(prefix, id string, n int) string { return fmt.Sprintf("%s%s/%d", prefix, id, n) }

// nextBack es el número de esta vuelta: uno más que la última que dejó su
// respaldo. El respaldo sin número de una versión anterior pasa a ser el 0
// (las dos formas no pueden convivir en git).
func (r repo) nextBack(id string) (int, error) {
	if sha, err := r.out("rev-parse", "-q", "--verify", refBefore+id); err == nil {
		if _, err := r.out("update-ref", "-d", refBefore+id); err != nil {
			return 0, err
		}
		if _, err := r.out("update-ref", backRef(refBefore, id, 0), sha); err != nil {
			return 0, err
		}
	}
	out, err := r.out("for-each-ref", "--format=%(refname)", refBefore+id)
	if err != nil {
		return 0, err
	}
	last := 0
	for _, ref := range strings.Fields(out) {
		if v, err := strconv.Atoi(path.Base(ref)); err == nil && v > last && path.Dir(ref) == refBefore+id {
			last = v
		}
	}
	return last + 1, nil
}

// recordWritten guarda en ref el commit W: L con los cambios done (los que
// apply escribió o borró), con L y b como padres.
func (r repo) recordWritten(ref, l, b string, done []change) error {
	tree, err := r.treeWith(l, done)
	if err != nil {
		return err
	}
	w, err := r.run(sys.GitCmd{Args: []string{"commit-tree", tree, "-p", l, "-p", b, "-m",
		"copysse: lo que escribió la vuelta " + strings.TrimPrefix(ref, refWritten)}, Env: identity})
	if err != nil {
		return err
	}
	_, err = r.out("update-ref", ref, w)
	return err
}

// indexInfo es la entrada de `update-index -z --index-info` que pone cada
// cambio de done en el índice: su versión de T o, si se borró, el modo 0
// (que quita la ruta).
func indexInfo(done []change) string {
	var b strings.Builder
	for _, c := range done {
		if c.status == "D" {
			fmt.Fprintf(&b, "0 %s\t%s\x00", strings.Repeat("0", len(c.srcSHA)), c.path)
		} else {
			fmt.Fprintf(&b, "%s %s\t%s\x00", c.dst, c.dstSHA, c.path)
		}
	}
	return b.String()
}
