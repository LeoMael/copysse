package app

import (
	"strings"

	"copysse/internal/domain"
)

// checkShell revisa las funciones de shell de las cuentas registradas: que
// no tapen ejecutables, que estén generadas y al día y que el archivo de
// arranque las cargue.
func (c *doctorRun) checkShell(all []domain.Account) {
	lister := c.Lister
	fns, err := lister.ShellFunctions(all)
	if err != nil {
		c.r.add(CheckFail, "funciones de shell: %v", err).on("shell.functions", "", "")
		return
	}
	if len(fns) == 0 {
		c.r.add(CheckOK, "no hay cuentas extra: no hacen falta funciones de shell").on("shell.functions", "", "")
		if c.req.Setup {
			c.checkRC(c.checkPolicy())
		}
		return
	}
	names := make([]string, 0, len(fns))
	for _, f := range fns {
		names = append(names, f.Command)
		if f.Command == string(f.Account.Tool) {
			continue // la del propio comando de la herramienta tapa su ejecutable a propósito
		}
		if w := lister.ShadowWarning(f.Command); w != "" {
			c.r.add(CheckWarn, "%s", w).on("shell.shadow", "", "")
		}
	}
	c.checkUpToDate(all, names)
	c.checkRC(c.checkPolicy())
}

func (c *doctorRun) checkUpToDate(all []domain.Account, names []string) {
	switch up, err := c.Status.UpToDate(c.ctx, all); {
	case err != nil:
		c.r.add(CheckFail, "funciones de shell: %v", err).on("shell.functions", "", "")
	case !up:
		c.r.add(CheckWarn, "las funciones de shell no existen o están desactualizadas: ejecuta `copysse shell-init`").
			on("shell.functions", "", "")
	default:
		c.r.add(CheckOK, "funciones de shell generadas: %s", strings.Join(names, ", ")).on("shell.functions", "", "")
	}
}

// checkRC revisa la línea del archivo de arranque. Si la directiva de
// PowerShell impide cargar el perfil (blocked), tener la línea no basta.
func (c *doctorRun) checkRC(blocked bool) {
	rcPort := c.RC
	rc := c.req.RC
	if rc == "" {
		var err error
		if rc, err = rcPort.DefaultRC(); err != nil {
			c.r.add(CheckWarn, "%v", err).on(KindRC, "", "")
			return
		}
	}
	p, err := rcPort.PlanRC(c.ctx, rc)
	switch {
	case err != nil:
		c.r.add(CheckWarn, "no pude leer %s: %v", rc, err).on(KindRC, "", "")
	case p.Current && blocked:
		c.r.add(CheckWarn, "%s tiene la línea de copysse, pero PowerShell no ejecuta el perfil (mira la directiva de ejecución)",
			rcNames(p)).on(KindRC, "", "")
	case p.Current:
		c.r.add(CheckOK, "%s carga las funciones de copysse", rcNames(p)).on(KindRC, "", "")
	case p.Present:
		c.r.add(CheckWarn, "%s tiene una línea de copysse antigua: ejecuta `copysse shell-init --install`", rcNames(p)).
			on(KindRC, "", "").installRC(rc, p)
	default:
		c.r.add(CheckWarn, "%s no carga las funciones de copysse: ejecuta `copysse shell-init --install`", rcNames(p)).
			on(KindRC, "", "").installRC(rc, p)
	}
}

// rcNames son los archivos de arranque del plan, separados por comas.
func rcNames(p *RCPlan) string {
	if len(p.Files) == 0 {
		return p.RC
	}
	return strings.Join(p.Files, ", ")
}
