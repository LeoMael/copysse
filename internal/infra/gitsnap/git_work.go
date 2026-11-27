package gitsnap

import (
	"context"
	"fmt"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// timeoutBig es el tope de lo que recorre o empaqueta un proyecto entero.
const timeoutBig = 30 * time.Minute

// unpackGit crea el repositorio de la carpeta de trabajo (vacía) desde el
// bundle src y deja la rama copysse/handoff en S, con su árbol. Los objetos
// del bundle se comprueban al traerlos (fsckObjects).
func unpackGit(ctx context.Context, src, workdir string, spec domain.HandoffSpec) error {
	r := openWork(ctx, workdir)
	ref := refHandoff + spec.ID
	steps := [][]string{
		{"init", "-q"},
		append(append([]string{}, fsckObjects...), "bundle", "verify", "-q", src),
		append(append([]string{}, fsckObjects...), "fetch", "-q", "--no-tags", src, ref+":"+ref),
	}
	for _, args := range steps {
		if _, err := r.run(sys.GitCmd{Args: args, Timeout: timeoutBig}); err != nil {
			return fmt.Errorf("preparar la carpeta de trabajo: %w", err)
		}
	}
	got, err := r.out("rev-parse", "--verify", ref+"^{commit}")
	if err != nil || got != spec.Commit {
		return fmt.Errorf("%w: el proyecto que llegó no es la foto anunciada", errIntegrity)
	}
	if _, err := r.run(sys.GitCmd{Args: []string{"checkout", "-q", "-B", branchWork, spec.Commit},
		Timeout: timeoutBig}); err != nil {
		return fmt.Errorf("sacar el proyecto: %w", err)
	}
	return nil
}

// packGit hace B (commit temporal de la carpeta de trabajo sobre su HEAD,
// con los commits que hiciera el agente encima de S), lo guarda en
// refs/copysse/back/<id> y deja en dst el bundle de lo nuevo desde S (que
// puede no tener padre: B desciende de S igual). Los --with-file no entran
// (ya están en este equipo); los sensibles que creó el agente sí: aquí se
// retienen, solo en refs/copysse/sensibles/<id> (auditorías N-6 y R2-2).
func packGit(ctx context.Context, h domain.HandoffHere, dst string) (*domain.HandoffBackInfo, error) {
	r := openWork(ctx, h.WorkDir)
	ref := refBack + h.Spec.ID
	b, tree, err := r.snapshotWorktree(ref, "copysse: vuelta del traspaso "+h.Spec.ID, snapOpts{skip: h.Spec.Files})
	if err != nil {
		return nil, fmt.Errorf("foto de vuelta: %w", err)
	}
	work, err := r.workChanges(h.Spec.Commit, tree)
	if err != nil {
		return nil, err
	}
	args := []string{"bundle", "create", "-q", dst, ref, "^" + h.Spec.Commit}
	if _, err := r.run(sys.GitCmd{Args: args, Timeout: timeoutBig}); err != nil {
		return nil, fmt.Errorf("empaquetar la vuelta: %w", err)
	}
	return &domain.HandoffBackInfo{Format: domain.HandoffSpecFormat, ID: h.Spec.ID, Snapshot: domain.SnapshotGit,
		Commit: b, Work: work}, nil
}

// changesGit cuenta los archivos de la carpeta de trabajo distintos de S
// (cambiados por el agente, con commit o sin él), con la huella del árbol.
func changesGit(ctx context.Context, h domain.HandoffHere) (domain.WorkChanges, error) {
	r := openWork(ctx, h.WorkDir)
	tree, err := r.worktreeTree(snapOpts{skip: h.Spec.Files})
	if err != nil {
		return domain.WorkChanges{}, err
	}
	return r.workChanges(h.Spec.Commit, tree)
}

// workChanges es lo que cambia de base a tree; la huella es el propio
// árbol (el mismo que tendría B).
func (r repo) workChanges(base, tree string) (domain.WorkChanges, error) {
	diff, err := r.out("diff-tree", "-r", "-z", "--name-only", base, tree)
	if err != nil {
		return domain.WorkChanges{}, err
	}
	return domain.WorkChanges{Count: countLines(diff), Print: tree}, nil
}
