package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
)

// ShellInitRequest pide regenerar las funciones de shell y, con Install,
// instalarlas en el archivo de arranque.
type ShellInitRequest struct {
	RC      string // archivo de arranque; "" = el del shell del usuario
	Install bool
}

// ShellInitResult es el resultado de ShellInit.
type ShellInitResult struct {
	Files     []string // archivos de funciones regenerados
	Functions []ShellFunction
	Warnings  []domain.Warning // funciones que tapan ejecutables
	RCErr     error            // no se sabe qué archivo de arranque usar (sin Install)
	Plan      *RCPlan          // estado del archivo de arranque
	Install   bool             // se pidió instalar (lo hace InstallRC)
	// Launchers es el estado de los lanzadores tras regenerar (nil = no hay
	// lanzadores en esta composición).
	Launchers *LauncherReport
	// PathPlan es el cambio del PATH que haría falta para que los
	// lanzadores se encuentren (nil = no hace falta o no se puede: entonces
	// PathHint dice cómo hacerlo a mano).
	PathPlan *PathPlan
	PathHint string
}

// ShellSetup regenera las funciones de shell e instala en el archivo de
// arranque la línea que las carga. Se construye con NewShellSetup.
type ShellSetup struct {
	repo   AccountRepo
	shell  ShellIntegration
	lister ShellLister
	rc     ShellRC
	act    activation
}

// NewShellSetup valida las dependencias y construye el servicio.
func NewShellSetup(repo AccountRepo, sh ShellIntegration, lister ShellLister, rc ShellRC) (*ShellSetup, error) {
	err := requireDeps("ShellSetup", has("Repo", repo != nil), has("Shell", sh != nil),
		has("Lister", lister != nil), has("RC", rc != nil))
	if err != nil {
		return nil, err
	}
	return &ShellSetup{repo: repo, shell: sh, lister: lister, rc: rc}, nil
}

// WithActivation añade los lanzadores y el PATH (opcionales) y devuelve el
// servicio.
func (a *ShellSetup) WithActivation(li LauncherInstaller, up UserPath) *ShellSetup {
	a.act = activation{launchers: li, path: up}
	return a
}

// ShellInit regenera las funciones de shell de todas las cuentas y
// comprueba la línea que las carga en el archivo de arranque (no escribe en
// él: eso lo hace InstallRC).
func (a *ShellSetup) ShellInit(ctx context.Context, req ShellInitRequest) (*ShellInitResult, error) {
	paths, rep, err := regenerate(ctx, a.repo, a.shell, a.act)
	if err != nil {
		return nil, err
	}
	res := &ShellInitResult{Files: paths, Install: req.Install, Launchers: rep}
	if err := a.listFunctions(ctx, res); err != nil {
		return res, err
	}
	a.planPath(ctx, res)
	rc := req.RC
	if rc == "" {
		if rc, err = a.rc.DefaultRC(); err != nil {
			if req.Install {
				return res, err
			}
			res.RCErr = err
			return res, nil
		}
	}
	if res.Plan, err = a.rc.PlanRC(ctx, rc); err != nil {
		return res, err
	}
	return res, nil
}

// planPath prepara el cambio del PATH si hay lanzadores y su carpeta no
// está en él (o, si no se puede cambiar, la pista).
func (a *ShellSetup) planPath(ctx context.Context, res *ShellInitResult) {
	rep, up := res.Launchers, a.act.path
	if rep == nil || up == nil || rep.BinDir == "" || len(rep.Commands) == 0 {
		return
	}
	if on, err := up.Contains(rep.BinDir); err != nil || on {
		return
	}
	if !up.CanAdd() {
		res.PathHint = up.Hint(rep.BinDir)
		return
	}
	if p, err := up.PlanAdd(ctx, rep.BinDir); err == nil && p.Changed {
		res.PathPlan = p
	} else {
		res.PathHint = up.Hint(rep.BinDir)
	}
}

// InstallPath añade, tras confirmarlo con c, la carpeta de los lanzadores
// al PATH del usuario (plan de ShellInit). Sin plan no hace nada.
func (a *ShellSetup) InstallPath(ctx context.Context, p *PathPlan, c Confirmer) (*PathResult, error) {
	if p == nil || !p.Changed || a.act.path == nil {
		return nil, nil
	}
	ask := domain.Confirmation{ID: domain.ConfirmApply, Text: pathQuestion(p.Dir)}
	if err := confirmAll(ctx, c, ask); err != nil {
		return nil, err
	}
	r, err := a.act.path.ApplyAdd(context.WithoutCancel(ctx), p)
	if err != nil {
		return nil, fmt.Errorf("añadir %s al PATH: %w", p.Dir, err)
	}
	return r, nil
}

// pathQuestion es la pregunta antes de añadir dir al PATH del usuario.
func pathQuestion(dir string) string {
	return fmt.Sprintf("¿Añadir %s al PATH de tu usuario? Se guarda una copia del PATH anterior; "+
		"las terminales que abras después encontrarán los comandos de las cuentas.", dir)
}

// listFunctions rellena las funciones generadas y sus avisos.
func (a *ShellSetup) listFunctions(ctx context.Context, res *ShellInitResult) error {
	l := a.lister
	all, err := a.repo.List(ctx, "")
	if err != nil {
		return fmt.Errorf("leer el registro de cuentas: %w", err)
	}
	if res.Functions, err = l.ShellFunctions(all); err != nil {
		return fmt.Errorf("funciones de shell: %w", err)
	}
	for _, f := range res.Functions {
		if w := l.ShadowWarning(f.Command); w != "" && f.Command != string(f.Account.Tool) {
			res.Warnings = append(res.Warnings, domain.Warning{Code: domain.WarnGeneric, Text: w})
		}
	}
	return nil
}

// InstallRC escribe, tras mostrar el cambio a c y confirmarlo, la línea que
// carga las funciones en el archivo de arranque del plan. Si ya está, no
// hace nada (devuelve nil).
func (a *ShellSetup) InstallRC(ctx context.Context, p *RCPlan, c Confirmer) (*RCResult, error) {
	if p == nil {
		return nil, fmt.Errorf("%w: falta el plan del archivo de arranque", ErrMisconfig)
	}
	if p.Current {
		return nil, nil
	}
	ask := domain.Confirmation{ID: domain.ConfirmApply, Text: "¿Escribir?"}
	if err := reviewAndConfirm(ctx, c, &RCPreview{Plan: p}, ask); err != nil {
		return nil, err
	}
	r, err := a.rc.ApplyRC(context.WithoutCancel(ctx), p)
	if err != nil {
		return nil, fmt.Errorf("instalar en %s: %w", p.RC, err)
	}
	if r == nil {
		return nil, errors.New("la instalación en el archivo de arranque no devolvió resultado")
	}
	return r, nil
}
