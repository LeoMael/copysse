package codex

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// promptObsolete es el aviso de los prompts personalizados de Codex.
const promptObsolete = "Los prompts personalizados están obsoletos en Codex: la herramienta recomienda usar skills"

// promptName devuelve el nombre de un prompt (el del archivo sin .md). ok=false
// si no es un .md visible.
func promptName(file string) (string, bool) {
	if strings.HasPrefix(file, ".") || !strings.EqualFold(filepath.Ext(file), promptExt) {
		return "", false
	}
	return strings.TrimSuffix(file, filepath.Ext(file)), true
}

// scanPrompts lee los prompts de $CODEX_HOME/prompts (solo el primer nivel).
// Omite con aviso los ilegibles o de nombre no válido.
func scanPrompts(acc domain.Account) ([]loadedExt, []domain.Warning, error) {
	dir := promptsDir(acc)
	ents, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("leer %s: %w", dir, err)
	}
	var out []loadedExt
	var warns []domain.Warning
	seen := map[string]bool{}
	for _, e := range ents {
		name, ok := promptName(e.Name())
		if !ok || e.IsDir() {
			continue
		}
		l, w, ok := readPrompt(acc, dir, e.Name(), name)
		warns = append(warns, w...)
		if !ok || seen[l.ext.Key] {
			continue
		}
		seen[l.ext.Key] = true
		out = append(out, l)
	}
	return out, warns, nil
}

// readPrompt lee un prompt y arma su fila. ok=false si se omite.
func readPrompt(acc domain.Account, dir, file, name string) (loadedExt, []domain.Warning, bool) {
	if err := extkit.ValidName(name); err != nil {
		return loadedExt{}, []domain.Warning{warning(domain.WarnPartial, "el prompt %q se omite: %v", file, err)}, false
	}
	data, err := readInside(dir, file)
	if err != nil {
		return loadedExt{}, []domain.Warning{warning(domain.WarnPartial, "no se pudo leer el prompt %q y se omite: %v", file, err)}, false
	}
	pf := domain.PayloadFile{Path: name + promptExt, Mode: 0o644, Data: data}
	ext := fileExt(acc, domain.ExtCommand, name, filepath.Join(dir, file), []domain.PayloadFile{pf})
	ext.Warnings = []domain.Warning{warning(domain.WarnGeneric, "%s", promptObsolete)}
	var warns []domain.Warning
	fm, _, err := extkit.Parse(data)
	if err != nil {
		warns = append(warns, warning(domain.WarnPartial, "el prompt %q tiene un frontmatter no válido: %v", file, err))
	} else {
		desc, _ := fm.Get("description")
		ext.Description = collapse(desc)
	}
	return loadedExt{ext: ext, files: []domain.PayloadFile{pf}}, warns, true
}

// fileExt arma la fila de una extensión de archivo suelto de la cuenta.
func fileExt(acc domain.Account, kind domain.ExtKind, name, path string, files []domain.PayloadFile) domain.Extension {
	return domain.Extension{
		Tool: domain.ToolCodex, Account: acc.Name, Kind: kind, Name: name, Key: domain.ExtKey(kind, name),
		Origin: domain.OriginUser, Scope: domain.ScopeAccount, Hash: extkit.HashTree(files), Size: extkit.TreeSize(files), Path: path,
		Transfer: domain.TransferFiles, RunsCode: kind != domain.ExtRule && extkit.RunsCode(files),
	}
}

// scanRules lee AGENTS.md (la regla global, ExtNameInstructions) y, si no
// está vacío, AGENTS.override.md (ruleOverrideName).
func scanRules(acc domain.Account) ([]loadedExt, []domain.Warning) {
	var out []loadedExt
	var warns []domain.Warning
	for _, file := range []string{ruleFile, ruleOverrideFile} {
		data, err := readInside(acc.Home, file)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			warns = append(warns, warning(domain.WarnPartial, "no se pudo leer %s y se omite: %v", file, err))
			continue
		}
		if file == ruleOverrideFile && len(bytes.TrimSpace(data)) == 0 {
			continue
		}
		out = append(out, ruleExt(acc, file, data))
	}
	return out, warns
}

// ruleExt arma la fila y la carga de una regla de la cuenta.
func ruleExt(acc domain.Account, file string, data []byte) loadedExt {
	name, canon := domain.ExtNameInstructions, domain.ExtInstructionsFile
	if file == ruleOverrideFile {
		name, canon = ruleOverrideName, ruleOverrideName+".md"
	}
	pf := domain.PayloadFile{Path: canon, Mode: 0o644, Data: data}
	ext := fileExt(acc, domain.ExtRule, name, filepath.Join(acc.Home, file), []domain.PayloadFile{pf})
	ext.Description = "instrucciones globales de Codex para esta cuenta (" + file + ")"
	if file == ruleOverrideFile {
		ext.Description = "instrucciones que Codex usa en lugar de " + ruleFile + " (" + file + ")"
		ext.Warnings = []domain.Warning{warning(domain.WarnDiscarded,
			"%s tiene prioridad sobre %s: mientras exista y no esté vacío, Codex ignora %s", file, ruleFile, ruleFile)}
	}
	return loadedExt{ext: ext, files: []domain.PayloadFile{pf}}
}
