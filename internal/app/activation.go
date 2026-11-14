package app

import (
	"context"
	"fmt"
	"slices"

	"copysse/internal/domain"
)

// CommandAccess dice si el comando de una cuenta funciona desde cualquier
// terminal: su lanzador está en la carpeta de comandos y esa carpeta está
// en el PATH. Lo muestran los resultados de crear una cuenta e importar un
// inicio de sesión; los arreglos los ofrece Diagnóstico.
type CommandAccess struct {
	Command    string
	BinDir     string
	Launcher   bool   // el lanzador existe y está al día
	PathKnown  bool   // se pudo comprobar el PATH
	OnPath     bool   // BinDir está en el PATH
	CanAddPath bool   // Diagnóstico puede añadirlo al PATH (Windows)
	PathHint   string // cómo añadirlo a mano (si no se puede)
}

// Ready indica que no hace falta nada más (nil = no aplica).
func (c *CommandAccess) Ready() bool {
	return c == nil || (c.Launcher && (c.OnPath || !c.PathKnown))
}

// activation son los puertos opcionales que dejan los comandos de las
// cuentas listos fuera de las funciones de shell: los lanzadores y el PATH.
// Con launchers nil no hace nada.
type activation struct {
	launchers LauncherInstaller
	path      UserPath
}

// sync pone los lanzadores al día. Un fallo no impide el resto de la
// operación: vuelve como aviso del informe.
func (v activation) sync(ctx context.Context, all []domain.Account) *LauncherReport {
	if v.launchers == nil {
		return nil
	}
	rep, err := v.launchers.SyncLaunchers(ctx, all)
	if rep == nil {
		rep = &LauncherReport{}
	}
	if err != nil {
		rep.Warnings = append(rep.Warnings, domain.Warning{Code: domain.WarnGeneric,
			Text: fmt.Sprintf("no se pudieron actualizar los lanzadores de las cuentas: %v", err)})
	}
	return rep
}

// status es el estado de los lanzadores de all, sin escribir (nil si no hay
// lanzadores o no se pudo comprobar).
func (v activation) status(ctx context.Context, all []domain.Account) *LauncherReport {
	if v.launchers == nil {
		return nil
	}
	rep, err := v.launchers.LauncherStatus(ctx, all)
	if err != nil {
		return nil
	}
	return rep
}

// access dice si cmd funciona desde cualquier terminal según rep (nil si no
// aplica: sin lanzadores, o el comando no es de una cuenta extra).
func (v activation) access(rep *LauncherReport, cmd string) *CommandAccess {
	if rep == nil || !slices.Contains(rep.Commands, cmd) {
		return nil
	}
	ca := &CommandAccess{Command: cmd, BinDir: rep.BinDir, Launcher: rep.Has(cmd)}
	if v.path == nil || rep.BinDir == "" {
		return ca
	}
	on, err := v.path.Contains(rep.BinDir)
	ca.PathKnown, ca.OnPath = err == nil, on
	if !ca.OnPath {
		ca.CanAddPath = v.path.CanAdd()
		ca.PathHint = v.path.Hint(rep.BinDir)
	}
	return ca
}
