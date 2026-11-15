package present

import (
	"copysse/internal/app"
	"copysse/internal/domain"
)

// browserHere dice primero dónde se abre el navegador al crear la llave
// automática: en ESTE equipo, una vez, para autorizar; el otro equipo solo
// importa el archivo, sin navegador. (El método manual lo dice en el texto
// de la herramienta, TokenGenerator.TokenSetupIntro.)
var browserHere = []string{
	"  Se abre el navegador EN ESTE EQUIPO, una sola vez, para autorizar la llave (si ya tienes",
	"  claude.ai abierto, es un clic en «Autorizar»). En el otro equipo no hará falta navegador:",
	"  solo importarás el archivo.",
	"  Si tu navegador ya tiene claude.ai abierto, solo verás la página «Autorizar»: un clic, sin",
	"  email ni códigos por correo. Si te pide iniciar sesión, es porque el navegador no tiene la",
	"  sesión de claude.ai abierta.",
}

// TokenSetupIntro explica qué hace `auth token setup` antes de ejecutar el
// generador de la herramienta: la cuenta y lo que la herramienta cuenta de
// su token (TokenGenerator.TokenSetupIntro, saneado), que empieza por dónde
// se abre el navegador.
func TokenSetupIntro(ts *app.TokenSetup) Lines {
	if ts == nil {
		return nil
	}
	out := info("Token de larga duración para la cuenta "+san(ts.Account.Name)+" ("+san(ts.Account.Home)+")", "")
	for _, l := range splitLines(ts.Intro) {
		out = out.add(KindInfo, "  "+san(l))
	}
	return out.add(KindInfo, "")
}

// TokenInstallIntro es la primera línea de `auth token install` en una terminal.
func TokenInstallIntro(acc domain.Account) Lines {
	return info("Instalar un token de larga duración de " + san(string(acc.Tool)) + " en la cuenta " + san(acc.Name) +
		" (" + san(acc.Home) + ").")
}

// TokenNextSteps explica cómo seguir tras instalar un token. En el equipo de
// destino (dest) no se repite cómo llevarlo a otro equipo.
func TokenNextSteps(acc domain.Account, dest bool) Lines {
	flag := accountCLIFlags(acc)
	out := info("",
		"Siguientes pasos:",
		"  1. copysse shell-init --install   (una vez; luego abre una terminal nueva)",
		"     Desde entonces `"+san(acc.Launcher())+"` carga el token en cada llamada, sin dejarlo en tu entorno.",
	)
	if !dest {
		out = out.add(KindInfo,
			"  2. Para usarlo en otro equipo:",
			"       copysse auth send HOST"+flag+"                 (por ssh, el token viaja por stdin)",
			"       copysse auth export --mode token"+flag+" -o token.copysse-auth   (cifrado, para USB)",
			"     y allí: copysse auth import token.copysse-auth")
	}
	return out.add(KindInfo, "  Recuerda: el token caduca. Para dejar de usarlo: copysse auth revoke-help"+toolFlag(acc.Tool))
}

// ForgetResult dibuja el token borrado.
func ForgetResult(r *app.ForgetResult) Lines {
	if r == nil {
		return nil
	}
	out := Lines{{KindOK, "Token borrado de este equipo" + inParens(san(r.TokenPath)) + "."}}
	if len(r.ShellFiles) > 0 {
		out = out.add(KindInfo, "Funciones de shell actualizadas: "+sanJoin(r.ShellFiles))
	}
	if r.UserEnvBackup != "" {
		out = out.add(KindOK, "Quitada también de las variables de tu usuario (copia en "+san(r.UserEnvBackup)+").")
	}
	return out.add(KindWarn,
		"El token sigue siendo válido hasta que caduque si existe otra copia (otro equipo, un archivo exportado).").add(KindInfo,
		"Más información: copysse auth revoke-help")
}

// RemindDelete recuerda borrar un archivo de secreto importado.
func RemindDelete(path string, deleted bool) Lines {
	if deleted {
		return Lines{{KindOK, "Borrado " + san(path) + ". (En memorias USB y SSD el borrado no es seguro: el archivo sigue " +
			"cifrado, pero no reutilices la frase de paso.)"}}
	}
	return info("").add(KindWarn, "Recuerda borrar "+san(path)+" del medio donde lo trajiste.")
}

func inParens(s string) string {
	if s == "" {
		return ""
	}
	return " (" + s + ")"
}

// TokenAutoIntro explica `auth token setup --auto` (EXPERIMENTAL) antes de
// empezar.
func TokenAutoIntro(ts *app.TokenSetup) Lines {
	if ts == nil {
		return nil
	}
	return info("Llave de acceso automática para la cuenta "+san(ts.Account.Name)+" ("+san(ts.Account.Home)+")").
		add(KindInfo, browserHere...).add(KindInfo, "",
		"  EXPERIMENTAL: copysse ejecuta el generador de la herramienta sin mostrar su salida.",
		"  1. En el navegador de este equipo (o en el enlace que aparece), pulsa «Autorizar».",
		"  2. Si el navegador muestra un código, pégalo cuando copysse lo pida (no se verá al escribir).",
		"  3. La llave se guarda directamente: nunca se muestra.",
		"")
}

// TokenFlowURL es la URL que hay que abrir para autorizar. copysse no
// abre el navegador (lo abre la herramienta): solo la muestra.
func TokenFlowURL(u string) Lines {
	return info("Si no se abrió el navegador solo, abre este enlace para autorizar:", "  "+san(u))
}

// TokenFlowProgress es un paso de la llave automática.
func TokenFlowProgress(text string) Lines { return info("… " + san(text)) }

// TokenAutoFallback propone el método manual cuando la llave automática no
// funcionó.
func TokenAutoFallback(acc domain.Account) Lines {
	return Lines{{KindWarn, "La llave automática no funcionó. Prueba el método manual (abre la herramienta en esta terminal):"}}.
		add(KindInfo, "  copysse auth token setup"+accountCLIFlags(acc))
}
