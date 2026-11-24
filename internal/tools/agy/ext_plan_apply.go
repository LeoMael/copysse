package agy

// Decidir qué hacer con cada destino (crear, omitir, conservar o reemplazar)
// y describirlo con operaciones fsplan de contenido en línea.

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/extfs"
	"copysse/internal/infra/extkit"
)

// destState es lo que hay en un destino.
type destState int

const (
	destNone    destState = iota // no existe
	destPresent                  // existe, del tipo esperado
	destBlocked                  // existe y es de otro tipo o un enlace: no se toca
)

const sharedSuffix = " (" + sharedNote + ")"

func (b *planBuilder) scopeSuffix() string {
	if b.isolated {
		return " (solo en esta cuenta de agy)"
	}
	return sharedSuffix
}

// installTree planifica una skill: una carpeta entera.
func (b *planBuilder) installTree(p domain.ExtPayload, it app.ExtInstallItem, dir string, tr translation) error {
	it.Dest = dir
	if !b.claim(dir) {
		b.record(p, it, tr, app.ExtKeep, "otra extensión de este mismo lote ya usa ese destino")
		return nil
	}
	cur, state, err := currentTree(dir)
	if err != nil {
		return err
	}
	files := installable(tr.files)
	switch {
	case state == destBlocked:
		b.record(p, it, tr, app.ExtKeep, "el destino existe y no es una carpeta normal (o es un enlace): no se toca")
	case state == destNone:
		b.plan.Install.Ops = append(b.plan.Install.Ops, treePuts(dir, files, fsplan.KeepExisting)...)
		b.record(p, it, tr, app.ExtInstall, join("se instala en "+dir+b.scopeSuffix(), tr.note))
	case extkit.HashTree(cur) == extkit.HashTree(files):
		b.record(p, it, tr, app.ExtSame, "ya existe idéntica; se omite")
	case !b.req.Replace:
		b.record(p, it, tr, app.ExtKeep, "ya existe una distinta en "+dir+"; se conserva (con reemplazar se sustituye y se respalda)")
	default:
		b.replaceTree(p, it, tr, dir, cur, files)
	}
	return nil
}

// replaceTree reemplaza una skill existente: sus archivos se sustituyen con
// respaldo y los que el origen no trae se apartan también al respaldo (así
// la carpeta queda igual que la del origen).
func (b *planBuilder) replaceTree(p domain.ExtPayload, it app.ExtInstallItem, tr translation, dir string, cur, files []domain.PayloadFile) {
	stale := staleFiles(cur, files)
	if pathsClash(files, stale) {
		b.record(p, it, tr, app.ExtKeep, "la estructura de la skill existente choca con la nueva; se conserva")
		return
	}
	ops := treePuts(dir, files, fsplan.Replace)
	for _, s := range stale {
		ops = append(ops, fsplan.MoveToBackup{Path: filepath.Join(dir, filepath.FromSlash(s))})
	}
	b.plan.Install.Ops = append(b.plan.Install.Ops, ops...)
	reason := "se reemplaza lo que hay en " + dir + " (con respaldo)" + b.scopeSuffix()
	b.record(p, it, tr, app.ExtReplace, join(reason, tr.note))
}

// installFile planifica una regla o un agente: un solo archivo.
func (b *planBuilder) installFile(p domain.ExtPayload, it app.ExtInstallItem, dest string, tr translation) error {
	it.Dest = dest
	if !b.claim(dest) {
		b.record(p, it, tr, app.ExtKeep, "otra extensión de este mismo lote ya usa ese destino")
		return nil
	}
	data := tr.files[0].Data
	cur, state, err := currentFile(dest)
	if err != nil {
		return err
	}
	put := func(pol fsplan.Policy) {
		b.plan.Install.Ops = append(b.plan.Install.Ops, fsplan.Put{Dst: dest, Data: append([]byte{}, data...), Perm: 0o644, Policy: pol})
	}
	switch {
	case state == destBlocked:
		b.record(p, it, tr, app.ExtKeep, "el destino existe y no es un archivo normal (o es un enlace): no se toca")
	case state == destNone:
		put(fsplan.KeepExisting)
		b.record(p, it, tr, app.ExtInstall, join("se instala en "+dest+b.scopeSuffix(), tr.note))
	case bytes.Equal(cur, data):
		b.record(p, it, tr, app.ExtSame, "ya existe idéntica; se omite")
	case !b.req.Replace:
		b.record(p, it, tr, app.ExtKeep, "ya existe una distinta en "+dest+"; se conserva (con reemplazar se sustituye y se respalda)")
	default:
		put(fsplan.Replace)
		b.record(p, it, tr, app.ExtReplace, join("se reemplaza "+dest+" (con respaldo)"+b.scopeSuffix(), tr.note))
	}
	return nil
}

// currentTree lee la skill que ya hay en dir.
func currentTree(dir string) ([]domain.PayloadFile, destState, error) {
	fi, err := os.Lstat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, destNone, nil
	case err != nil:
		return nil, 0, fmt.Errorf("comprobar %s: %w", dir, err)
	case !fi.IsDir():
		return nil, destBlocked, nil
	}
	files, warns, err := extfs.ReadTree(dir, extfs.Limits{})
	if err != nil {
		return nil, 0, fmt.Errorf("leer lo que ya hay en %s: %w", dir, err)
	}
	if len(warns) > 0 {
		// Enlaces a carpetas, rotos o hacia fuera dentro de la skill:
		// escribir en su ruta saldría de ella.
		return nil, destBlocked, nil
	}
	return files, destPresent, nil
}

// currentFile lee el archivo que ya hay en p.
func currentFile(p string) ([]byte, destState, error) {
	fi, err := os.Lstat(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, destNone, nil
	case err != nil:
		return nil, 0, fmt.Errorf("comprobar %s: %w", p, err)
	case !fi.Mode().IsRegular():
		return nil, destBlocked, nil
	}
	data, err := extfs.ReadLimited(p, maxMarkdownBytes)
	if err != nil {
		return nil, 0, fmt.Errorf("leer lo que ya hay en %s: %w", p, err)
	}
	return data, destPresent, nil
}

// installable quita los archivos efímeros (.DS_Store, .git…).
func installable(files []domain.PayloadFile) []domain.PayloadFile {
	out := make([]domain.PayloadFile, 0, len(files))
	for _, f := range files {
		if !extkit.IsEphemeral(f.Path) {
			out = append(out, f)
		}
	}
	return out
}

// treePuts describe cada archivo de la skill con su contenido en línea.
func treePuts(dir string, files []domain.PayloadFile, pol fsplan.Policy) []fsplan.Op {
	ops := make([]fsplan.Op, 0, len(files))
	for _, f := range files {
		perm := fs.FileMode(0o644)
		if f.Executable() {
			perm = 0o755
		}
		ops = append(ops, fsplan.Put{Dst: filepath.Join(dir, filepath.FromSlash(f.Path)),
			Data: append([]byte{}, f.Data...), Perm: perm, Policy: pol})
	}
	return ops
}

// staleFiles son las rutas que ya existen y la carga no trae.
func staleFiles(cur, files []domain.PayloadFile) []string {
	keep := map[string]bool{}
	for _, f := range files {
		keep[f.Path] = true
	}
	var out []string
	for _, f := range cur {
		if !keep[f.Path] {
			out = append(out, f.Path)
		}
	}
	return out
}

// pathsClash indica si una ruta nueva y una vieja se contienen entre sí
// (un archivo donde había una carpeta), que fsx no admite en un mismo plan.
func pathsClash(files []domain.PayloadFile, stale []string) bool {
	for _, s := range stale {
		for _, f := range files {
			if strings.HasPrefix(s, f.Path+"/") || strings.HasPrefix(f.Path, s+"/") {
				return true
			}
		}
	}
	return false
}

// join une dos frases del resumen, saltando las vacías.
func join(parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "; ")
}
