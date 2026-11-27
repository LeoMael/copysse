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
	refHandoff = "refs/copysse/handoff/" // S, la foto de ida
	refBack    = "refs/copysse/back/"    // B, la foto de vuelta
	// L y W de cada vuelta, en <id>/<n> (git_written.go): lo de aquí antes
	// de volver y lo que la vuelta escribió.
	refBefore  = "refs/copysse/antes-de-volver/"
	refWritten = "refs/copysse/escrito/"
	branchWork = "copysse/handoff" // rama de la carpeta de trabajo
	branchBack = "copysse/vuelta-" // rama local con la historia del servidor
)

// identity es el autor de los commits temporales: nunca el del usuario
// (no viaja su nombre ni su correo) ni hace falta configurarlo.
var identity = []string{"GIT_AUTHOR_NAME=copysse", "GIT_AUTHOR_EMAIL=copysse@localhost",
	"GIT_COMMITTER_NAME=copysse", "GIT_COMMITTER_EMAIL=copysse@localhost"}

// repo es git en una carpeta, con un índice temporal propio cuando hace
// falta (en la carpeta .git, que es privada del repositorio).
type repo struct {
	git sys.GitRepo
	env []string // en todas sus llamadas (p. ej. GIT_CEILING_DIRECTORIES)
}

func open(ctx context.Context, dir string) repo { return repo{git: sys.NewGitRepo(ctx, dir)} }

// openWork es git en una carpeta de trabajo del servidor: nunca sube a las
// carpetas de arriba buscando un repositorio (si la carpeta perdió su .git
// y el $HOME de allí es un repositorio, git no lo usa).
func openWork(ctx context.Context, dir string) repo {
	r := open(ctx, dir)
	r.env = []string{"GIT_CEILING_DIRECTORIES=" + filepath.Dir(filepath.Clean(dir))}
	return r
}

// run ejecuta c con el entorno del repositorio.
func (r repo) run(c sys.GitCmd) (string, error) {
	c.Env = append(append([]string{}, r.env...), c.Env...)
	out, _, err := r.git.Run(c)
	return out, err
}

func (r repo) out(args ...string) (string, error) { return r.run(sys.GitCmd{Args: args}) }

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

// snapOpts es cómo se hace un commit temporal del árbol de trabajo.
type snapOpts struct {
	skip   []string // no entran: los sensibles sin seguimiento y los --with-file
	lfs    []string // con el filtro lfs: llevan el puntero de HEAD (lfs.go)
	strict bool     // un archivo de lfs cambiado o nuevo es un error (la foto de ida)
	orphan bool     // sin padre: no lleva la historia (la foto de ida sin --history)
}

// worktreeTree escribe el árbol del árbol de trabajo tal como está (con los
// archivos sin seguimiento que no están ignorados, salvo o.skip) sin tocar
// el índice del usuario.
func (r repo) worktreeTree(o snapOpts) (string, error) {
	idx, done, err := r.tempIndex()
	if err != nil {
		return "", err
	}
	defer done()
	env := []string{"GIT_INDEX_FILE=" + idx}
	if r.hasHead() {
		if _, err := r.run(sys.GitCmd{Args: []string{"read-tree", "HEAD"}, Env: env}); err != nil {
			return "", err
		}
	}
	if _, err := r.run(sys.GitCmd{Args: []string{"add", "-A", "--", "."}, Env: env, Timeout: timeoutBig}); err != nil {
		return "", fmt.Errorf("leer el árbol de trabajo: %w", err)
	}
	if len(o.skip) > 0 {
		args := append([]string{"rm", "-q", "--cached", "--ignore-unmatch", "--"}, o.skip...)
		if _, err := r.run(sys.GitCmd{Args: args, Env: env}); err != nil {
			return "", err
		}
	}
	if err := r.keepPointers(env, o.lfs, o.strict); err != nil {
		return "", err
	}
	return r.run(sys.GitCmd{Args: []string{"write-tree"}, Env: env})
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

// commitTree hace un commit temporal de tree sobre HEAD (si hay y no es
// orphan).
func (r repo) commitTree(tree, msg string, orphan bool) (string, error) {
	args := []string{"commit-tree", tree, "-m", msg}
	if !orphan && r.hasHead() {
		args = append(args, "-p", "HEAD")
	}
	return r.run(sys.GitCmd{Args: args, Env: identity})
}

// snapshotWorktree hace el commit temporal del árbol de trabajo y lo guarda
// en ref (así no lo borra un gc y el usuario lo ve si lo busca). Devuelve
// el commit y su árbol.
func (r repo) snapshotWorktree(ref, msg string, o snapOpts) (commit, tree string, err error) {
	if tree, err = r.worktreeTree(o); err != nil {
		return "", "", err
	}
	if commit, err = r.commitTree(tree, msg, o.orphan); err != nil {
		return "", "", err
	}
	if _, err := r.out("update-ref", ref, commit); err != nil {
		return "", "", err
	}
	return commit, tree, nil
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
// Sin want.History, S no tiene padre: viaja el árbol de ahora, no la
// historia de HEAD (ni lo que se borró de ella: auditoría M5). Los
// --with-file (want.WithFiles) no entran: viajan aparte.
func takeGit(ctx context.Context, root, id string, want domain.Snapshot) (*domain.Snapshot, error) {
	r := open(ctx, root)
	lfs, err := r.checkFilters()
	if err != nil {
		return nil, err
	}
	skip, err := r.untrackedSensitive()
	if err != nil {
		return nil, err
	}
	o := snapOpts{skip: append(skip, want.WithFiles...), lfs: lfs, strict: true, orphan: !want.History}
	s, _, err := r.snapshotWorktree(refHandoff+id, "copysse: foto del traspaso "+id, o)
	if err != nil {
		return nil, fmt.Errorf("foto del proyecto: %w", err)
	}
	files, err := r.out("ls-tree", "-r", "-z", "--name-only", s)
	if err != nil {
		return nil, err
	}
	snap := &domain.Snapshot{Kind: domain.SnapshotGit, Commit: s, Files: countLines(files), History: want.History,
		WithFiles: want.WithFiles}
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

// writeGit deja en dst el bundle de S (con su historia solo si se pidió:
// sin ella, S no tiene padre): lo que viaja.
func writeGit(ctx context.Context, root, id string, dst string) error {
	r := open(ctx, root)
	if _, err := r.run(sys.GitCmd{Args: []string{"bundle", "create", "-q", dst, refHandoff + id},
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
