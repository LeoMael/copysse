package app

import (
	"context"
	"fmt"
	"sort"

	"copysse/internal/domain"
)

// AccountResolver resuelve nombres de cuenta a su carpeta: la principal
// (también cuando la variable de la herramienta apunta a otra cuenta: estás
// dentro de ella) y las registradas. Implementa AccountLookup para Sessions,
// Auth, Credentials, AccountOverview y Doctor. Se construye con
// NewAccountResolver.
type AccountResolver struct {
	tools ToolSource
	repo  AccountRepo
}

var _ AccountLookup = (*AccountResolver)(nil)

// NewAccountResolver valida las dependencias y construye el servicio.
func NewAccountResolver(tools ToolSource, repo AccountRepo) (*AccountResolver, error) {
	if err := requireDeps("AccountResolver", has("Tools", tools != nil), has("Repo", repo != nil)); err != nil {
		return nil, err
	}
	return &AccountResolver{tools: tools, repo: repo}, nil
}

// Resolve devuelve la cuenta: "" o DefaultAccount = la principal (exista o no
// en el registro); cualquier otro nombre debe estar registrado.
func (a *AccountResolver) Resolve(ctx context.Context, tool domain.ToolID, name string) (domain.Account, error) {
	if name == "" {
		name = domain.DefaultAccount
	}
	if err := domain.ValidAccountName(name); err != nil {
		return domain.Account{}, err
	}
	t, err := lookupTool(a.tools, tool)
	if err != nil {
		return domain.Account{}, err
	}
	acc, ok, err := a.repo.Get(ctx, tool, name)
	if err != nil {
		return domain.Account{}, fmt.Errorf("leer el registro de cuentas: %w", err)
	}
	if ok {
		acc.IsDefault = name == domain.DefaultAccount
		return acc, nil
	}
	if name != domain.DefaultAccount {
		return domain.Account{}, unknownAccount(t, name)
	}
	return defaultAccount(t)
}

// MainHome es la carpeta principal por defecto de la herramienta (sin mirar
// su variable de entorno); "" si no tiene carpetas por cuenta.
func (a *AccountResolver) MainHome(tool domain.ToolID) (string, error) {
	t, err := lookupTool(a.tools, tool)
	if err != nil {
		return "", err
	}
	l := t.Layout()
	if l == nil {
		return "", nil
	}
	home, err := l.MainHome()
	if err != nil {
		return "", fmt.Errorf("carpeta principal de %s: %w", tool, err)
	}
	return home, nil
}

// unknownAccount explica que la cuenta no existe (es ErrUnknownAccount).
// Solo sugiere crearla si la herramienta tiene carpetas por cuenta.
func unknownAccount(t Tool, name string) error {
	if !Capabilities(t).Accounts {
		return &unknownAccountError{fmt.Sprintf("%s no tiene cuentas propias en copysse: usa la principal (sin --account)", t.ID())}
	}
	flag := toolArg(t.ID())
	return &unknownAccountError{fmt.Sprintf("no hay ninguna cuenta %s de %s (mira copysse account list%s o créala con copysse account add %s%s)",
		name, t.ID(), flag, name, flag)}
}

// defaultAccount es la cuenta principal de una herramienta sin registrar.
func defaultAccount(t Tool) (domain.Account, error) {
	acc := domain.Account{Tool: t.ID(), Name: domain.DefaultAccount, IsDefault: true}
	l := t.Layout()
	if l == nil {
		return acc, nil
	}
	home, err := l.Home(domain.DefaultAccount)
	if err != nil {
		return domain.Account{}, fmt.Errorf("carpeta principal de %s: %w", t.ID(), err)
	}
	acc.Home = home
	return acc, nil
}

// ListAccounts devuelve la principal y después las registradas, por nombre.
// No falla aunque la variable de la herramienta apunte a otra cuenta
// registrada (estás dentro de ella): la principal se lista con
// AccountRepo.DefaultHome.
func (a *AccountResolver) ListAccounts(ctx context.Context, tool domain.ToolID) ([]domain.Account, error) {
	t, err := lookupTool(a.tools, tool)
	if err != nil {
		return nil, err
	}
	reg, err := a.repo.List(ctx, tool)
	if err != nil {
		return nil, fmt.Errorf("leer el registro de cuentas: %w", err)
	}
	def, rest := splitDefault(t, reg)
	if t.Layout() != nil {
		if def.Home, err = a.repo.DefaultHome(ctx, tool); err != nil {
			return nil, fmt.Errorf("carpeta principal de %s: %w", tool, err)
		}
	}
	sort.SliceStable(rest, func(i, j int) bool { return rest[i].Name < rest[j].Name })
	return append([]domain.Account{def}, rest...), nil
}

// splitDefault separa la principal (registrada o no) del resto de cuentas de t.
func splitDefault(t Tool, reg []domain.Account) (domain.Account, []domain.Account) {
	def := domain.Account{Tool: t.ID(), Name: domain.DefaultAccount, IsDefault: true}
	var rest []domain.Account
	for _, acc := range reg {
		switch {
		case acc.Tool != t.ID():
		case acc.IsMain():
			def = acc
			def.IsDefault = true
		default:
			rest = append(rest, acc)
		}
	}
	return def, rest
}

// regenerate reescribe las funciones de shell con todas las cuentas
// registradas y pone al día los lanzadores (act; un fallo de estos es un
// aviso del informe, no un error).
func regenerate(ctx context.Context, repo AccountRepo, sh ShellIntegration, act activation) ([]string, *LauncherReport, error) {
	all, err := repo.List(ctx, "")
	if err != nil {
		return nil, nil, fmt.Errorf("leer el registro de cuentas: %w", err)
	}
	paths, err := sh.Regenerate(ctx, all)
	if err != nil {
		return nil, nil, fmt.Errorf("regenerar las funciones de shell: %w", err)
	}
	return paths, act.sync(ctx, all), nil
}

// multiLayout devuelve el layout de una herramienta con cuentas múltiples.
func multiLayout(src ToolSource, tool domain.ToolID) (Tool, AccountLayout, error) {
	t, err := lookupTool(src, tool)
	if err != nil {
		return nil, nil, err
	}
	if !Capabilities(t).Accounts {
		return nil, nil, fmt.Errorf("cuentas de %s: %w", tool, ErrUnsupported)
	}
	return t, t.Layout(), nil
}

// checkNewName valida el nombre de una cuenta que se va a crear o quitar.
func checkNewName(name string) error {
	if err := domain.ValidAccountName(name); err != nil {
		return err
	}
	if name == domain.DefaultAccount {
		return fmt.Errorf("la cuenta principal (%s) no se crea ni se quita", domain.DefaultAccount)
	}
	return nil
}
