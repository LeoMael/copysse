package shell

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"copysse/internal/app"
)

// En Windows hay dos PowerShell con perfiles distintos (pwsh 7 en
// Documentos\PowerShell y Windows PowerShell 5.1 en
// Documentos\WindowsPowerShell): la línea de copysse va al perfil
// CurrentUserAllHosts (profile.ps1) de los dos, y se considera instalada
// solo si la carga cada edición presente (desde profile.ps1 o desde el
// Microsoft.PowerShell_profile.ps1 de versiones anteriores).

func (i *Integration) os() string {
	if i.goos != "" {
		return i.goos
	}
	return runtime.GOOS
}

func (i *Integration) look() func(string) (string, error) {
	if i.lookPath != nil {
		return i.lookPath
	}
	return exec.LookPath
}

// psProfiles son las ediciones de PowerShell si rc es uno de los perfiles
// por defecto de Windows (nil si no: entonces solo se toca rc).
func (i *Integration) psProfiles(rc string) []psEdition {
	if i.os() != "windows" || ShellForRC(rc) != PowerShell {
		return nil
	}
	eds, err := windowsEditions(i.look())
	if err != nil {
		return nil
	}
	for _, ed := range eds {
		for _, name := range []string{psAllHosts, psCurrentHost} {
			if strings.EqualFold(filepath.Clean(rc), filepath.Join(ed.dir, name)) {
				return eds
			}
		}
	}
	return nil
}

// editionLoaded dice si alguno de los perfiles de la edición ya carga las
// funciones con la línea actual.
func editionLoaded(ed psEdition) (bool, error) {
	for _, name := range []string{psAllHosts, psCurrentHost} {
		_, current, err := RCStatus(filepath.Join(ed.dir, name))
		if err != nil {
			return false, err
		}
		if current {
			return true, nil
		}
	}
	return false, nil
}

// planEditions planifica la línea en el profile.ps1 de cada edición que
// todavía no la carga. Current = la cargan todas las ediciones presentes.
func planEditions(eds []psEdition) (*app.RCPlan, error) {
	out := &app.RCPlan{Shell: PowerShell, Current: true}
	var plans []*RCPlan
	for _, ed := range eds {
		loaded, err := editionLoaded(ed)
		if err != nil {
			return nil, err
		}
		if ed.present && !loaded {
			out.Current = false
		}
		p, err := PlanRC(filepath.Join(ed.dir, psAllHosts))
		if err != nil {
			return nil, err
		}
		out.Present = out.Present || p.Present || loaded
		if out.Line == "" {
			out.RC, out.Line = p.RC, p.Line
		}
		if !loaded && !p.Current {
			plans = append(plans, p)
			out.Files = append(out.Files, p.RC)
		}
	}
	if len(out.Files) > 0 {
		out.RC = out.Files[0]
	}
	out.State = plans
	return out, nil
}

// applyPlans escribe los planes de planEditions (cada uno con su respaldo).
func applyPlans(plans []*RCPlan) (*app.RCResult, error) {
	res := &app.RCResult{}
	for _, p := range plans {
		r, err := ApplyRC(p)
		if err != nil {
			return res, err
		}
		if r.Backup != "" {
			res.Backups = append(res.Backups, r.Backup)
			if res.Backup == "" {
				res.Backup = r.Backup
			}
		}
		res.Changed = res.Changed || r.Changed
	}
	return res, nil
}

// installedEditions dice si cada edición presente carga las funciones y la
// directiva de ejecución (si se sabe) permite el perfil.
func (i *Integration) installedEditions(ctx context.Context, eds []psEdition) (bool, error) {
	seen := false
	for _, ed := range eds {
		if !ed.present {
			continue
		}
		seen = true
		loaded, err := editionLoaded(ed)
		if err != nil || !loaded {
			return false, err
		}
	}
	if !seen {
		return false, nil
	}
	if i.Policy != nil {
		p, err := i.Policy.ExecutionPolicy(ctx)
		if err == nil && app.PolicyBlocksProfile(p) {
			return false, nil
		}
	}
	return true, nil
}

// errBadRCPlan es un plan que no salió de PlanRC.
var errBadRCPlan = errors.New("plan de instalación en el archivo de arranque no válido")
