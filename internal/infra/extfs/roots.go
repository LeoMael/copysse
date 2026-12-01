package extfs

import "path/filepath"

// WithReal es dir y, si se llega a ella por enlaces, su ruta real: los
// inventarios dan unas veces una y otras la otra.
func WithReal(dir string) []string {
	real, err := filepath.EvalSymlinks(dir)
	if err != nil || real == filepath.Clean(dir) {
		return []string{filepath.Clean(dir)}
	}
	return []string{filepath.Clean(dir), real}
}
