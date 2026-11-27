package gitsnap

import (
	"fmt"
	"strconv"
	"strings"

	"copysse/internal/infra/sys"
)

// Las marcas de conflicto de `git merge-tree` llevan como nombre los
// argumentos tal cual: con commits temporales, solo hashes
// («<<<<<<< 2c38410…»). Se cambian por nombres que se entienden: «aquí»
// (L), «servidor (handoff ID)» (B) y, con merge.conflictStyle=diff3,
// «base» (la base de la vuelta).

// maxRelabel es el tamaño máximo de un archivo en conflicto al que se le
// cambian los nombres de las marcas (uno mayor se queda con los hashes).
const maxRelabel = 32 << 20

// markerLabels son los nombres de las marcas: hash → nombre.
func markerLabels(id, base, ours, theirs string) map[string]string {
	return map[string]string{ours: "aquí", theirs: "servidor (handoff " + id + ")", base: "base"}
}

// relabel devuelve tree con los nombres de las marcas cambiados en los
// archivos en conflicto (paths) que las llevan.
func (r repo) relabel(tree string, paths []string, names map[string]string) (string, error) {
	var done []change
	for _, p := range paths {
		c, ok, err := r.relabelFile(tree, p, names)
		if err != nil {
			return "", fmt.Errorf("nombrar las marcas de conflicto de %s: %w", p, err)
		}
		if ok {
			done = append(done, c)
		}
	}
	if len(done) == 0 {
		return tree, nil
	}
	return r.treeWith(tree, done)
}

// relabelFile es el cambio que deja p (de tree) con las marcas nombradas;
// ok = false si no es un archivo normal, es muy grande o no las lleva.
func (r repo) relabelFile(tree, p string, names map[string]string) (change, bool, error) {
	out, err := r.raw(sys.GitCmd{Args: []string{"ls-tree", "-z", "-l", tree, "--", p}})
	if err != nil {
		return change{}, false, err
	}
	meta, got, _ := strings.Cut(strings.TrimRight(out, "\x00"), "\t")
	f := strings.Fields(meta) // modo, tipo, sha, tamaño
	if got != p || len(f) != 4 || (f[0] != "100644" && f[0] != "100755") {
		return change{}, false, nil
	}
	if size, err := strconv.ParseInt(f[3], 10, 64); err != nil || size > maxRelabel {
		return change{}, false, nil
	}
	body, err := r.raw(sys.GitCmd{Args: []string{"cat-file", "blob", f[2]}})
	if err != nil {
		return change{}, false, err
	}
	named := relabelMarkers(body, names)
	if named == body {
		return change{}, false, nil
	}
	sha, err := r.run(sys.GitCmd{Args: []string{"hash-object", "-w", "--no-filters", "--stdin"}, Stdin: strings.NewReader(named)})
	if err != nil {
		return change{}, false, err
	}
	return change{status: "M", dst: f[0], dstSHA: sha, path: p}, true, nil
}

// relabelMarkers cambia en body el nombre de cada línea de marca («<<<<<<<
// H», «||||||| H», «>>>>>>> H» o «… H:ruta», con 7 o más caracteres) cuyo
// hash H está en names. Lo demás queda igual, también los finales «\r\n».
func relabelMarkers(body string, names map[string]string) string {
	lines := strings.SplitAfter(body, "\n")
	for i, l := range lines {
		lines[i] = relabelLine(l, names)
	}
	return strings.Join(lines, "")
}

func relabelLine(l string, names map[string]string) string {
	if len(l) < 9 || !strings.ContainsRune("<|>", rune(l[0])) {
		return l
	}
	n := len(l) - len(strings.TrimLeft(l, l[:1]))
	if n < 7 || l[n] != ' ' {
		return l
	}
	rest := l[n+1:]
	for hash, name := range names {
		if tail, ok := strings.CutPrefix(rest, hash); ok && (tail == "" || strings.ContainsRune(":\r\n", rune(tail[0]))) {
			return l[:n+1] + name + tail
		}
	}
	return l
}
