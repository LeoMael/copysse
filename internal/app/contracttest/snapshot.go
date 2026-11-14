package contracttest

import (
	"errors"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"copysse/internal/domain"
)

type fileState struct {
	size  int64
	mode  fs.FileMode
	mtime time.Time
}

// snapshot registra tamaño, modo y fecha de todo lo que cuelga de roots.
func snapshot(t testing.TB, roots ...string) map[string]fileState {
	t.Helper()
	out := map[string]fileState{}
	for _, root := range roots {
		if root == "" {
			continue
		}
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			fi, err := d.Info()
			if err != nil {
				return err
			}
			out[p] = fileState{size: fi.Size(), mode: fi.Mode(), mtime: fi.ModTime()}
			return nil
		})
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("recorrer %s: %v", root, err)
		}
	}
	return out
}

// assertUnchanged falla si algo se creó, se borró o cambió entre a y b.
func assertUnchanged(t testing.TB, a, b map[string]fileState, what string) {
	t.Helper()
	var diffs []string
	for p, sa := range a {
		sb, ok := b[p]
		switch {
		case !ok:
			diffs = append(diffs, "borrado "+p)
		case sa != sb:
			diffs = append(diffs, "cambiado "+p)
		}
	}
	for p := range b {
		if _, ok := a[p]; !ok {
			diffs = append(diffs, "creado "+p)
		}
	}
	if len(diffs) > 0 {
		sort.Strings(diffs)
		t.Errorf("%s no debe escribir nada, pero:\n  %s", what, strings.Join(diffs, "\n  "))
	}
}

func watched(acc domain.Account, fx Fixture, extra ...string) []string {
	out := append([]string{acc.Home}, fx.Watch...)
	return append(out, extra...)
}

// within indica si p es root o cuelga de él.
func within(p, root string) bool {
	if root == "" || p == "" {
		return false
	}
	rel, err := filepath.Rel(filepath.Clean(root), filepath.Clean(p))
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel))
}
