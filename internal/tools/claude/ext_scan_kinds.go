package claude

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// commands lee <carpeta>/commands/**/*.md. La ruta forma parte del nombre:
// commands/a/b.md es "a/b" (el comando /a:b).
func (s *scanner) commands() []extItem {
	keep := func(rel string) bool { return s.wants(domain.ExtCommand, strings.TrimSuffix(rel, mdExt)) }
	var out []extItem
	for _, f := range s.walkMarkdown(s.base.commandsDir(), keep) {
		name := strings.TrimSuffix(f.rel, mdExt)
		if err := validExtName(domain.ExtCommand, name); err != nil {
			s.warn(domain.WarnNotIncluded, "se omite el command %q: %v", name, err)
			continue
		}
		e := s.base.newExt(domain.ExtCommand, name, f.path)
		files := singleFile(path.Base(f.rel), f.data)
		e.Hash, e.Size = extkit.HashTree(files), extkit.TreeSize(files)
		e.Description, e.RunsCode = s.docDescription(&e, f.data), extkit.RunsCode(files)
		out = append(out, extItem{ext: e, files: files})
	}
	return out
}

// docDescription lee la description y, si el encabezado está roto, lo anota
// en la fila.
func (s *scanner) docDescription(e *domain.Extension, data []byte) string {
	desc, err := extkit.Description(data)
	if err != nil {
		e.Warnings = append(e.Warnings, domain.Warning{Code: domain.WarnPartial,
			Text: fmt.Sprintf("el encabezado de %s no se pudo leer: %v", e.Name, err)})
	}
	return desc
}

// agents lee <carpeta>/agents/**/*.md. La identidad es el name del
// encabezado; sin name o sin description Claude lo ignora y aquí también.
func (s *scanner) agents() []extItem {
	var out []extItem
	seen := map[string]bool{}
	for _, f := range s.walkMarkdown(s.base.agentsDir(), nil) {
		it, ok := s.agent(f)
		if !ok || !s.wants(domain.ExtAgent, it.ext.Name) {
			continue
		}
		if seen[it.ext.Key] {
			s.warn(domain.WarnNotIncluded, "el agente %q está repetido en %s y se omite", it.ext.Name, f.rel)
			continue
		}
		seen[it.ext.Key] = true
		out = append(out, it)
	}
	return out
}

// agent interpreta un archivo de agents/.
func (s *scanner) agent(f mdFile) (extItem, bool) {
	fm, _, err := extkit.Parse(f.data)
	if err != nil {
		s.warn(domain.WarnNotIncluded, "se ignora el agente %s: %v", f.rel, err)
		return extItem{}, false
	}
	name, _ := fm.Get("name")
	desc, _ := fm.Get("description")
	if strings.TrimSpace(name) == "" || strings.TrimSpace(desc) == "" {
		s.warn(domain.WarnDiscarded, "se ignora el agente %s: le falta name o description", f.rel)
		return extItem{}, false
	}
	if err := extkit.ValidName(name); err != nil {
		s.warn(domain.WarnNotIncluded, "se ignora el agente %s: %v", f.rel, err)
		return extItem{}, false
	}
	e := s.base.newExt(domain.ExtAgent, name, f.path)
	files := singleFile(name+mdExt, f.data)
	e.Hash, e.Size = extkit.HashTree(files), extkit.TreeSize(files)
	e.Description, e.RunsCode = strings.TrimSpace(desc), extkit.RunsCode(files)
	if fm.Has("mcpServers") {
		e.HasSecrets = true
		e.Warnings = append(e.Warnings, domain.Warning{Code: domain.WarnSecrets,
			Text: fmt.Sprintf("el agente %q declara mcpServers: pueden llevar claves o ejecutar programas", name)})
	}
	return extItem{ext: e, files: files}, true
}

// rule lee <carpeta>/CLAUDE.md como la regla global (ExtNameInstructions). Los
// proyectos no tienen regla en la fase 1.
func (s *scanner) rule() []extItem {
	if s.base.scope != domain.ScopeAccount || !s.wants(domain.ExtRule, domain.ExtNameInstructions) {
		return nil
	}
	p := s.base.ruleFile()
	if _, err := os.Lstat(p); err != nil {
		return nil
	}
	root, err := filepath.EvalSymlinks(s.base.ruleDir)
	if err != nil {
		return nil
	}
	data, ok := s.readDoc(root, p, ruleFileName)
	if !ok {
		return nil
	}
	e := s.base.newExt(domain.ExtRule, domain.ExtNameInstructions, p)
	e.Description = "instrucciones globales de Claude Code (" + ruleFileName + ")"
	files := singleFile(domain.ExtInstructionsFile, data)
	e.Hash, e.Size = extkit.HashTree(files), extkit.TreeSize(files)
	return []extItem{{ext: e, files: files}}
}
