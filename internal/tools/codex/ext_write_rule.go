package codex

import (
	"bytes"
	"fmt"
	"path/filepath"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// ruleTarget es el archivo de Codex que corresponde a una regla: las
// instrucciones globales (cualquier nombre de IsInstructionsName) van a
// AGENTS.md y la de prioridad a AGENTS.override.md. Cualquier otra regla no
// tiene archivo en Codex ("" y el motivo).
func ruleTarget(p domain.ExtPayload) (file, reason string) {
	name := p.Ext.Name
	switch {
	case extkit.IsGlobalRule(p):
		return ruleFile, ""
	case name == ruleOverrideName || domain.NormalizeExtName(name) == domain.NormalizeExtName(ruleOverrideFile):
		return ruleOverrideFile, ""
	}
	return "", fmt.Sprintf("esta herramienta solo admite una regla global (%s) y %q no son esas instrucciones; pásala a mano o usa rules/…", ruleFile, name)
}

// planRule planifica una regla: las instrucciones globales (instructions, o
// CLAUDE.md, GEMINI.md… de paquetes antiguos) como el AGENTS.md de la cuenta,
// o AGENTS.override.md si así se llama. Solo se escribe si no existe o con
// Replace (que lo respalda): es un archivo personal que nadie quiere pisar
// sin querer.
func (pl *extPlanner) planRule(p domain.ExtPayload) error {
	if err := extkit.ValidName(p.Ext.Name); err != nil {
		return fmt.Errorf("instalar la regla: %w", err)
	}
	files, err := cleanFiles(p.Ext.Name, p.Files)
	if err != nil {
		return err
	}
	if pl.req.Scope == domain.ScopeMachine || pl.req.Scope == domain.ScopeProject {
		pl.skip(p, "las instrucciones de Codex de la cuenta solo existen en la cuenta")
		return nil
	}
	file, reason := singleFile(files)
	if reason != "" {
		pl.skip(p, reason)
		return nil
	}
	target, reason := ruleTarget(p)
	if reason != "" {
		pl.skip(p, reason)
		return nil
	}
	if !pl.claim("rule|" + target) {
		pl.skip(p, "otra regla del mismo lote ya se instala en "+target)
		return nil
	}
	pl.installFile(fileTarget{p: p, dst: filepath.Join(pl.acc.Home, target), data: file.Data},
		target+" ya existe con otro contenido: se conserva (usa reemplazar para sustituirlo con respaldo)")
	if pl.lastInstalls() {
		pl.ruleWarnings(p, target, file.Data)
	}
	return nil
}

// ruleWarnings avisa de los límites de AGENTS.md y de lo que lo tapa.
func (pl *extPlanner) ruleWarnings(p domain.ExtPayload, target string, data []byte) {
	pl.common(p)
	if len(data) > maxRuleBytes {
		pl.warn(domain.WarnLossy, "%s pasa de %d KiB y Codex solo lee los primeros %d KiB", target, maxRuleBytes>>10, maxRuleBytes>>10)
	}
	if target != ruleFile {
		return
	}
	if over, err := readInside(pl.acc.Home, ruleOverrideFile); err == nil && len(bytes.TrimSpace(over)) > 0 {
		pl.warn(domain.WarnDiscarded, "%s existe y tiene prioridad: Codex no usará el AGENTS.md que se instale", ruleOverrideFile)
	}
}
