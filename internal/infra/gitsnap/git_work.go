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
// bundle src y deja la rama copysse/handoff en S, con su árbol.
func unpackGit(ctx context.Context, src, workdir string, spec domain.HandoffSpec) error {
	r := open(ctx, workdir)
	ref := refHandoff + spec.ID
	steps := [][]string{
		{"init", "-q"},
		{"bundle", "verify", "-q", src},
		{"fetch", "-q", "--no-tags", src, ref + ":" + ref},
	}
	for _, args := range steps {
		if _, _, err := r.git.Run(sys.GitCmd{Args: args, Timeout: timeoutBig}); err != nil {
			return fmt.Errorf("preparar la carpeta de trabajo: %w", err)
		}
	}
	got, err := r.out("rev-parse", "--verify", ref+"^{commit}")
	if err != nil || got != spec.Commit {
		return fmt.Errorf("%w: el proyecto que llegó no es la foto anunciada", errIntegrity)
	}
	if _, _, err := r.git.Run(sys.GitCmd{Args: []string{"checkout", "-q", "-B", branchWork, spec.Commit},
		Timeout: timeoutBig}); err != nil {
		return fmt.Errorf("sacar el proyecto: %w", err)
	}
	return nil
}

// packGit hace B (commit temporal de la carpeta de trabajo sobre su HEAD,
// con los commits que hiciera el agente encima de S), lo guarda en
// refs/copysse/back/<id> y deja en dst el bundle de lo nuevo desde S.
func packGit(ctx context.Context, h domain.HandoffHere, dst string) (*domain.HandoffBackInfo, error) {
	r := open(ctx, h.WorkDir)
	ref := refBack + h.Spec.ID
	skip, err := r.workSkip(h)
	if err != nil {
		return nil, err
	}
	b, err := r.snapshotWorktree(ref, "copysse: vuelta del traspaso "+h.Spec.ID, skip)
	if err != nil {
		return nil, fmt.Errorf("foto de vuelta: %w", err)
	}
	args := []string{"bundle", "create", "-q", dst, ref, "^" + h.Spec.Commit}
	if _, _, err := r.git.Run(sys.GitCmd{Args: args, Timeout: timeoutBig}); err != nil {
		return nil, fmt.Errorf("empaquetar la vuelta: %w", err)
	}
	return &domain.HandoffBackInfo{Format: domain.HandoffSpecFormat, ID: h.Spec.ID, Snapshot: domain.SnapshotGit,
		Commit: b}, nil
}

// changesGit cuenta los archivos de la carpeta de trabajo distintos de S
// (cambiados por el agente, con commit o sin él).
func changesGit(ctx context.Context, h domain.HandoffHere) (int, error) {
	r := open(ctx, h.WorkDir)
	skip, err := r.workSkip(h)
	if err != nil {
		return 0, err
	}
	tree, err := r.worktreeTree(skip)
	if err != nil {
		return 0, err
	}
	diff, err := r.out("diff-tree", "-r", "-z", "--name-only", h.Spec.Commit, tree)
	if err != nil {
		return 0, err
	}
	return countLines(diff), nil
}

// workSkip es lo que nunca vuelve en la foto: los --with-file (ya están en
// este equipo) y, como a la ida, los archivos sensibles sin seguimiento.
func (r repo) workSkip(h domain.HandoffHere) ([]string, error) {
	loose, err := r.untrackedSensitive()
	if err != nil {
		return nil, err
	}
	return append(append([]string{}, h.Spec.Files...), loose...), nil
}
