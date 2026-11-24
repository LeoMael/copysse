package codex

import (
	"fmt"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// codexSkillKeys son las claves del SKILL.md que Codex usa. Cualquier otra
// (allowed-tools, model, context… de Claude) se conserva en el archivo pero
// Codex la ignora.
var codexSkillKeys = map[string]bool{
	"name": true, "description": true, "license": true, "metadata": true, "compatibility": true,
}

// planSkill planifica la instalación de una skill.
func (pl *extPlanner) planSkill(p domain.ExtPayload) error {
	name := p.Ext.Name
	if pl.skipNamespaced(p) {
		return nil
	}
	if err := checkInstallName(name); err != nil {
		return fmt.Errorf("instalar la skill: %w", err)
	}
	files, err := cleanFiles(name, p.Files)
	if err != nil {
		return err
	}
	root, err := pl.skillRootFor()
	if err != nil {
		return err
	}
	final, warns, reason := translateSkill(p, files)
	if reason != "" {
		pl.skip(p, reason)
		return nil
	}
	dir, err := skillDestDir(root, name)
	if err != nil {
		return err
	}
	if !pl.claim("skill|" + root.dir + "|" + domain.ExtKey(domain.ExtSkill, name)) {
		pl.skip(p, "otra skill del mismo lote ya se instala con este nombre")
		return nil
	}
	pl.installTree(treeTarget{p: p, dir: dir, files: final})
	if pl.lastInstalls() {
		pl.plan.Warnings = append(pl.plan.Warnings, warns...)
		pl.common(p)
		pl.skillNotes(root)
	}
	return nil
}

// skillRootFor elige dónde se instalan las skills: la cuenta por defecto,
// ~/.agents/skills con la opción codex-agents-dir (o alcance machine) y el
// proyecto con alcance project.
func (pl *extPlanner) skillRootFor() (skillRoot, error) {
	switch {
	case pl.req.Scope == domain.ScopeProject:
		if pl.req.Project == "" {
			return skillRoot{}, fmt.Errorf("falta la carpeta del proyecto para instalar la skill con alcance de proyecto")
		}
		return projectSkills(pl.req.Project)
	case pl.req.Scope == domain.ScopeMachine || pl.req.Options[app.OptCodexAgentsDir]:
		return pl.t.machineSkills()
	}
	return accountSkills(pl.acc), nil
}

// skillNotes da los avisos generales del destino de las skills (una vez).
func (pl *extPlanner) skillNotes(root skillRoot) {
	switch root.scope {
	case domain.ScopeAccount:
		pl.note("skills-legacy", "las skills van a la carpeta skills de la cuenta de Codex: Codex la da por obsoleta pero la sigue leyendo, y así cada cuenta queda aparte")
	case domain.ScopeMachine:
		pl.noteAs(domain.WarnShared, "skills-shared", "las skills de ~/.agents/skills las comparten todas las cuentas de Codex de este equipo, no solo esta")
	}
}

// skillDestDir es la carpeta de la skill en root: la de la skill que ya
// tiene ese nombre (aunque la carpeta se llame distinto) o <root>/<name>.
func skillDestDir(root skillRoot, name string) (string, error) {
	heads, _, err := skillHeads(root.dir)
	if err != nil {
		return "", err
	}
	key := domain.ExtKey(domain.ExtSkill, name)
	for _, h := range heads {
		if domain.ExtKey(domain.ExtSkill, h.name) == key {
			return h.dir, nil
		}
	}
	return filepath.Join(root.dir, name), nil
}

// translateSkill prepara los archivos de la skill para Codex: pone el name
// que falte en el SKILL.md y avisa de lo que Codex no usa. Si la carpeta no
// es una skill devuelve el motivo. No modifica p.
func translateSkill(p domain.ExtPayload, files []domain.PayloadFile) ([]domain.PayloadFile, []domain.Warning, string) {
	i := extkit.FileIndex(files, skillFile)
	if i < 0 {
		return nil, nil, "la carpeta no tiene SKILL.md"
	}
	fm, body, err := extkit.Parse(files[i].Data)
	if err != nil {
		return files, []domain.Warning{warning(domain.WarnDiscarded,
			"%s: el SKILL.md tiene un frontmatter no válido (%v): Codex no cargará la skill", p.Ext.Name, err)}, ""
	}
	out := append([]domain.PayloadFile(nil), files...)
	var warns []domain.Warning
	if name, _ := fm.Get("name"); strings.TrimSpace(name) == "" {
		fm.Set("name", p.Ext.Name)
		if data, err := extkit.Render(fm, body); err == nil {
			out[i].Data = data
			warns = append(warns, warning(domain.WarnGeneric, "%s: el SKILL.md no tenía name y se le ha puesto (Codex lo exige)", p.Ext.Name))
		}
	}
	return out, append(warns, skillFrontWarnings(p, fm)...), ""
}

// skillFrontWarnings avisa de la descripción que falta y de las claves que
// Codex ignora. Entre cuentas de Codex no hay claves ajenas que avisar.
func skillFrontWarnings(p domain.ExtPayload, fm *extkit.Frontmatter) []domain.Warning {
	var warns []domain.Warning
	if d, _ := fm.Get("description"); strings.TrimSpace(d) == "" {
		warns = append(warns, warning(domain.WarnDiscarded, "%s: el SKILL.md no tiene description y Codex no cargará la skill", p.Ext.Name))
	}
	if p.Ext.Tool == domain.ToolCodex {
		return warns
	}
	if foreign := extkit.UnknownKeys(fm, codexSkillKeys); len(foreign) > 0 {
		warns = append(warns, warning(domain.WarnLossy,
			"%s: Codex ignora las claves %s del SKILL.md (se conservan en el archivo)", p.Ext.Name, strings.Join(foreign, ", ")))
	}
	return warns
}
