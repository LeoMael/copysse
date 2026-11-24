package app

import (
	"context"
	"errors"
	"fmt"
	"runtime"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// ImportResult es el resultado de ImportSessions. Con error, Install puede
// traer lo que llegó a hacerse (fallo a mitad) para mostrarlo.
type ImportResult struct {
	Preview *ImportPreview
	Install *fsplan.Result
	Native  *NativeImportResult // resultado de un NativeImporter (Install es nil)
	DryRun  bool
	Resume  []ResumeHint
}

// ResumeHint es cómo reanudar una sesión importada: present.ResumeLine la
// convierte en una línea para el shell del usuario.
type ResumeHint struct {
	SessionID string
	Cwd       string   // carpeta donde reanudar ("" = la actual)
	Argv      []string // orden; Argv[0] es el lanzador
	Env       []string // KEY=VALUE que se fijan delante
}

// errExtensionsBundle: el paquete lleva extensiones y no conversaciones.
var errExtensionsBundle = errors.New("el paquete lleva extensiones, no conversaciones: impórtalo con «ext import»")

// ImportSessions extrae el paquete en un temporal, elige el adaptador por
// manifest.tool, muestra el plan a c (si es Reviewer), pide las
// confirmaciones a c e instala con Installer. Si el adaptador no es
// SessionImporter pero sí NativeImporter, sigue el mismo flujo y ejecuta
// RunNativeImport. tg.Tool, si no está vacío, debe coincidir con el
// paquete. Una vez aceptada la última pregunta, la instalación no se
// interrumpe aunque se cancele ctx (context.WithoutCancel): termina o se
// deshace entera.
func (s *Sessions) ImportSessions(ctx context.Context, path string, tg Target, req ImportRequest, c Confirmer) (res *ImportResult, err error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	b, err := s.d.Bundles.Extract(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("abrir el paquete %s: %w", path, err)
	}
	defer func() {
		if cerr := b.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("borrar la carpeta temporal del paquete: %w", cerr))
		}
	}()
	tool, pv, err := s.planImport(ctx, b, tg, req, c)
	if err != nil {
		return nil, err
	}
	if req.DryRun {
		return s.dryRun(ctx, pv, c)
	}
	asks := append(append([]domain.Confirmation(nil), pv.Plan.Confirmations...),
		domain.Confirmation{ID: domain.ConfirmApply, Text: "¿Importar?"})
	if err := reviewAndConfirm(ctx, c, pv, asks...); err != nil {
		return nil, err
	}
	return s.install(ctx, tool, pv)
}

func (s *Sessions) planImport(ctx context.Context, b BundleView, tg Target, req ImportRequest, c Confirmer) (Tool, *ImportPreview, error) {
	m := b.Manifest()
	tool, acc, err := s.importTarget(ctx, m, tg)
	if err != nil {
		return nil, nil, err
	}
	// Destino resuelto y confirmado antes de que el adaptador lo examine.
	req, err = s.importDest(ctx, tool, m, req, c)
	if err != nil {
		return nil, nil, err
	}
	pv := &ImportPreview{Tool: m.Tool, Account: acc, Manifest: m, DryRun: req.DryRun, DestConfirmed: req.DestFromManifest}
	if err := planWith(ctx, tool, pv, b, req); err != nil {
		return nil, nil, err
	}
	completePlan(tool, pv, req)
	pv.LocalVersion, pv.LocalFound = tool.Detect(ctx)
	return tool, pv, nil
}

// importTarget comprueba la herramienta del paquete y resuelve la cuenta.
// Los adaptadores ya no vuelven a comprobar m.Tool.
func (s *Sessions) importTarget(ctx context.Context, m Manifest, tg Target) (Tool, domain.Account, error) {
	if m.IsExtensions() {
		return nil, domain.Account{}, errExtensionsBundle
	}
	if !m.Tool.Valid() {
		return nil, domain.Account{}, fmt.Errorf("el paquete es de una herramienta desconocida (%q)", m.Tool)
	}
	if tg.Tool != "" && tg.Tool != m.Tool {
		return nil, domain.Account{}, fmt.Errorf("el paquete es de %s, no de %s", m.Tool, tg.Tool)
	}
	tool, err := lookupTool(s.d.Tools, m.Tool)
	if err != nil {
		return nil, domain.Account{}, err
	}
	acc, err := s.resolve(ctx, m.Tool, tg.Account)
	if err != nil {
		return nil, domain.Account{}, err
	}
	return tool, acc, nil
}

// completePlan añade lo que decide app: el destino de un ProjectImporter (el
// que se resolvió y confirmó) y el aviso de paquete de otro sistema.
func completePlan(tool Tool, pv *ImportPreview, req ImportRequest) {
	sum := &pv.Plan.Summary
	if _, ok := As[ProjectImporter](tool); ok {
		sum.DestFromManifest = req.DestFromManifest
		if sum.DestCwd == "" {
			sum.DestCwd = req.DestCwd
		}
	}
	if w, ok := crossOSWarning(pv.Manifest.Source.OS, runtime.GOOS); ok {
		pv.Plan.Warnings = append(pv.Plan.Warnings, w)
	}
}

// crossOSWarning avisa de que la conversación menciona rutas y comandos de
// otro sistema (solo se traduce la carpeta de trabajo de los metadatos).
func crossOSWarning(src, local string) (domain.Warning, bool) {
	if src == "" || src == local {
		return domain.Warning{}, false
	}
	return domain.Warning{Code: domain.WarnCrossOS, Text: fmt.Sprintf(
		"el paquete viene de %s y este equipo es %s: la conversación menciona rutas y comandos de ese sistema, que no se traducen",
		src, local)}, true
}

// planWith pide el plan al SessionImporter o, si no lo hay, al NativeImporter.
func planWith(ctx context.Context, tool Tool, pv *ImportPreview, b BundleView, req ImportRequest) error {
	var err error
	if imp, ok := As[SessionImporter](tool); ok {
		pv.Plan, err = imp.PlanImport(ctx, pv.Account, b, req)
	} else if nat, ok := As[NativeImporter](tool); ok {
		pv.Native, err = nat.PlanNativeImport(ctx, pv.Account, b, req)
		if pv.Native != nil {
			pv.Plan = &ImportPlan{Summary: pv.Native.Summary, Warnings: pv.Native.Warnings,
				Confirmations: pv.Native.Confirmations}
		}
	} else {
		return fmt.Errorf("importar sesiones con %s: %w", pv.Tool, ErrUnsupported)
	}
	if err != nil {
		return fmt.Errorf("planificar la importación en %s: %w", pv.Tool, err)
	}
	if pv.Plan == nil {
		return fmt.Errorf("el adaptador de %s no devolvió plan de importación", pv.Tool)
	}
	return nil
}

// dryRun muestra el plan y simula la instalación sin escribir.
func (s *Sessions) dryRun(ctx context.Context, pv *ImportPreview, c Confirmer) (*ImportResult, error) {
	if err := review(ctx, c, pv); err != nil {
		return nil, err
	}
	if pv.Native != nil {
		return &ImportResult{Preview: pv, DryRun: true}, nil
	}
	r, err := s.d.FS.Apply(ctx, pv.Plan.Install, fsplan.ApplyOptions{Now: s.now(), DryRun: true})
	if err != nil {
		return &ImportResult{Preview: pv, Install: r, DryRun: true}, fmt.Errorf("simular la importación: %w", err)
	}
	return &ImportResult{Preview: pv, Install: r, DryRun: true}, nil
}

// install ejecuta el plan ya confirmado. Si ctx ya estaba cancelado no
// empieza; una vez empezado, la cancelación no lo corta (WithoutCancel).
func (s *Sessions) install(ctx context.Context, tool Tool, pv *ImportPreview) (*ImportResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("importación: %w", err)
	}
	ctx = context.WithoutCancel(ctx)
	out := &ImportResult{Preview: pv}
	var err error
	if pv.Native != nil {
		out.Native, err = tool.(NativeImporter).RunNativeImport(ctx, pv.Native)
	} else {
		out.Install, err = s.d.FS.Apply(ctx, pv.Plan.Install, fsplan.ApplyOptions{Now: s.now()})
	}
	if err != nil {
		return out, fmt.Errorf("instalar la importación: %w", err)
	}
	if r, ok := As[Resumer](tool); ok {
		out.Resume = resumeHints(r, pv)
	}
	return out, nil
}

// resumeHints arma cómo reanudar cada sesión importada (las que no tienen
// orden se omiten).
func resumeHints(r Resumer, pv *ImportPreview) []ResumeHint {
	sessions := pv.Plan.Summary.Sessions
	if len(sessions) == 0 {
		sessions = pv.Manifest.Sessions
	}
	out := make([]ResumeHint, 0, len(sessions))
	for _, ss := range sessions {
		argv, env := r.ResumeArgs(pv.Account, ss.ID)
		if len(argv) > 0 {
			out = append(out, ResumeHint{SessionID: ss.ID, Cwd: pv.Plan.Summary.DestCwd, Argv: argv, Env: env})
		}
	}
	return out
}
