package app

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// Un archivo para otra persona (session export --share): los mismos filtros
// y el mismo detector de secretos que hacia un grupo, con la vista previa de
// lo que se tapa antes de escribir nada.

// shareRequest deja fuera lo que no va en un archivo para otra persona: la
// memoria y los checkpoints (copias enteras de archivos, que el filtro no
// revisa y que tampoco van a un grupo). Devuelve los avisos de lo que se
// pidió y no va.
func (s *Sessions) shareRequest(req *ExportRequest) ([]domain.Warning, error) {
	if !req.Share {
		return nil, nil
	}
	if s.d.Secrets == nil {
		return nil, fmt.Errorf("%w: falta Secrets para exportar para otra persona", ErrMisconfig)
	}
	var out []domain.Warning
	leave := func(asked *bool, what string) {
		if *asked {
			*asked = false
			out = append(out, domain.Warning{Code: domain.WarnNotIncluded,
				Text: "el archivo es para otra persona: " + what + " fuera"})
		}
	}
	leave(&req.WithMemory, "la memoria del proyecto queda")
	leave(&req.WithCheckpoints, "los checkpoints quedan")
	return out, nil
}

// scanShare completa la vista previa de un archivo para otra persona: los
// posibles secretos y lo que tapan los filtros, sobre lo mismo que se
// escribirá, y sus avisos.
func (s *Sessions) scanShare(ctx context.Context, pv *ExportPreview) error {
	if !pv.ForOther {
		return nil
	}
	plan := pv.Plan
	found, err := s.d.Secrets.ScanSecrets(ctx, append([]ExportEntry{manifestEntry(s.manifest(pv))}, plan.Entries...))
	if err != nil {
		return fmt.Errorf("buscar posibles secretos: %w", err)
	}
	// Los filtros vuelven a contar al escribir el paquete: lo que se enseña
	// es una copia.
	seen := *pv.Share
	seen.Other = maps.Clone(seen.Other)
	pv.Share, pv.Secrets = &seen, found
	plan.Warnings = append(plan.Warnings, s.shareNotes(pv)...)
	return nil
}

// shareNotes son los avisos de un archivo para otra persona: lo que podrá
// leer, los posibles secretos, los registros tapados que no son de la
// conversación y si no se pudo revisar.
func (s *Sessions) shareNotes(pv *ExportPreview) []domain.Warning {
	notes := []domain.Warning{{Code: domain.WarnShare, Text: shareText(pv)}}
	if n := domain.SecretTotal(pv.Secrets); n > 0 {
		notes = append(notes, domain.Warning{Code: domain.WarnSecrets, Text: text.Pluralf(n,
			"%d línea con un posible secreto", "%d líneas con posibles secretos") + " (arriba, el tipo; nunca se muestra el " +
			"valor): copysse no los tapa, revísalos antes de dar el archivo"})
	}
	if kinds := slices.Sorted(maps.Keys(pv.Share.Other)); len(kinds) > 0 {
		notes = append(notes, domain.Warning{Code: domain.WarnShareScrub, Text: "se tapan registros que no son de la " +
			"conversación (contexto que el agente añade solo o tipos que copysse no conoce: " + strings.Join(kinds, ", ") +
			"): quien la siga no tendrá ese contexto"})
	}
	if pv.Share.Invalid > 0 {
		notes = append(notes, domain.Warning{Code: domain.WarnShareScrub, Text: text.Pluralf(pv.Share.Invalid,
			"se quita %d línea ilegible", "se quitan %d líneas ilegibles") + " (la herramienta no las lee y copysse no puede " +
			"saber qué llevan)"})
	}
	if pv.Share.Unchecked {
		notes = append(notes, domain.Warning{Code: domain.WarnShareScrub, Text: "copysse no sabe revisar las conversaciones " +
			"de " + toolName(s.d.Tools, pv.Tool) + ": van tal cual, quizá con tus instrucciones o datos de tu cuenta"})
	}
	return notes
}

// shareScope dice, sin prometer de más, qué se tapa al compartir y qué no.
const shareScope = "lo que escribas o pegues en el chat y lo que el agente muestre con sus comandos viaja tal cual. copysse " +
	"tapa lo que reconoce: las instrucciones del agente, la memoria y los datos de tu cuenta (email e identificadores) que " +
	"la herramienta añade a los registros, y las lecturas y ediciones de CLAUDE.md, AGENTS.md y MEMORY.md"

// shareText es lo que podrá leer quien reciba el archivo.
func shareText(pv *ExportPreview) string {
	where := ""
	if pv.Plan.Project.Cwd != "" {
		where = " (como " + pv.Plan.Project.Cwd + ")"
	}
	out := "quien reciba el archivo podrá leer las conversaciones completas, incluidas las salidas de comandos y los " +
		"archivos que el agente leyó, con rutas de este equipo" + where
	if pv.Share.Unchecked {
		return out
	}
	return out + "; " + shareScope
}

// exportAsks son las confirmaciones de exportar: crear el archivo y, si es
// para otra persona y la herramienta no sabe tapar lo suyo, la de peligro
// experimental (como en un grupo).
func (s *Sessions) exportAsks(pv *ExportPreview) []domain.Confirmation {
	asks := []domain.Confirmation{{ID: domain.ConfirmCreate, Text: fmt.Sprintf("¿Crear %s?", pv.Output)}}
	if pv.ForOther && pv.Share.Unchecked {
		asks = append(asks, domain.Confirmation{ID: domain.ConfirmExperimental, Danger: true, Text: fmt.Sprintf(
			"copysse no sabe revisar las conversaciones de %s (no puede tapar tus instrucciones ni los datos de tu cuenta, "+
				"y apenas busca secretos en ellas): quien reciba el archivo las tendrá tal cual. ¿Crearlo?",
			toolName(s.d.Tools, pv.Tool))})
	}
	return asks
}

// recheckShare vuelve a contar los posibles secretos en el archivo ya
// escrito: si el agente siguió escribiendo y ahora hay más de algún tipo que
// en la vista previa, o no se pudo revisar, lo avisa en el resultado (el archivo ya
// está creado).
func (s *Sessions) recheckShare(ctx context.Context, pv *ExportPreview, info *BundleInfo) {
	if !pv.ForOther {
		return
	}
	warn := func(text string) {
		info.Warnings = append(info.Warnings, domain.Warning{Code: domain.WarnSecrets, Text: text})
	}
	var found []domain.SecretCount
	err := s.ScanBundle(ctx, info.Path, func(es []ExportEntry) (err error) {
		found, err = s.d.Secrets.ScanSecrets(ctx, es)
		return err
	})
	switch {
	case err != nil:
		warn("no se pudo volver a revisar el archivo creado: " + err.Error())
	case len(domain.SecretsGrew(pv.Secrets, found)) > 0:
		pv.Secrets = found
		warn("la conversación cambió después de la vista previa y el archivo tiene más posibles secretos: revísalo antes " +
			"de darlo, o bórralo y créalo otra vez")
	}
}
