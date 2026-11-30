package jsonv1

import (
	"strconv"

	"copysse/internal/app"
)

// Estados de inicio de sesión de una cuenta (Account.State).
const (
	AccountLoggedIn      = "logged_in"      // la herramienta confirma la sesión
	AccountLoggedOut     = "logged_out"     // la herramienta dice que no hay sesión
	AccountSessionClosed = "session_closed" // la sesión copiada se cerró en este equipo
	AccountNoHome        = "no_home"        // la cuenta ya no tiene carpeta
	AccountUnknown       = "unknown"        // no se pudo comprobar
	AccountNoStatus      = "no_status"      // la herramienta no informa del estado
)

// Account es una cuenta de `account ls` (nunca un token ni una credencial).
type Account struct {
	Tool string `json:"tool"`
	Name string `json:"name"`
	// Number es el número de una cuenta numerada (2, 3…); no va en la
	// principal ni en las que tienen nombre.
	Number int    `json:"number,omitempty"`
	Main   bool   `json:"main"`
	Active bool   `json:"active"`
	Email  string `json:"email,omitempty"`
	// EmailSource: "status" (la sesión que usa la cuenta), "stored" o
	// "remembered" (la sesión guardada o el último conocido).
	EmailSource string `json:"email_source,omitempty"`
	Mode        string `json:"mode,omitempty"` // "login", "token" o "creds"
	State       string `json:"state"`
	Method      string `json:"method,omitempty"` // el que informa la herramienta
	// FormatOnly: solo se comprobó la forma de la llave, no contra el servidor.
	FormatOnly bool   `json:"format_only,omitempty"`
	Home       string `json:"home"`
	Command    string `json:"command"`
	Sessions   int    `json:"sessions"` // -1 = no se pudo contar
}

// AccountListData es `account ls`.
type AccountListData struct {
	Accounts []Account `json:"accounts"`
}

// AccountList traduce AccountOverview.Overview.
func AccountList(rows []app.OverviewRow) AccountListData {
	out := AccountListData{Accounts: []Account{}}
	for _, r := range rows {
		out.Accounts = append(out.Accounts, accountOf(r))
	}
	return out
}

func accountOf(r app.OverviewRow) Account {
	a := r.Account
	out := Account{Tool: string(a.Tool), Name: san(a.Name), Number: accountNumber(a.Name), Main: a.IsMain(), Active: a.Active,
		Mode: string(a.AuthMode), State: accountState(r), Home: san(a.Home),
		Command: san(a.Launcher()), Sessions: r.Sessions}
	if r.Status == nil || r.StatusErr != nil {
		return out
	}
	if r.Status.Email != "" {
		out.Email, out.EmailSource = san(r.Status.Email), string(r.Status.EmailSource)
	}
	if out.State == AccountLoggedIn {
		out.Method, out.FormatOnly = san(r.Status.Method), r.Status.FormatOnly
	}
	return out
}

func accountState(r app.OverviewRow) string {
	switch {
	case !r.HomeExists && !r.Account.IsMain():
		return AccountNoHome
	case r.Status == nil && r.StatusErr == nil:
		return AccountNoStatus
	case r.SessionClosed():
		return AccountSessionClosed
	case r.StatusErr != nil, !r.Status.Verified:
		return AccountUnknown
	case r.Status.LoggedIn:
		return AccountLoggedIn
	}
	return AccountLoggedOut
}

// accountNumber es N si el nombre es el de una cuenta numerada (0 si no).
func accountNumber(name string) int {
	n, err := strconv.Atoi(name)
	if err != nil || n < 2 || strconv.Itoa(n) != name {
		return 0
	}
	return n
}
