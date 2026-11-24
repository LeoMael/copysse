package claude

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// Nombres de lo que Claude Code guarda en su carpeta (fase 1 de extensiones:
// skills, commands, agents y la regla CLAUDE.md).
const (
	skillsDirName   = "skills"
	commandsDirName = "commands"
	agentsDirName   = "agents"
	ruleFileName    = "CLAUDE.md"
	skillFileName   = "SKILL.md"
	syncedDirName   = "synced"
	trashDirName    = ".trash"
	mdExt           = ".md"
	// maxDocBytes limita un archivo Markdown suelto (command, agent, regla).
	maxDocBytes = 1 << 20
)

var (
	_ app.ExtensionCatalog = (*Tool)(nil)
	_ app.ExtensionReader  = (*Tool)(nil)
	_ app.ExtensionWriter  = (*Tool)(nil)
)

// errExtNotFound: la extensión pedida no existe.
var errExtNotFound = errors.New("la extensión no existe")

// extBase es una carpeta donde Claude busca extensiones: la de una cuenta o
// la .claude de un proyecto. Todo lo que se lee o se planifica queda dentro.
type extBase struct {
	dir     string // carpeta con skills/, commands/ y agents/
	ruleDir string // carpeta con CLAUDE.md ("" = este ámbito no tiene regla)
	scope   domain.ExtScope
	origin  domain.ExtOrigin
	account string // nombre de la cuenta si el alcance es account
	project string // carpeta del proyecto si el alcance es project
}

// accountBase es la carpeta de la cuenta acc.
func accountBase(acc domain.Account) (extBase, error) {
	if acc.Home == "" || !filepath.IsAbs(acc.Home) {
		return extBase{}, fmt.Errorf("la cuenta %q no tiene una carpeta absoluta (%q)", acc.Name, acc.Home)
	}
	home := filepath.Clean(acc.Home)
	return extBase{dir: home, ruleDir: home, scope: domain.ScopeAccount, origin: domain.OriginUser, account: acc.Name}, nil
}

// projectBase es la carpeta .claude del proyecto project (CLAUDE.md va en la
// raíz del proyecto).
func projectBase(project string) (extBase, error) {
	if project == "" || !filepath.IsAbs(project) {
		return extBase{}, fmt.Errorf("el proyecto %q no es una ruta absoluta", project)
	}
	root := filepath.Clean(project)
	return extBase{dir: filepath.Join(root, ".claude"), ruleDir: root, scope: domain.ScopeProject,
		origin: domain.OriginProject, project: root}, nil
}

// readBase elige la carpeta de donde leer una extensión según su origen.
func readBase(acc domain.Account, origin domain.ExtOrigin, project string) (extBase, error) {
	switch origin {
	case domain.OriginUser, "":
		return accountBase(acc)
	case domain.OriginProject:
		return projectBase(project)
	}
	return extBase{}, fmt.Errorf("las extensiones de origen %q solo se muestran: no se pueden copiar", origin)
}

// installBase elige la carpeta donde instalar según el alcance pedido.
func installBase(acc domain.Account, req app.ExtInstallRequest) (extBase, error) {
	switch req.Scope {
	case "", domain.ScopeAccount:
		return accountBase(acc)
	case domain.ScopeProject:
		return projectBase(req.Project)
	}
	return extBase{}, fmt.Errorf("Claude Code no tiene extensiones de alcance %q", req.Scope)
}

func (b extBase) skillsDir() string   { return filepath.Join(b.dir, skillsDirName) }
func (b extBase) commandsDir() string { return filepath.Join(b.dir, commandsDirName) }
func (b extBase) agentsDir() string   { return filepath.Join(b.dir, agentsDirName) }
func (b extBase) ruleFile() string    { return filepath.Join(b.ruleDir, ruleFileName) }

// newExt crea la fila base de una extensión de esta carpeta.
func (b extBase) newExt(kind domain.ExtKind, name, path string) domain.Extension {
	return domain.Extension{Tool: domain.ToolClaude, Account: b.account, Kind: kind, Name: name,
		Key: domain.ExtKey(kind, name), Origin: b.origin, Scope: b.scope, Project: b.project,
		Path: path, Transfer: domain.TransferFiles}
}

// validExtName comprueba el nombre de una extensión que se va a escribir en
// disco. Un command puede llevar subcarpetas ("a/b" = /a:b): cada segmento se
// valida como un nombre. La regla no usa su nombre para nada.
func validExtName(kind domain.ExtKind, name string) error {
	switch kind {
	case domain.ExtRule:
		return nil
	case domain.ExtCommand:
		for _, seg := range strings.Split(name, "/") {
			if err := extkit.ValidName(seg); err != nil {
				return fmt.Errorf("el command %q: %w", name, err)
			}
		}
		return nil
	case domain.ExtSkill:
		return validSkillName(name)
	}
	return extkit.ValidName(name)
}

// validSkillName es extkit.ValidName más los nombres de carpeta que el
// catálogo no lee como skills de usuario: skills/.trash (la papelera de la
// cuenta de claude.ai) y los efímeros (.git, .DS_Store, .in_use). Instalar
// una skill con ese nombre la dejaría invisible o dentro de la papelera.
func validSkillName(name string) error {
	if err := extkit.ValidName(name); err != nil {
		return err
	}
	if domain.NormalizeExtName(name) == trashDirName || extkit.IsEphemeral(name) {
		return fmt.Errorf("%w: %q es una carpeta que Claude Code usa para otra cosa", extkit.ErrInvalidName, name)
	}
	return nil
}

// phaseOneKind indica si el adaptador sabe leer e instalar este tipo.
func phaseOneKind(k domain.ExtKind) bool {
	switch k {
	case domain.ExtSkill, domain.ExtCommand, domain.ExtAgent, domain.ExtRule:
		return true
	}
	return false
}
