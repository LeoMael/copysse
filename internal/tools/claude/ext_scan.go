package claude

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"copysse/internal/domain"
	"copysse/internal/infra/extfs"
	"copysse/internal/infra/extkit"
)

// extItem es una extensión leída: su fila del inventario y su contenido
// canónico.
type extItem struct {
	ext   domain.Extension
	files []domain.PayloadFile
}

func (it extItem) payload() domain.ExtPayload {
	return domain.ExtPayload{Ext: it.ext, Files: it.files}
}

// scanner lee las extensiones de una carpeta (extBase) sin escribir nada. No
// recorre el disco buscando archivos: mira solo las rutas de cada tipo.
type scanner struct {
	base extBase
	// want filtra por clave antes de leer el contenido (nil = todas).
	want func(key string) bool
	// warns son los avisos de lo que se omitió al leer.
	warns []domain.Warning
}

func (s *scanner) wants(kind domain.ExtKind, name string) bool {
	return s.want == nil || s.want(domain.ExtKey(kind, name))
}

func (s *scanner) warn(code, format string, args ...any) {
	s.warns = append(s.warns, domain.Warning{Code: code, Text: fmt.Sprintf(format, args...)})
}

// scanKind lee las extensiones de un tipo.
func (s *scanner) scanKind(kind domain.ExtKind) []extItem {
	switch kind {
	case domain.ExtSkill:
		return s.skills()
	case domain.ExtCommand:
		return s.commands()
	case domain.ExtAgent:
		return s.agents()
	case domain.ExtRule:
		return s.rule()
	}
	return nil
}

// readDirOpt lista una carpeta; si no existe devuelve nada y sin aviso.
func (s *scanner) readDirOpt(dir string) []os.DirEntry {
	ents, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		s.warn(domain.WarnPartial, "no pude leer %s: %v", dir, err)
	}
	return ents
}

// skills lee <carpeta>/skills/<n>/ de una en una. Excluye synced (caché de
// claude.ai) y .trash (su papelera).
func (s *scanner) skills() []extItem {
	root := s.base.skillsDir()
	var out []extItem
	for _, e := range s.readDirOpt(root) {
		name := e.Name()
		if name == syncedDirName || name == trashDirName || extkit.IsEphemeral(name) {
			continue
		}
		if fi, err := os.Stat(filepath.Join(root, name)); err != nil || !fi.IsDir() {
			continue
		}
		if err := extkit.ValidName(name); err != nil {
			s.warn(domain.WarnNotIncluded, "se omite la skill %q: %v", name, err)
			continue
		}
		if !s.wants(domain.ExtSkill, name) {
			continue
		}
		if it, ok := s.skill(filepath.Join(root, name), name); ok {
			out = append(out, it)
		}
	}
	return out
}

// skill lee la carpeta de una skill.
func (s *scanner) skill(dir, name string) (extItem, bool) {
	files, treeWarns, err := extfs.ReadTree(dir, extfs.Limits{})
	if err != nil {
		s.warn(domain.WarnNotIncluded, "se omite la skill %q: %v", name, err)
		return extItem{}, false
	}
	md, ok := extkit.FindFile(files, skillFileName)
	if !ok {
		s.warn(domain.WarnNotIncluded, "se omite la carpeta %q: no tiene %s", name, skillFileName)
		return extItem{}, false
	}
	e := s.base.newExt(domain.ExtSkill, name, dir)
	e.Hash, e.Size = extkit.HashTree(files), extkit.TreeSize(files)
	e.RunsCode, e.Plugin = extkit.RunsCode(files), extkit.IsPlugin(files)
	e.Warnings = append(e.Warnings, treeWarns...)
	desc, err := extkit.Description(md.Data)
	if err != nil {
		e.Warnings = append(e.Warnings, domain.Warning{Code: domain.WarnPartial,
			Text: fmt.Sprintf("el encabezado de %s/%s no se pudo leer: %v", name, skillFileName, err)})
	}
	e.Description = desc
	return extItem{ext: e, files: files}, true
}
