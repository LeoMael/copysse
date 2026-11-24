package codex

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
)

var (
	_ app.ExtensionCatalog = (*Tool)(nil)
	_ app.ExtensionReader  = (*Tool)(nil)
	_ app.ExtensionWriter  = (*Tool)(nil)
)

// Nombres de archivos y carpetas de las extensiones de Codex.
const (
	skillFile        = "SKILL.md"
	skillsDirName    = "skills"
	promptsDirName   = "prompts"
	promptExt        = ".md"
	ruleFile         = "AGENTS.md"
	ruleOverrideFile = "AGENTS.override.md"
	// ruleOverrideName es el nombre de AGENTS.override.md en el inventario
	// (AGENTS.md es domain.ExtNameInstructions).
	ruleOverrideName = "instructions-override"
	// maxRuleBytes es lo que Codex lee de un AGENTS.md (project_doc_max_bytes).
	maxRuleBytes = 32 << 10
	// maxExtFileBytes limita un archivo suelto (prompt, regla, SKILL.md).
	maxExtFileBytes = 4 << 20
)

// ErrExtNotFound es el error de una extensión pedida que no existe.
var ErrExtNotFound = errors.New("la extensión no existe en Codex")

// skillRoot es una carpeta con skills (<nombre>/SKILL.md) y lo que implica:
// de quién son y quién las ve.
type skillRoot struct {
	dir     string
	origin  domain.ExtOrigin
	scope   domain.ExtScope
	account string // solo con alcance account
	project string // solo con alcance project
}

// userHome es la carpeta personal (la de las pruebas o la del usuario).
func (t *Tool) userHome() (string, error) {
	if t.UserHome != "" {
		return t.UserHome, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("carpeta personal: %w", err)
	}
	return home, nil
}

// accountSkills son las skills de la cuenta: $CODEX_HOME/skills (ruta antigua
// que Codex sigue leyendo).
func accountSkills(acc domain.Account) skillRoot {
	return skillRoot{dir: filepath.Join(acc.Home, skillsDirName), origin: domain.OriginUser,
		scope: domain.ScopeAccount, account: acc.Name}
}

// machineSkills son las skills compartidas: ~/.agents/skills.
func (t *Tool) machineSkills() (skillRoot, error) {
	home, err := t.userHome()
	if err != nil {
		return skillRoot{}, err
	}
	return skillRoot{dir: filepath.Join(home, ".agents", skillsDirName), origin: domain.OriginUser,
		scope: domain.ScopeMachine}, nil
}

// projectSkills son las skills del repositorio: <proy>/.agents/skills.
func projectSkills(project string) (skillRoot, error) {
	if !filepath.IsAbs(project) {
		return skillRoot{}, fmt.Errorf("la carpeta del proyecto debe ser una ruta absoluta: %q", project)
	}
	p := filepath.Clean(project)
	return skillRoot{dir: filepath.Join(p, ".agents", skillsDirName), origin: domain.OriginProject,
		scope: domain.ScopeProject, project: p}, nil
}

// promptsDir es la carpeta de prompts de la cuenta.
func promptsDir(acc domain.Account) string { return filepath.Join(acc.Home, promptsDirName) }

// checkAccountHome exige una carpeta de cuenta absoluta.
func checkAccountHome(acc domain.Account) error {
	if acc.Home == "" || !filepath.IsAbs(acc.Home) {
		return fmt.Errorf("la cuenta de Codex no tiene una carpeta absoluta: %q", acc.Home)
	}
	return nil
}
