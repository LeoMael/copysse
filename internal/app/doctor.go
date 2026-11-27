package app

import (
	"context"
	"fmt"
	"slices"

	"copysse/internal/domain"
)

// CheckLevel es el resultado de una comprobación de Doctor.
type CheckLevel int

// Niveles de una comprobación.
const (
	CheckOK   CheckLevel = iota // todo bien
	CheckWarn                   // aviso
	CheckFail                   // problema
	// CheckInfo es información opcional: no es un problema para quien
	// pregunta (p. ej. copysse fuera del PATH en la app de escritorio).
	CheckInfo
)

// DoctorCheck es una comprobación del informe. Msg puede traer rutas y
// nombres del registro: present lo sanea al mostrarlo. Kind, Tool y Account
// la clasifican para la app de escritorio; Detail explica qué significa y si
// importa ("" = nada que añadir); Fix es su arreglo seguro (nil = no hay).
type DoctorCheck struct {
	Level   CheckLevel
	Msg     string
	Kind    string
	Tool    domain.ToolID
	Account string
	Detail  string
	Fix     *DoctorFix
	// Blocked explica por qué no se puede arreglar sin un administrador
	// (p. ej. una directiva de grupo); "" = no está bloqueada. copysse
	// nunca lo intenta.
	Blocked string
	// Danger marca un aviso de peligro (p. ej. el usuario del servidor
	// puede usar sudo).
	Danger bool
	// CLIHint es la pista para la terminal, con órdenes u opciones de la
	// CLI: va justo después de Detail, tal cual (con su separador), y
	// Detail nunca las nombra. La app de escritorio no la enseña.
	CLIHint string
}

// TerminalDetail es la explicación de c en la terminal: Detail y, a
// continuación, su pista con órdenes de la CLI.
func (c DoctorCheck) TerminalDetail() string { return c.Detail + c.CLIHint }

// DoctorReport es el resultado de Doctor.Run.
type DoctorReport struct{ Checks []DoctorCheck }

// add añade una comprobación y la devuelve para clasificarla (on) y darle un
// arreglo (chmod) en la misma expresión.
func (r *DoctorReport) add(l CheckLevel, format string, a ...any) *DoctorCheck {
	r.Checks = append(r.Checks, DoctorCheck{Level: l, Msg: fmt.Sprintf(format, a...)})
	return &r.Checks[len(r.Checks)-1]
}

// Failures cuenta las comprobaciones fallidas.
func (r *DoctorReport) Failures() int {
	n := 0
	for _, c := range r.Checks {
		if c.Level == CheckFail {
			n++
		}
	}
	return n
}

// DoctorDeps son las dependencias de Doctor. Son obligatorias salvo
// Required, LookPath, Getenv, Perms, CLI, FS, Launchers, Path, Policy,
// Tokens, Modes y UserEnv.
type DoctorDeps struct {
	Tools      ToolSource
	Accounts   AccountLookup
	Repo       AccountRepo
	Registry   RegistryWarner // avisos de la carga del registro
	TokenPaths TokenPather    // archivos de token y su carpeta
	Lister     ShellLister
	Status     ShellStatus
	RC         ShellRC
	Files      FilePerms
	// Required son las herramientas cuya ausencia es un fallo (nil = domain.DefaultTool).
	Required []domain.ToolID
	LookPath func(string) (string, error) // nil = no se busca copysse en el PATH
	Getenv   func(string) string          // nil = entorno vacío
	// Perms arregla permisos (Fix); nil = no se ofrecen esos arreglos.
	Perms PermFixer
	// CLI es el binario de la CLI que se puede instalar en el PATH (Fix) y
	// FS lo instala con respaldo; con cualquiera de los dos nil, no se ofrece.
	CLI CLISource
	FS  Installer
	// Launchers revisa (y Fix crea) los lanzadores de las cuentas; Path, si
	// su carpeta está en el PATH (y en Windows lo añade); Policy, la
	// directiva de ejecución de PowerShell (solo en Windows). nil = no se
	// revisa.
	Launchers LauncherInstaller
	Path      UserPath
	Policy    ExecPolicy
	// Tokens, opcional, deja revisar la forma de las llaves guardadas
	// (token.shape, con TokenValidator) y olvidarlas con respaldo (Fix, si
	// implementa TokenForgetter); Modes guarda entonces el modo de la
	// cuenta. nil = no se revisa.
	Tokens TokenStore
	Modes  AuthModeRecorder
	// UserEnv, opcional, deja revisar (token.userenv) y arreglar la llave
	// de la principal en el entorno del usuario (Windows).
	UserEnv UserEnv
}

// DoctorRequest ajusta una revisión.
type DoctorRequest struct {
	// RC es el archivo de arranque del shell que se revisa ("" = el del
	// shell del usuario).
	RC string
	// Desktop: quien pregunta es la app de escritorio, que no necesita la
	// CLI en el PATH (ese aviso baja a CheckInfo).
	Desktop bool
	// Setup: es la preparación del equipo (Setup.Plan), que revisa también
	// lo que hará falta antes de que haya cuentas extra (PATH de la
	// carpeta de comandos, directiva de PowerShell y perfil).
	Setup bool
}

// Doctor revisa la instalación: herramientas, copysse en el PATH, variables
// que pisan el inicio de sesión, registro de cuentas, carpetas, credenciales
// y tokens con sus permisos, sesiones abiertas y funciones de shell. Todo lo
// propio de cada herramienta lo dicen sus puertos (Layout, SecretFiler,
// TokenEnvVarer, EnvOverrider). Se construye con NewDoctor.
type Doctor struct{ d DoctorDeps }

// NewDoctor valida las dependencias y construye el servicio.
func NewDoctor(d DoctorDeps) (*Doctor, error) {
	err := requireDeps("Doctor", has("Tools", d.Tools != nil), has("Accounts", d.Accounts != nil),
		has("Repo", d.Repo != nil), has("Registry", d.Registry != nil), has("TokenPaths", d.TokenPaths != nil),
		has("Lister", d.Lister != nil), has("Status", d.Status != nil), has("RC", d.RC != nil),
		has("Files", d.Files != nil))
	if err != nil {
		return nil, err
	}
	return &Doctor{d: d}, nil
}

// doctorRun lleva el estado de una revisión.
type doctorRun struct {
	DoctorDeps
	ctx      context.Context
	r        *DoctorReport
	detected map[domain.ToolID]bool
	req      DoctorRequest
}

// Run hace todas las comprobaciones para la CLI. rc es el archivo de
// arranque del shell que se revisa ("" = el del shell del usuario).
func (d *Doctor) Run(ctx context.Context, rc string) (*DoctorReport, error) {
	return d.RunFor(ctx, DoctorRequest{RC: rc})
}

// RunFor hace todas las comprobaciones según req.
func (d *Doctor) RunFor(ctx context.Context, req DoctorRequest) (*DoctorReport, error) {
	c := &doctorRun{DoctorDeps: d.d, ctx: ctx, r: &DoctorReport{}, detected: map[domain.ToolID]bool{}, req: req}
	all, err := c.Repo.List(ctx, "")
	if err != nil {
		c.r.add(CheckFail, "registro de cuentas: %v", err).on("accounts.registry", "", "")
	}
	c.checkTools(all)
	c.checkPath()
	c.checkEnv()
	c.checkRegistry()
	var listed []domain.Account
	for _, t := range c.Tools.All() {
		listed = append(listed, c.checkToolAccounts(t, all)...)
	}
	c.checkTokenDir(listed)
	c.checkShell(all)
	c.checkLaunchers(all)
	finish(c.r, c.DoctorDeps)
	return c.r, nil
}

func (c *doctorRun) required(id domain.ToolID) bool {
	if c.Required == nil {
		return id == domain.DefaultTool
	}
	return slices.Contains(c.Required, id)
}

func (c *doctorRun) getenv(k string) string {
	if c.Getenv == nil {
		return ""
	}
	return c.Getenv(k)
}

// checkTools comprueba que las herramientas estén instaladas: las
// requeridas siempre; las demás, solo si tienen cuentas registradas.
func (c *doctorRun) checkTools(all []domain.Account) {
	for _, t := range c.Tools.All() {
		id := t.ID()
		v, ok := t.Detect(c.ctx)
		c.detected[id] = ok
		switch {
		case ok && v != "":
			c.r.add(CheckOK, "%s %s", id, v).on("tool", id, "")
		case ok:
			c.r.add(CheckOK, "%s instalado", id).on("tool", id, "")
		case c.required(id):
			c.r.add(CheckFail, "no encontré `%s` (o no responde)", id).on("tool", id, "")
		case hasAccounts(all, id):
			c.r.add(CheckWarn, "no encontré `%s` y hay cuentas suyas registradas", id).on("tool", id, "")
		}
	}
}

func hasAccounts(all []domain.Account, id domain.ToolID) bool {
	for _, a := range all {
		if a.Tool == id {
			return true
		}
	}
	return false
}

func (c *doctorRun) checkPath() {
	if c.LookPath == nil {
		return
	}
	p, err := c.LookPath("copysse")
	switch {
	case err == nil:
		c.r.add(CheckOK, "copysse en el PATH: %s", p).on(KindPath, "", "")
	case c.req.Desktop:
		c.r.add(CheckInfo, "copysse no está en el PATH: solo hace falta para usarlo desde la terminal").
			on(KindPath, "", "").installCLI(c.DoctorDeps)
	default:
		c.r.add(CheckWarn, "copysse no está en el PATH (cópialo a ~/.local/bin, por ejemplo)").
			on(KindPath, "", "").installCLI(c.DoctorDeps)
	}
}

// checkEnv avisa de las variables que pisan el inicio de sesión: las que
// declara cada herramienta (EnvOverrider) y su variable de token heredada.
func (c *doctorRun) checkEnv() {
	for _, t := range c.Tools.All() {
		if eo, ok := As[EnvOverrider](t); ok {
			for _, w := range eo.EnvOverrides() {
				c.r.add(CheckWarn, "%s", w.Text).on("env.override", t.ID(), "")
			}
		}
		tv, ok := As[TokenEnvVarer](t)
		if !ok || tv.TokenEnvVar() == "" || c.getenv(tv.TokenEnvVar()) == "" {
			continue
		}
		if c.isMainToken(t, c.getenv(tv.TokenEnvVar())) {
			c.r.add(CheckOK, "%s es la llave de la cuenta principal (en todo Windows)", tv.TokenEnvVar()).
				on("env.token", t.ID(), "")
			continue
		}
		c.r.add(CheckWarn, "%s está definida en tu entorno: la usa el `%s` de la cuenta principal cuando no está en "+
			"modo token; las funciones de copysse la quitan (o la reemplazan por el token de la cuenta)", tv.TokenEnvVar(), t.ID()).
			on("env.token", t.ID(), "")
	}
}

// isMainToken: v es la llave guardada de la principal de t y se usa en
// todo el sistema (UserEnv).
func (c *doctorRun) isMainToken(t Tool, v string) bool {
	if _, ok := userEnvVar(c.UserEnv, t, domain.Account{Tool: t.ID(), Name: domain.DefaultAccount}); !ok || c.Tokens == nil {
		return false
	}
	tok, err := c.Tokens.Token(c.ctx, t.ID(), domain.DefaultAccount)
	return err == nil && tok != "" && sameSecret(tok, v)
}

// checkRegistry muestra los avisos del registro y, si la variable que elige
// la carpeta de una herramienta está definida, qué cuenta usa la principal.
func (c *doctorRun) checkRegistry() {
	ws, err := c.Registry.Warnings(c.ctx)
	if err != nil {
		c.r.add(CheckFail, "registro de cuentas: %v", err).on("accounts.registry", "", "")
	}
	for _, m := range ws {
		c.r.add(CheckWarn, "registro de cuentas: %s", m).on("accounts.registry", "", "")
	}
	for _, t := range c.Tools.All() {
		c.checkEnvHome(t)
	}
}

func (c *doctorRun) checkEnvHome(t Tool) {
	l := t.Layout()
	if l == nil || l.EnvVar() == "" {
		return
	}
	env := c.getenv(l.EnvVar())
	if env == "" {
		return
	}
	if _, _, err := c.Repo.Get(c.ctx, t.ID(), domain.DefaultAccount); err != nil {
		c.r.add(CheckWarn, "%v", err).on("accounts.envhome", t.ID(), "")
		return
	}
	c.r.add(CheckOK, "%s=%s: la cuenta principal usa esa carpeta", l.EnvVar(), env).on("accounts.envhome", t.ID(), "")
}
