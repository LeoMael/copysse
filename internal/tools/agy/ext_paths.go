package agy

// Extensiones de usuario de agy: dónde viven y qué se tiene en cuenta.
//
//	~/.gemini/config/skills/<n>/SKILL.md      skills (excluye builtin, mcp,
//	                                          implicit, plugin_data y cache)
//	~/.gemini/config/rules/*.md               reglas con frontmatter `trigger`
//	~/.gemini/GEMINI.md                       la regla global (Name instructions)
//	~/.gemini/AGENTS.md                       instrucciones sueltas
//	~/.gemini/config/{GEMINI,AGENTS}.md       ídem, dentro de config
//	~/.gemini/config/agents/*.md              agentes
//	<repo>/{.agents,.agent,_agents,_agent}/skills/<n>/   skills de proyecto
//
// Todo es del equipo (domain.ScopeMachine): lo comparten todas las cuentas.
// Los plugins (config/plugins) son de la fase 3 y no se leen.

import (
	"path/filepath"

	"copysse/internal/domain"
)

const (
	// sharedNote es la marca que lleva cada extensión y cada aviso de agy.
	sharedNote = "compartido con las aplicaciones que usan el perfil principal de agy"
	// maxRuleBytes es el límite de agy por archivo de reglas.
	maxRuleBytes = 24 << 10
	// maxMarkdownBytes limita lo que se lee de una regla o un agente.
	maxMarkdownBytes = 1 << 20
	// skillFile es el archivo que define una skill.
	skillFile = "SKILL.md"
)

// projectAgentDirs son las carpetas de proyecto en las que agy busca skills
// (la primera es la oficial; el resto son alias aceptados).
var projectAgentDirs = []string{".agents", ".agent", "_agents", "_agent"}

// builtinSkillDirs son carpetas de config/skills que no son skills de
// usuario: vienen con agy o son datos suyos.
var builtinSkillDirs = map[string]bool{
	"builtin": true, "mcp": true, "implicit": true, "plugin_data": true, "cache": true,
}

// validTriggers son los valores de `trigger` que agy acepta en una regla.
var validTriggers = map[string]bool{"always_on": true, "glob": true, "model_decision": true, "manual": true}

// extRoots son las carpetas donde agy guarda las extensiones de usuario.
type extRoots struct {
	gemini string // ~/.gemini
	config string // ~/.gemini/config
}

// extRoots deriva las carpetas de extensiones: Tool.ConfigDir si se
// inyectó; si no, la carpeta hermana "config" de la carpeta de datos.
func (t *Tool) extRoots(acc domain.Account) (extRoots, error) {
	if t.ConfigDir != "" {
		return extRoots{gemini: filepath.Dir(t.ConfigDir), config: t.ConfigDir}, nil
	}
	s, err := t.storeFor(acc)
	if err != nil {
		return extRoots{}, err
	}
	g := filepath.Dir(s.dir)
	return extRoots{gemini: g, config: filepath.Join(g, "config")}, nil
}

func (r extRoots) skillsDir() string { return filepath.Join(r.config, "skills") }
func (r extRoots) rulesDir() string  { return filepath.Join(r.config, "rules") }
func (r extRoots) agentsDir() string { return filepath.Join(r.config, "agents") }

// loosePath es una regla suelta (sin carpeta de reglas) y su ruta.
type loosePath struct {
	name string // nombre en el inventario
	path string
}

// looseRules son los archivos de instrucciones sueltos que agy lee.
func (r extRoots) looseRules() []loosePath {
	return []loosePath{
		{domain.ExtNameInstructions, filepath.Join(r.gemini, "GEMINI.md")},
		{"AGENTS.md", filepath.Join(r.gemini, "AGENTS.md")},
		{"config-GEMINI.md", filepath.Join(r.config, "GEMINI.md")},
		{"config-AGENTS.md", filepath.Join(r.config, "AGENTS.md")},
	}
}

// loosePathFor devuelve la ruta de la regla suelta que se llama name
// (GEMINI.md es el nombre antiguo de instructions).
func (r extRoots) loosePathFor(name string) (string, bool) {
	if domain.NormalizeExtName(name) == "gemini.md" {
		name = domain.ExtNameInstructions
	}
	for _, l := range r.looseRules() {
		if domain.NormalizeExtName(l.name) == domain.NormalizeExtName(name) {
			return l.path, true
		}
	}
	return "", false
}

// projectSkillDirs son las carpetas de skills de un proyecto, por orden.
func projectSkillDirs(project string) []string {
	out := make([]string, 0, len(projectAgentDirs))
	for _, a := range projectAgentDirs {
		out = append(out, filepath.Join(project, a, "skills"))
	}
	return out
}

// sharedWarning es el aviso de que la extensión no es de una cuenta.
func sharedWarning() domain.Warning {
	return domain.Warning{Code: domain.WarnShared,
		Text: "Extensión del perfil principal de agy, compartida con sus otras aplicaciones; las cuentas adicionales están aisladas."}
}
