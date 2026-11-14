package codex

import (
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// MoveWarning explica por qué copiar auth.json es mover la sesión.
const MoveWarning = "Esto es un traslado, no una copia: Codex renueva el refresh token y la documentación " +
	"pide no compartir el mismo auth.json entre equipos ni trabajos simultáneos. En el equipo de origen " +
	"ejecuta `codex logout` (o deja de usar Codex allí con esa cuenta); si no, una de las dos copias " +
	"acabará perdiendo la sesión."

// LoginGuide explica cómo iniciar sesión sin navegador en la cuenta con
// `codex login --device-auth` (el método recomendado).
func (t *Tool) LoginGuide(acc domain.Account) string {
	return DeviceAuthGuide(acc.Launcher(), accountHomeEnv(acc))
}

// ResumeArgs (app.Resumer) es `<lanzador> resume ID`; si la cuenta no tiene
// función de shell que fije su carpeta (y no es la principal), con
// CODEX_HOME=<carpeta> delante.
func (t *Tool) ResumeArgs(acc domain.Account, id string) ([]string, []string) {
	argv := []string{acc.Launcher(), "resume", id}
	if argv[0] == "" {
		argv[0] = string(domain.ToolCodex)
	}
	if h := accountHomeEnv(acc); h != "" {
		return argv, []string{EnvVar + "=" + h}
	}
	return argv, nil
}

// AuthModes (app.AuthModesDescriber) explica el único modo de Codex para la
// ayuda de `copysse auth`.
func (t *Tool) AuthModes() string {
	return `  creds  copia auth.json de la cuenta. Es un traslado, no una copia: Codex renueva
         el refresh token, así que cierra la sesión en el origen (` + "`codex logout`" + `).
         Para iniciar sesión sin navegador: ` + "`codex login --device-auth`" + `.
`
}

// accountHomeEnv es la carpeta que hay que fijar en CODEX_HOME para la
// cuenta: "" si es la principal o si su función de shell ya la fija.
func accountHomeEnv(acc domain.Account) string {
	if acc.Command != "" || acc.IsMain() {
		return ""
	}
	return acc.Home
}

// DeviceAuthGuide explica el inicio de sesión con código de dispositivo.
// launcher es el comando de la cuenta ("" = "codex") y homeEnv la carpeta a
// fijar en CODEX_HOME ("" = no hace falta).
func DeviceAuthGuide(launcher, homeEnv string) string {
	return "Inicio de sesión sin navegador en este equipo (método oficial, recomendado):\n" +
		"  1. En ChatGPT (web), en Configuración > Seguridad, activa el inicio de sesión con código de dispositivo para Codex.\n" +
		"  2. Aquí ejecuta:\n" +
		"       " + codexCmd(launcher, homeEnv, "login --device-auth") + "\n" +
		"  3. Abre en cualquier otro dispositivo la dirección que muestre e introduce el código.\n" +
		"  4. Comprueba con: " + codexCmd(launcher, homeEnv, "login status") + "\n" +
		"Así cada equipo tiene su propia sesión y no hace falta mover auth.json."
}

// LogoutHint es el comando para cerrar la sesión de una cuenta de Codex.
func LogoutHint(launcher, homeEnv string) string {
	return codexCmd(launcher, homeEnv, "logout")
}

func codexCmd(launcher, homeEnv, args string) string {
	if launcher == "" {
		launcher = string(domain.ToolCodex)
	}
	if homeEnv != "" {
		return EnvVar + "=" + text.QuoteSh(homeEnv) + " " + launcher + " " + args
	}
	return launcher + " " + args
}
