package gitsnap

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/sys"
)

// Snapshots es app.ProjectSnapshots y app.WorkSnapshots: elige git o el
// árbol entero según la foto.
type Snapshots struct{}

var (
	_ app.ProjectSnapshots = Snapshots{}
	_ app.WorkSnapshots    = Snapshots{}
)

// Inspect describe la carpeta del proyecto.
func (Snapshots) Inspect(ctx context.Context, root string) (*domain.ProjectFacts, error) {
	return inspect(ctx, root)
}

// GitVersion es «2.45.1» o "" si git no está.
func (Snapshots) GitVersion(ctx context.Context) string {
	out, err := sys.NewGitRepo(ctx, ".").Out("--version")
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(out, "git version ")
}

// Take hace la foto de ida, sin la historia (S sin padre) y sin
// --with-file: TakeWith con solo want.Kind.
func (s Snapshots) Take(ctx context.Context, root, id, kind string) (*domain.Snapshot, error) {
	return s.TakeWith(ctx, root, id, domain.Snapshot{Kind: kind})
}

// TakeWith hace la foto de ida que pide want: Kind; History (git: S lleva
// la historia de HEAD, --history) y WithFiles (no entran en la foto y no
// se escriben al volver). La foto que devuelve los conserva.
func (Snapshots) TakeWith(ctx context.Context, root, id string, want domain.Snapshot) (*domain.Snapshot, error) {
	if err := domain.ValidHandoffID(id); err != nil {
		return nil, err
	}
	switch want.Kind {
	case domain.SnapshotGit:
		return takeGit(ctx, root, id, want)
	case domain.SnapshotRsync:
		return takeTree(ctx, root, want)
	}
	return nil, fmt.Errorf("foto no válida: %q", want.Kind)
}

// Write deja en dst lo que viaja.
func (Snapshots) Write(ctx context.Context, root, id string, snap domain.Snapshot, dst string) error {
	if snap.Kind == domain.SnapshotGit {
		return writeGit(ctx, root, id, dst)
	}
	return writeTreeFile(ctx, root, snap, dst)
}

// Merge trae la vuelta; MergeResult.Next es la base de la siguiente.
func (Snapshots) Merge(ctx context.Context, root, id string, snap domain.Snapshot, back domain.HandoffBackInfo, src string) (*domain.MergeResult, *fsplan.Plan, error) {
	if back.Snapshot != snap.Kind || back.ID != id {
		return nil, nil, fmt.Errorf("%w: la vuelta no es de este traspaso", app.ErrIntegrity)
	}
	if snap.Kind == domain.SnapshotGit {
		res, err := mergeGit(ctx, root, id, snap, back, src)
		return res, nil, integrity(err)
	}
	res, plan, err := mergeTree(ctx, root, id, snap, back, src)
	return res, plan, integrity(err)
}

// Drop quita la referencia de la foto de ida (con rsync no hay nada).
func (Snapshots) Drop(ctx context.Context, root, id string) error {
	if !isGitRoot(ctx, root) {
		return nil
	}
	return dropGit(ctx, root, id)
}

// Unpack llena la carpeta de trabajo.
func (Snapshots) Unpack(ctx context.Context, src, workdir string, spec domain.HandoffSpec) (map[string]string, error) {
	if spec.Snapshot == domain.SnapshotGit {
		return nil, integrity(unpackGit(ctx, src, workdir, spec))
	}
	m, err := unpackTree(src, workdir)
	return m, integrity(err)
}

// Pack hace la foto de vuelta.
func (Snapshots) Pack(ctx context.Context, h domain.HandoffHere, dst string) (*domain.HandoffBackInfo, error) {
	if h.Spec.Snapshot == domain.SnapshotGit {
		return packGit(ctx, h, dst)
	}
	return packTree(ctx, h, dst)
}

// Changes cuenta lo que cambió en el servidor, con la huella del contenido.
func (Snapshots) Changes(ctx context.Context, h domain.HandoffHere) (domain.WorkChanges, error) {
	if h.Spec.Snapshot == domain.SnapshotGit {
		return changesGit(ctx, h)
	}
	return changesTree(ctx, h)
}

// integrity convierte los errores de integridad propios en app.ErrIntegrity.
func integrity(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, errIntegrity) || errors.Is(err, errBadTar) {
		return fmt.Errorf("%w: %v", app.ErrIntegrity, err)
	}
	return err
}
