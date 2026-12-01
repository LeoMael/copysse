package extfs

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
	"copysse/internal/infra/text"
)

// PluginWarnings avisa de las skills de la carpeta root (al copiarla entera a
// otra cuenta propia) que son también plugins o llevan uno dentro: allí
// también podrán ejecutar código solas. skip son las que no se copian. Lo que
// no se puede leer no cuenta: es solo un aviso.
func PluginWarnings(root string, skip ...string) []domain.Warning {
	entries, _ := os.ReadDir(root)
	var names []string
	for _, e := range entries {
		skipped := false
		for _, s := range skip {
			skipped = skipped || strings.EqualFold(e.Name(), s)
		}
		if e.IsDir() && !skipped && extkit.IsPlugin(pathsUnder(filepath.Join(root, e.Name()))) {
			names = append(names, text.Sanitize(e.Name()))
		}
	}
	if len(names) == 0 {
		return nil
	}
	sort.Strings(names)
	return []domain.Warning{{Code: domain.WarnExtPlugin, Text: fmt.Sprintf("%s (%s): en la cuenta nueva también %s ejecutar código al abrir una sesión, sin usarlas",
		text.Plural(len(names), "una de las skills es también un plugin o lleva uno dentro", "varias de las skills son también plugins o llevan uno dentro"),
		strings.Join(names, ", "), text.Plural(len(names), "podrá", "podrán"))}}
}

// pathsUnder son las rutas de los archivos de dir, sin su contenido.
func pathsUnder(dir string) []domain.PayloadFile {
	var out []domain.PayloadFile
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if rel, err := filepath.Rel(dir, p); err == nil {
			out = append(out, domain.PayloadFile{Path: filepath.ToSlash(rel)})
		}
		return nil
	})
	return out
}
