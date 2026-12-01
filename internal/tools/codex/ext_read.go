package codex

import (
	"context"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// ReadExtensions lee las extensiones pedidas en forma canónica
// (app.ExtensionReader). No escribe nada. Una skill es su carpeta entera
// (incluido agents/openai.yaml, que se conserva); un prompt (Kind command) y
// una regla son un archivo. Una skill de origen user se busca primero en la
// cuenta y luego en ~/.agents/skills, o solo donde diga ref.Scope. Una extensión que no existe es un error.
func (t *Tool) ReadExtensions(ctx context.Context, acc domain.Account, refs []domain.ExtRef) ([]domain.ExtPayload, []domain.Warning, error) {
	if err := checkAccountHome(acc); err != nil {
		return nil, nil, err
	}
	var out []domain.ExtPayload
	var warns []domain.Warning
	for _, ref := range refs {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		l, err := t.readOne(acc, ref)
		if err != nil {
			return nil, nil, err
		}
		out = append(out, domain.ExtPayload{Ext: l.ext, Files: l.files})
		warns = append(warns, l.warns...)
	}
	return out, warns, nil
}

// readOne lee una extensión según su tipo.
func (t *Tool) readOne(acc domain.Account, ref domain.ExtRef) (loadedExt, error) {
	if ref.Origin != "" && ref.Origin != domain.OriginUser && ref.Origin != domain.OriginProject {
		return loadedExt{}, fmt.Errorf("la extensión %s de origen %s no se puede copiar: %w", refName(ref), ref.Origin, ErrExtNotFound)
	}
	switch ref.Kind {
	case domain.ExtSkill:
		return t.readSkill(acc, ref)
	case domain.ExtCommand:
		rows, _, err := scanPrompts(acc)
		return pickByKey(rows, ref, err)
	case domain.ExtRule:
		rows, _ := scanRules(acc)
		return pickByKey(rows, ruleRef(ref), nil)
	}
	return loadedExt{}, fmt.Errorf("Codex no tiene extensiones de tipo %s (%s): %w", ref.Kind, refName(ref), ErrExtNotFound)
}

// ruleRef pasa los nombres antiguos de las reglas (AGENTS.md,
// AGENTS.override.md) a los del inventario.
func ruleRef(ref domain.ExtRef) domain.ExtRef {
	switch n := domain.NormalizeExtName(ref.Name); {
	case domain.IsInstructionsName(n):
		ref.Name = domain.ExtNameInstructions
	case n == domain.NormalizeExtName(ruleOverrideFile):
		ref.Name = ruleOverrideName
	}
	return ref
}

// readSkill busca la skill en las carpetas que corresponden a su origen.
func (t *Tool) readSkill(acc domain.Account, ref domain.ExtRef) (loadedExt, error) {
	roots, err := t.refRoots(acc, ref)
	if err != nil {
		return loadedExt{}, err
	}
	for _, r := range roots {
		heads, _, err := skillHeads(r.dir)
		if err != nil {
			return loadedExt{}, err
		}
		for _, h := range heads {
			if domain.ExtKey(domain.ExtSkill, h.name) == ref.Key() {
				return r.loadSkill(h)
			}
		}
	}
	return loadedExt{}, fmt.Errorf("la skill %s: %w", refName(ref), ErrExtNotFound)
}

// refRoots son las carpetas de skills donde buscar la referencia.
func (t *Tool) refRoots(acc domain.Account, ref domain.ExtRef) ([]skillRoot, error) {
	if ref.Origin == domain.OriginProject {
		if ref.Project == "" {
			return nil, fmt.Errorf("la skill de proyecto %s no indica el proyecto", refName(ref))
		}
		p, err := projectSkills(ref.Project)
		return []skillRoot{p}, err
	}
	var roots []skillRoot
	if ref.Scope != domain.ScopeMachine {
		roots = append(roots, accountSkills(acc))
	}
	if m, err := t.machineSkills(); err == nil && ref.Scope != domain.ScopeAccount {
		roots = append(roots, m)
	}
	return roots, nil
}

// pickByKey devuelve la fila cuya clave es la de ref.
func pickByKey(rows []loadedExt, ref domain.ExtRef, err error) (loadedExt, error) {
	if err != nil {
		return loadedExt{}, err
	}
	for _, r := range rows {
		if r.ext.Key == ref.Key() && (ref.Scope == "" || ref.Scope == r.ext.Scope) {
			return r, nil
		}
	}
	return loadedExt{}, fmt.Errorf("%s %s: %w", ref.Kind, refName(ref), ErrExtNotFound)
}

// refName es el nombre de la referencia, saneado para un mensaje.
func refName(ref domain.ExtRef) string { return fmt.Sprintf("%q", text.Sanitize(ref.Name)) }
