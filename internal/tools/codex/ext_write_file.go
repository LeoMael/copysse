package codex

import (
	"bytes"
	"errors"
	"io/fs"
	"os"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/extfs"
	"copysse/internal/infra/text"
)

// fileTarget es un archivo suelto (prompt o regla) por instalar.
type fileTarget struct {
	p    domain.ExtPayload
	dst  string
	data []byte
}

// inspectFile compara el archivo de destino con lo que se quiere escribir.
// Un enlace simbólico o lo que no es un archivo normal no se toca.
func inspectFile(dst string, want []byte) (destState, string) {
	fi, err := os.Lstat(dst)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return destMissing, ""
	case err != nil:
		return destUnsafe, "no se puede comprobar el destino: " + err.Error()
	case fi.Mode()&fs.ModeSymlink != 0:
		return destUnsafe, "el destino es un enlace simbólico y copysse no escribe a través de enlaces"
	case !fi.Mode().IsRegular():
		return destUnsafe, "el destino existe y no es un archivo normal"
	}
	have, err := extfs.ReadLimited(dst, maxExtFileBytes)
	if err != nil {
		return destUnsafe, "no se puede leer el destino: " + err.Error()
	}
	if bytes.Equal(have, want) {
		return destSame, ""
	}
	return destDiffers, ""
}

// installFile decide qué hacer con el archivo de destino y lo anota en el plan.
func (pl *extPlanner) installFile(ft fileTarget, keepReason string) {
	state, reason := inspectFile(ft.dst, ft.data)
	put := func(policy fsplan.Policy) {
		pl.plan.Install.Ops = append(pl.plan.Install.Ops, fsplan.Put{Dst: ft.dst,
			Data: append([]byte{}, ft.data...), Perm: 0o644, Policy: policy})
	}
	switch {
	case state == destUnsafe:
		pl.item(ft.p, ft.dst, app.ExtUnsupported, reason)
	case state == destSame:
		pl.item(ft.p, ft.dst, app.ExtSame, "ya está instalada con el mismo contenido")
	case state == destDiffers && !pl.req.Replace:
		pl.item(ft.p, ft.dst, app.ExtKeep, keepReason)
	case state == destDiffers:
		put(fsplan.Replace)
		pl.item(ft.p, ft.dst, app.ExtReplace, "se reemplaza y la versión anterior va al respaldo")
	default:
		put(fsplan.KeepExisting)
		pl.item(ft.p, ft.dst, app.ExtInstall, "")
	}
}

// singleFile devuelve el único archivo de la carga, o "" y el motivo.
func singleFile(files []domain.PayloadFile) (domain.PayloadFile, string) {
	if len(files) != 1 {
		return domain.PayloadFile{}, "debe ser un único archivo y la carga trae " + text.Pluralf(len(files), "%d archivo", "%d archivos")
	}
	return files[0], ""
}
