package agy

// app.SessionImporter: decide qué crear o reemplazar con un fsplan.Plan
// declarativo. No escribe nada: instalar, respaldar y deshacer es de fsx.

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/text"
)

// PlanImport arma la instalación de un paquete de agy ya extraído:
//
//   - conversación nueva: sus archivos con fsplan.KeepExisting (si algo
//     aparece entre planificar e instalar, se respeta);
//   - conversación existente sin Force: no se toca y se avisa;
//   - conversación existente con Force: fsplan.Replace (con respaldo) y
//     fsplan.MoveToBackup de lo que el paquete no trae (-wal, -shm, brain,
//     anotaciones), para que SQLite no aplique un WAL ajeno a la base nueva.
func (t *Tool) PlanImport(ctx context.Context, acc domain.Account, src app.BundleView, req app.ImportRequest) (*app.ImportPlan, error) {
	m := src.Manifest()
	ids, err := manifestIDs(m)
	if err != nil {
		return nil, err
	}
	files, err := bundleFiles(m, ids)
	if err != nil {
		return nil, err
	}
	s, err := t.storeFor(acc)
	if err != nil {
		return nil, err
	}
	if err := s.checkDir(); err != nil {
		return nil, err
	}
	b := &importBuilder{s: s, root: filepath.Join(src.Root(), bundlePrefix), force: req.Force}
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("planificar la importación en agy: %w", err)
		}
		if err := b.add(files[id]); err != nil {
			return nil, err
		}
	}
	if len(b.installed) == 0 {
		return nil, fmt.Errorf("%w: %s (usa --force para reemplazarlas; lo actual se respalda)", ErrExists, strings.Join(b.skipped, ", "))
	}
	return b.plan(m, req), nil
}

// importBuilder acumula operaciones y decisiones por conversación.
type importBuilder struct {
	s         store
	root      string // <paquete>/agy
	force     bool
	ops       []fsplan.Op
	installed map[string]bool
	replaced  []string
	skipped   []string
}

// add decide qué hacer con la conversación cf. Si no se puede saber qué hay
// en el destino (error de lectura), falla en vez de suponer que no hay nada.
func (b *importBuilder) add(cf *convFiles) error {
	if b.installed == nil {
		b.installed = map[string]bool{}
	}
	existing, err := b.s.existing(cf.id)
	if err != nil {
		return err
	}
	switch {
	case !existing:
		b.ops = append(b.ops, b.convOps(cf, fsplan.KeepExisting)...)
	case b.force:
		stale, err := b.staleOps(cf)
		if err != nil {
			return err
		}
		b.ops = append(b.ops, b.convOps(cf, fsplan.Replace)...)
		b.ops = append(b.ops, stale...)
		b.replaced = append(b.replaced, cf.id)
	default:
		b.skipped = append(b.skipped, cf.id)
		return nil
	}
	b.installed[cf.id] = true
	return nil
}

// convOps instala los archivos de la conversación con la política dada.
func (b *importBuilder) convOps(cf *convFiles, pol fsplan.Policy) []fsplan.Op {
	db := b.dbSrc(cf.id)
	ops := []fsplan.Op{fsplan.Put{Dst: b.s.dbPath(cf.id), Src: db, Policy: pol}}
	if cf.hasWAL {
		ops = append(ops, fsplan.Put{Dst: b.s.dbPath(cf.id) + "-wal", Src: db + "-wal", Policy: pol})
	}
	if cf.brain {
		ops = append(ops, fsplan.PutTree{Dst: b.s.brainDir(cf.id), Src: filepath.Join(b.root, "brain", cf.id), Policy: pol})
	}
	for _, a := range cf.annots {
		ops = append(ops, fsplan.Put{Dst: b.s.annotation(a), Src: filepath.Join(b.root, "annotations", a), Policy: pol})
	}
	return ops
}

// staleOps aparta al respaldo (fsplan.MoveToBackup, nunca se borra) lo que la
// conversación tiene en el destino y el paquete no trae: el -wal (SQLite lo
// aplicaría a la base nueva), el -shm, brain/<id>/ y anotaciones sobrantes.
func (b *importBuilder) staleOps(cf *convFiles) ([]fsplan.Op, error) {
	var stale []string
	dst := b.s.dbPath(cf.id)
	if !cf.hasWAL {
		stale = append(stale, dst+"-wal")
	}
	stale = append(stale, dst+"-shm")
	if !cf.brain {
		stale = append(stale, b.s.brainDir(cf.id))
	}
	keep := map[string]bool{}
	for _, a := range cf.annots {
		keep[a] = true
	}
	annots, err := b.s.annotationsByID()
	if err != nil {
		return nil, err
	}
	for _, a := range annots[cf.id] {
		if !keep[a] {
			stale = append(stale, b.s.annotation(a))
		}
	}
	var ops []fsplan.Op
	for _, p := range stale {
		ok, err := exists(p)
		if err != nil {
			return nil, err
		}
		if ok {
			ops = append(ops, fsplan.MoveToBackup{Path: p})
		}
	}
	return ops, nil
}

func (b *importBuilder) dbSrc(id string) string {
	return filepath.Join(b.root, "conversations", id+".db")
}

// existing indica si hay algo de la conversación id en el destino.
func (s store) existing(id string) (bool, error) {
	db := s.dbPath(id)
	for _, p := range []string{db, db + "-wal", db + "-shm", s.brainDir(id)} {
		if ok, err := exists(p); ok || err != nil {
			return ok, err
		}
	}
	annots, err := s.annotationsByID()
	if err != nil {
		return false, err
	}
	return len(annots[id]) > 0, nil
}

// plan arma el resultado con el resumen, los avisos y las confirmaciones. El
// aviso de paquete de otro sistema lo añade app (domain.WarnCrossOS).
func (b *importBuilder) plan(m app.Manifest, req app.ImportRequest) *app.ImportPlan {
	p := &app.ImportPlan{Install: fsplan.Plan{Ops: b.ops}}
	p.Summary = domain.ImportSummary{Source: m.Project, DestCwd: req.DestCwd, DestRoot: b.s.dir, Replace: b.replaced}
	for _, se := range m.Sessions {
		if b.installed[se.ID] {
			p.Summary.Sessions = append(p.Summary.Sessions, se)
		}
	}
	p.Warnings = append(p.Warnings, domain.Warning{Code: domain.WarnExperimental, Text: ExperimentalWarning})
	for _, id := range b.skipped {
		p.Warnings = append(p.Warnings, domain.Warning{Code: domain.WarnPartial,
			Text: fmt.Sprintf("la conversación %s ya existe en este equipo: se conserva (usa --force para reemplazarla)", id)})
	}
	p.Confirmations = append(p.Confirmations, domain.Confirmation{ID: domain.ConfirmExperimental, Danger: true,
		Text: "La importación en agy es EXPERIMENTAL y puede no reanudarse en otro equipo o con otra cuenta de Google. ¿Continuar?"})
	if len(b.replaced) > 0 {
		p.Confirmations = append(p.Confirmations, domain.Confirmation{ID: domain.ConfirmReplace, Danger: true,
			Text: text.Pluralf(len(b.replaced), "¿Reemplazar %d conversación que ya existe (se respalda)?",
				"¿Reemplazar %d conversaciones que ya existen (se respaldan)?")})
	}
	return p
}
