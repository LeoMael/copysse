package present

import (
	"copysse/internal/app"
	"copysse/internal/infra/text"
)

// pwsh es el nombre de PowerShell en app.RCPlan.Shell.
const pwsh = "pwsh"

// RCPreview dibuja el cambio que se va a escribir en el archivo de arranque.
func RCPreview(pv *app.RCPreview) Lines {
	if pv == nil || pv.Plan == nil {
		return nil
	}
	p := pv.Plan
	files := san(p.RC)
	if len(p.Files) > 1 {
		files = sanJoin(p.Files)
	}
	if p.Present && len(p.Files) <= 1 {
		return info("Se reemplazará la línea de copysse en "+files+" por:", "  "+san(p.Line))
	}
	return info("Se añadirá al final de "+files+":", "  "+san(p.Line))
}

// ShellInit dibuja las funciones regeneradas y el estado del archivo de
// arranque (o lo que se instaló).
func ShellInit(r *app.ShellInitResult) Lines {
	if r == nil {
		return nil
	}
	out := Lines{{KindOK, "Generado: " + sanJoin(r.Files)}}
	if len(r.Functions) == 0 {
		out = out.add(KindInfo, "  (todavía no hay funciones: crea una cuenta con `copysse account add NOMBRE`)")
	}
	for _, f := range r.Functions {
		out = out.add(KindInfo, "  "+san(f.Command)+" → "+Dash(f.Home))
	}
	for _, w := range r.Warnings {
		out = out.add(KindWarn, "    ! "+san(w.Text))
	}
	out = append(out, launcherLines(r.Launchers)...)
	out = append(out, pathLines(r)...)
	return append(out, rcLines(r)...)
}

func rcLines(r *app.ShellInitResult) Lines {
	switch {
	case r.RCErr != nil:
		return info("").add(KindWarn, san(r.RCErr.Error()))
	case r.Plan == nil:
		return nil
	case r.Install && r.Plan.Current:
		return info("", san(r.Plan.RC)+" ya carga las funciones de copysse; no cambio nada.")
	case r.Install:
		return info("")
	case r.Plan.Current:
		return info("", san(r.Plan.RC)+" ya las carga. Abre una terminal nueva para ver los cambios.")
	}
	return info("",
		"Para cargarlas en cada terminal: copysse shell-init --install",
		"o añade tú mismo a "+san(r.Plan.RC)+":",
		"  "+san(r.Plan.Line))
}

// RCInstalled dibuja la instalación en el archivo de arranque (InstallRC).
func RCInstalled(p *app.RCPlan, res *app.RCResult) Lines {
	if p == nil || res == nil {
		return nil
	}
	var out Lines
	backups := res.Backups
	if len(backups) == 0 && res.Backup != "" {
		backups = []string{res.Backup}
	}
	for _, b := range backups {
		out = out.add(KindInfo, "Respaldo: "+san(b))
	}
	q := text.QuoteShAlways(p.RC)
	if p.Shell == pwsh {
		q = text.QuotePS(p.RC)
	}
	out = out.add(KindOK, "Listo. Abre una terminal nueva o ejecuta: . "+san(q))
	if p.Shell == pwsh {
		out = out.add(KindInfo,
			"Si PowerShell dice que la ejecución de scripts está deshabilitada, permite los scripts locales con:",
			"  Set-ExecutionPolicy -Scope CurrentUser RemoteSigned")
	}
	return out
}
