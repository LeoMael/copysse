package opencode

// app.NativeImporter: `opencode session import` no se puede expresar como un
// fsplan.Plan, así que el adaptador no implementa app.SessionImporter: planifica
// sin escribir y ejecuta la CLI después de confirmar.

import (
	"context"
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// nativeState es el app.NativeImportPlan.State de opencode.
type nativeState struct {
	files     []string // archivos extraídos del paquete, uno por sesión
	directory string   // --directory: la carpeta confirmada del proyecto
}

// ImportsIntoProject marca a opencode como app.ProjectImporter: app resuelve
// y confirma DestCwd antes de PlanNativeImport.
func (t *Tool) ImportsIntoProject() {}

// PlanNativeImport valida el paquete (solo opencode/sessions/<id>.json de las
// sesiones del manifiesto) y arma el plan. req.DestCwd es la carpeta física
// que app ya resolvió y confirmó: se pasa siempre como --directory, para que
// opencode no use la carpeta que trae cada archivo (no confiable). No
// escribe nada.
func (t *Tool) PlanNativeImport(_ context.Context, _ domain.Account, src app.BundleView, req app.ImportRequest) (*app.NativeImportPlan, error) {
	if req.DestCwd == "" || !filepath.IsAbs(req.DestCwd) {
		return nil, fmt.Errorf("%w: falta la carpeta de destino o no es absoluta (la resuelve app): %q", app.ErrMisconfig, req.DestCwd)
	}
	m := src.Manifest()
	files, err := nativeFiles(m, src.Root())
	if err != nil {
		return nil, err
	}
	p := &app.NativeImportPlan{State: nativeState{files: files, directory: req.DestCwd},
		Summary: domain.ImportSummary{Sessions: m.Sessions, Source: m.Project, DestCwd: req.DestCwd,
			DestFromManifest: req.DestFromManifest}}
	if req.Force {
		p.Warnings = append(p.Warnings, domain.Warning{Code: domain.WarnGeneric,
			Text: "opencode nunca reemplaza una sesión que ya existe: --force no cambia nada"})
	}
	return p, nil
}

// nativeFiles comprueba que cada sesión del manifiesto tenga su archivo.
func nativeFiles(m app.Manifest, root string) ([]string, error) {
	have := map[string]bool{}
	for _, f := range m.Files {
		have[f.Path] = true
		id, ok := strings.CutSuffix(strings.TrimPrefix(f.Path, bundleDir+"/"), ".json")
		if !strings.HasPrefix(f.Path, bundleDir+"/") || !ok || !ValidSessionID(id) {
			return nil, fmt.Errorf("archivo inesperado en el paquete: %s", text.Sanitize(f.Path))
		}
	}
	var files []string
	for _, s := range m.Sessions {
		rel := path.Join(bundleDir, s.ID+".json")
		if !ValidSessionID(s.ID) || !have[rel] {
			return nil, fmt.Errorf("al paquete le falta la sesión %q", text.Sanitize(s.ID))
		}
		files = append(files, filepath.Join(root, filepath.FromSlash(rel)))
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("el paquete no tiene sesiones de opencode: %w", app.ErrNoSessions)
	}
	return files, nil
}

// RunNativeImport ejecuta `opencode session import` con cada archivo del
// plan. opencode no pisa sesiones existentes: se informan como aviso.
func (t *Tool) RunNativeImport(ctx context.Context, p *app.NativeImportPlan) (*app.NativeImportResult, error) {
	st, ok := p.State.(nativeState)
	if !ok || st.directory == "" {
		return nil, fmt.Errorf("%w: el plan no es de opencode o no tiene carpeta de destino", app.ErrMisconfig)
	}
	res := &app.NativeImportResult{}
	for _, f := range st.files {
		name := text.Sanitize(filepath.Base(f))
		r, err := t.Client.ImportSession(ctx, f, st.directory)
		if err != nil {
			return res, fmt.Errorf("importar %s: %w", name, err)
		}
		switch {
		case r.AlreadyExists:
			res.Warnings = append(res.Warnings, domain.Warning{Code: domain.WarnPartial,
				Text: fmt.Sprintf("la sesión de %s ya existía: opencode no la reemplaza", name)})
		case r.ID != "":
			res.Written = append(res.Written, r.ID)
		default:
			res.Written = append(res.Written, name)
		}
	}
	return res, nil
}
