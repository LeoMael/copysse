package codex

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// codexPromptKeys son las claves del frontmatter de un prompt de Codex.
var codexPromptKeys = map[string]bool{"description": true, "argument-hint": true}

// namedPlaceholder reconoce $NOMBRE (en Codex se rellena con NOMBRE=valor).
var namedPlaceholder = regexp.MustCompile(`\$([A-Z_][A-Z0-9_]*)`)

// planCommand planifica un command (de Claude) como prompt de Codex.
func (pl *extPlanner) planCommand(p domain.ExtPayload) error {
	name := p.Ext.Name
	if pl.skipNamespaced(p) {
		return nil
	}
	if err := checkInstallName(name); err != nil {
		return fmt.Errorf("instalar el command: %w", err)
	}
	files, err := cleanFiles(name, p.Files)
	if err != nil {
		return err
	}
	if pl.req.Scope == domain.ScopeMachine || pl.req.Scope == domain.ScopeProject {
		pl.skip(p, "los prompts de Codex solo existen en la cuenta")
		return nil
	}
	file, reason := singleFile(files)
	if reason != "" {
		pl.skip(p, reason)
		return nil
	}
	if !pl.claim("prompt|" + domain.ExtKey(domain.ExtCommand, name)) {
		pl.skip(p, "otro command del mismo lote ya se instala con este nombre")
		return nil
	}
	data, warns := translatePrompt(p, file.Data)
	pl.installFile(fileTarget{p: p, dst: promptDest(pl.acc, name), data: data},
		"ya existe con otro contenido: se conserva (usa reemplazar para sustituirlo con respaldo)")
	if pl.lastInstalls() {
		pl.plan.Warnings = append(pl.plan.Warnings, warns...)
		pl.common(p)
		pl.note("prompts-obsolete", "%s", promptObsolete)
	}
	return nil
}

// isNamespaced indica si el nombre de un command es de subcarpeta (a/b o
// a:b): dos o más segmentos válidos. Un nombre con segmentos vacíos o que
// sale de la carpeta no es un namespace sino un nombre hostil.
func isNamespaced(name string) bool {
	segs := strings.Split(strings.ReplaceAll(name, ":", "/"), "/")
	if len(segs) < 2 {
		return false
	}
	for _, s := range segs {
		if checkInstallName(s) != nil {
			return false
		}
	}
	return true
}

// promptDest es el archivo del prompt: el que ya tiene ese nombre (aunque
// cambien las mayúsculas) o <prompts>/<name>.md.
func promptDest(acc domain.Account, name string) string {
	dir := promptsDir(acc)
	if ents, err := os.ReadDir(dir); err == nil {
		key := domain.ExtKey(domain.ExtCommand, name)
		for _, e := range ents {
			if n, ok := promptName(e.Name()); ok && domain.ExtKey(domain.ExtCommand, n) == key {
				return filepath.Join(dir, e.Name())
			}
		}
	}
	return filepath.Join(dir, name+promptExt)
}

// translatePrompt adapta el command de otra herramienta al prompt de Codex:
// conserva description y argument-hint, quita el resto del frontmatter
// (allowed-tools, model…) y avisa de lo que se pierde. Entre cuentas de
// Codex se copia tal cual.
func translatePrompt(p domain.ExtPayload, data []byte) ([]byte, []domain.Warning) {
	if p.Ext.Tool == domain.ToolCodex {
		return data, nil
	}
	fm, body, err := extkit.Parse(data)
	if err != nil {
		return data, []domain.Warning{warning(domain.WarnLossy, "%s: el frontmatter no es válido (%v) y se copia sin cambios", p.Ext.Name, err)}
	}
	var warns []domain.Warning
	if dropped := dropForeignKeys(fm); len(dropped) > 0 {
		if out, err := extkit.Render(fm, body); err == nil {
			data = out
			warns = append(warns, warning(domain.WarnLossy,
				"%s: Codex no tiene %s y se quitan del prompt", p.Ext.Name, strings.Join(dropped, ", ")))
		}
	}
	return data, append(warns, promptBodyWarnings(p.Ext.Name, body)...)
}

// dropForeignKeys quita del frontmatter las claves que un prompt de Codex
// no tiene y devuelve cuáles eran.
func dropForeignKeys(fm *extkit.Frontmatter) []string {
	var dropped []string
	for _, k := range fm.Keys() {
		if !codexPromptKeys[k] {
			dropped = append(dropped, k)
			fm.Delete(k)
		}
	}
	return dropped
}

// promptBodyWarnings avisa de lo del cuerpo que Codex entiende distinto:
// $NOMBRE se rellena con NOMBRE=valor, $$ es un $ literal y !`comando` de
// Claude no se ejecuta.
func promptBodyWarnings(name string, body []byte) []domain.Warning {
	var warns []domain.Warning
	if strings.Contains(string(body), "$$") || hasNamedPlaceholder(body) {
		warns = append(warns, warning(domain.WarnLossy,
			"%s: en Codex $NOMBRE se rellena con NOMBRE=valor al invocar el prompt y $$ es un $ literal: revisa el cuerpo", name))
	}
	if strings.Contains(string(body), "!`") {
		warns = append(warns, warning(domain.WarnLossy, "%s: Codex no ejecuta los comandos !`…` del cuerpo", name))
	}
	return warns
}

// hasNamedPlaceholder indica si el cuerpo usa algún $NOMBRE que no sea $ARGUMENTS.
func hasNamedPlaceholder(body []byte) bool {
	for _, m := range namedPlaceholder.FindAllSubmatch(body, -1) {
		if string(m[1]) != "ARGUMENTS" {
			return true
		}
	}
	return false
}

// skipNamespaced anota como no admitida una extensión con namespace (a/b,
// a:b): Codex no tiene subcarpetas de prompts ni de skills y aplanar el
// nombre cambiaría su identidad.
func (pl *extPlanner) skipNamespaced(p domain.ExtPayload) bool {
	if !isNamespaced(p.Ext.Name) {
		return false
	}
	pl.skip(p, "el nombre tiene un namespace (subcarpeta) y Codex no tiene equivalente: no se aplana el nombre")
	return true
}
