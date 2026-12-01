package agy

// Leer una extensión de disco en forma canónica: la misma ruta alimenta el
// catálogo (fila + hash) y el lector (fila + archivos), así que el hash de
// la fila siempre es el de los archivos que se leen.

import (
	"fmt"
	"path/filepath"

	"copysse/internal/domain"
	"copysse/internal/infra/extfs"
	"copysse/internal/infra/extkit"
	"copysse/internal/infra/text"
)

// row es la fila base de una extensión de agy: siempre del equipo (o del
// proyecto), nunca de una cuenta.
func (e extEntry) row() domain.Extension {
	scope := domain.ScopeMachine
	if e.origin == domain.OriginProject {
		scope = domain.ScopeProject
	}
	return domain.Extension{
		Tool: domain.ToolAgy, Kind: e.kind, Name: e.name, Key: e.key(),
		Origin: e.origin, Scope: scope, Project: e.project, Path: e.path,
		Transfer: domain.TransferFiles, Warnings: []domain.Warning{sharedWarning()},
	}
}

// loadEntry lee la extensión y devuelve su carga canónica y los avisos
// no fatales de la lectura.
func loadEntry(e extEntry) (domain.ExtPayload, []domain.Warning, error) {
	if e.kind == domain.ExtSkill {
		return loadSkill(e)
	}
	return loadMarkdown(e)
}

func loadSkill(e extEntry) (domain.ExtPayload, []domain.Warning, error) {
	files, warns, err := extfs.ReadTree(e.path, extfs.Limits{})
	if err != nil {
		return domain.ExtPayload{}, nil, fmt.Errorf("leer la skill %q de agy: %w", e.name, err)
	}
	row := e.row()
	desc, problems := checkSkill(e.name, files)
	row.Hash, row.Size = extkit.HashTree(files), extkit.TreeSize(files)
	row.Description = text.Sanitize(desc)
	row.RunsCode, row.Plugin = extkit.RunsCode(files), extkit.IsPlugin(files)
	row.Warnings = append(row.Warnings, discardWarnings(fmt.Sprintf("la skill %q", e.name), problems)...)
	return domain.ExtPayload{Ext: row, Files: files}, warns, nil
}

// loadMarkdown lee una regla o un agente: un solo archivo .md.
func loadMarkdown(e extEntry) (domain.ExtPayload, []domain.Warning, error) {
	data, mode, err := extfs.ReadLimitedMode(e.path, maxMarkdownBytes)
	if err != nil {
		return domain.ExtPayload{}, nil, fmt.Errorf("leer %q de agy: %w", e.name, err)
	}
	file := domain.PayloadFile{Path: filepath.Base(e.path), Mode: uint32(mode), Data: data}
	if e.isInstructions() {
		file.Path = domain.ExtInstructionsFile
	}
	row := e.row()
	row.Hash, row.Size = extkit.HashTree([]domain.PayloadFile{file}), int64(len(data))
	label := fmt.Sprintf("la %s %q", kindLabel(e.kind), e.name)
	switch {
	case e.kind == domain.ExtRule && filepath.Base(filepath.Dir(e.path)) == "rules":
		desc, problems := checkRule(data)
		row.Description = text.Sanitize(desc)
		row.Warnings = append(row.Warnings, discardWarnings(label, problems)...)
	case e.isInstructions():
		row.Description = "instrucciones globales de agy (" + filepath.Base(e.path) + ")"
	case e.kind == domain.ExtAgent:
		row.RunsCode = extkit.RunsCode([]domain.PayloadFile{file})
		row.Description = text.Sanitize(frontDescription(data))
	}
	if e.kind == domain.ExtRule {
		row.Warnings = append(row.Warnings, sizeWarning(label, len(data))...)
	}
	return domain.ExtPayload{Ext: row, Files: []domain.PayloadFile{file}}, nil, nil
}

// kindLabel es el nombre de un tipo para los mensajes.
func kindLabel(k domain.ExtKind) string {
	switch k {
	case domain.ExtSkill:
		return "skill"
	case domain.ExtRule:
		return "regla"
	case domain.ExtAgent:
		return "agente"
	case domain.ExtCommand:
		return "command"
	}
	return string(k)
}

// frontDescription devuelve la description del frontmatter ("" si no hay o
// no es válido).
func frontDescription(data []byte) string {
	d, _ := extkit.Description(data)
	return d
}
