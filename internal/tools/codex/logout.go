package codex

import (
	"context"
	"fmt"
	"strings"

	"copysse/internal/domain"
)

// Logout (app.AuthLogout) ejecuta `codex logout` con CODEX_HOME de la
// cuenta: borra las credenciales guardadas de esa carpeta. Si Codex dice
// que no había sesión, no es un error.
func (t *Tool) Logout(ctx context.Context, acc domain.Account) error {
	if err := CheckAccountHome(acc); err != nil {
		return err
	}
	res, err := t.run(ctx, acc.Home, "logout")
	if err != nil {
		return err
	}
	if res.code == 0 {
		return nil
	}
	msg := statusText(res.stderr + "\n" + res.stdout)
	if strings.Contains(strings.ToLower(msg), "not logged in") {
		return nil
	}
	if msg == "" {
		msg = "sin detalles"
	}
	return fmt.Errorf("`codex logout` terminó con código %d: %s", res.code, msg)
}

// RevokeGuide (app.RevokeGuider) explica cómo cerrar la sesión de la cuenta
// y por qué un auth.json copiado es un traslado.
func (t *Tool) RevokeGuide(acc domain.Account) string {
	return "Cerrar sesión y revocar (Codex, cuenta " + displayName(acc) + ")\n\n" +
		"En este equipo:\n" +
		"      " + LogoutHint(acc.Launcher(), accountHomeEnv(acc)) + "\n" +
		"    Borra las credenciales guardadas de " + acc.Home + " (auth.json o el llavero,\n" +
		"    según cli_auth_credentials_store).\n\n" +
		"auth.json copiado con copysse (--mode creds): es una credencial TRASLADADA, no\n" +
		"una copia. Codex renueva el refresh token y no admite el mismo auth.json en dos\n" +
		"equipos: en el equipo de origen ejecuta `codex logout` (o deja de usar Codex allí\n" +
		"con esa cuenta). Mejor aún: inicia sesión en cada equipo con\n" +
		"`codex login --device-auth`.\n\n" +
		"En el servidor: una clave de API (OPENAI_API_KEY) se revoca en la plataforma de\n" +
		"OpenAI; para una sesión de ChatGPT, revisa en Configuración > Seguridad si\n" +
		"ofrece cerrar la sesión en todos los dispositivos.\n\n" +
		"Archivos exportados (.copysse-auth): están cifrados, pero equivalen a una\n" +
		"contraseña. Bórralos del USB y no reutilices la frase de paso.\n"
}

func displayName(acc domain.Account) string {
	if acc.Name == "" {
		return domain.DefaultAccount
	}
	return acc.Name
}
