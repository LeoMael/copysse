package claude

import (
	"context"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// destination es dónde quedará el proyecto en este equipo.
type destination struct {
	Cwd, Root    string
	FromManifest bool // Cwd lo decidió el paquete (no se pasó --cwd) y se confirmó
	Warnings     []domain.Warning
}

// resolveDest toma la carpeta de destino que app ya resolvió (ruta física)
// y confirmó, y calcula la raíz del proyecto en el destino (con git: solo se
// examina una carpeta confirmada).
func resolveDest(ctx context.Context, req app.ImportRequest, m app.Manifest) (destination, error) {
	if req.DestCwd == "" {
		return destination{}, fmt.Errorf("%w: falta la carpeta de destino (la resuelve app)", app.ErrMisconfig)
	}
	d := destination{Cwd: req.DestCwd, FromManifest: req.DestFromManifest}
	d.Root, d.Warnings = destRoot(ctx, m.Project, d.Cwd)
	return d, nil
}

// destRoot es la raíz git del destino o, sin git, la carpeta de destino sin
// el mismo tramo que separaba cwd y raíz en el origen.
func destRoot(ctx context.Context, src domain.Project, cwd string) (string, []domain.Warning) {
	var warns []domain.Warning
	if isDir(cwd) {
		if g := sys.Git(ctx, cwd); g != nil {
			return g.Root, nil
		}
	} else {
		warns = append(warns, domain.Warning{Code: domain.WarnGeneric,
			Text: fmt.Sprintf("%s no existe todavía: clona o copia el repo ahí antes de reanudar", cwd)})
	}
	if src.Root == src.Cwd || !hasPathPrefix(src.Cwd, src.Root) {
		return cwd, warns
	}
	suffix := toSep(strings.TrimPrefix(src.Cwd, strings.TrimRight(src.Root, `/\`)), sys.IsWindowsPath(cwd))
	if strings.HasSuffix(cwd, suffix) {
		return strings.TrimSuffix(cwd, suffix), warns
	}
	return cwd, warns
}

func hasPathPrefix(p, root string) bool {
	root = strings.TrimRight(root, `/\`)
	return p == root || strings.HasPrefix(p, root+"/") || strings.HasPrefix(p, root+`\`)
}

func toSep(p string, win bool) string {
	if win {
		return strings.ReplaceAll(p, "/", `\`)
	}
	return strings.ReplaceAll(p, `\`, "/")
}
