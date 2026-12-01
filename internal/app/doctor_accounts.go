package app

import (
	"errors"
	"io/fs"
	"path/filepath"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// checkToolAccounts revisa las cuentas de t (la principal y las
// registradas, con Accounts.ListAccounts) si t tiene carpetas de cuenta y
// está instalada, es requerida o tiene cuentas registradas. Devuelve las
// cuentas revisadas.
func (c *doctorRun) checkToolAccounts(t Tool, all []domain.Account) []domain.Account {
	id := t.ID()
	if t.Layout() == nil {
		return nil
	}
	if !c.detected[id] && !c.required(id) && !hasAccounts(all, id) {
		return nil
	}
	list, err := c.Accounts.ListAccounts(c.ctx, id)
	if err != nil {
		c.r.add(CheckFail, "cuentas de %s: %v", id, err).on("accounts.list", id, "")
		return nil
	}
	for _, a := range list {
		if a.Active {
			c.r.add(CheckOK, "`%s` a secas abre la cuenta %s (copysse account use)", id, a.Name).
				on("account.active", id, a.Name)
		}
		c.checkAccount(t, a)
	}
	return list
}

// label es "cuenta X" (más la herramienta si no es la de por defecto).
func label(a domain.Account) string {
	if a.Tool == domain.DefaultTool {
		return "cuenta " + a.Name
	}
	return "cuenta " + a.Name + " (" + string(a.Tool) + ")"
}

func (c *doctorRun) checkAccount(t Tool, a domain.Account) {
	l := label(a)
	if !c.checkHome(l, a) {
		return
	}
	c.checkSecretFiles(t, l, a)
	c.checkToken(l, a)
	c.checkTokenShape(t, l, a)
	c.checkTokenUserEnv(t, a)
	c.checkSessionClosed(t, l, a)
	c.checkRunning(t, l, a)
}

// KindSessionClosed es la comprobación de una sesión copiada que se cerró
// en este equipo.
const KindSessionClosed = "account.session"

// SessionClosedHint dice, con los nombres de la app, cómo volver a copiar
// una sesión que se cerró en este equipo (Gestión → Cuentas y Diagnóstico).
const SessionClosedHint = "vuelve a copiar tu sesión: en el otro equipo, Llevar → Cuenta → Copiar mi sesión; " +
	"aquí, Traer → De un archivo"

// checkSessionClosed avisa si la cuenta usa una sesión copiada (modo creds)
// y la herramienta dice que ya no hay sesión (domain.SessionClosed): el
// otro equipo la renovó o caducó. No hay arreglo automático: se vuelve a
// copiar. Solo con la herramienta instalada y fuera de la preparación del
// equipo (pregunta a la herramienta, que tarda).
func (c *doctorRun) checkSessionClosed(t Tool, l string, a domain.Account) {
	if a.AuthMode != domain.AuthCreds || c.req.Setup || !c.detected[a.Tool] {
		return
	}
	prov, ok := As[AuthProvider](t)
	if !ok {
		return
	}
	st, err := prov.Status(c.ctx, a)
	if err != nil || !domain.SessionClosed(a, st) {
		return
	}
	ch := c.r.add(CheckWarn, "%s: la sesión se cerró en este equipo; %s", l, SessionClosedHint).
		on(KindSessionClosed, a.Tool, a.Name)
	ch.Detail = "Los dos equipos comparten la sesión: si uno se queda fuera, copysse te lo dirá en Gestión → Cuentas y " +
		"la vuelves a copiar."
}

// checkHome revisa que la carpeta exista y sus permisos. Devuelve false si
// no se puede seguir revisando la cuenta.
func (c *doctorRun) checkHome(l string, a domain.Account) bool {
	st, err := c.Files.Stat(a.Home)
	switch {
	case errors.Is(err, fs.ErrNotExist) && a.IsMain():
		c.r.add(CheckWarn, "%s: %s no existe (¿%s nunca se ejecutó aquí?)", l, a.Home, a.Tool).
			on("account.home", a.Tool, a.Name)
		return false
	case errors.Is(err, fs.ErrNotExist):
		c.r.add(CheckFail, "%s: %s no existe (créala de nuevo o quítala con `copysse account remove %s%s`)",
			l, a.Home, a.Name, toolArg(a.Tool)).on("account.home", a.Tool, a.Name)
		return false
	case err != nil:
		c.r.add(CheckFail, "%s: %v", l, err).on("account.home", a.Tool, a.Name)
		return false
	case !st.IsDir:
		c.r.add(CheckFail, "%s: %s no es una carpeta", l, a.Home).on("account.home", a.Tool, a.Name)
		return false
	}
	c.homePerms(l, a, st.Perm)
	return true
}

// toolArg es " -t <herramienta>" salvo para la de por defecto.
func toolArg(id domain.ToolID) string {
	if id == "" || id == domain.DefaultTool {
		return ""
	}
	return " -t " + string(id)
}

func (c *doctorRun) homePerms(l string, a domain.Account, mode fs.FileMode) {
	home := a.Home
	switch {
	case !c.Files.UnixPerms():
		c.r.add(CheckOK, "%s: %s", l, home).on("account.perms", a.Tool, a.Name)
	case mode&0o022 != 0:
		c.r.add(CheckFail, "%s: %s tiene permisos %03o (otros pueden escribir); usa chmod 700", l, home, mode).
			on("account.perms", a.Tool, a.Name).chmod(home, 0o700)
	case mode&0o077 != 0:
		c.r.add(CheckWarn, "%s: %s tiene permisos %03o; recomendado 700", l, home, mode).
			on("account.perms", a.Tool, a.Name).chmod(home, 0o700)
	default:
		c.r.add(CheckOK, "%s: %s (%03o)", l, home, mode).on("account.perms", a.Tool, a.Name)
	}
}

// checkSecretFiles exige 600 a los archivos de credenciales que declara la
// herramienta (SecretFiler).
func (c *doctorRun) checkSecretFiles(t Tool, l string, a domain.Account) {
	sf, ok := As[SecretFiler](t)
	if !ok || !c.Files.UnixPerms() {
		return
	}
	for _, p := range sf.SecretFiles(a) {
		st, err := c.Files.Stat(p)
		if err != nil {
			continue
		}
		if st.Perm&0o077 != 0 {
			c.r.add(CheckFail, "%s: %s tiene permisos %03o; debe ser 600 (chmod 600)", l, p, st.Perm).
				on("account.secret", a.Tool, a.Name).chmod(p, 0o600)
		} else {
			c.r.add(CheckOK, "%s: %s con permisos 600", l, filepath.Base(p)).on("account.secret", a.Tool, a.Name)
		}
	}
}

// tokenPath es la ruta del token de la cuenta ("" si no se sabe).
func (c *doctorRun) tokenPath(a domain.Account) string {
	p, err := c.TokenPaths.Path(a.Tool, a.Name)
	if err != nil {
		return ""
	}
	return p
}

// checkToken revisa el archivo de token de copysse de la cuenta.
func (c *doctorRun) checkToken(l string, a domain.Account) {
	tok := c.tokenPath(a)
	if tok == "" {
		return
	}
	st, err := c.Files.Stat(tok)
	if err != nil {
		return
	}
	switch {
	case c.Files.UnixPerms() && st.Perm&0o077 != 0:
		c.r.add(CheckFail, "%s: el token %s tiene permisos %03o; debe ser 600 (chmod 600)", l, tok, st.Perm).
			on("account.token", a.Tool, a.Name).chmod(tok, 0o600)
	case a.IsMain() && a.AuthMode != domain.AuthToken:
		c.r.add(CheckWarn, "%s: hay token en %s pero la cuenta principal no está en modo token; la función `%s` no lo usará",
			l, tok, a.Tool).on("account.token", a.Tool, a.Name)
	default:
		c.r.add(CheckOK, "%s: token en %s", l, tok).on("account.token", a.Tool, a.Name)
	}
}

// checkTokenDir exige 700 a la carpeta de tokens (si ya existe).
func (c *doctorRun) checkTokenDir(list []domain.Account) {
	if len(list) == 0 || !c.Files.UnixPerms() {
		return
	}
	tok := c.tokenPath(list[0])
	if tok == "" {
		return
	}
	dir := filepath.Dir(tok)
	st, err := c.Files.Stat(dir)
	if err != nil {
		return // sin tokens todavía
	}
	if st.Perm&0o077 != 0 {
		c.r.add(CheckFail, "la carpeta de tokens %s tiene permisos %03o; debe ser 700 (chmod 700)", dir, st.Perm).
			on("tokens.dir", "", "").chmod(dir, 0o700)
	} else {
		c.r.add(CheckOK, "carpeta de tokens %s (700)", dir).on("tokens.dir", "", "")
	}
}

// checkRunning cuenta las sesiones abiertas con la cuenta (si la
// herramienta tiene catálogo).
func (c *doctorRun) checkRunning(t Tool, l string, a domain.Account) {
	if n := runningCount(c.ctx, t, a); n > 0 {
		c.r.add(CheckOK, "%s: %d %s ahora", l, n, text.Plural(n, "sesión abierta", "sesiones abiertas")).
			on("account.running", a.Tool, a.Name)
	}
}
