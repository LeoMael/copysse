package gitsnap

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// errIntegrity: lo que llegó no es lo que se anunció.
var errIntegrity = errors.New("fallo de integridad")

// mergeGit trae la vuelta sin perder nada (§5.7, paso 4):
//  1. el bundle src se guarda en refs/copysse/back/<id> y la rama
//     copysse/vuelta-<id> apunta a B (la historia del servidor), sin lo
//     sensible que estaba sin commit, que solo queda en
//     refs/copysse/sensibles/<id> (git_sensitive.go);
//  2. L, el árbol de aquí tal como está, queda en
//     refs/copysse/antes-de-volver/<id>/<n> (el respaldo de la vuelta n);
//  3. git merge-tree con la base de la foto (S, o la B de la vuelta
//     anterior si el traspaso siguió: snap.Commit), L y B sin lo sensible
//     da el árbol T y los conflictos, con las marcas nombradas «aquí» y
//     «servidor (handoff ID)» (git_labels.go). Lo sensible sin commit no
//     entra en la fusión (no se escribiría: se retiene) y se nombra en
//     Held si B lo trae distinto de aquí;
//  4. T se escribe en el árbol de trabajo sin mover HEAD ni el índice: los
//     cambios quedan sin commit, y los conflictos, con sus marcas. Lo que
//     no se puede escribir sin riesgo se queda solo en la rama de vuelta
//     (MergeResult.Held; git_apply.go);
//  5. W, lo que se escribió, queda en refs/copysse/escrito/<id>/<n>
//     (git_written.go), y B sin lo sensible pasa a ser la base de la
//     próxima vuelta (Next).
//
// S puede no tener padre (la foto sin --history): B desciende de S igual
// (el bundle de vuelta es «B ^S»).
func mergeGit(ctx context.Context, root, id string, snap domain.Snapshot, back domain.HandoffBackInfo, src string) (*domain.MergeResult, error) {
	r := open(ctx, root)
	if err := r.fetchBack(id, back.Commit, src); err != nil {
		return nil, err
	}
	seen, err := r.trackedHere(snap.Commit)
	if err != nil {
		return nil, err
	}
	clean, secrets, err := r.splitBack(id, back.Commit, seen)
	if err != nil {
		return nil, fmt.Errorf("apartar los archivos con secretos de la rama de vuelta: %w", err)
	}
	lfs, _, err := r.filtered()
	if err != nil {
		return nil, err
	}
	n, err := r.nextBack(id)
	if err != nil {
		return nil, err
	}
	before, written := backRef(refBefore, id, n), backRef(refWritten, id, n)
	l, _, err := r.snapshotWorktree(before, fmt.Sprintf("copysse: lo de este equipo antes de la vuelta %d de %s", n, id),
		snapOpts{lfs: lfs})
	if err != nil {
		return nil, fmt.Errorf("respaldo antes de volver: %w", err)
	}
	tree, conflicts, err := r.merge3(id, snap.Commit, l, clean)
	if err != nil {
		return nil, err
	}
	done, held, err := r.apply(l, tree, snap.WithFiles, seen)
	if err != nil {
		return nil, err
	}
	if held, err = r.heldSecrets(held, l, back.Commit, secrets.paths); err != nil {
		return nil, err
	}
	if err := r.recordWritten(written, l, clean, done); err != nil {
		return nil, fmt.Errorf("guardar lo que escribió la vuelta: %w", err)
	}
	next := snap
	next.Commit = clean
	return &domain.MergeResult{Applied: len(done), Conflicts: conflicts, Branch: branchBack + id, Backup: before,
		Written: written, Held: held, SensitiveRef: secrets.ref, Next: next}, nil
}

// fsckObjects comprueba cada objeto que llega de un bundle (auditoría B6):
// un árbol con «.git», «..» o modos raros se rechaza al traerlo, no solo al
// escribirlo.
var fsckObjects = []string{"-c", "fetch.fsckObjects=true", "-c", "transfer.fsckObjects=true"}

// fetchBack comprueba el bundle y trae B (la rama de vuelta la crea
// splitBack).
func (r repo) fetchBack(id, commit, src string) error {
	ref := refBack + id
	for _, args := range [][]string{{"bundle", "verify", "-q", src}, {"fetch", "-q", "--no-tags", src, "+" + ref + ":" + ref}} {
		if _, err := r.run(sys.GitCmd{Args: append(append([]string{}, fsckObjects...), args...),
			Timeout: timeoutBig}); err != nil {
			return fmt.Errorf("traer los cambios del servidor: %w", err)
		}
	}
	if got, err := r.out("rev-parse", "--verify", ref+"^{commit}"); err != nil || got != commit {
		return fmt.Errorf("%w: la vuelta no es la foto anunciada", errIntegrity)
	}
	return nil
}

// merge3 es `git merge-tree --write-tree --merge-base=S L B`: el árbol
// resultante (con marcas nombradas en los archivos en conflicto) y esos
// archivos.
func (r repo) merge3(id, base, ours, theirs string) (string, []string, error) {
	out, err := r.raw(sys.GitCmd{Args: []string{"merge-tree", "--write-tree", "-z", "--name-only", "--no-messages",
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
	tree, err := r.relabel(parts[0], conflicts, markerLabels(id, base, ours, theirs))
	return tree, conflicts, err
}
