package gitsnap

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// errIntegrity: lo que llegó no es lo que se anunció.
var errIntegrity = errors.New("fallo de integridad")

// mergeGit trae la vuelta sin perder nada (§5.7, paso 4):
//  1. el bundle src se guarda en refs/copysse/back/<id> y la rama
//     copysse/vuelta-<id> apunta a B (la historia del servidor);
//  2. L, el árbol de aquí tal como está, queda en
//     refs/copysse/antes-de-volver/<id> (el respaldo);
//  3. git merge-tree con base S da el árbol T y los conflictos;
//  4. T se escribe en el árbol de trabajo sin mover HEAD ni el índice: los
//     cambios quedan sin commit, y los conflictos, con sus marcas.
func mergeGit(ctx context.Context, root, id string, snap domain.Snapshot, back domain.HandoffBackInfo, src string) (*domain.MergeResult, error) {
	r := open(ctx, root)
	if err := r.fetchBack(id, back.Commit, src); err != nil {
		return nil, err
	}
	l, err := r.snapshotWorktree(refBefore+id, "copysse: lo de este equipo antes de volver "+id, nil)
	if err != nil {
		return nil, fmt.Errorf("respaldo antes de volver: %w", err)
	}
	tree, conflicts, err := r.merge3(snap.Commit, l, back.Commit)
	if err != nil {
		return nil, err
	}
	applied, err := r.apply(l, tree)
	if err != nil {
		return nil, err
	}
	return &domain.MergeResult{Applied: applied, Conflicts: conflicts, Branch: branchBack + id, Backup: refBefore + id}, nil
}

// fetchBack trae B del bundle y crea la rama de vuelta.
func (r repo) fetchBack(id, commit, src string) error {
	ref := refBack + id
	if _, _, err := r.git.Run(sys.GitCmd{Args: []string{"fetch", "-q", "--no-tags", src, "+" + ref + ":" + ref},
		Timeout: timeoutBig}); err != nil {
		return fmt.Errorf("traer los cambios del servidor: %w", err)
	}
	got, err := r.out("rev-parse", "--verify", ref+"^{commit}")
	if err != nil || got != commit {
		return fmt.Errorf("%w: la vuelta no es la foto anunciada", errIntegrity)
	}
	_, err = r.out("branch", "-f", branchBack+id, commit)
	return err
}

// merge3 es `git merge-tree --write-tree --merge-base=S L B`: el árbol
// resultante (con marcas en los archivos en conflicto) y esos archivos.
func (r repo) merge3(base, ours, theirs string) (string, []string, error) {
	out, _, err := r.git.Run(sys.GitCmd{Args: []string{"merge-tree", "--write-tree", "-z", "--name-only", "--no-messages",
		"--merge-base=" + base, ours, theirs}, OK: []int{1}, Timeout: timeoutBig})
	if err != nil {
		return "", nil, fmt.Errorf("combinar los cambios (hace falta git 2.40 o posterior): %w", err)
	}
	parts := strings.Split(strings.TrimRight(out, "\x00"), "\x00")
	if !domain.ValidGitSHA(parts[0]) {
		return "", nil, fmt.Errorf("git merge-tree no dio un árbol")
	}
	var conflicts []string
	for _, p := range parts[1:] {
		if p != "" {
			conflicts = append(conflicts, p)
		}
	}
	return parts[0], conflicts, nil
}

// apply escribe en el árbol de trabajo lo que cambia de L a T (añadidos,
// cambios y borrados) con un índice temporal: HEAD y el índice del usuario
// no se mueven.
func (r repo) apply(l, tree string) (int, error) {
	out, err := r.out("diff-tree", "-r", "-z", "--no-renames", "--name-status", l, tree)
	if err != nil {
		return 0, err
	}
	write, remove := splitStatus(out)
	if err := r.checkout(tree, write); err != nil {
		return 0, err
	}
	for _, p := range remove {
		if err := removeInside(r.git.Dir(), p); err != nil {
			return 0, err
		}
	}
	return len(write) + len(remove), nil
}

// splitStatus separa la salida -z de --name-status en lo que se escribe
// (A, M, T) y lo que se borra (D).
func splitStatus(out string) (write, remove []string) {
	f := strings.Split(strings.Trim(out, "\x00"), "\x00")
	for i := 0; i+1 < len(f); i += 2 {
		switch st, p := f[i], f[i+1]; {
		case !safePath(p):
			continue
		case st == "D":
			remove = append(remove, p)
		default:
			write = append(write, p)
		}
	}
	return write, remove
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
	if _, _, err := r.git.Run(sys.GitCmd{Args: []string{"read-tree", tree}, Env: env}); err != nil {
		return err
	}
	in := strings.NewReader(strings.Join(paths, "\x00") + "\x00")
	if _, _, err := r.git.Run(sys.GitCmd{Args: []string{"checkout-index", "-f", "-z", "--stdin"}, Env: env, Stdin: in,
		Timeout: timeoutBig}); err != nil {
		return fmt.Errorf("escribir los cambios: %w", err)
	}
	return nil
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

// safePath: una ruta relativa con «/» que no sale de su raíz ni entra en
// .git (los nombres de Unix pueden llevar «:» o «\», que en un árbol de git
// son válidos).
func safePath(p string) bool {
	if p == "" || strings.ContainsRune(p, 0) || strings.HasPrefix(p, "/") {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." || part == ".." || strings.EqualFold(part, ".git") {
			return false
		}
	}
	return true
}
