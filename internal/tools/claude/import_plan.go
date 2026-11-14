package claude

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// importer reúne lo que se sabe de una importación mientras se planifica.
type importer struct {
	home    string // carpeta de la cuenta de destino
	root    string // carpeta donde está extraído el paquete
	m       app.Manifest
	req     app.ImportRequest
	dest    destination
	projDir string // projects/<carpeta> del destino
	rewrite bool
	plan    *app.ImportPlan
}

// ImportsIntoProject marca a Claude como app.ProjectImporter: app resuelve y
// confirma DestCwd antes de PlanImport.
func (t *Tool) ImportsIntoProject() {}

// PlanImport valida el paquete ya extraído y devuelve qué instalar: sesiones
// (con el cwd traducido), carpetas hermanas y, solo si se piden,
// checkpoints y memoria. req.DestCwd es la carpeta física que app ya
// resolvió y confirmó. No escribe nada.
func (t *Tool) PlanImport(ctx context.Context, acc domain.Account, src app.BundleView, req app.ImportRequest) (*app.ImportPlan, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	im, err := newImporter(ctx, acc.Home, src, req)
	if err != nil {
		return nil, err
	}
	c, err := checkConflicts(im.home, im.projDir, im.m.Sessions, req.Force)
	if err != nil {
		return nil, err
	}
	im.plan.Summary.Replace = c.replace
	im.sessionOps()
	im.checkpointOps()
	if err := im.memoryOps(); err != nil {
		return nil, err
	}
	im.runningOps(c.running)
	return im.plan, nil
}

// newImporter valida el manifiesto y decide destino y carpeta de proyecto.
func newImporter(ctx context.Context, home string, src app.BundleView, req app.ImportRequest) (*importer, error) {
	m := src.Manifest()
	if err := validateManifest(m); err != nil {
		return nil, err
	}
	if err := checkBundleFiles(src.Root(), m.Sessions); err != nil {
		return nil, err
	}
	dest, err := resolveDest(ctx, req, m)
	if err != nil {
		return nil, err
	}
	enc, err := projectDirName(home, dest.Cwd)
	if err != nil {
		return nil, err
	}
	im := &importer{home: home, root: src.Root(), m: m, req: req, dest: dest,
		projDir: filepath.Join(projectsDir(home), enc)}
	im.rewrite = !req.NoRewrite && (m.Project.Root != dest.Root || m.Project.Cwd != dest.Cwd)
	im.plan = &app.ImportPlan{Warnings: dest.Warnings, Summary: domain.ImportSummary{
		Sessions: m.Sessions, Source: m.Project, DestCwd: dest.Cwd, DestRoot: dest.Root,
		DestFromManifest: dest.FromManifest,
	}}
	if im.rewrite {
		im.plan.Summary.RewriteFrom, im.plan.Summary.RewriteTo = m.Project.Root, dest.Root
	}
	return im, nil
}

// runningOps avisa y pide confirmar aparte si se van a reemplazar sesiones
// que Claude tiene abiertas: seguiría escribiendo en el archivo reemplazado.
func (im *importer) runningOps(running []string) {
	if len(running) == 0 {
		return
	}
	ids := make([]string, len(running))
	for i, id := range running {
		ids[i] = short(id)
	}
	list := strings.Join(ids, ", ")
	im.warn(domain.WarnSessionRunning, fmt.Sprintf(
		"la sesión %s está abierta ahora en Claude Code: ciérrala antes de reemplazarla o seguirá escribiendo sobre la copia importada", list))
	im.plan.Confirmations = append(im.plan.Confirmations, domain.Confirmation{
		ID:     domain.ConfirmReplaceRunning,
		Text:   fmt.Sprintf("Vas a reemplazar sesiones que están abiertas ahora en Claude Code (%s). ¿Reemplazarlas igualmente?", list),
		Danger: true,
	})
}

func (im *importer) warn(code, msg string) {
	im.plan.Warnings = append(im.plan.Warnings, domain.Warning{Code: code, Text: msg})
}

// bundlePath es la ruta en disco de una ruta interna del paquete.
func (im *importer) bundlePath(rel string) string {
	return filepath.Join(im.root, filepath.FromSlash(rel))
}
