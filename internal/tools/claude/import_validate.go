package claude

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// validateManifest rechaza un manifiesto sin sesiones, con IDs que no son
// UUID (se usan como nombre de archivo) o sin raíz del proyecto. La
// herramienta y las rutas ya las validó app; el manifiesto no es confiable.
func validateManifest(m app.Manifest) error {
	if len(m.Sessions) == 0 {
		return errors.New("el paquete no contiene sesiones")
	}
	seen := map[string]bool{}
	for _, s := range m.Sessions {
		if !isSessionID(s.ID) {
			return fmt.Errorf("el paquete trae un ID de sesión inválido: %q", s.ID)
		}
		if seen[s.ID] {
			return fmt.Errorf("el paquete trae la sesión %s repetida", s.ID)
		}
		seen[s.ID] = true
	}
	if m.Project.Root == "" {
		return errors.New("el paquete no indica root")
	}
	return nil
}

// checkBundleFiles exige que el paquete traiga el .jsonl de cada sesión.
func checkBundleFiles(root string, sessions []domain.Session) error {
	for _, s := range sessions {
		p := filepath.Join(root, filepath.FromSlash(bundleSessions), s.ID+".jsonl")
		if fi, err := os.Stat(p); err != nil || !fi.Mode().IsRegular() {
			return fmt.Errorf("el paquete no trae el archivo de la sesión %s", s.ID)
		}
	}
	return nil
}

// conflicts son las sesiones del paquete que ya existen en el destino.
type conflicts struct {
	replace []string // existen en este proyecto: se reemplazan (con Force)
	running []string // de ellas, las que Claude tiene abiertas ahora
}

// checkConflicts devuelve los IDs que ya existen en projDir (se reemplazan
// con Force) y cuáles están abiertos. Un ID en otro proyecto es siempre un
// error: Claude se niega a reanudar un ID ambiguo.
func checkConflicts(home, projDir string, sessions []domain.Session, force bool) (conflicts, error) {
	var c conflicts
	for _, s := range sessions {
		existing, err := findSessions(home, s.ID)
		if err != nil {
			return conflicts{}, err
		}
		for _, e := range existing {
			if filepath.Join(projectsDir(home), e.ProjectDir) != projDir {
				return conflicts{}, fmt.Errorf("la sesión %s ya existe en otro proyecto (%s); Claude no podría reanudarla por ser ambigua", short(s.ID), e.ProjectDir)
			}
			if !force {
				return conflicts{}, fmt.Errorf("la sesión %s ya existe en este proyecto; usa --force para reemplazarla (se guarda respaldo)", short(s.ID))
			}
			c.replace = append(c.replace, s.ID)
			if e.Running {
				c.running = append(c.running, s.ID)
			}
		}
	}
	return c, nil
}
