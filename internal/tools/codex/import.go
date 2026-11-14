package codex

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/text"
)

// placement es dónde y cómo se instala un rollout del paquete.
type placement struct {
	file    bundleRollout
	dst     string
	replace bool     // dst ya existe con este ID: se reemplaza con respaldo
	aside   []string // otras copias del mismo ID que se apartan al respaldo
}

// ImportsIntoProject marca a Codex como app.ProjectImporter: app resuelve y
// confirma DestCwd antes de PlanImport.
func (t *Tool) ImportsIntoProject() {}

// PlanImport valida el paquete extraído y describe la instalación: cada
// rollout en sessions/YYYY/MM/DD (con las carpetas de trabajo traducidas) y,
// si el paquete lo trae, las líneas que falten en session_index.jsonl. Nunca
// toca las bases SQLite de Codex. No escribe nada.
func (t *Tool) PlanImport(ctx context.Context, acc domain.Account, src app.BundleView, req app.ImportRequest) (*app.ImportPlan, error) {
	if err := CheckAccountHome(acc); err != nil {
		return nil, err
	}
	m := src.Manifest()
	want, err := manifestIDs(m)
	if err != nil {
		return nil, err
	}
	if m.Project.Root == "" {
		return nil, errors.New("el paquete no indica root")
	}
	content, err := readBundle(src, want)
	if err != nil {
		return nil, err
	}
	dest, err := resolveDestination(ctx, m, req)
	if err != nil {
		return nil, err
	}
	places, err := placeRollouts(acc.Home, content.rollouts, req.Force)
	if err != nil {
		return nil, err
	}
	plan, err := buildImportPlan(acc.Home, src, req, content, dest, places)
	if err != nil {
		return nil, err
	}
	return plan, ctx.Err()
}

// placeRollouts decide el destino de cada rollout. Un ID que ya existe en
// la cuenta haría ambiguo `codex resume`: sin Force es un error; con Force la
// copia en el mismo sitio se reemplaza y las demás (archivadas o repetidas)
// se apartan al respaldo. fsx respalda todo.
func placeRollouts(home string, files []bundleRollout, force bool) ([]placement, error) {
	all, err := scanHomeStrict(home)
	if err != nil {
		return nil, err
	}
	out := make([]placement, 0, len(files))
	for _, f := range files {
		p, err := placeRollout(home, f, matchID(all, f.ID), force)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func placeRollout(home string, f bundleRollout, existing []*rollout, force bool) (placement, error) {
	dst, err := filepath.Abs(filepath.Join(home, SessionsDir, filepath.FromSlash(f.RelPath)))
	if err != nil {
		return placement{}, fmt.Errorf("ruta de destino de %s: %w", short(f.ID), err)
	}
	p := placement{file: f, dst: dst}
	if len(existing) > 0 && !force {
		return placement{}, fmt.Errorf("la sesión %s ya existe en %s; usa --force para reemplazarla (se guarda respaldo)", short(f.ID), home)
	}
	for _, r := range existing {
		if filepath.Clean(r.Path) == dst {
			p.replace = true
		} else {
			p.aside = append(p.aside, r.Path)
		}
	}
	return p, nil
}

// buildImportPlan arma las operaciones de fsplan, el resumen y los avisos.
func buildImportPlan(home string, src app.BundleView, req app.ImportRequest, c *bundleContent, d *destination, places []placement) (*app.ImportPlan, error) {
	m := src.Manifest()
	rewrite := !req.NoRewrite && (m.Project.Root != d.root || m.Project.Cwd != d.cwd)
	var tr fsplan.Transform
	if rewrite {
		tr = cwdRewrite(m.Project.Cwd, d.cwd, m.Project.Root, d.root)
	}
	plan := &app.ImportPlan{Warnings: d.warnings}
	plan.Summary = domain.ImportSummary{Source: m.Project, DestCwd: d.cwd, DestRoot: d.root, DestFromManifest: d.fromManifest}
	if rewrite {
		plan.Summary.RewriteFrom, plan.Summary.RewriteTo = m.Project.Cwd, d.cwd
	}
	for _, p := range places {
		addRollout(plan, src.Root(), p, tr)
	}
	plan.Summary.Sessions = mainSessions(m, c.rollouts)
	if err := addIndex(plan, home, m, c); err != nil {
		return nil, err
	}
	if len(plan.Summary.Replace) > 0 {
		// Codex no deja rastro de qué sesiones tiene abiertas (no hay
		// archivo de pid como en Claude): no se puede comprobar, se avisa.
		plan.Warnings = append(plan.Warnings, warning(domain.WarnSessionRunning,
			"no puedo saber si Codex tiene abierta alguna de las sesiones que se reemplazan: ciérralo antes, o seguirá escribiendo sobre la copia importada"))
	}
	return plan, nil
}

// addRollout añade la instalación de un rollout: aparta antes las otras
// copias del mismo ID y lo anota como reemplazo si ya existía.
func addRollout(plan *app.ImportPlan, root string, p placement, tr fsplan.Transform) {
	for _, old := range p.aside {
		plan.Install.Ops = append(plan.Install.Ops, fsplan.MoveToBackup{Path: old})
		plan.Warnings = append(plan.Warnings, warning(domain.WarnGeneric,
			"la copia de la sesión %s en %s se aparta al respaldo", short(p.file.ID), text.Sanitize(old)))
	}
	plan.Install.Ops = append(plan.Install.Ops, putRollout(root, p, tr))
	if p.replace || len(p.aside) > 0 {
		plan.Summary.Replace = append(plan.Summary.Replace, p.file.ID)
	}
}

func putRollout(root string, p placement, tr fsplan.Transform) fsplan.Put {
	pol := fsplan.FailIfExists
	if p.replace {
		pol = fsplan.Replace
	}
	src := filepath.Join(root, filepath.FromSlash(bundleSessions+p.file.RelPath))
	return fsplan.Put{Dst: p.dst, Src: src, Perm: 0o600, Policy: pol, Transform: tr}
}

// mainSessions son las sesiones que se pueden reanudar (no subagentes), con
// los textos del manifiesto saneados.
func mainSessions(m app.Manifest, files []bundleRollout) []domain.Session {
	sub := map[string]bool{}
	for _, f := range files {
		sub[f.ID] = f.Subagent
	}
	var out []domain.Session
	for _, s := range m.Sessions {
		if sub[strings.ToLower(s.ID)] {
			continue
		}
		s.Tool, s.ID = domain.ToolCodex, strings.ToLower(s.ID)
		s.Title, s.FirstPrompt, s.Cwd = text.Sanitize(s.Title), text.Sanitize(s.FirstPrompt), text.Sanitize(s.Cwd)
		out = append(out, s)
	}
	return out
}

// addIndex añade al índice de destino las líneas de las sesiones del
// paquete que falten (sin el bloqueo de Codex: hay que cerrarlo).
func addIndex(plan *app.ImportPlan, home string, m app.Manifest, c *bundleContent) error {
	data, err := importIndex(m, c.index)
	if err != nil || len(data) == 0 {
		return err
	}
	dst := filepath.Join(home, IndexFile)
	plan.Install.Ops = append(plan.Install.Ops, fsplan.AppendMissingLines{Dst: dst, Data: data})
	plan.Summary.Items = append(plan.Summary.Items, domain.ImportItem{Kind: domain.ItemIndex, Dest: dst, Merge: true})
	plan.Warnings = append(plan.Warnings, warning(domain.WarnSessionRunning,
		"cierra Codex en este equipo antes de importar: %s se actualiza sin el bloqueo de Codex", IndexFile))
	return nil
}
