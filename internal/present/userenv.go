package present

import (
	"copysse/internal/app"
)

// userEnvLines dicen, tras instalar una llave en la principal (Windows), si
// ya se usa en todo el sistema o cómo hacerlo, y qué se creó.
func userEnvLines(r *app.AuthInstallResult) Lines {
	var out Lines
	for _, s := range r.Seeded {
		out = out.add(KindInfo, "Creado: "+san(s))
	}
	if r.UserEnv != nil {
		return append(out, UserEnvResult(r.UserEnv)...)
	}
	if r.UserEnvOffer {
		out = out.add(KindInfo, "Para que CMD, Git Bash, los IDE y `claude` a secas usen la llave: Este equipo → \""+
			app.UserEnvFixLabel+"\".")
	}
	return out
}

// UserEnvResult dibuja la variable escrita o quitada del entorno del usuario.
func UserEnvResult(r *app.UserEnvResult) Lines {
	if r == nil {
		return nil
	}
	out := Lines{{KindOK, "Listo: la llave de la cuenta principal se usa en todo Windows (" + san(r.Var) +
		" de tu usuario). Abre una terminal o un programa nuevo para que la vea."}}
	if r.Removed {
		out = Lines{{KindOK, "Quitada " + san(r.Var) + " de tu usuario."}}
	}
	if r.Backup != "" {
		out = out.add(KindInfo, "Copia del valor anterior: "+san(r.Backup)+" (bórrala cuando ya no la necesites).")
	}
	return out
}
