package app

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// AddAccountRequest pide crear una cuenta.
type AddAccountRequest struct {
	Tool domain.ToolID
	// Name "" = la siguiente de la numeración (NextAccount: "2", "3"…).
	Name string
	// Command "" = <herramienta>-<nombre>, o <herramienta>N si Name es "".
	Command string
	From    string   // cuenta de la que copiar la configuración ("" = la principal)
	Copy    []string // qué copiar (lo valida el AccountProvisioner); vacío = nada
	// CopyDefaults copia lo que la herramienta copia por defecto
	// (AccountProvisioner.ProvisionItems); se ignora Copy.
	CopyDefaults bool
}

// AddAccountResult es el resultado de Add.
type AddAccountResult struct {
	Preview    *AccountPreview
	Install    *fsplan.Result // nil si no se copió nada
	ShellFiles []string
	LoginGuide string // cómo iniciar sesión en la cuenta nueva ("" si la herramienta no lo explica)
	// Discarded es adonde se movió la carpeta nueva al deshacer un fallo
	// de la copia ("" si se borró o no hubo fallo).
	Discarded string
	// Launchers es el estado de los lanzadores tras crearla y Access, si su
	// comando ya funciona desde cualquier terminal (nil = no aplica).
	Launchers *LauncherReport
	Access    *CommandAccess
}

// Add crea la carpeta de la cuenta, copia la configuración pedida, la
// registra y regenera las funciones de shell, tras mostrar el plan a c y
// confirmarlo. Una vez confirmado no se interrumpe aunque se cancele ctx
// (context.WithoutCancel): o la cuenta queda completa o se deshace.
func (a *Accounts) Add(ctx context.Context, req AddAccountRequest, c Confirmer) (*AddAccountResult, error) {
	pv, err := a.PlanAdd(ctx, req)
	if err != nil {
		return nil, err
	}
	ask := domain.Confirmation{ID: domain.ConfirmCreate, Text: "¿Crear la cuenta?"}
	if err := reviewAndConfirm(ctx, c, pv, ask); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("crear la cuenta: %w", err)
	}
	ctx = context.WithoutCancel(ctx)
	res, err := a.create(ctx, pv)
	if err != nil {
		return res, err
	}
	paths, rep, err := regenerate(ctx, a.d.Repo, a.d.Shell, a.d.act())
	res.ShellFiles, res.Launchers = paths, rep
	res.Access = a.d.act().access(rep, pv.Account.Command)
	if err != nil {
		return res, fmt.Errorf("cuenta creada, pero: %w", err)
	}
	return res, nil
}

// create crea la carpeta de la cuenta ya confirmada, copia la
// configuración y la registra (sin regenerar las funciones). Si falla la
// copia, la carpeta se deshace.
func (a *Accounts) create(ctx context.Context, pv *AccountPreview) (*AddAccountResult, error) {
	res := &AddAccountResult{Preview: pv}
	if err := a.d.Homes.Create(ctx, pv.Account.Home); err != nil {
		return nil, fmt.Errorf("crear la carpeta %s: %w", pv.Account.Home, err)
	}
	if err := a.provision(ctx, pv, res); err != nil {
		return res, err
	}
	if err := a.d.Repo.Save(ctx, pv.Account); err != nil {
		return res, fmt.Errorf("guardar el registro de cuentas: %w", err)
	}
	res.LoginGuide = a.loginGuide(pv.Account)
	return res, nil
}

// provision copia la configuración pedida; si falla, deshace la carpeta
// recién creada (la cuenta no queda a medias ni registrada).
func (a *Accounts) provision(ctx context.Context, pv *AccountPreview, res *AddAccountResult) error {
	if pv.Provision == nil {
		return nil
	}
	r, err := a.d.FS.Apply(ctx, pv.Provision.Install, fsplan.ApplyOptions{Now: clockNow(a.d.Clock)})
	res.Install = r
	if err == nil {
		return nil
	}
	err = fmt.Errorf("copiar la configuración a %s: %w", pv.Account.Home, err)
	bk, derr := a.d.Homes.Discard(context.WithoutCancel(ctx), pv.Account.Home)
	if derr != nil {
		return errors.Join(err, fmt.Errorf("deshacer la carpeta %s: %w", pv.Account.Home, derr))
	}
	res.Discarded = bk
	return err
}

// loginGuide es la guía de inicio de sesión de la herramienta, si la tiene.
func (a *Accounts) loginGuide(acc domain.Account) string {
	t, err := lookupTool(a.d.Tools, acc.Tool)
	if err != nil {
		return ""
	}
	if g, ok := As[LoginGuider](t); ok {
		return g.LoginGuide(acc)
	}
	return ""
}

// PlanAdd valida la petición y describe la cuenta que crearía Add (con la
// copia de configuración), sin crear nada. Con Name vacío usa la siguiente
// de la numeración (NextAccount).
func (a *Accounts) PlanAdd(ctx context.Context, req AddAccountRequest) (*AccountPreview, error) {
	if req.Name != "" {
		if err := checkNewName(req.Name); err != nil {
			return nil, err
		}
	}
	t, layout, err := multiLayout(a.d.Tools, req.Tool)
	if err != nil {
		return nil, err
	}
	if req.Name == "" {
		name, cmd, err := a.NextAccount(ctx, req.Tool)
		if err != nil {
			return nil, err
		}
		req.Name = name
		if req.Command == "" {
			req.Command = cmd
		}
	}
	acc, err := a.newAccount(ctx, layout, req)
	if err != nil {
		return nil, err
	}
	pv := &AccountPreview{Action: AccountAdd, Account: acc}
	if w := a.d.Lister.ShadowWarning(acc.Command); w != "" {
		pv.Warnings = append(pv.Warnings, domain.Warning{Code: domain.WarnGeneric, Text: w})
	}
	if err := a.planProvision(ctx, t, req, pv); err != nil {
		return nil, err
	}
	planSeed(t, pv)
	return pv, nil
}

// planSeed añade al plan los archivos iniciales de la cuenta nueva
// (AccountSeeder), que nunca pisan nada.
func planSeed(t Tool, pv *AccountPreview) {
	s, ok := As[AccountSeeder](t)
	if !ok {
		return
	}
	ops, notes := s.SeedAccount(pv.Account)
	if len(ops) == 0 {
		return
	}
	// Copia: el plan de la copia no se comparte con otra cuenta.
	pp := ProvisionPlan{}
	if pv.Provision != nil {
		pp = *pv.Provision
	}
	pp.Install.Ops = append(append([]fsplan.Op(nil), pp.Install.Ops...), ops...)
	pp.Seeded = append(append([]string(nil), pp.Seeded...), notes...)
	pv.Provision = &pp
}

func (a *Accounts) newAccount(ctx context.Context, layout AccountLayout, req AddAccountRequest) (domain.Account, error) {
	if _, ok, err := a.d.Repo.Get(ctx, req.Tool, req.Name); err != nil || ok {
		if err != nil {
			return domain.Account{}, fmt.Errorf("leer el registro de cuentas: %w", err)
		}
		return domain.Account{}, fmt.Errorf("la cuenta %s de %s ya existe", req.Name, req.Tool)
	}
	cmd := req.Command
	if cmd == "" {
		cmd = fmt.Sprintf("%s-%s", req.Tool, req.Name)
	}
	if err := a.checkCommand(ctx, cmd); err != nil {
		return domain.Account{}, err
	}
	home, err := layout.Home(req.Name)
	if err != nil {
		return domain.Account{}, fmt.Errorf("carpeta de la cuenta %s: %w", req.Name, err)
	}
	exists, err := a.d.Homes.Exists(ctx, home)
	if err != nil {
		return domain.Account{}, fmt.Errorf("comprobar %s: %w", home, err)
	}
	if exists {
		return domain.Account{}, fmt.Errorf("la carpeta %s ya existe: no la piso (muévela o elige otro nombre)", home)
	}
	return domain.Account{Tool: req.Tool, Name: req.Name, Home: home, Command: cmd}, nil
}

// reservedCommand es el nombre de copysse, que ninguna cuenta puede tapar.
const reservedCommand = "copysse"

// checkCommand valida el nombre de la función de shell: identificador
// seguro, distinto de copysse y del comando de cualquier herramienta
// registrada (esos los gestiona copysse account use), y de la función de
// otra cuenta (de cualquier herramienta).
func (a *Accounts) checkCommand(ctx context.Context, cmd string) error {
	if err := domain.ValidCommandName(cmd); err != nil {
		return err
	}
	// copysse-* y copysse_* también: el lanzador de la cuenta se llamaría
	// como la propia CLI (multi-call, infra/launcher).
	if cmd == reservedCommand || strings.HasPrefix(cmd, reservedCommand+"-") || strings.HasPrefix(cmd, reservedCommand+"_") {
		return fmt.Errorf("el comando %s está reservado: elige otro con --command", cmd)
	}
	for _, t := range a.d.Tools.All() {
		if cmd == string(t.ID()) {
			return fmt.Errorf("el comando %s es el de la herramienta %s y está reservado (para que %s abra otra cuenta usa "+
				"copysse account use NOMBRE%s): elige otro con --command", cmd, t.ID(), cmd, toolArg(t.ID()))
		}
	}
	all, err := a.d.Repo.List(ctx, "")
	if err != nil {
		return fmt.Errorf("leer el registro de cuentas: %w", err)
	}
	for _, other := range all {
		if !other.IsMain() && other.Launcher() == cmd {
			return fmt.Errorf("el comando %s ya lo usa la cuenta %s de %s: elige otro con --command", cmd, other.Name, other.Tool)
		}
	}
	return nil
}

func (a *Accounts) planProvision(ctx context.Context, t Tool, req AddAccountRequest, pv *AccountPreview) error {
	prov, ok := As[AccountProvisioner](t)
	if !ok {
		if len(req.Copy) > 0 && !req.CopyDefaults {
			return fmt.Errorf("--copy: %s no sabe copiar configuración entre cuentas", req.Tool)
		}
		return nil
	}
	items := req.Copy
	if req.CopyDefaults {
		_, items = prov.ProvisionItems()
	}
	if len(items) == 0 {
		return nil
	}
	from, err := a.d.Resolver.Resolve(ctx, req.Tool, req.From)
	if err != nil {
		return err
	}
	pp, err := prov.PlanProvision(ctx, from, pv.Account, items)
	if err != nil {
		return fmt.Errorf("planificar la copia desde %s: %w", from.Name, err)
	}
	pv.From, pv.Provision = &from, pp
	if pp != nil {
		pv.Warnings = append(pv.Warnings, pp.Warnings...)
	}
	return nil
}
