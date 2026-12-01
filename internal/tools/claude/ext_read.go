package claude

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// ReadExtensions lee cada extensión pedida en forma canónica, en el mismo
// orden. Una skill es su carpeta entera (sin seguir enlaces que salgan de
// ella); un command, un agent o la regla, un archivo. Falla si alguna no
// existe o si su origen es solo informativo. No escribe nada.
func (t *Tool) ReadExtensions(ctx context.Context, acc domain.Account, refs []domain.ExtRef) ([]domain.ExtPayload, []domain.Warning, error) {
	out := make([]domain.ExtPayload, 0, len(refs))
	var warns []domain.Warning
	for _, r := range refs {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		it, w, err := readExtRef(acc, r)
		if err != nil {
			return nil, nil, fmt.Errorf("leer %s %q: %w", r.Kind, r.Name, err)
		}
		out = append(out, it.payload())
		warns = append(warns, w...)
		warns = append(warns, it.ext.Warnings...)
	}
	return out, warns, nil
}

// readExtRef lee una extensión: solo recorre el tipo pedido y solo lee el
// contenido de la que coincide con la clave.
func readExtRef(acc domain.Account, r domain.ExtRef) (extItem, []domain.Warning, error) {
	if !phaseOneKind(r.Kind) {
		return extItem{}, nil, fmt.Errorf("este adaptador aún no lee extensiones de tipo %q", r.Kind)
	}
	if err := validExtName(r.Kind, r.Name); err != nil {
		return extItem{}, nil, err
	}
	base, err := readBase(acc, r.Origin, r.Project)
	if err != nil {
		return extItem{}, nil, err
	}
	if r.Scope != "" && r.Scope != base.scope {
		return extItem{}, nil, errExtNotFound // Claude Code no tiene otro alcance de ese origen
	}
	key := r.Key()
	if r.Kind == domain.ExtRule {
		key = domain.ExtKey(domain.ExtRule, domain.ExtNameInstructions) // un solo CLAUDE.md, se pida como se pida
	}
	s := &scanner{base: base, want: func(k string) bool { return k == key }}
	for _, it := range s.scanKind(r.Kind) {
		if it.ext.Key == key {
			return it, s.warns, nil
		}
	}
	return extItem{}, s.warns, errExtNotFound
}
