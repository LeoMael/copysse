package present

import (
	"fmt"

	"copysse/internal/app"
)

// FixResult dibuja el resultado de un arreglo de Doctor (app.Doctor.Fix).
func FixResult(r *app.FixResult) Lines {
	if r == nil {
		return nil
	}
	var out Lines
	switch r.Fix.Kind {
	case app.FixChmod:
		out = out.add(KindOK, fmt.Sprintf("Listo: %s tiene ahora permisos %03o.", san(r.Fix.Path), r.Fix.Mode))
	case app.FixInstallCLI:
		out = out.add(KindOK, "Listo: el comando copysse está en "+san(r.Fix.Path)+".").
			add(KindInfo, "Si la terminal no lo encuentra, añade esa carpeta al PATH y abre una terminal nueva.")
	default:
		out = fixActivationResult(r)
	}
	if r.BackupDir != "" {
		out = out.add(KindInfo, "Respaldo de lo reemplazado: "+san(r.BackupDir))
	}
	return out
}
