package accountsrepo

import (
	"fmt"
	"os"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// layout devuelve el AccountLayout de la herramienta o nil.
func (r *Repo) layout(tool domain.ToolID) app.AccountLayout {
	if r.Tools == nil {
		return nil
	}
	t, ok := r.Tools.Get(tool)
	if !ok || t == nil {
		return nil
	}
	return t.Layout()
}

// runtimeHome es la carpeta de la principal según el layout ("" sin layout).
func (r *Repo) runtimeHome(tool domain.ToolID) (string, error) {
	l := r.layout(tool)
	if l == nil {
		return "", nil
	}
	home, err := l.Home(domain.DefaultAccount)
	if err != nil {
		return "", fmt.Errorf("carpeta principal de %s: %w", tool, err)
	}
	return home, nil
}

// insideAccount busca la cuenta registrada (no principal) a la que apunta la
// variable de la herramienta. Devuelve la variable, su valor y la cuenta.
func (r *Repo) insideAccount(reg *registry, tool domain.ToolID) (envVar, value string, acc entry, ok bool) {
	l := r.layout(tool)
	if l == nil || l.EnvVar() == "" {
		return "", "", entry{}, false
	}
	envVar = l.EnvVar()
	value = os.Getenv(envVar)
	if value == "" {
		return "", "", entry{}, false
	}
	for _, e := range reg.valid {
		if e.Tool == string(tool) && !e.isDefault() && samePath(e.ConfigDir, value) {
			return envVar, value, e, true
		}
	}
	return "", "", entry{}, false
}

// insideError explica que la principal no se puede usar desde otra cuenta.
func insideError(envVar, value string, e entry) error {
	return fmt.Errorf("%s=%s: estás dentro de la cuenta %s; usa --account %s (o quita %s para usar la principal)",
		envVar, value, e.Name, e.Name, envVar)
}

// samePath compara dos rutas tras limpiarlas y, si se puede, resolver enlaces.
func samePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	a, b = filepath.Clean(a), filepath.Clean(b)
	if a == b {
		return true
	}
	ra, err1 := filepath.EvalSymlinks(a)
	rb, err2 := filepath.EvalSymlinks(b)
	return err1 == nil && err2 == nil && ra == rb
}
