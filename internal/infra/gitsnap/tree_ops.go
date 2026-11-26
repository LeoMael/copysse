package gitsnap

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// takeTree es la foto con el árbol entero: el manifiesto de sha256.
func takeTree(root string) (*domain.Snapshot, error) {
	t, err := walkTree(root)
	if err != nil {
		return nil, fmt.Errorf("recorrer el proyecto: %w", err)
	}
	m, err := t.manifest(root)
	if err != nil {
		return nil, err
	}
	return &domain.Snapshot{Kind: domain.SnapshotRsync, Files: len(t.list), Dirty: len(t.list), Size: t.size, Manifest: m}, nil
}

// writeTreeFile deja en dst el tar de los archivos de la foto (los que
// sigan igual que en su manifiesto: lo que cambie entretanto se nota al
// volver).
func writeTreeFile(root string, snap domain.Snapshot, dst string) error {
	t, err := walkTree(root)
	if err != nil {
		return err
	}
	return writeTar(root, t, dst, func(rel string) bool { _, ok := snap.Manifest[rel]; return ok })
}

// unpackTree saca el árbol en la carpeta de trabajo y devuelve su
// manifiesto: la base para la vuelta.
func unpackTree(src, workdir string) (map[string]string, error) {
	if _, err := readTar(src, workdir); err != nil {
		return nil, err
	}
	t, err := walkTree(workdir)
	if err != nil {
		return nil, err
	}
	return t.manifest(workdir)
}

// packTree deja en dst los archivos de la carpeta de trabajo que no están
// igual que en la base, y en la cabecera el manifiesto entero (lo que
// falta, se borró).
func packTree(h domain.HandoffHere, dst string) (*domain.HandoffBackInfo, error) {
	t, err := walkTree(h.WorkDir, h.Spec.Files...)
	if err != nil {
		return nil, err
	}
	m, err := t.manifest(h.WorkDir)
	if err != nil {
		return nil, err
	}
	if err := writeTar(h.WorkDir, t, dst, func(rel string) bool { return h.Base[rel] != m[rel] }); err != nil {
		return nil, err
	}
	return &domain.HandoffBackInfo{Format: domain.HandoffSpecFormat, ID: h.Spec.ID, Snapshot: domain.SnapshotRsync,
		Manifest: m}, nil
}

// changesTree cuenta los archivos añadidos, cambiados o borrados frente a
// la base.
func changesTree(h domain.HandoffHere) (int, error) {
	t, err := walkTree(h.WorkDir, h.Spec.Files...)
	if err != nil {
		return 0, err
	}
	m, err := t.manifest(h.WorkDir)
	if err != nil {
		return 0, err
	}
	return len(changed(h.Base, m)), nil
}

// changed son las rutas que no están igual en a y en b.
func changed(a, b map[string]string) []string {
	var out []string
	for p, sum := range b {
		if a[p] != sum {
			out = append(out, p)
		}
	}
	for p := range a {
		if _, ok := b[p]; !ok {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// mergeTree planifica la vuelta archivo por archivo (§5.7, paso 4.5):
//   - cambió solo en el servidor: se instala (con respaldo de fsx) o, si se
//     borró allí, se aparta al respaldo;
//   - cambió en los dos lados de forma distinta: se queda el de aquí y el
//     del servidor se guarda como <archivo>.servidor (un conflicto);
//   - igual en los dos lados, o solo cambió aquí: no se toca.
func mergeTree(root string, snap domain.Snapshot, back domain.HandoffBackInfo, src string) (*domain.MergeResult, *fsplan.Plan, error) {
	got := src + ".d"
	if err := os.Mkdir(got, 0o700); err != nil {
		return nil, nil, err
	}
	if _, err := readTar(src, got); err != nil {
		return nil, nil, err
	}
	t, err := walkTree(root)
	if err != nil {
		return nil, nil, err
	}
	local, err := t.manifest(root)
	if err != nil {
		return nil, nil, err
	}
	res, plan := &domain.MergeResult{}, &fsplan.Plan{}
	for _, p := range changed(snap.Manifest, back.Manifest) {
		if err := mergeOne(mergeCtx{root: root, got: got, res: res, plan: plan}, p, local[p], snap.Manifest[p], back.Manifest[p]); err != nil {
			return nil, nil, err
		}
	}
	return res, plan, nil
}

type mergeCtx struct {
	root, got string
	res       *domain.MergeResult
	plan      *fsplan.Plan
}

func mergeOne(m mergeCtx, rel, local, base, server string) error {
	dst := filepath.Join(m.root, filepath.FromSlash(rel))
	src := filepath.Join(m.got, filepath.FromSlash(rel))
	switch {
	case local == server:
		return nil
	case local == base && server == "":
		m.plan.Ops = append(m.plan.Ops, fsplan.MoveToBackup{Path: dst})
	case local == base:
		m.plan.Ops = append(m.plan.Ops, fsplan.Put{Dst: dst, Src: src, Perm: permOf(src), Policy: fsplan.Replace})
	case server == "":
		return nil // se borró allí y cambió aquí: se queda lo de aquí
	default:
		m.plan.Ops = append(m.plan.Ops, fsplan.Put{Dst: dst + ".servidor", Src: src, Perm: permOf(src), Policy: fsplan.Replace})
		m.res.Conflicts = append(m.res.Conflicts, rel)
		return nil
	}
	m.res.Applied++
	return nil
}

func permOf(p string) os.FileMode {
	if fi, err := os.Stat(p); err == nil && fi.Mode()&0o111 != 0 {
		return 0o755
	}
	return 0o644
}
