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
}

// ShellSetup regenera las funciones de shell e instala en el archivo de
// arranque la línea que las carga. Se construye con NewShellSetup.
type ShellSetup struct {
	repo   AccountRepo
	shell  ShellIntegration
	lister ShellLister
	rc     ShellRC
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

// ShellInit regenera las funciones de shell de todas las cuentas y
// comprueba la línea que las carga en el archivo de arranque (no escribe en
// él: eso lo hace InstallRC).
func (a *ShellSetup) ShellInit(ctx context.Context, req ShellInitRequest) (*ShellInitResult, error) {
	paths, err := regenerate(ctx, a.repo, a.shell)
	if err != nil {
		return nil, err
	}
	res := &ShellInitResult{Files: paths, Install: req.Install}
	if err := a.listFunctions(ctx, res); err != nil {
		return res, err
	}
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
