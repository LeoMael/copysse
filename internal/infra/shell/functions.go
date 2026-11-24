package shell

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Function es una función de shell que abre una herramienta con una cuenta.
type Function struct {
	Launch    app.LaunchConfig
	Account   domain.Account
	Command   string // nombre de la función
	Bin       string // ejecutable de la herramienta
	HomeVar   string // variable que elige la carpeta ("" = ninguna)
	Home      string // carpeta de la cuenta
	TokenVar  string // variable del token de copysse ("" = la herramienta no usa token)
	TokenFile string // archivo del token (solo si TokenVar no está vacío)
	// Active: es el comando de la herramienta a secas (Command == Bin), que
	// abre la cuenta activa (copysse account use) en lugar de la principal.
	Active bool
}

// isDefault indica si la función es la de la cuenta principal.
func (f Function) isDefault() bool { return isDefaultAccount(f.Account) }

// setsHomeSh: en zsh/bash solo las cuentas que no son la principal fijan la
// carpeta (la principal hereda la que haya en el entorno).
func (f Function) setsHomeSh() bool { return !f.isDefault() && f.HomeVar != "" }

// setsHomePS: en PowerShell, como en zsh/bash, solo las cuentas que no son
// la principal fijan la carpeta. No depende del entorno del proceso que
// genera el archivo (la app de escritorio y la terminal generarían archivos
// distintos).
func (f Function) setsHomePS() bool {
	return !f.isDefault() && f.HomeVar != "" && f.Home != ""
}

// guardsForeignHome indica si la función debe comprobar, al llamarse, que la
// variable de la carpeta heredada del entorno no apunte a otra cuenta:
//   - la principal con token que no fija su carpeta (setsHome). Si el
//     usuario exportó la variable hacia otra cuenta, pasarle el token de la
//     principal haría que esa cuenta se abriera con la sesión de otra;
//   - la función de la cuenta activa: si la variable apunta a otra carpeta,
//     se respeta (sin token) en lugar de cambiarla en silencio.
func (f Function) guardsForeignHome(setsHome bool) bool {
	if f.Active {
		return f.HomeVar != ""
	}
	return f.isDefault() && f.TokenVar != "" && f.HomeVar != "" && !setsHome
}

// mainHome es la carpeta que se compara con la variable del entorno (la de
// la principal o la de la cuenta activa), sin separadores finales; "" si no
// se conoce.
func (f Function) mainHome() string {
	h := strings.TrimRight(f.Home, `/\`)
	if h == "" || strings.HasSuffix(h, ":") {
		return f.Home
	}
	return h
}

// foreignNotice es el aviso (una línea, a stderr) cuando no se pasa el token.
func (f Function) foreignNotice() string {
	if f.Active {
		return fmt.Sprintf("copysse: %s apunta a otra carpeta; %s se abre con ella, no con la cuenta activa (%s).",
			f.HomeVar, f.Bin, f.Account.Name)
	}
	return fmt.Sprintf("copysse: %s apunta a otra cuenta; %s se abre sin el token de la cuenta principal.",
		f.HomeVar, f.Bin)
}

func isDefaultAccount(a domain.Account) bool {
	return a.IsDefault || a.Name == "" || a.Name == domain.DefaultAccount
}

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Functions devuelve las funciones que se generan para accs, ordenadas por
// herramienta, la principal primero y luego por nombre (la función de la
// cuenta activa va detrás de la propia de la cuenta). Nada sin validar
// llega a los archivos generados.
func (i *Integration) Functions(accs []domain.Account) ([]Function, error) {
	if i.Tokens == nil {
		return nil, ErrNoTokenPather
	}
	sorted := append([]domain.Account(nil), accs...)
	sort.SliceStable(sorted, func(x, y int) bool { return lessAccount(sorted[x], sorted[y]) })
	active := activeTools(sorted)
	var res []Function
	seen := map[string]string{}
	for _, a := range sorted {
		fns, err := i.accountFunctions(a, active)
		if err != nil {
			return nil, err
		}
		for _, f := range fns {
			if other, dup := seen[f.Command]; dup {
				return nil, fmt.Errorf("las cuentas %s y %s usan el mismo comando %s", other, a.Name, f.Command)
			}
			seen[f.Command] = a.Name
			res = append(res, f)
		}
	}
	return res, nil
}

// activeTools son las herramientas con una cuenta activa que no es la principal.
func activeTools(accs []domain.Account) map[domain.ToolID]bool {
	out := map[domain.ToolID]bool{}
	for _, a := range accs {
		if a.Active && !isDefaultAccount(a) {
			out[a.Tool] = true
		}
	}
	return out
}

// accountFunctions son las funciones de una cuenta: la suya y, si es la
// activa, también la del comando de la herramienta a secas. La principal no
// lleva función si otra cuenta de su herramienta está activa.
func (i *Integration) accountFunctions(a domain.Account, active map[domain.ToolID]bool) ([]Function, error) {
	if isDefaultAccount(a) && active[a.Tool] {
		return nil, nil
	}
	f, ok, err := i.function(a)
	if err != nil || !ok {
		return nil, err
	}
	out := []Function{f}
	if a.Active && !f.isDefault() {
		act := f
		act.Command, act.Active = f.Bin, true
		out = append(out, act)
	}
	return out, nil
}

func lessAccount(a, b domain.Account) bool {
	if a.Tool != b.Tool {
		return a.Tool < b.Tool
	}
	if isDefaultAccount(a) != isDefaultAccount(b) {
		return isDefaultAccount(a)
	}
	return a.Name < b.Name
}

// function arma la función de una cuenta; ok = false si no lleva función.
func (i *Integration) function(a domain.Account) (Function, bool, error) {
	if a.Name == "" {
		a.Name = domain.DefaultAccount
	}
	f, ok := i.toolInfo(a)
	if !ok {
		return Function{}, false, nil
	}
	if f.isDefault() {
		if f.TokenVar == "" || a.AuthMode != domain.AuthToken {
			return Function{}, false, nil
		}
		f.Command = f.Bin
	} else if f.HomeVar == "" {
		return Function{}, false, nil
	}
	if err := checkFunction(&f); err != nil {
		return Function{}, false, err
	}
	if f.TokenVar != "" {
		tok, err := i.Tokens.Path(a.Tool, a.Name)
		if err != nil {
			return Function{}, false, fmt.Errorf("cuenta %s: %w", a.Name, err)
		}
		f.TokenFile = tok
	}
	return f, true, nil
}

// toolInfo completa binario y variables según la herramienta; ok = false si
// la herramienta no está registrada o no tiene carpetas por cuenta.
func (i *Integration) toolInfo(a domain.Account) (Function, bool) {
	if i.Tools == nil {
		return Function{}, false
	}
	t, ok := i.Tools.Get(a.Tool)
	if !ok || t == nil || t.Layout() == nil {
		return Function{}, false
	}
	f := Function{Account: a, Command: a.Command, Bin: string(a.Tool), HomeVar: t.Layout().EnvVar(), Home: a.Home}
	if lc, ok := app.As[app.AccountLaunchConfigurer](t); ok {
		f.Launch = lc.AccountLaunch(a)
	}
	if tv, ok := app.As[app.TokenEnvVarer](t); ok {
		f.TokenVar = tv.TokenEnvVar()
	}
	return f, true
}

// checkFunction valida nombre, comando, carpeta y variables.
func checkFunction(f *Function) error {
	a := f.Account
	if err := checkLaunch(a.Name, f.Launch); err != nil {
		return err
	}
	if err := domain.ValidAccountName(a.Name); err != nil {
		return err
	}
	if f.Command == "" {
		f.Command = f.Bin + "-" + a.Name
	}
	if err := domain.ValidCommandName(f.Command); err != nil {
		return fmt.Errorf("cuenta %s: %w", a.Name, err)
	}
	if !f.isDefault() && f.Home == "" {
		return fmt.Errorf("cuenta %s: falta la carpeta en el registro", a.Name)
	}
	for _, v := range []string{f.HomeVar, f.TokenVar} {
		if v != "" && !envName.MatchString(v) {
			return fmt.Errorf("cuenta %s: nombre de variable no válido: %q", a.Name, v)
		}
	}
	if err := domain.ValidCommandName(f.Bin); err != nil {
		return fmt.Errorf("cuenta %s: ejecutable no válido: %w", a.Name, err)
	}
	return nil
}

func checkLaunch(name string, l app.LaunchConfig) error {
	for _, kv := range l.Env {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || !envName.MatchString(k) || strings.ContainsRune(v, 0) {
			return fmt.Errorf("cuenta %s: entorno de lanzamiento no válido", name)
		}
	}
	for _, k := range l.Unset {
		if !envName.MatchString(k) {
			return fmt.Errorf("cuenta %s: variable no válida", name)
		}
	}
	return nil
}
