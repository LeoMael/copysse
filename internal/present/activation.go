package present

import (
	"fmt"
	"strings"

	"copysse/internal/app"
)

// Comandos de terminal de las cuentas: lanzadores, PATH y directiva de
// PowerShell (ARQUITECTURA.md §6.7).

// CommandAccess dice si el comando de una cuenta ya funciona desde cualquier
// terminal y, si no, qué arreglo de Diagnóstico (o de la CLI) lo deja listo.
func CommandAccess(ca *app.CommandAccess) Lines {
	if ca == nil {
		return nil
	}
	return Lines{accessLine(ca, "")}
}

// accessLine es CommandAccess en una línea, con prefix delante (p. ej. el
// número del paso).
func accessLine(ca *app.CommandAccess, prefix string) Line {
	cmd := san(ca.Command)
	switch {
	case !ca.Launcher:
		return Line{KindWarn, fmt.Sprintf("%s`%s` todavía no funciona en CMD, Git Bash ni los IDE: en Este equipo → Diagnóstico pulsa «%s» "+
			"(o ejecuta copysse shell-init).", prefix, cmd, san(app.LaunchersFixLabel([]string{ca.Command})))}
	case ca.PathKnown && !ca.OnPath && ca.CanAddPath:
		return Line{KindWarn, fmt.Sprintf("%s%s no está en el PATH, así que las terminales no encontrarán `%s`: en Este equipo → Diagnóstico "+
			"pulsa «%s» (o ejecuta copysse shell-init --install).", prefix, san(ca.BinDir), cmd, app.UserPathFixLabel)}
	case ca.PathKnown && !ca.OnPath:
		return Line{KindWarn, fmt.Sprintf("%s%s no está en el PATH, así que las terminales no encontrarán `%s`: %s; "+
			"o carga las funciones en tu shell con copysse shell-init --install.", prefix, san(ca.BinDir), cmd, san(ca.PathHint))}
	}
	return Line{KindOK, fmt.Sprintf("%s`%s` funciona en cualquier terminal nueva (también CMD, Git Bash y los IDE).", prefix, cmd)}
}

// launcherLines dibuja el estado de los lanzadores tras regenerar.
func launcherLines(rep *app.LauncherReport) Lines {
	if rep == nil || (len(rep.Commands) == 0 && len(rep.Removed) == 0) {
		return nil
	}
	var out Lines
	ready := make([]string, 0, len(rep.Commands))
	for _, c := range rep.Commands {
		if rep.Has(c) {
			ready = append(ready, c)
		}
	}
	if len(ready) > 0 {
		out = out.add(KindOK, "Comandos de las cuentas en "+san(rep.BinDir)+": "+sanJoin(ready))
	}
	if len(rep.Missing) > 0 {
		out = out.add(KindWarn, "Sin comando de terminal todavía: "+sanJoin(rep.Missing))
	}
	if len(rep.Removed) > 0 {
		out = out.add(KindInfo, "Comandos quitados: "+sanJoin(rep.Removed))
	}
	return append(out, Warnings(rep.Warnings)...)
}

// pathLines dice qué falta para que las terminales encuentren los comandos.
func pathLines(r *app.ShellInitResult) Lines {
	if r.Launchers == nil || len(r.Launchers.Commands) == 0 {
		return nil
	}
	dir := san(r.Launchers.BinDir)
	switch {
	case r.PathPlan != nil && !r.Install:
		return Lines{{KindWarn, dir + " no está en el PATH: para añadirlo, copysse shell-init --install"}}
	case r.PathHint != "":
		return Lines{{KindWarn, dir + " no está en el PATH: " + san(r.PathHint)}}
	}
	return nil
}

// PathInstalled dibuja el cambio del PATH del usuario (InstallPath).
func PathInstalled(p *app.PathPlan, res *app.PathResult) Lines {
	if p == nil || res == nil || !res.Changed {
		return nil
	}
	out := Lines{{KindOK, "Listo: " + san(p.Dir) + " está en el PATH de tu usuario. Abre una terminal nueva para usar los comandos."}}
	if res.Backup != "" {
		out = out.add(KindInfo, "Copia del PATH anterior: "+san(res.Backup))
	}
	return out
}

// bareLines explica, tras instalar la llave en la principal, qué usa el
// comando normal (sin las funciones de copysse).
func bareLines(r *app.AuthInstallResult) Lines {
	if r.Bare == nil || r.Preview == nil {
		return nil
	}
	cmd := san(r.Preview.Account.Launcher())
	what := AuthLabel(r.Bare, nil)
	if r.Bare.Verified && r.Bare.LoggedIn && r.Bare.Email != "" {
		what += " (" + san(r.Bare.Email) + ")"
	}
	return Lines{{KindWarn, fmt.Sprintf("Sin la llave, el `%s` normal (CMD, Git Bash, los IDE) usa: %s.", cmd, what)}}
}

// fixActivationResult dibuja el resultado de los arreglos de los comandos
// de terminal.
func fixActivationResult(r *app.FixResult) Lines {
	switch r.Fix.Kind {
	case app.FixInstallLaunchers:
		return Lines{{KindOK, "Listo: comandos de las cuentas en " + san(r.Fix.Path) + "."},
			{KindInfo, "Abre una terminal nueva para usarlos."}}
	case app.FixUserPath:
		return Lines{{KindOK, "Listo: " + san(r.Fix.Path) + " está en el PATH de tu usuario."},
			{KindInfo, "Abre una terminal nueva (las que ya están abiertas no ven el cambio)."}}
	case app.FixExecPolicy:
		return Lines{{KindOK, "Listo: PowerShell ya ejecuta los scripts locales de tu usuario (RemoteSigned)."},
			{KindInfo, "Abre una ventana de PowerShell nueva."}}
	case app.FixInstallRC:
		return Lines{{KindOK, "Listo: la línea de copysse está en " + san(strings.Join(r.Written, ", ")) + "."},
			{KindInfo, "Abre una terminal nueva."}}
	}
	return nil
}
