package agy

// Descubrir qué extensiones hay en disco sin leer su contenido. Solo se
// leen las rutas de ext_paths.go: nunca se busca **/SKILL.md.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// extEntry es una extensión encontrada en disco, aún sin leer.
type extEntry struct {
	kind    domain.ExtKind
	name    string
	origin  domain.ExtOrigin
	project string
	path    string // carpeta (skill) o archivo (regla, agente)
}

func (e extEntry) key() string { return domain.ExtKey(e.kind, e.name) }

// isInstructions indica si es la regla global de agy (GEMINI.md).
func (e extEntry) isInstructions() bool {
	return e.kind == domain.ExtRule && e.name == domain.ExtNameInstructions
}

// scanResult reúne lo encontrado y los avisos de lo que se omitió.
type scanResult struct {
	entries []extEntry
	warns   []domain.Warning
	seen    map[string]bool
}

func (s *scanResult) warnf(format string, args ...any) {
	s.warns = append(s.warns, domain.Warning{Code: domain.WarnPartial, Text: fmt.Sprintf(format, args...)})
}

// add registra e salvo que ya haya otra con la misma identidad (la primera
// manda).
func (s *scanResult) add(e extEntry) {
	id := e.key() + "|" + string(e.origin) + "|" + e.project
	if s.seen[id] {
		s.warnf("agy: %q (%s) está repetida (%s); se ignora esa copia", e.name, e.kind, e.path)
		return
	}
	s.seen[id] = true
	s.entries = append(s.entries, e)
}

// scanExtensions recorre las rutas de usuario y las de cada proyecto dado.
func scanExtensions(r extRoots, projects []string) *scanResult {
	s := &scanResult{seen: map[string]bool{}}
	s.skillDirs(r.skillsDir(), domain.OriginUser, "", true)
	s.markdownFiles(r.rulesDir(), domain.ExtRule)
	s.looseFiles(r)
	s.markdownFiles(r.agentsDir(), domain.ExtAgent)
	for _, p := range projects {
		for _, d := range projectSkillDirs(p) {
			s.skillDirs(d, domain.OriginProject, p, false)
		}
	}
	return s
}

// readDir lista dir; una carpeta que no existe no es un problema.
func (s *scanResult) readDir(dir string) []fs.DirEntry {
	ents, err := os.ReadDir(dir)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, fs.ErrInvalid) {
			s.warnf("agy: no se pudo leer %s: %v", dir, err)
		}
		return nil
	}
	return ents
}

// skillDirs añade una skill por cada subcarpeta de dir. En la carpeta del
// usuario se saltan las que no son skills (builtin, mcp, implicit…).
func (s *scanResult) skillDirs(dir string, origin domain.ExtOrigin, project string, user bool) {
	for _, ent := range s.readDir(dir) {
		name := ent.Name()
		if strings.HasPrefix(name, ".") || (user && builtinSkillDirs[domain.NormalizeExtName(name)]) {
			continue
		}
		p := filepath.Join(dir, name)
		if fi, err := os.Stat(p); err != nil || !fi.IsDir() {
			continue
		}
		if err := extkit.ValidName(name); err != nil {
			s.warnf("agy: se omite la skill %q: %v", name, err)
			continue
		}
		s.add(extEntry{kind: domain.ExtSkill, name: name, origin: origin, project: project, path: p})
	}
}

// markdownFiles añade un archivo .md por cada regla o agente de dir.
func (s *scanResult) markdownFiles(dir string, kind domain.ExtKind) {
	for _, ent := range s.readDir(dir) {
		stem, ok := markdownStem(ent.Name())
		if !ok || ent.IsDir() {
			continue
		}
		p := filepath.Join(dir, ent.Name())
		if !s.regularFile(p, ent.Name()) {
			continue
		}
		if err := extkit.ValidName(stem); err != nil {
			s.warnf("agy: se omite %q: %v", ent.Name(), err)
			continue
		}
		s.add(extEntry{kind: kind, name: stem, origin: domain.OriginUser, path: p})
	}
}

// looseFiles añade GEMINI.md y AGENTS.md sueltos si existen.
func (s *scanResult) looseFiles(r extRoots) {
	for _, l := range r.looseRules() {
		fi, err := os.Lstat(l.path)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				s.warnf("agy: no se pudo leer %s: %v", l.path, err)
			}
			continue
		}
		if fi.IsDir() || !s.regularFile(l.path, filepath.Base(l.path)) {
			continue
		}
		s.add(extEntry{kind: domain.ExtRule, name: l.name, origin: domain.OriginUser, path: l.path})
	}
}

// regularFile exige un archivo normal. Un enlace simbólico se omite con
// aviso: no se sigue ninguno fuera de su carpeta (docs/EXTENSIONES.md §8).
func (s *scanResult) regularFile(p, label string) bool {
	fi, err := os.Lstat(p)
	switch {
	case err != nil:
		s.warnf("agy: no se pudo leer %s: %v", label, err)
	case fi.Mode()&fs.ModeSymlink != 0:
		s.warnf("agy: %q es un enlace simbólico y se omite (copysse no los sigue)", label)
	case fi.Mode().IsRegular():
		return true
	}
	return false
}

// markdownStem devuelve el nombre sin la extensión .md (cualquier
// capitalización) y si tenía esa extensión. Los ocultos no cuentan.
func markdownStem(file string) (string, bool) {
	if strings.HasPrefix(file, ".") || !strings.EqualFold(filepath.Ext(file), ".md") {
		return "", false
	}
	return strings.TrimSuffix(file, file[len(file)-3:]), true
}
