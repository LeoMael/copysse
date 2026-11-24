package agy

// Reglas con las que agy descarta en silencio una extensión mal formada.
// El catálogo las usa para avisar; el escritor, para no instalar nada que
// agy fuera a ignorar.

import (
	"fmt"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// checkSkill analiza SKILL.md: devuelve la descripción y los motivos por los
// que agy descartaría la skill (vacío si es válida): sin SKILL.md, sin
// frontmatter válido, sin description o con name distinto del de la carpeta.
func checkSkill(folder string, files []domain.PayloadFile) (desc string, problems []string) {
	skill, ok := extkit.FindFile(files, skillFile)
	if !ok {
		return "", []string{"no tiene " + skillFile}
	}
	fm, _, err := extkit.Parse(skill.Data)
	if err != nil {
		return "", []string{"el frontmatter de " + skillFile + " no es válido (" + err.Error() + ")"}
	}
	desc, _ = fm.Get("description")
	if desc = strings.TrimSpace(desc); desc == "" {
		problems = append(problems, "falta description en el frontmatter de "+skillFile)
	}
	switch got, has := fm.Get("name"); {
	case !has:
		problems = append(problems, fmt.Sprintf("%s no declara name (debe ser %q, igual que la carpeta)", skillFile, folder))
	case got != folder:
		problems = append(problems, fmt.Sprintf("name %q no coincide con la carpeta %q", got, folder))
	}
	return desc, problems
}

// checkRule analiza una regla de config/rules: agy exige un frontmatter
// válido con un trigger conocido. Devuelve la descripción (si la hay) y los
// motivos por los que la descartaría.
func checkRule(data []byte) (desc string, problems []string) {
	fm, _, err := extkit.Parse(data)
	if err != nil {
		return "", []string{"el frontmatter no es válido (" + err.Error() + ")"}
	}
	desc, _ = fm.Get("description")
	trigger, has := fm.Get("trigger")
	switch {
	case !has:
		problems = append(problems, "no tiene trigger en el frontmatter (always_on, glob, model_decision o manual)")
	case !validTriggers[trigger]:
		problems = append(problems, fmt.Sprintf("trigger %q desconocido (always_on, glob, model_decision o manual)", trigger))
	}
	return strings.TrimSpace(desc), problems
}

// sizeWarning avisa de que un archivo de reglas pasa del límite de agy.
func sizeWarning(label string, n int) []domain.Warning {
	if n <= maxRuleBytes {
		return nil
	}
	return []domain.Warning{{Code: domain.WarnLossy, Text: fmt.Sprintf(
		"%s ocupa %d KB y agy lee como máximo %d KB por archivo de reglas: puede ignorar el resto (copysse no lo recorta)",
		label, (n+1023)/1024, maxRuleBytes>>10)}}
}

// discardWarnings convierte los motivos de descarte en avisos de la fila.
func discardWarnings(label string, problems []string) []domain.Warning {
	out := make([]domain.Warning, 0, len(problems))
	for _, p := range problems {
		out = append(out, domain.Warning{Code: domain.WarnDiscarded,
			Text: fmt.Sprintf("agy descartaría en silencio %s: %s", label, p)})
	}
	return out
}
