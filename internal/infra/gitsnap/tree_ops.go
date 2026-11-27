package gitsnap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// takeTree es la foto con el árbol entero: el manifiesto de sha256, sin lo
// que ignora .gitignore ni los --with-file. Un repositorio del árbol con
// filtros de cifrado (la raíz, uno anidado o un submódulo) la hace fallar,
// como con git (filters.go): aquí también viajaría en claro.
func takeTree(ctx context.Context, root string, want domain.Snapshot) (*domain.Snapshot, error) {
	t, err := walkLocal(ctx, root, want.WithFiles)
	if err != nil {
		return nil, fmt.Errorf("recorrer el proyecto: %w", err)
	}
	m, err := t.manifest(root)
	if err != nil {
		return nil, err
	}
	return &domain.Snapshot{Kind: domain.SnapshotRsync, Files: len(t.list), Dirty: len(t.list), Size: t.size, Manifest: m,
		WithFiles: want.WithFiles}, nil
}

// walkLocal es el árbol de root que viajaría: sin lo ignorado ni skip, y
// comprobando los filtros de cada repositorio que haya dentro.
func walkLocal(ctx context.Context, root string, skip []string) (*treeList, error) {
	ign, err := ignoredTree(ctx, root)
	if err != nil {
		return nil, err
	}
	return walkTree(root, walkOpts{skip: skip, ignored: ign, repo: repoFilters(ctx, root)})
}

// repoFilters comprueba los filtros de git de una carpeta con .git del
// árbol (auditoría N-3 de la fase 3): con el árbol entero, lo cifrado de un
// repositorio anidado o de un submódulo viajaría descifrado. Sin git
// instalado no hay filtros que mirar.
func repoFilters(ctx context.Context, root string) func(string) error {
	if _, err := exec.LookPath("git"); err != nil {
		return nil
	}
	return func(dir string) error {
		err := dirFilters(ctx, dir)
		if err == nil || dir == root {
			return err
		}
		rel, _ := filepath.Rel(root, dir)
		return fmt.Errorf("en la carpeta %s: %w", text.Sanitize(filepath.ToSlash(rel)), err)
	}
}

// dirFilters comprueba los filtros del repositorio de dir, sin subir a los
// de arriba. Un .git que git no puede leer (un submódulo copiado sin su
// .git/modules, una carpeta .git vacía, una fixture de pruebas) no bloquea
// la foto (auditoría R2-4): se miran sus .gitattributes (brokenFilters).
func dirFilters(ctx context.Context, dir string) error {
	r := openWork(ctx, dir)
	if _, err := r.out("rev-parse", "--git-dir"); err != nil {
		return brokenFilters(dir)
	}
	_, err := r.checkFilters()
	return err
}

// walkWork es el árbol de la carpeta de trabajo de h: sin lo ignorado (salvo
// lo que llegó en la base) ni los --with-file, con los sensibles (vuelven
// para que este equipo los retenga: auditoría N-6).
func walkWork(ctx context.Context, h domain.HandoffHere) (*treeList, map[string]string, error) {
	ign, err := ignoredTree(ctx, h.WorkDir)
	if err != nil {
		return nil, nil, err
	}
	t, err := walkTree(h.WorkDir, walkOpts{skip: h.Spec.Files, ignored: ign, keep: h.Base, sensitive: true})
	if err != nil {
		return nil, nil, err
	}
	m, err := t.manifest(h.WorkDir)
	return t, m, err
}

// writeTreeFile deja en dst el tar de los archivos de la foto, cada uno con
// el sha256 de su manifiesto en la cabecera (tarOpts.declared).
func writeTreeFile(ctx context.Context, root string, snap domain.Snapshot, dst string) error {
	t, err := walkLocal(ctx, root, snap.WithFiles)
	if err != nil {
		return err
	}
	return writeTar(root, t, dst, tarOpts{want: func(rel string) bool { _, ok := snap.Manifest[rel]; return ok },
		declared: snap.Manifest})
}

// unpackTree saca el árbol en la carpeta de trabajo y devuelve su
// manifiesto: la base para la vuelta. Es el sha256 que anuncia cada
// cabecera (lo que este equipo cree que mandó) o, sin él, el de lo que llegó.
func unpackTree(src, workdir string) (map[string]string, error) {
	seen, err := readTar(src, workdir)
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(seen))
	for rel, sum := range seen {
		if sha256Re.MatchString(sum) {
			m[rel] = sum
		} else if m[rel], err = fileSHA(filepath.Join(workdir, filepath.FromSlash(rel))); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// packTree deja en dst los archivos de la carpeta de trabajo que no están
// igual que en la base o que ya mandó otra vuelta (h.Sent: la base de este
// equipo puede ser la de cualquiera de ellas, auditoría N-4), y en la
// cabecera el manifiesto entero (lo que falta, se borró).
func packTree(ctx context.Context, h domain.HandoffHere, dst string) (*domain.HandoffBackInfo, error) {
	t, m, err := walkWork(ctx, h)
	if err != nil {
		return nil, err
	}
	sent := make(map[string]bool, len(h.Sent))
	for _, p := range h.Sent {
		sent[p] = true
	}
	if err := writeTar(h.WorkDir, t, dst, tarOpts{want: func(rel string) bool { return sent[rel] || h.Base[rel] != m[rel] }}); err != nil {
		return nil, err
	}
	work := treeWork(h.Base, m)
	work.Sent = union(h.Sent, changed(h.Base, m))
	return &domain.HandoffBackInfo{Format: domain.HandoffSpecFormat, ID: h.Spec.ID, Snapshot: domain.SnapshotRsync,
		Manifest: m, Work: work}, nil
}

// changesTree cuenta los archivos añadidos, cambiados o borrados frente a
// la base, con la huella del manifiesto.
func changesTree(ctx context.Context, h domain.HandoffHere) (domain.WorkChanges, error) {
	_, m, err := walkWork(ctx, h)
	if err != nil {
		return domain.WorkChanges{}, err
	}
	return treeWork(h.Base, m), nil
}

// treeWork es lo que cambió de base a m y la huella de m (el sha256 del
// manifiesto ordenado).
func treeWork(base, m map[string]string) domain.WorkChanges {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		fmt.Fprintf(h, "%s\x00%s\x00", k, m[k])
	}
	return domain.WorkChanges{Count: len(changed(base, m)), Print: hex.EncodeToString(h.Sum(nil))}
}

// union son las rutas de a y b, ordenadas y sin repetir.
func union(a, b []string) []string {
	set := map[string]bool{}
	for _, p := range append(append([]string{}, a...), b...) {
		set[p] = true
	}
	out := make([]string, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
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
