package fsx

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"copysse/internal/fsplan"
)

// stageTree prepara una carpeta entera (PutTree con Replace).
func (s *stager) stageTree(it *item, res *fsplan.Result) error {
	root := ""
	if !s.dry {
		p, err := s.newPath(it.dst)
		if err != nil {
			return err
		}
		if err := os.Mkdir(p, 0o700); err != nil {
			return fmt.Errorf("no pude preparar %s: %w", it.dst, err)
		}
		root, it.staged = p, p
	}
	err := walkSource(it.src, res, func(rel, full string, isDir bool) error {
		return s.stageTreeEntry(it, root, rel, full, isDir)
	})
	if err != nil {
		return fmt.Errorf("no pude preparar %s desde %s: %w", it.dst, it.src, err)
	}
	if s.dry {
		return nil
	}
	return setTreeDirPerm(root, it.dirPerm)
}

func (s *stager) stageTreeEntry(it *item, root, rel, full string, isDir bool) error {
	var t fsplan.Transform
	if it.treeTransform != nil && !isDir {
		t = it.treeTransform(rel)
	}
	fill := func(w io.Writer) error {
		st, err := transformFile(w, full, t)
		addStats(&it.stats, st)
		return err
	}
	if s.dry {
		if isDir {
			return nil
		}
		return fill(io.Discard)
	}
	target := filepath.Join(root, filepath.FromSlash(rel))
	if isDir {
		return os.MkdirAll(target, 0o700)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	return writeStaged(target, it.perm, fill)
}

// setTreeDirPerm pone perm a las carpetas del árbol, de dentro hacia fuera
// para no perder el acceso a mitad.
func setTreeDirPerm(root string, perm fs.FileMode) error {
	var dirs []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			dirs = append(dirs, p)
		}
		return err
	})
	if err != nil {
		return fmt.Errorf("no pude recorrer %s: %w", root, err)
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		if err := setPerm(dirs[i], perm); err != nil {
			return err
		}
	}
	return nil
}

// stageAppend prepara el resultado de AppendMissingLines.
func (s *stager) stageAppend(it *item, fi fs.FileInfo) error {
	add, err := it.readSource()
	if err != nil {
		return fmt.Errorf("no puedo leer %s: %w", it.srcName(), err)
	}
	data := add
	if it.exists {
		if !fi.Mode().IsRegular() {
			return fmt.Errorf("%s existe y no es un archivo normal", it.dst)
		}
		old, err := os.ReadFile(it.dst)
		if err != nil {
			return fmt.Errorf("no puedo leer %s: %w", it.dst, err)
		}
		data, it.added = appendMissingLines(old, add)
		it.perm = defaultPerm(it.perm, fi.Mode().Perm())
	} else {
		_, it.added = appendMissingLines(nil, add)
		it.perm = defaultPerm(it.perm, 0o644)
	}
	if it.exists && it.added == 0 {
		it.decision = dSkip
		return nil
	}
	it.decision = dWrite
	_, err = s.produce(it, func(w io.Writer) (fsplan.Stats, error) {
		_, err := w.Write(data)
		return fsplan.Stats{}, err
	})
	return err
}
