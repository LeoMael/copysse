package present

import (
	"fmt"

	"copysse/internal/domain"
)

// Dash es s saneado o "-" si está vacío (celdas de tablas, CLI y TUI).
func Dash(s string) string {
	if s == "" {
		return "-"
	}
	return san(s)
}

// AuthLabel es la etiqueta corta del estado de inicio de sesión de una
// cuenta (columnas de `auth status`, `account list` y la TUI): "-" si la
// herramienta no informa (st nil), "?" si no se pudo comprobar, "sin
// sesión", o el método con el que inició sesión ("con sesión" si no lo dice).
func AuthLabel(st *domain.AuthStatus, err error) string {
	switch {
	case st == nil:
		return "-"
	case err != nil || !st.Verified:
		return "?"
	case !st.LoggedIn:
		return "sin sesión"
	case st.Method == "":
		return "con sesión"
	}
	return san(st.Method)
}

// accountWho nombra una cuenta de este equipo por su nombre y su comando, que
// es lo que la distingue (varias pueden tener el mismo email), con su
// carpeta: «trabajo (`claude-trabajo`, carpeta /home/u/.claude-trabajo)».
func accountWho(acc domain.Account) string {
	return fmt.Sprintf("%s (`%s`, carpeta %s)", san(acc.Name), san(acc.Launcher()), san(acc.Home))
}
