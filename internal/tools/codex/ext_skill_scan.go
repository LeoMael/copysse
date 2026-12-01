package codex

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extfs"
	"copysse/internal/infra/extkit"
)

// loadedExt es una extensión con los archivos leídos y los avisos de leerla.
type loadedExt struct {
	ext   domain.Extension
	files []domain.PayloadFile
	warns []domain.Warning
}

// skillHead es lo que se sabe de una skill con solo leer su SKILL.md.
type skillHead struct {
	dir  string // carpeta de la skill (sin resolver enlaces)
	base string // nombre de la carpeta
	name string // identidad: el name del frontmatter
	desc string
}

// skillHeads lee el SKILL.md de cada subcarpeta de root, en orden. Omite las
// carpetas ocultas (.system y similares), las que no tienen SKILL.md y las
// de frontmatter o nombre no válidos (con aviso). Si dos carpetas tienen el
// mismo name gana la primera. Una carpeta root que no existe no es un error.
func skillHeads(root string) ([]skillHead, []domain.Warning, error) {
	ents, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("leer %s: %w", root, err)
	}
	var heads []skillHead
	var warns []domain.Warning
	seen := map[string]string{}
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), ".") || !isDirEntry(root, e) {
			continue
		}
		h, w, ok := readHead(root, e.Name())
		warns = append(warns, w...)
		if !ok {
			continue
		}
		key := domain.ExtKey(domain.ExtSkill, h.name)
		if first, dup := seen[key]; dup {
			warns = append(warns, warning(domain.WarnPartial, "la skill %q de la carpeta %q repite el nombre de la carpeta %q y se omite", h.name, h.base, first))
			continue
		}
		seen[key] = h.base
		heads = append(heads, h)
	}
	return heads, warns, nil
}

// readHead lee la cabecera de la skill de la carpeta base de root. ok=false
// si no es una skill utilizable.
func readHead(root, base string) (skillHead, []domain.Warning, bool) {
	dir := filepath.Join(root, base)
	data, err := readInside(dir, skillFile)
	if errors.Is(err, fs.ErrNotExist) {
		return skillHead{}, nil, false
	}
	if err != nil {
		return skillHead{}, []domain.Warning{warning(domain.WarnPartial, "no se pudo leer el SKILL.md de %q y se omite: %v", base, err)}, false
	}
	fm, _, err := extkit.Parse(data)
	if err != nil {
		return skillHead{}, []domain.Warning{warning(domain.WarnPartial, "el SKILL.md de %q tiene un frontmatter no válido y se omite: %v", base, err)}, false
	}
	name, warns := headName(fm, base)
	if err := extkit.ValidName(name); err != nil {
		return skillHead{}, append(warns, warning(domain.WarnPartial, "la skill de la carpeta %q se omite: %v", base, err)), false
	}
	desc, _ := fm.Get("description")
	return skillHead{dir: dir, base: base, name: name, desc: collapse(desc)}, warns, true
}

// headName es el name del frontmatter o, si falta, el de la carpeta (con aviso).
func headName(fm *extkit.Frontmatter, base string) (string, []domain.Warning) {
	if name, ok := fm.Get("name"); ok && strings.TrimSpace(name) != "" {
		return name, nil
	}
	return base, []domain.Warning{warning(domain.WarnDiscarded, "el SKILL.md de %q no tiene name: se usa el nombre de la carpeta (Codex no cargará la skill)", base)}
}

// loadSkill lee los archivos de la skill y arma su fila del inventario.
func (r skillRoot) loadSkill(h skillHead) (loadedExt, error) {
	files, warns, err := extfs.ReadTree(h.dir, extfs.Limits{})
	if err != nil {
		return loadedExt{}, fmt.Errorf("leer la skill %q: %w", h.name, err)
	}
	ext := domain.Extension{
		Tool: domain.ToolCodex, Account: r.account, Kind: domain.ExtSkill, Name: h.name,
		Key: domain.ExtKey(domain.ExtSkill, h.name), Origin: r.origin, Scope: r.scope, Project: r.project,
		Hash: extkit.HashTree(files), Size: extkit.TreeSize(files), Description: h.desc, Path: h.dir,
		Transfer: domain.TransferFiles, RunsCode: extkit.RunsCode(files), Plugin: extkit.IsPlugin(files),
	}
	if r.scope == domain.ScopeMachine {
		ext.Warnings = append(ext.Warnings, warning(domain.WarnShared,
			"la skill %q está en ~/.agents/skills: la comparten todas las cuentas de Codex de este equipo", h.name))
	}
	return loadedExt{ext: ext, files: files, warns: prefixWarnings(h.name, warns)}, nil
}

// prefixWarnings antepone el nombre de la extensión a los avisos de leerla.
func prefixWarnings(name string, ws []domain.Warning) []domain.Warning {
	out := make([]domain.Warning, len(ws))
	for i, w := range ws {
		out[i] = domain.Warning{Code: w.Code, Text: name + ": " + w.Text}
	}
	return out
}
