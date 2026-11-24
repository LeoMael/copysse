package agy

// Avisos de lo que se pierde al traer una extensión de otra herramienta.
// Solo avisan: el contenido se conserva tal cual (docs/EXTENSIONES.md §5.1).

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// foreignSkillKeys son claves de frontmatter propias de Claude y Codex que
// agy ignora.
var foreignSkillKeys = []string{
	"allowed-tools", "model", "context", "agent", "argument-hint", "arguments",
	"disable-model-invocation", "user-invocable", "hooks", "effort", "paths", "shell", "when_to_use",
}

// foreignRuleKeys son claves de frontmatter de reglas de otra herramienta.
var foreignRuleKeys = []string{"paths"}

// maxScanBytes es lo que se mira de cada archivo buscando rutas del origen.
const maxScanBytes = 512 << 10

var (
	// sourcePathRe reconoce rutas y variables de otra herramienta que agy no
	// resuelve.
	sourcePathRe = regexp.MustCompile(`\.claude\b|\.codex\b|CLAUDE_PLUGIN_ROOT|CLAUDE_SKILL_DIR|CLAUDE_CONFIG_DIR|CODEX_HOME`)
	// argsRe reconoce los marcadores de argumentos de un command.
	argsRe = regexp.MustCompile(`\$ARGUMENTS|\$\{ARGUMENTS\}|\$[1-9]\b|\$@`)
	// shellInjectRe reconoce la inyección de salida de comandos de Claude.
	shellInjectRe = regexp.MustCompile("(^|\\s)!`")
)

// lossy construye un aviso WarnLossy.
func lossy(format string, args ...any) domain.Warning {
	return domain.Warning{Code: domain.WarnLossy, Text: fmt.Sprintf(format, args...)}
}

// overrideWarning avisa de lo que pierden las instrucciones de prioridad de
// Codex (AGENTS.override.md) al pasar a agy.
func overrideWarning(label string) domain.Warning {
	return lossy("%s: en Codex sustituye a AGENTS.md (tiene prioridad sobre él); en agy no existe esa prioridad: "+
		"se instala como una regla más (trigger always_on en rules/) que se suma a GEMINI.md y no lo sustituye", label)
}

// foreignKeyWarnings avisa de las claves de fm que agy no tiene.
func foreignKeyWarnings(label string, fm *extkit.Frontmatter, known []string) []domain.Warning {
	var found []string
	for _, k := range fm.Keys() {
		for _, f := range known {
			if k == f {
				found = append(found, k)
			}
		}
	}
	if len(found) == 0 {
		return nil
	}
	return []domain.Warning{lossy(
		"%s: las claves %s no existen en agy; se conservan en el archivo pero agy las ignora", label, strings.Join(found, ", "))}
}

// sourcePathWarnings avisa de rutas del origen (~/.claude/…,
// ${CLAUDE_PLUGIN_ROOT}…) dentro de los archivos de texto: no se reescriben.
func sourcePathWarnings(label string, files []domain.PayloadFile) []domain.Warning {
	var tokens []string
	var where []string
	seen := map[string]bool{}
	for _, f := range files {
		if len(f.Data) > maxScanBytes || !utf8.Valid(f.Data) {
			continue
		}
		hits := sourcePathRe.FindAllString(string(f.Data), -1)
		if len(hits) > 0 {
			where = append(where, f.Path)
		}
		for _, h := range hits {
			if !seen[h] {
				seen[h] = true
				tokens = append(tokens, h)
			}
		}
	}
	if len(tokens) == 0 {
		return nil
	}
	return []domain.Warning{lossy(
		"%s: menciona rutas o variables de la herramienta de origen (%s) en %s; no se reescriben y en agy no existen",
		label, strings.Join(tokens, ", "), strings.Join(where, ", "))}
}

// openAIWarnings avisa de agents/openai.yaml (metadatos de Codex).
func openAIWarnings(label string, files []domain.PayloadFile) []domain.Warning {
	if _, ok := extkit.FindFile(files, "agents/openai.yaml"); !ok {
		return nil
	}
	return []domain.Warning{lossy("%s: agents/openai.yaml es de Codex; se copia pero agy lo ignora", label)}
}

// commandWarnings avisa de lo que un command pierde al ser skill.
func commandWarnings(label string, body []byte) []domain.Warning {
	var out []domain.Warning
	if m := argsRe.FindAllString(string(body), -1); len(m) > 0 {
		out = append(out, lossy(
			"%s: usa argumentos (%s) y una skill de agy no los sustituye: quedan como texto literal en las instrucciones",
			label, strings.Join(uniq(m), ", ")))
	}
	if shellInjectRe.Match(body) {
		out = append(out, lossy(
			"%s: usa !`comando` para insertar la salida de un comando y agy no lo ejecuta: queda como texto", label))
	}
	return out
}

// uniq quita repetidos conservando el orden.
func uniq(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
