package contracttest

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/fsplan"
	"copysse/internal/infra/installer"
	"copysse/internal/infra/sys"
)

// DirBundles es un app.BundleIO de prueba: el "paquete" es una carpeta con
// las entradas copiadas por infra/installer y el manifiesto en memoria. Sirve
// para probar adaptadores antes de tener infra/bundle, sin comprimir ni
// verificar sha256.
type DirBundles struct {
	T         interface{ TempDir() string }
	manifests map[string]app.Manifest
}

var (
	_ app.BundleIO  = (*DirBundles)(nil)
	_ app.LocalHost = (*DirBundles)(nil)
)

// HostHome es la carpeta personal de este equipo.
func (b *DirBundles) HostHome() (string, error) { return os.UserHomeDir() }

// RealPath es sys.RealPath, como en infra/bundle.
func (b *DirBundles) RealPath(p string) (string, error) { return sys.RealPath(p) }

// NewDirBundles crea el BundleIO de prueba.
func NewDirBundles(t interface{ TempDir() string }) *DirBundles {
	return &DirBundles{T: t, manifests: map[string]app.Manifest{}}
}

// Write copia cada entrada (o escribe su contenido en línea) a dst/<Dst> con
// infra/installer.
func (b *DirBundles) Write(ctx context.Context, dst string, m app.Manifest, entries []app.ExportEntry) (*app.BundleInfo, error) {
	var plan fsplan.Plan
	for _, e := range entries {
		if err := checkBundlePath(e.Dst); err != nil {
			return nil, err
		}
		target := filepath.Join(dst, filepath.FromSlash(e.Dst))
		if e.Data != nil {
			plan.Ops = append(plan.Ops, fsplan.Put{Dst: target, Data: e.Data, Policy: fsplan.FailIfExists})
			m.Files = append(m.Files, app.BundleFile{Path: e.Dst, Size: int64(len(e.Data)), Mode: 0o600})
			continue
		}
		fi, err := os.Stat(e.Src)
		if err != nil {
			return nil, fmt.Errorf("entrada %s: %w", e.Dst, err)
		}
		if fi.IsDir() {
			plan.Ops = append(plan.Ops, fsplan.PutTree{Dst: target, Src: e.Src, Policy: fsplan.FailIfExists})
		} else {
			plan.Ops = append(plan.Ops, fsplan.Put{Dst: target, Src: e.Src, Policy: fsplan.FailIfExists})
			m.Files = append(m.Files, app.BundleFile{Path: e.Dst, Size: fi.Size(), Mode: uint32(fi.Mode().Perm())})
		}
	}
	if _, err := (installer.Installer{}).Apply(ctx, plan, fsplan.ApplyOptions{BackupRoot: b.T.TempDir()}); err != nil {
		return nil, fmt.Errorf("escribir el paquete de prueba: %w", err)
	}
	m.Format = 1
	b.manifests[dst] = m
	return &app.BundleInfo{Path: dst, Manifest: m}, nil
}

// Extract devuelve la vista de la carpeta escrita por Write.
func (b *DirBundles) Extract(_ context.Context, src string) (app.ExtractedBundle, error) {
	m, ok := b.manifests[src]
	if !ok {
		return nil, fmt.Errorf("paquete de prueba desconocido: %s", src)
	}
	return &dirView{root: src, m: m}, nil
}

type dirView struct {
	root string
	m    app.Manifest
}

func (v *dirView) Manifest() app.Manifest { return v.m }
func (v *dirView) Root() string           { return v.root }
func (v *dirView) Close() error           { return nil }

func (v *dirView) Open(p string) (io.ReadCloser, error) {
	if err := checkBundlePath(p); err != nil {
		return nil, err
	}
	return os.Open(filepath.Join(v.root, filepath.FromSlash(p)))
}

// checkBundlePath exige rutas internas relativas, con '/' y sin "..".
func checkBundlePath(p string) error {
	if p == "" || strings.Contains(p, `\`) || path.IsAbs(p) || path.Clean(p) != p || strings.HasPrefix(p, "../") || p == ".." {
		return fmt.Errorf("ruta interna no válida en el paquete: %q", p)
	}
	return nil
}
