package codex

import (
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// SharedWarning es el aviso breve de «Copiar mi sesión» con Codex: los dos
// equipos comparten la sesión (Codex renueva el refresh token y su
// documentación no lo prevé para varios equipos), y si uno se queda fuera
// copysse lo dice en Gestión → Cuentas.
const SharedWarning = "los dos equipos comparten la sesión (Codex renueva el refresh token y no es un mecanismo " +
	"oficial): si uno se queda fuera, copysse te lo dirá en Gestión → Cuentas (o en copysse account list) y la vuelves a copiar"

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

// ForkArgs (app.ForkResumer) es `<lanzador> fork ID`: sigue la conversación
// de otra persona como rama nueva (Codex elige el id) y la original no
// cambia. Mismo entorno que ResumeArgs.
func (t *Tool) ForkArgs(acc domain.Account, id string) ([]string, []string) {
	argv, env := t.ResumeArgs(acc, id)
	argv[1] = "fork"
	return argv, env
}

// AuthModes (app.AuthModesDescriber) explica el único modo de Codex para la
// ayuda de `copysse auth`: Copiar mi sesión.
func (t *Tool) AuthModes() string {
	return `  creds  Copiar mi sesión (por defecto): lleva auth.json de la cuenta en un archivo
         cifrado, sin navegador. Los dos equipos comparten la sesión (Codex renueva el
         refresh token): si uno se queda fuera, copysse te lo dirá y la vuelves a copiar.
         Sesión propia en cada equipo: ` + "`codex login --device-auth`" + `.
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
		"Así cada equipo tiene su propia sesión y no hace falta copiar auth.json."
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
