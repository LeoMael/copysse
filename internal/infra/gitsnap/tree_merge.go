package gitsnap

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"time"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/sys"
)

// mergeTree planifica la vuelta archivo por archivo (§5.7, paso 4.5):
//   - cambió solo en el servidor: se instala (con respaldo de fsx) o, si se
//     borró allí, se aparta al respaldo;
//   - cambió en los dos lados de forma distinta: se queda el de aquí y el
//     del servidor se guarda como <archivo>.servidor (un conflicto);
//   - igual en los dos lados, o solo cambió aquí: no se toca;
//   - lo que no se puede escribir sin riesgo no se escribe en el proyecto:
//     se retiene en una carpeta propia fuera de él (treeHeld).
//
// Antes, checkBack valida lo que dice el servidor. La base de la próxima
// vuelta es el manifiesto del servidor, salvo en lo retenido (nextTree).
func mergeTree(ctx context.Context, root, id string, snap domain.Snapshot, back domain.HandoffBackInfo, src string) (*domain.MergeResult, *fsplan.Plan, error) {
	got := src + ".d"
	if err := os.Mkdir(got, 0o700); err != nil {
		return nil, nil, err
	}
	seen, err := readTar(src, got)
	if err != nil {
		return nil, nil, err
	}
	todo, err := checkBack(snap, back, seen, got)
	if err != nil {
		return nil, nil, err
	}
	m, err := newTreeMerge(ctx, root, id, got, todo)
	if err != nil {
		return nil, nil, err
	}
	for _, p := range todo {
		if err := m.one(p, snap.Manifest[p], back.Manifest[p]); err != nil {
			return nil, nil, err
		}
	}
	m.res.Next = nextTree(snap, back, m.held)
	return m.res, m.plan, nil
}

// treeMerge es la vuelta con el árbol entero mientras se planifica.
type treeMerge struct {
	root, got string
	held      map[string]bool // se retienen en vez de escribirse (treeHeld y hold)
	heldDir   string          // dónde (la crea el plan, si hace falta)
	res       *domain.MergeResult
	plan      *fsplan.Plan
}

func newTreeMerge(ctx context.Context, root, id, got string, todo []string) (*treeMerge, error) {
	held, err := treeHeld(ctx, root, todo)
	if err != nil {
		return nil, err
	}
	state, err := sys.StateDir()
	if err != nil {
		return nil, err
	}
	dir, err := heldDirName(filepath.Join(state, "retenidos"), id)
	if err != nil {
		return nil, err
	}
	return &treeMerge{root: root, got: got, held: held, heldDir: dir, res: &domain.MergeResult{}, plan: &fsplan.Plan{}}, nil
}

// one decide qué hacer con rel, que cambió en el servidor (de base a
// server; "" es que allí ya no está).
func (m *treeMerge) one(rel, base, server string) error {
	local, err := localSHA(m.root, rel)
	if errors.Is(err, errBehindLink) {
		m.hold(rel, server)
		return nil
	}
	if err != nil {
		return err
	}
	dst, src := filepath.Join(m.root, filepath.FromSlash(rel)), filepath.Join(m.got, filepath.FromSlash(rel))
	switch {
	case local == server, local != base && server == "":
		return nil // igual en los dos lados, o se borró allí y cambió aquí: se queda lo de aquí
	case m.held[rel]:
		m.hold(rel, server)
		return nil
	case local == base && server == "":
		m.plan.Ops = append(m.plan.Ops, fsplan.MoveToBackup{Path: dst})
	case local == base:
		m.plan.Ops = append(m.plan.Ops, fsplan.Put{Dst: dst, Src: src, Perm: permOf(src), Policy: fsplan.Replace})
	default:
		return m.conflict(rel, server, dst, src)
	}
	m.res.Applied++
	return nil
}

// conflict guarda la versión del servidor como <archivo>.servidor.
func (m *treeMerge) conflict(rel, server, dst, src string) error {
	_, err := localSHA(m.root, rel+conflictSuffix)
	if errors.Is(err, errBehindLink) {
		m.hold(rel, server)
		return nil
	}
	if err != nil {
		return err
	}
	m.plan.Ops = append(m.plan.Ops, fsplan.Put{Dst: dst + conflictSuffix, Src: src, Perm: permOf(src), Policy: fsplan.Replace})
	m.res.Conflicts = append(m.res.Conflicts, rel)
	return nil
}

// hold retiene rel: se nombra en Held y, si el servidor lo tiene, se copia
// a la carpeta de retenidos (0600, sin permiso de ejecución).
func (m *treeMerge) hold(rel, server string) {
	m.held[rel] = true
	m.res.Held = append(m.res.Held, rel)
	if server == "" {
		return
	}
	m.res.HeldDir = m.heldDir
	m.plan.Ops = append(m.plan.Ops, fsplan.Put{Dst: filepath.Join(m.heldDir, filepath.FromSlash(rel)),
		Src: filepath.Join(m.got, filepath.FromSlash(rel)), Perm: 0o600, Policy: fsplan.FailIfExists})
}

// treeHeld son las rutas de todo que no se tocan en el proyecto
// (auditorías M2, N-1, N-2, N-6, R2-1 y R2-6 de la fase 3): las sensibles,
// los .gitignore (uno nuevo escondería lo que se escribe a su lado) y lo
// nuevo, cambiado o borrado allí que aquí está ignorado, dentro de un
// submódulo o detrás de un enlace.
func treeHeld(ctx context.Context, root string, todo []string) (map[string]bool, error) {
	held := map[string]bool{}
	var ask []string
	for _, p := range todo {
		if sensitive(p) || isGitignore(p) {
			held[p] = true
		} else {
			ask = append(ask, p)
		}
	}
	r, done, ok, err := ignoreRepo(ctx, root)
	if !ok || err != nil {
		return held, err
	}
	defer done()
	hidden, err := r.hiddenHere(ask)
	for _, p := range hidden {
		held[p] = true
	}
	return held, err
}

// nextTree es la base de la próxima vuelta: la foto con el manifiesto del
// servidor, salvo en lo retenido (held), que sigue con la base de esta
// vuelta (auditoría R2-1): aquí no se escribió, así que no puede servir de
// base para borrar o cambiar lo de aquí en la próxima.
func nextTree(snap domain.Snapshot, back domain.HandoffBackInfo, held map[string]bool) domain.Snapshot {
	next := snap
	next.Manifest = make(map[string]string, len(back.Manifest))
	for k, v := range back.Manifest {
		if !held[k] {
			next.Manifest[k] = v
		}
	}
	for k, v := range snap.Manifest {
		if held[k] {
			next.Manifest[k] = v
		}
	}
	next.Files = len(next.Manifest)
	return next
}

// heldDirName es una carpeta nueva, con un nombre único, para los
// retenidos de una vuelta de id (auditoría R2-7): dos vueltas en el mismo
// segundo no chocan. No se crea: planificar no escribe nada.
func heldDirName(parent, id string) (string, error) {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return filepath.Join(parent, id+"-"+time.Now().Format("20060102-150405")+"-"+hex.EncodeToString(b[:])), nil
}

// conflictSuffix es lo que se añade al nombre de la versión del servidor de
// un archivo que cambió en los dos lados.
const conflictSuffix = ".servidor"

func permOf(p string) os.FileMode {
	if fi, err := os.Stat(p); err == nil && fi.Mode()&0o111 != 0 {
		return 0o755
	}
	return 0o644
}
