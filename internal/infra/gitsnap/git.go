// Package gitsnap hace la foto del proyecto de un traspaso
// (docs/SERVIDOR.md §5.2) y la vuelta (§5.7), con git por defecto y, para
// carpetas sin git o cuando se quiere llevar todo, con el árbol entero
// (rsync en la CLI; aquí, un tar con manifiesto de sha256).
//
// Con git nunca se tocan el índice ni la rama del usuario: la foto es un
// commit hecho con un índice temporal (GIT_INDEX_FILE), y lo que viaja es
// un git bundle por la entrada estándar del ssh (nunca un `git push` por
// ssh ni al origin). Todo git va endurecido (sys.GitRepo).
package gitsnap

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// Referencias de copysse en los repositorios (nunca ramas del usuario,
// salvo la de vuelta, que se crea a propósito: §5.7).
const (
	refHandoff = "refs/copysse/handoff/"         // S, la foto de ida
	refBack    = "refs/copysse/back/"            // B, la foto de vuelta
	refBefore  = "refs/copysse/antes-de-volver/" // L, lo de aquí antes de volver
	branchWork = "copysse/handoff"               // rama de la carpeta de trabajo
	branchBack = "copysse/vuelta-"               // rama local con la historia del servidor
)

// identity es el autor de los commits temporales: nunca el del usuario
// (no viaja su nombre ni su correo) ni hace falta configurarlo.
var identity = []string{"GIT_AUTHOR_NAME=copysse", "GIT_AUTHOR_EMAIL=copysse@localhost",
	"GIT_COMMITTER_NAME=copysse", "GIT_COMMITTER_EMAIL=copysse@localhost"}

// repo es git en una carpeta, con un índice temporal propio cuando hace
// falta (en la carpeta .git, que es privada del repositorio).
type repo struct{ git sys.GitRepo }

func open(ctx context.Context, dir string) repo { return repo{git: sys.NewGitRepo(ctx, dir)} }

func (r repo) out(args ...string) (string, error) { return r.git.Out(args...) }

// hasHead dice si el repositorio tiene algún commit.
func (r repo) hasHead() bool {
	_, err := r.out("rev-parse", "--verify", "-q", "HEAD^{commit}")
	return err == nil
}

// tempIndex es la ruta de un índice temporal dentro de .git (se borra al
// terminar con done).
func (r repo) tempIndex() (string, func(), error) {
	gitDir, err := r.out("rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", nil, err
	}
	f, err := os.CreateTemp(gitDir, "copysse-index-")
	if err != nil {
		return "", nil, err
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name) // git lo crea; solo queríamos un nombre único
	return name, func() { _ = os.Remove(name); _ = os.Remove(name + ".lock") }, nil
}

// worktreeTree escribe el árbol del árbol de trabajo tal como está (con los
// archivos sin seguimiento que no están ignorados, salvo skip) sin tocar el
// índice del usuario.
func (r repo) worktreeTree(skip []string) (string, error) {
	idx, done, err := r.tempIndex()
	if err != nil {
		return "", err
	}
	defer done()
	env := []string{"GIT_INDEX_FILE=" + idx}
	if r.hasHead() {
		if _, _, err := r.git.Run(sys.GitCmd{Args: []string{"read-tree", "HEAD"}, Env: env}); err != nil {
			return "", err
		}
	}
	if _, _, err := r.git.Run(sys.GitCmd{Args: []string{"add", "-A", "--", "."}, Env: env, Timeout: timeoutBig}); err != nil {
		return "", fmt.Errorf("leer el árbol de trabajo: %w", err)
	}
	if len(skip) > 0 {
		args := append([]string{"rm", "-q", "--cached", "--ignore-unmatch", "--"}, skip...)
		if _, _, err := r.git.Run(sys.GitCmd{Args: args, Env: env}); err != nil {
			return "", err
		}
	}
	tree, _, err := r.git.Run(sys.GitCmd{Args: []string{"write-tree"}, Env: env})
	return tree, err
}

// untrackedSensitive son los archivos sin seguimiento (no ignorados) que
// suelen llevar secretos: no van en la foto sin --with-file.
func (r repo) untrackedSensitive() ([]string, error) {
	out, err := r.out("ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	var list []string
	for _, p := range strings.Split(out, "\x00") {
		if p != "" && sensitive(p) {
			list = append(list, p)
		}
	}
	return list, nil
}

// commitTree hace un commit temporal de tree sobre HEAD (si hay).
func (r repo) commitTree(tree, msg string) (string, error) {
	args := []string{"commit-tree", tree, "-m", msg}
	if r.hasHead() {
		args = append(args, "-p", "HEAD")
	}
	sha, _, err := r.git.Run(sys.GitCmd{Args: args, Env: identity})
	return sha, err
}

// snapshotWorktree hace el commit temporal del árbol de trabajo y lo guarda
// en ref (así no lo borra un gc y el usuario lo ve si lo busca).
func (r repo) snapshotWorktree(ref, msg string, skip []string) (string, error) {
	tree, err := r.worktreeTree(skip)
	if err != nil {
		return "", err
	}
	sha, err := r.commitTree(tree, msg)
	if err != nil {
		return "", err
	}
	if _, err := r.out("update-ref", ref, sha); err != nil {
		return "", err
	}
	return sha, nil
}

// countLines cuenta las líneas no vacías de s (separadas por NUL o salto).
func countLines(s string) int {
	n := 0
	for _, l := range strings.FieldsFunc(s, func(r rune) bool { return r == 0 || r == '\n' }) {
		if l != "" {
			n++
		}
	}
	return n
}

// takeGit es la foto de ida con git: el commit S en refs/copysse/handoff/<id>.
func takeGit(ctx context.Context, root, id string) (*domain.Snapshot, error) {
	r := open(ctx, root)
	skip, err := r.untrackedSensitive()
	if err != nil {
		return nil, err
	}
	s, err := r.snapshotWorktree(refHandoff+id, "copysse: foto del traspaso "+id, skip)
	if err != nil {
		return nil, fmt.Errorf("foto del proyecto: %w", err)
	}
	files, err := r.out("ls-tree", "-r", "-z", "--name-only", s)
	if err != nil {
		return nil, err
	}
	snap := &domain.Snapshot{Kind: domain.SnapshotGit, Commit: s, Files: countLines(files)}
	if r.hasHead() {
		diff, err := r.out("diff-tree", "-r", "-z", "--name-only", "HEAD", s)
		if err != nil {
			return nil, err
		}
		snap.Dirty = countLines(diff)
	} else {
		snap.Dirty = snap.Files
	}
	return snap, nil
}

// writeGit deja en dst el bundle de S (con su historia): lo que viaja.
func writeGit(ctx context.Context, root, id string, dst string) error {
	r := open(ctx, root)
	if _, _, err := r.git.Run(sys.GitCmd{Args: []string{"bundle", "create", "-q", dst, refHandoff + id},
		Timeout: timeoutBig}); err != nil {
		return fmt.Errorf("empaquetar el proyecto: %w", err)
	}
	return nil
}

// dropGit quita la referencia de la foto de ida (al volver).
func dropGit(ctx context.Context, root, id string) error {
	_, err := open(ctx, root).out("update-ref", "-d", refHandoff+id)
	return err
}

// isGitRoot dice si root es la raíz de un repositorio git.
func isGitRoot(ctx context.Context, root string) bool {
	top, err := open(ctx, root).out("rev-parse", "--show-toplevel")
	if err != nil {
		return false
	}
	a, _ := filepath.EvalSymlinks(top)
	b, _ := filepath.EvalSymlinks(root)
	return a != "" && a == b
}
