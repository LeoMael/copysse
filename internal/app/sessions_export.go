package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// BundleExt es la extensión de los paquetes de sesiones.
const BundleExt = ".copysse"

// ExportResult es el resultado de ExportSessions.
type ExportResult struct {
	Preview *ExportPreview
	Bundle  *BundleInfo
}

// ExportSessions planifica con el adaptador, muestra el plan a c (si es
// Reviewer), confirma con c y escribe el paquete con BundleIO.
// ExportPlan.Cleanup se llama siempre al terminar y su error se une al resultado.
func (s *Sessions) ExportSessions(ctx context.Context, tg Target, req ExportRequest, c Confirmer) (res *ExportResult, err error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	pv, err := s.planExport(ctx, tg, req)
	if err != nil {
		return nil, err
	}
	defer runCleanup(pv.Plan, &err)
	if err := s.checkOutput(ctx, pv, c); err != nil {
		return nil, err
	}
	if err := s.scanShare(ctx, pv); err != nil {
		return nil, err
	}
	if err := gateAsk(ctx, c, pv, s.exportAsks(pv)...); err != nil {
		return nil, err
	}
	info, err := s.d.Bundles.Write(ctx, pv.Output, s.manifest(pv), pv.Plan.Entries)
	if err != nil {
		return nil, fmt.Errorf("escribir el paquete %s: %w", pv.Output, err)
	}
	s.recheckShare(ctx, pv, info)
	return &ExportResult{Preview: pv, Bundle: info}, nil
}

// ScanExport planifica la exportación de req con el adaptador, sin escribir
// nada, y pasa a visit las entradas que llevaría el paquete, con sus filtros
// y el texto del manifiesto (p. ej. para buscar secretos antes de subir a un
// grupo). Devuelve lo que los filtros taparon al recorrerlas (nil sin
// ForTeam ni Share). Cleanup se llama al terminar.
func (s *Sessions) ScanExport(ctx context.Context, tg Target, req ExportRequest, visit func([]ExportEntry) error) (_ *ShareStats, err error) {
	pv, err := s.planExport(ctx, tg, req)
	if err != nil {
		return nil, err
	}
	defer runCleanup(pv.Plan, &err)
	if err := visit(append([]ExportEntry{manifestEntry(s.manifest(pv))}, pv.Plan.Entries...)); err != nil {
		return nil, err
	}
	return pv.Share, nil
}

// checkOutput marca si la salida ya existe; en ese caso muestra el plan (con
// el aviso) y termina sin preguntar, porque el paquete nunca pisa nada.
func (s *Sessions) checkOutput(ctx context.Context, pv *ExportPreview, c Confirmer) error {
	exists, err := s.d.Output.Exists(ctx, pv.Output)
	if err != nil {
		return fmt.Errorf("comprobar %s: %w", pv.Output, err)
	}
	if !exists {
		return nil
	}
	pv.OutputExists = true
	if err := review(ctx, c, pv); err != nil {
		return err
	}
	base := pv.Output + " ya existe: no lo piso"
	return WithSteps(errors.New(base+" (elige otro nombre con -o)"), base)
}

// planExport pide el plan al adaptador y lo valida; si falla después de
// obtenerlo, llama a su Cleanup.
func (s *Sessions) planExport(ctx context.Context, tg Target, req ExportRequest) (_ *ExportPreview, err error) {
	tool, exp, err := port[SessionExporter](s.d.Tools, tg.Tool, "exportar sesiones")
	if err != nil {
		return nil, err
	}
	leftOut, err := s.shareRequest(&req)
	if err != nil {
		return nil, err
	}
	acc, err := s.resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return nil, err
	}
	plan, err := exp.PlanExport(ctx, acc, req)
	defer func() {
		if err != nil {
			runCleanup(plan, &err)
		}
	}()
	if err != nil {
		return nil, fmt.Errorf("planificar la exportación de %s: %w", tg.Tool, err)
	}
	if plan == nil || len(plan.Sessions) == 0 {
		return nil, fmt.Errorf("exportar de %s: %w", tg.Tool, ErrNoSessions)
	}
	if err := checkEntries(plan.Entries); err != nil {
		return nil, err
	}
	plan.Warnings = append(append(plan.Warnings, leftOut...), notIncluded(tg.Tool, req, plan)...)
	version, _ := tool.Detect(ctx)
	out := req.Output
	if out == "" {
		out = DefaultBundleName(plan.Project.Cwd, s.now())
	}
	pv := &ExportPreview{Tool: tg.Tool, Account: acc, Plan: plan, Output: out, ToolVersion: version,
		ForOther: req.Share}
	if req.ForTeam || req.Share {
		pv.Share = s.shareFilters(tool, plan, req.WithMemory)
	}
	return pv, nil
}

// checkEntries exige al menos una entrada y que todas sean válidas.
func checkEntries(es []ExportEntry) error {
	if len(es) == 0 {
		return errors.New("el plan de exportación no tiene archivos")
	}
	for _, e := range es {
		if err := e.Validate(); err != nil {
			return fmt.Errorf("plan de exportación: %w", err)
		}
	}
	return nil
}

// notIncluded avisa de lo que pidió req y el plan no incluye (la
// herramienta no lo admite o no hay nada que copiar), salvo que el adaptador
// ya lo haya explicado con un aviso que nombra la opción.
func notIncluded(tool domain.ToolID, req ExportRequest, plan *ExportPlan) []domain.Warning {
	var out []domain.Warning
	for _, o := range []struct {
		asked, got bool
		flag, what string
	}{
		{req.WithMemory, plan.WithMemory, "--with-memory", "memoria del proyecto"},
		{req.WithCheckpoints, plan.WithCheckpoints, "--with-checkpoints", "checkpoints"},
	} {
		if o.asked && !o.got && !mentions(plan.Warnings, o.flag) {
			out = append(out, domain.Warning{Code: domain.WarnNotIncluded, Text: fmt.Sprintf(
				"pediste %s pero el paquete no llevará %s: %s no lo admite o no hay nada que copiar", o.flag, o.what, tool)})
		}
	}
	return out
}

func mentions(ws []domain.Warning, flag string) bool {
	for _, w := range ws {
		if strings.Contains(w.Text, flag) {
			return true
		}
	}
	return false
}

// runCleanup llama a plan.Cleanup (si hay) y une su error a *err.
func runCleanup(plan *ExportPlan, err *error) {
	if plan == nil || plan.Cleanup == nil {
		return
	}
	if cerr := plan.Cleanup(); cerr != nil {
		*err = errors.Join(*err, fmt.Errorf("limpiar la exportación: %w", cerr))
	}
}

// manifest es el manifiesto del paquete. El remoto git nunca lleva
// credenciales (M1 de la fase 2): el manifiesto lo lee quien reciba el
// paquete, también un grupo entero.
func (s *Sessions) manifest(pv *ExportPreview) Manifest {
	proj := pv.Plan.Project
	if proj.Git != nil {
		g := *proj.Git
		g.Remote = text.StripRemoteCredentials(g.Remote)
		proj.Git = &g
	}
	return Manifest{
		CreatedAt:       s.now().UTC().Truncate(time.Second),
		Anonymous:       pv.Share != nil,
		Tool:            pv.Tool,
		ToolVersion:     pv.ToolVersion,
		Project:         proj,
		Sessions:        pv.Plan.Sessions,
		WithMemory:      pv.Plan.WithMemory,
		WithCheckpoints: pv.Plan.WithCheckpoints,
	}
}
