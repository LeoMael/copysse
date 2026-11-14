package codex

import (
	"context"
	"fmt"
	"os"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/text"
)

// destination es la carpeta del proyecto en este equipo.
type destination struct {
	cwd, root    string
	fromManifest bool
	warnings     []domain.Warning
}

// resolveDestination toma la carpeta de destino que app ya resolvió (ruta
// física) y confirmó, y calcula su raíz: la de git (solo se examina una
// carpeta confirmada) o, si no hay repo, la que corresponde a la raíz de
// origen.
func resolveDestination(ctx context.Context, m app.Manifest, req app.ImportRequest) (*destination, error) {
	if req.DestCwd == "" {
		return nil, fmt.Errorf("%w: falta la carpeta de destino (la resuelve app)", app.ErrMisconfig)
	}
	d := &destination{cwd: req.DestCwd, root: req.DestCwd, fromManifest: req.DestFromManifest}
	if fi, err := os.Stat(d.cwd); err == nil && fi.IsDir() {
		if g := sys.Git(ctx, d.cwd); g != nil {
			d.root = g.Root
			return d, nil
		}
	} else {
		d.warnings = append(d.warnings, warning(domain.WarnGeneric,
			"%s no existe todavía: clona o copia el repo ahí antes de reanudar", text.Sanitize(d.cwd)))
	}
	d.root = rootFromSource(m.Project, d.cwd)
	return d, nil
}

// rootFromSource deduce la raíz de destino cuando no hay repo: si en el
// origen cwd era una subcarpeta de root, se quita el mismo sufijo.
func rootFromSource(src domain.Project, dstCwd string) string {
	if src.Root == src.Cwd || !hasPathPrefix(src.Cwd, src.Root) {
		return dstCwd
	}
	suffix := toSep(strings.TrimPrefix(src.Cwd, strings.TrimRight(src.Root, `/\`)), sys.IsWindowsPath(dstCwd))
	if suffix != "" && strings.HasSuffix(dstCwd, suffix) {
		return strings.TrimSuffix(dstCwd, suffix)
	}
	return dstCwd
}
