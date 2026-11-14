package app

import (
	"context"
	"fmt"
	"strings"

	"copysse/internal/domain"
)

// Tipos de las comprobaciones de los comandos de terminal (lanzadores,
// PATH, directiva de PowerShell y archivo de arranque).
const (
	KindLaunchers = "launcher.files"
	KindUserPath  = "launcher.path"
	KindPolicy    = "shell.policy"
	KindRC        = "shell.rc"
)

// IDs estables de los arreglos de los comandos de terminal.
const (
	FixInstallLaunchersID = "install-launchers"
	FixUserPathID         = "user-path"
	FixExecPolicyID       = "exec-policy"
	FixInstallRCID        = "install-rc"
)

// LaunchersFixLabel es el texto del botón que crea los lanzadores de cmds
// (lo usan Diagnóstico y los resultados que remiten a él).
func LaunchersFixLabel(cmds []string) string {
	if len(cmds) == 0 {
		return "Activar comandos de terminal"
	}
	return "Activar comandos " + strings.Join(cmds, ", ")
}

// UserPathFixLabel es el texto del botón que añade la carpeta al PATH.
const UserPathFixLabel = "Añadir al PATH"

// checkLaunchers revisa que cada cuenta extra tenga su lanzador y que su
// carpeta esté en el PATH.
func (c *doctorRun) checkLaunchers(all []domain.Account) {
	if c.Launchers == nil {
		return
	}
	rep, err := c.Launchers.LauncherStatus(c.ctx, all)
	if err != nil {
		c.r.add(CheckWarn, "lanzadores de las cuentas: %v", err).on(KindLaunchers, "", "")
		return
	}
	if rep == nil || len(rep.Commands) == 0 {
		if rep != nil && c.req.Setup {
			c.checkUserPath(rep)
		}
		return
	}
	for _, w := range rep.Warnings {
		c.r.add(CheckWarn, "%s", w.Text).on(KindLaunchers, "", "")
	}
	if rep.Ready() {
		c.r.add(CheckOK, "comandos de terminal listos en %s: %s", rep.BinDir, strings.Join(rep.Commands, ", ")).
			on(KindLaunchers, "", "")
	} else {
		ch := c.r.add(CheckWarn, "faltan los comandos %s en %s: sin ellos solo funcionan en una terminal que cargue "+
			"las funciones de copysse (no en CMD, Git Bash ni los IDE)", strings.Join(rep.Missing, ", "), rep.BinDir).
			on(KindLaunchers, "", "")
		ch.Fix = &DoctorFix{ID: FixInstallLaunchersID, Kind: FixInstallLaunchers, Path: rep.BinDir,
			Label: LaunchersFixLabel(rep.Missing),
			Text: fmt.Sprintf("¿Crear los comandos %s en %s? Abren la herramienta con su cuenta desde cualquier terminal; "+
				"copysse los quita al quitar la cuenta.", strings.Join(rep.Missing, ", "), rep.BinDir)}
	}
	c.checkUserPath(rep)
}

// checkUserPath revisa que la carpeta de los lanzadores esté en el PATH.
func (c *doctorRun) checkUserPath(rep *LauncherReport) {
	if c.Path == nil || rep.BinDir == "" {
		return
	}
	on, err := c.Path.Contains(rep.BinDir)
	cmds := strings.Join(rep.Commands, ", ")
	if cmds == "" {
		cmds = "los comandos que instale copysse"
	}
	switch {
	case err != nil:
		c.r.add(CheckWarn, "no pude leer el PATH: %v", err).on(KindUserPath, "", "")
	case on:
		c.r.add(CheckOK, "%s está en el PATH", rep.BinDir).on(KindUserPath, "", "")
	case c.Path.CanAdd():
		ch := c.r.add(CheckWarn, "%s no está en el PATH: las terminales no encontrarán %s", rep.BinDir, cmds).
			on(KindUserPath, "", "")
		ch.Fix = &DoctorFix{ID: FixUserPathID, Kind: FixUserPath, Path: rep.BinDir, Label: UserPathFixLabel,
			Text: pathQuestion(rep.BinDir)}
	default:
		ch := c.r.add(CheckWarn, "%s no está en el PATH: las terminales no encontrarán %s", rep.BinDir, cmds).
			on(KindUserPath, "", "")
		ch.Detail = "Para arreglarlo, " + c.Path.Hint(rep.BinDir) + "."
	}
}

// checkPolicy revisa la directiva de ejecución de PowerShell (solo si hay
// Policy, es decir, en Windows) y dice si impide cargar el perfil.
func (c *doctorRun) checkPolicy() bool {
	if c.Policy == nil {
		return false
	}
	p, err := c.Policy.ExecutionPolicy(c.ctx)
	switch {
	case err != nil:
		c.r.add(CheckWarn, "no pude consultar la directiva de ejecución de PowerShell: %v", err).on(KindPolicy, "", "")
		return false
	case PolicyBlocksProfile(p):
		ch := c.r.add(CheckWarn, "PowerShell no ejecuta scripts (directiva %s): no carga las funciones de copysse", p).
			on(KindPolicy, "", "")
		if ch.Blocked = c.policyLock(); ch.Blocked != "" {
			ch.Detail = ch.Blocked
			return true
		}
		ch.Fix = &DoctorFix{ID: FixExecPolicyID, Kind: FixExecPolicy, Label: "Permitir scripts de PowerShell",
			Text: "¿Permitir los scripts locales en PowerShell para tu usuario? Se ejecuta " +
				"`Set-ExecutionPolicy -Scope CurrentUser RemoteSigned` (los scripts descargados siguen necesitando firma)."}
		return true
	}
	c.r.add(CheckOK, "directiva de ejecución de PowerShell: %s", p).on(KindPolicy, "", "")
	return false
}

// policyLock explica, si una directiva de grupo (MachinePolicy o
// UserPolicy) fija la directiva de ejecución y tu usuario no la puede
// cambiar, que hace falta un administrador ("" si no hay ninguna o no se
// sabe). La directiva de LocalMachine no bloquea: CurrentUser la anula.
func (c *doctorRun) policyLock() string {
	pl, ok := c.Policy.(PolicyLocker)
	if !ok {
		return ""
	}
	scope, value, err := pl.PolicyLock(c.ctx)
	if err != nil || scope == "" {
		return ""
	}
	return fmt.Sprintf("La directiva la fija una directiva de grupo del equipo (%s = %s), que tu usuario no puede "+
		"cambiar: hace falta que un administrador la cambie. copysse no lo intenta.", scope, value)
}

// installRC ofrece escribir la línea de copysse en el archivo de arranque.
func (c *DoctorCheck) installRC(rc string, p *RCPlan) *DoctorCheck {
	label := "Activar en la terminal"
	if p.Shell == "pwsh" {
		label = "Activar en PowerShell"
	}
	c.Fix = &DoctorFix{ID: FixInstallRCID, Kind: FixInstallRC, Path: rc, Label: label,
		Text: fmt.Sprintf("¿Añadir a %s la línea que carga las funciones de copysse? Se guarda una copia del archivo anterior.",
			rcNames(p))}
	return c
}

// applyActivation aplica los arreglos de los comandos de terminal.
func (d *Doctor) applyActivation(ctx context.Context, fix DoctorFix, res *FixResult) error {
	switch fix.Kind {
	case FixInstallLaunchers:
		return d.fixLaunchers(ctx, res)
	case FixUserPath:
		p, err := d.d.Path.PlanAdd(ctx, fix.Path)
		if err != nil {
			return err
		}
		r, err := d.d.Path.ApplyAdd(ctx, p)
		if r != nil {
			res.BackupDir = r.Backup
		}
		return err
	case FixExecPolicy:
		return d.d.Policy.AllowLocalScripts(ctx)
	case FixInstallRC:
		return d.fixRC(ctx, fix, res)
	}
	return fmt.Errorf("%w: arreglo desconocido", ErrMisconfig)
}

func (d *Doctor) fixLaunchers(ctx context.Context, res *FixResult) error {
	all, err := d.d.Repo.List(ctx, "")
	if err != nil {
		return fmt.Errorf("leer el registro de cuentas: %w", err)
	}
	rep, err := d.d.Launchers.SyncLaunchers(ctx, all)
	if rep != nil {
		res.Written = rep.Written
		if !rep.Ready() && err == nil {
			err = fmt.Errorf("no se pudieron crear %s", strings.Join(rep.Missing, ", "))
		}
	}
	return err
}

func (d *Doctor) fixRC(ctx context.Context, fix DoctorFix, res *FixResult) error {
	p, err := d.d.RC.PlanRC(ctx, fix.Path)
	if err != nil || p.Current {
		return err
	}
	r, err := d.d.RC.ApplyRC(ctx, p)
	if err != nil {
		return err
	}
	res.Written = p.Files
	if len(res.Written) == 0 {
		res.Written = []string{p.RC}
	}
	if r != nil && r.Backup != "" {
		res.BackupDir = r.Backup
	}
	return nil
}
