package owned

import (
	"os"
	"path/filepath"

	"copysse/internal/domain"
)

// Broken describe la entrada dir de una papelera, que no se puede leer (why).
func Broken(dir string, why error) domain.TrashBroken {
	out := domain.TrashBroken{ID: filepath.Base(dir), Path: dir, Why: why.Error()}
	if fi, err := os.Lstat(dir); err == nil {
		out.Stamp = fi.ModTime()
		out.Size, _ = measureTree(dir, out.Stamp)
	}
	return out
}
