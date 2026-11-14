package fsx

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"copysse/internal/fsplan"
)

// kind es el tipo de elemento a instalar.
type kind int

const (
	kindFile   kind = iota + 1 // un archivo
	kindTree                   // una carpeta entera (PutTree + Replace)
	kindAppend                 // AppendMissingLines
	kindMove                   // MoveToBackup
)

// decision es lo que Apply hará con un elemento.
type decision int

const (
	dWrite    decision = iota + 1 // se instala
	dSkip                         // no cambia nada
	dConflict                     // existe distinto y se respeta (KeepExisting)
	dFail                         // existe y aborta el plan
)

// item es una operación ya expandida a un único destino.
type item struct {
	kind          kind
	dst, src      string
	data          []byte // contenido en línea (en lugar de src)
	perm, dirPerm fs.FileMode
	policy        fsplan.Policy
	transform     fsplan.Transform
	treeTransform func(rel string) fsplan.Transform

	exists    bool // el destino existía al preparar
	decision  decision
	stats     fsplan.Stats
	added     int    // líneas añadidas (kindAppend)
	staged    string // ruta preparada (vacía con DryRun)
	backup    string // ruta en el respaldo
	copied    bool   // el respaldo es una copia (el original sigue en su sitio)
	committed bool
}

// expand valida el plan y lo convierte en elementos con un destino cada uno.
func expand(p fsplan.Plan, res *fsplan.Result) ([]*item, error) {
	var items []*item
	for i, op := range p.Ops {
		its, err := expandOp(op, res)
		if err != nil {
			return nil, fmt.Errorf("operación %d del plan: %w", i+1, err)
		}
		items = append(items, its...)
	}
	if err := checkOverlap(items); err != nil {
		return nil, err
	}
	return items, nil
}

func expandOp(op fsplan.Op, res *fsplan.Result) ([]*item, error) {
	switch o := op.(type) {
	case fsplan.Put:
		return expandPut(o)
	case *fsplan.Put:
		return expandPut(*o)
	case fsplan.PutTree:
		return expandTree(o, res)
	case *fsplan.PutTree:
		return expandTree(*o, res)
	case fsplan.AppendMissingLines:
		return expandAppend(o)
	case *fsplan.AppendMissingLines:
		return expandAppend(*o)
	case fsplan.MoveToBackup:
		return expandMove(o)
	case *fsplan.MoveToBackup:
		return expandMove(*o)
	}
	return nil, fmt.Errorf("operación desconocida: %T", op)
}

func expandPut(o fsplan.Put) ([]*item, error) {
	dst, src, err := checkFileSource(o.Dst, o.Src, o.Data)
	if err != nil {
		return nil, err
	}
	return []*item{{kind: kindFile, dst: dst, src: src, data: o.Data, perm: defaultPerm(o.Perm, 0o600),
		dirPerm: 0o700, policy: o.Policy, transform: o.Transform}}, nil
}

func expandAppend(o fsplan.AppendMissingLines) ([]*item, error) {
	dst, src, err := checkFileSource(o.Dst, o.Src, o.Data)
	if err != nil {
		return nil, err
	}
	return []*item{{kind: kindAppend, dst: dst, src: src, data: o.Data, perm: o.Perm.Perm(), dirPerm: 0o700}}, nil
}

func expandMove(o fsplan.MoveToBackup) ([]*item, error) {
	p, err := checkDst(o.Path)
	if err != nil {
		return nil, err
	}
	return []*item{{kind: kindMove, dst: p}}, nil
}

// checkFileSource exige destino absoluto y exactamente uno de: un archivo
// de origen o contenido en línea.
func checkFileSource(dst, src string, data []byte) (string, string, error) {
	switch {
	case src != "" && data != nil:
		return "", "", fmt.Errorf("indica el origen o el contenido en línea, no ambos")
	case data == nil:
		return checkPaths(dst, src, false)
	}
	d, err := checkDst(dst)
	return d, "", err
}

// checkDst exige una ruta absoluta y la limpia.
func checkDst(dst string) (string, error) {
	if dst == "" {
		return "", fmt.Errorf("falta el destino")
	}
	if !filepath.IsAbs(dst) {
		return "", fmt.Errorf("el destino no es una ruta absoluta: %q", dst)
	}
	return filepath.Clean(dst), nil
}

func expandTree(o fsplan.PutTree, res *fsplan.Result) ([]*item, error) {
	dst, src, err := checkPaths(o.Dst, o.Src, true)
	if err != nil {
		return nil, err
	}
	perm, dirPerm := defaultPerm(o.Perm, 0o600), defaultPerm(o.DirPerm, 0o700)
	if o.Policy == fsplan.Replace {
		return []*item{{kind: kindTree, dst: dst, src: src, perm: perm, dirPerm: dirPerm,
			policy: fsplan.Replace, treeTransform: o.Transform}}, nil
	}
	var items []*item
	err = walkSource(src, res, func(rel, full string, isDir bool) error {
		if isDir {
			return nil
		}
		it := &item{kind: kindFile, dst: filepath.Join(dst, filepath.FromSlash(rel)), src: full,
			perm: perm, dirPerm: dirPerm, policy: o.Policy}
		if o.Transform != nil {
			it.transform = o.Transform(rel)
		}
		items = append(items, it)
		return nil
	})
	return items, err
}

// checkPaths exige destino absoluto y un origen del tipo esperado.
func checkPaths(dst, src string, wantDir bool) (string, string, error) {
	if src == "" {
		return "", "", fmt.Errorf("falta el origen")
	}
	cdst, err := checkDst(dst)
	if err != nil {
		return "", "", err
	}
	fi, err := os.Stat(src)
	if err != nil {
		return "", "", fmt.Errorf("no puedo leer el origen: %w", err)
	}
	if wantDir && !fi.IsDir() {
		return "", "", fmt.Errorf("el origen %s no es una carpeta", src)
	}
	if !wantDir && !fi.Mode().IsRegular() {
		return "", "", fmt.Errorf("el origen %s no es un archivo", src)
	}
	return cdst, filepath.Clean(src), nil
}

// checkOverlap rechaza dos elementos con el mismo destino, uno dentro de
// una carpeta que se sustituye entera, y cualquier destino dentro de (o que
// contenga) una ruta que se mueve al respaldo.
func checkOverlap(items []*item) error {
	seen := make(map[string]bool, len(items))
	var trees, moves []string
	for _, it := range items {
		k := dstKey(it.dst)
		if seen[k] {
			return fmt.Errorf("dos operaciones escriben en %s", it.dst)
		}
		seen[k] = true
		switch it.kind {
		case kindTree:
			trees = append(trees, k)
		case kindMove:
			moves = append(moves, k)
		}
	}
	for _, t := range trees {
		if k, ok := nestedIn(seen, t); ok {
			return fmt.Errorf("una operación escribe en %s, dentro de %s, que se sustituye entera", k, t)
		}
	}
	for _, m := range moves {
		if k, ok := nestedIn(seen, m); ok {
			return fmt.Errorf("una operación escribe en %s, dentro de %s, que se mueve al respaldo", k, m)
		}
		if k, ok := containing(seen, m); ok {
			return fmt.Errorf("%s se mueve al respaldo y está dentro de %s, que también se toca", m, k)
		}
	}
	return nil
}

// nestedIn busca una clave de seen dentro de la carpeta dir.
func nestedIn(seen map[string]bool, dir string) (string, bool) {
	for k := range seen {
		if isUnder(k, dir) {
			return k, true
		}
	}
	return "", false
}

// containing busca una clave de seen que sea carpeta antecesora de p.
func containing(seen map[string]bool, p string) (string, bool) {
	for k := range seen {
		if isUnder(p, k) {
			return k, true
		}
	}
	return "", false
}

func isUnder(p, dir string) bool {
	return strings.HasPrefix(p, strings.TrimSuffix(dir, string(filepath.Separator))+string(filepath.Separator))
}

// dstKey normaliza un destino para compararlo (Windows no distingue
// mayúsculas).
func dstKey(p string) string {
	if runtime.GOOS == "windows" {
		return strings.ToLower(p)
	}
	return p
}
