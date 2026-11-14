package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// UseResult dice cómo abrir la herramienta con una cuenta y, si se pidió
// una cuenta, qué cambió en el comando de la herramienta a secas.
type UseResult struct {
	Account    domain.Account
	Launcher   string // función de shell o ejecutable
	EnvVar     string // variable que elige la carpeta ("" si no aplica)
	Home       string
	Shell      domain.Shell
	ShellReady bool // las funciones de shell ya se cargan en el rc/profile
	// Switched: el comando de la herramienta a secas (p. ej. "claude") abre
	// ahora esta cuenta (Account.Active) o, si es la principal, vuelve a ella.
	Switched   bool
	ToolCmd    string   // comando de la herramienta a secas
	ShellFiles []string // funciones de shell regeneradas al cambiar
}

// Use resuelve la cuenta y devuelve cómo usarla. Si switchTo es true (se
// nombró una cuenta) la marca como activa de su herramienta: las funciones
// de shell se regeneran para que el comando de la herramienta a secas la
// abra; con la principal ("default") se vuelve a la normalidad.
func (a *Accounts) Use(ctx context.Context, tg Target, sh domain.Shell, switchTo bool) (*UseResult, error) {
	acc, err := a.d.Resolver.Resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return nil, err
	}
	t, err := lookupTool(a.d.Tools, tg.Tool)
	if err != nil {
		return nil, err
	}
	res := &UseResult{Account: acc, Launcher: acc.Launcher(), Home: acc.Home, Shell: sh, ToolCmd: string(t.ID())}
	if l := t.Layout(); l != nil {
		res.EnvVar = l.EnvVar()
	}
	if switchTo {
		if err := a.switchActive(ctx, t, res); err != nil {
			return res, err
		}
	}
	ready, err := a.d.Shell.Installed(ctx)
	if err != nil {
		return nil, fmt.Errorf("comprobar las funciones de shell: %w", err)
	}
	res.ShellReady = ready
	return res, nil
}

// switchActive guarda la cuenta activa y regenera las funciones de shell.
func (a *Accounts) switchActive(ctx context.Context, t Tool, res *UseResult) error {
	if !Capabilities(t).Accounts {
		return fmt.Errorf("cambiar la cuenta activa de %s: %w", t.ID(), ErrUnsupported)
	}
	name := res.Account.Name
	if res.Account.IsMain() {
		name = ""
	}
	if err := a.d.Repo.SetActive(ctx, t.ID(), name); err != nil {
		return fmt.Errorf("guardar la cuenta activa: %w", err)
	}
	res.Switched, res.Account.Active = true, name != ""
	paths, _, err := regenerate(ctx, a.d.Repo, a.d.Shell, a.d.act())
	res.ShellFiles = paths
	if err != nil {
		return fmt.Errorf("cuenta activa guardada, pero: %w", err)
	}
	return nil
}
