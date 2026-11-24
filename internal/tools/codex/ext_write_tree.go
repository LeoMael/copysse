package codex

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/extfs"
	"copysse/internal/infra/extkit"
)

// destState es el estado de lo que hay en el destino de una instalación.
type destState int

const (
	destMissing destState = iota // no existe
	destSame                     // existe con el mismo contenido
	destDiffers                  // existe con otro contenido
	destUnsafe                   // no se puede escribir de forma segura
)

// treeInspection es lo que se encontró en la carpeta de destino.
type treeInspection struct {
	state    destState
	existing []domain.PayloadFile
	reason   string // por qué es destUnsafe
}

// cleanFiles valida las rutas de la carga (extkit.CleanTree). Una ruta que
// sale de la carpeta es un error: la carga está manipulada.
func cleanFiles(name string, files []domain.PayloadFile) ([]domain.PayloadFile, error) {
	out, err := extkit.CleanTree(files)
	if err != nil {
		return nil, fmt.Errorf("instalar %q: %w", name, err)
	}
	return out, nil
}

// inspectTree mira la carpeta dir y la compara con lo que se quiere instalar.
// Un enlace simbólico en lugar de la carpeta, o dentro de ella, no se toca.
func inspectTree(dir string, want []domain.PayloadFile) treeInspection {
	fi, err := os.Lstat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return treeInspection{state: destMissing}
	case err != nil:
		return unsafeTree(fmt.Sprintf("no se puede comprobar el destino: %v", err))
	case fi.Mode()&fs.ModeSymlink != 0:
		return unsafeTree("el destino es un enlace simbólico y copysse no escribe a través de enlaces")
	case !fi.IsDir():
		return unsafeTree("el destino existe y no es una carpeta")
	}
	files, warns, err := extfs.ReadTree(dir, extfs.Limits{})
	switch {
	case err != nil:
		return unsafeTree(fmt.Sprintf("no se puede leer el destino: %v", err))
	case len(warns) > 0:
		return unsafeTree("el destino tiene enlaces simbólicos o archivos especiales")
	}
	if shape := shapeClash(want, files); shape != "" {
		return unsafeTree(shape)
	}
	state := destDiffers
	if extkit.HashTree(files) == extkit.HashTree(want) {
		state = destSame
	}
	return treeInspection{state: state, existing: files}
}

func unsafeTree(reason string) treeInspection {
	return treeInspection{state: destUnsafe, reason: reason}
}

// shapeClash detecta un archivo nuevo donde hay una carpeta, o al revés.
func shapeClash(want, existing []domain.PayloadFile) string {
	files, dirs := map[string]bool{}, map[string]bool{}
	for _, f := range existing {
		files[f.Path] = true
		for dir := path.Dir(f.Path); dir != "."; dir = path.Dir(dir) {
			dirs[dir] = true
		}
	}
	for _, f := range want {
		if dirs[f.Path] {
			return fmt.Sprintf("en el destino %q es una carpeta y se quiere instalar un archivo", f.Path)
		}
		for dir := path.Dir(f.Path); dir != "."; dir = path.Dir(dir) {
			if files[dir] {
				return fmt.Sprintf("en el destino %q es un archivo y se quiere instalar una carpeta", dir)
			}
		}
	}
	return ""
}

// treeOps son las operaciones de instalar files en dir: un Put por archivo
// con el contenido en línea. Con replace, lo que ya hay se respalda y los
// archivos del destino que ya no existen en la carga se mueven al respaldo.
func treeOps(dir string, files, existing []domain.PayloadFile, replace bool) []fsplan.Op {
	policy := fsplan.KeepExisting
	if replace {
		policy = fsplan.Replace
	}
	var ops []fsplan.Op
	keep := map[string]bool{}
	for _, f := range files {
		keep[f.Path] = true
		ops = append(ops, fsplan.Put{Dst: filepath.Join(dir, filepath.FromSlash(f.Path)),
			Data: append([]byte{}, f.Data...), Perm: filePerm(f), Policy: policy})
	}
	if !replace {
		return ops
	}
	for _, f := range existing {
		if !keep[f.Path] {
			ops = append(ops, fsplan.MoveToBackup{Path: filepath.Join(dir, filepath.FromSlash(f.Path))})
		}
	}
	return ops
}

// filePerm es 0755 si el archivo es ejecutable y 0644 si no.
func filePerm(f domain.PayloadFile) fs.FileMode {
	if f.Executable() {
		return 0o755
	}
	return 0o644
}

// treeTarget es una carpeta de extensión por instalar.
type treeTarget struct {
	p     domain.ExtPayload
	dir   string
	files []domain.PayloadFile
}

// installTree decide qué hacer con la carpeta de destino y lo anota en el plan.
func (pl *extPlanner) installTree(tt treeTarget) {
	in := inspectTree(tt.dir, tt.files)
	switch {
	case in.state == destUnsafe:
		pl.item(tt.p, tt.dir, app.ExtUnsupported, in.reason)
	case in.state == destSame:
		pl.item(tt.p, tt.dir, app.ExtSame, "ya está instalada con el mismo contenido")
	case in.state == destDiffers && !pl.req.Replace:
		pl.item(tt.p, tt.dir, app.ExtKeep, "ya existe con otro contenido: se conserva (usa reemplazar para sustituirla con respaldo)")
	case in.state == destDiffers:
		pl.plan.Install.Ops = append(pl.plan.Install.Ops, treeOps(tt.dir, tt.files, in.existing, true)...)
		pl.item(tt.p, tt.dir, app.ExtReplace, "se reemplaza y la versión anterior va al respaldo")
		pl.noteCode(tt.p, tt.files)
	default:
		pl.plan.Install.Ops = append(pl.plan.Install.Ops, treeOps(tt.dir, tt.files, nil, false)...)
		pl.item(tt.p, tt.dir, app.ExtInstall, "")
		pl.noteCode(tt.p, tt.files)
	}
}

// noteCode avisa de que lo instalado ejecuta código y lo apunta para la
// confirmación.
func (pl *extPlanner) noteCode(p domain.ExtPayload, files []domain.PayloadFile) {
	if !p.Ext.RunsCode && !extkit.RunsCode(files) {
		return
	}
	pl.runs = append(pl.runs, p.Ext.Name)
	pl.warn(domain.WarnRunsCode, "%s lleva scripts que se ejecutarán al usarla", p.Ext.Name)
}
