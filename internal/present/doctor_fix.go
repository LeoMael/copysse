package present

import (
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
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
	case app.FixTokenUserEnv, app.FixTokenUserEnvUnset:
		return UserEnvResult(&app.UserEnvResult{Var: "la variable", Backup: r.BackupDir,
			Removed: r.Fix.Kind == app.FixTokenUserEnvUnset})
	case app.FixForgetToken:
		out = out.add(KindOK, "Listo: la llave no válida de la cuenta "+san(r.Fix.Account)+" está olvidada.").
			add(KindInfo, "Inicia sesión de nuevo (copysse account login"+loginArgs(domain.Account{Tool: r.Fix.Tool,
				Name: r.Fix.Account})+") o crea otra llave.")
		if r.BackupDir != "" {
			return out.add(KindInfo, "Copia de la llave olvidada: "+san(r.BackupDir)+" (permisos 600; bórrala cuando ya no la necesites).")
		}
		return out
	default:
		out = fixActivationResult(r)
	}
	if r.BackupDir != "" {
		out = out.add(KindInfo, "Respaldo de lo reemplazado: "+san(r.BackupDir))
	}
	return out
}
