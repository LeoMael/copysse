package desktop

import (
	"path/filepath"
	"sync"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Métodos síncronos del contrato. Wails no pasa contexto a los métodos
// enlazados: usan el de la API, que se cancela al cerrar la ventana.

// Tools son las herramientas registradas, con su versión instalada (las
// comprobaciones van en paralelo) y sus capacidades.
func (a *API) Tools() ([]Tool, error) {
	ts := a.d.Tools.All()
	out := make([]Tool, len(ts))
	var wg sync.WaitGroup
	for i, t := range ts {
		name, exp := app.Describe(t)
		out[i] = Tool{ID: string(t.ID()), Name: san(name), Experimental: exp, Caps: capsOf(app.Capabilities(t)),
			AuthModes: authModesOf(t)}
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, ok := t.Detect(a.base)
			out[i].Version, out[i].Detected = san(v), ok
		}()
	}
	wg.Wait()
	return out, nil
}

// Accounts son las cuentas de tool ("" = de todas).
func (a *API) Accounts(tool string) ([]Account, error) {
	rows, err := a.d.Overview.Overview(a.base, domain.ToolID(tool))
	if err != nil {
		return nil, userError(err)
	}
	out := make([]Account, 0, len(rows))
	for _, r := range rows {
		out = append(out, accountOf(r))
	}
	return out, nil
}

// Sessions lista las sesiones del proyecto (o todas, con all).
func (a *API) Sessions(tool, account, project string, all bool) (SessionList, error) {
	q := app.SessionQuery{All: all}
	if !all {
		if project == "" {
			return SessionList{}, userError(errNoProject)
		}
		real, err := a.d.RealPath(project)
		if err != nil {
			return SessionList{}, userError(err)
		}
		q.Cwd = real
	}
	l, err := a.d.Sessions.ListSessions(a.base, target(tool, account), q)
	if err != nil {
		return SessionList{}, userError(err)
	}
	out := SessionList{Items: make([]Session, 0, len(l.Sessions)), Warnings: lines(present.Warnings(l.Warnings))}
	for _, s := range l.Sessions {
		out.Items = append(out.Items, sessionOf(s))
	}
	return out, nil
}

// DefaultExportPath es la ruta que propone la pantalla de exportar: el
// nombre de app.DefaultBundleName en la carpeta personal (la app de
// escritorio no tiene "carpeta actual").
func (a *API) DefaultExportPath(_, _, project string) (string, error) {
	home, err := a.d.HomeDir()
	if err != nil {
		return "", userError(err)
	}
	return filepath.Join(home, app.DefaultBundleName(project, a.d.Clock())), nil
}

// DefaultAuthExportPath es la ruta que propone la exportación de
// credenciales (app.DefaultAuthFileName en la carpeta personal). El modo
// ya no forma parte del nombre; el argumento se conserva por el contrato.
func (a *API) DefaultAuthExportPath(tool, account, _ string) (string, error) {
	acc, err := a.d.Resolver.Resolve(a.base, domain.ToolID(tool), account)
	if err != nil {
		return "", userError(err)
	}
	home, err := a.d.HomeDir()
	if err != nil {
		return "", userError(err)
	}
	return filepath.Join(home, app.DefaultAuthFileName(acc, a.d.Clock())), nil
}

// Doctor es el informe de diagnóstico.
func (a *API) Doctor() ([]Line, error) {
	rep, err := a.d.Doctor.Run(a.base, "")
	if err != nil {
		return nil, userError(err)
	}
	return lines(present.Doctor(rep)), nil
}

// AuthStatus es el estado del inicio de sesión de una cuenta.
func (a *API) AuthStatus(tool, account string) ([]Line, error) {
	rows, err := a.d.Auth.Status(a.base, target(tool, account), false)
	if err != nil {
		return nil, userError(err)
	}
	return lines(present.AuthStatusTableWith(rows, desktopOpts)), nil
}

// ProvisionItems son los elementos que la herramienta sabe copiar a una
// cuenta nueva y los que copia por defecto (listas vacías si no sabe).
func (a *API) ProvisionItems(tool string) (ProvisionItems, error) {
	t, ok := a.d.Tools.Get(domain.ToolID(tool))
	if !ok {
		return ProvisionItems{}, userError(app.ErrUnknownTool)
	}
	out := ProvisionItems{All: []string{}, Defaults: []string{}}
	if p, ok := app.As[app.AccountProvisioner](t); ok {
		all, defs := p.ProvisionItems()
		out.All, out.Defaults = orEmpty(all), orEmpty(defs)
	}
	return out, nil
}

// InspectBundle extrae y verifica el paquete en un temporal, lee su
// manifiesto y lo borra. No instala nada.
func (a *API) InspectBundle(path string) (BundleSummary, error) {
	in, err := a.d.Sessions.Inspect(a.base, path)
	if err != nil {
		return BundleSummary{}, userError(err)
	}
	return summaryOf(in), nil
}

// PickFile abre el diálogo de abrir un archivo ("" si se cancela).
func (a *API) PickFile(title, pattern string) (string, error) {
	p, err := a.d.Dialogs.OpenFile(title, pattern)
	return p, userError(err)
}

// PickDir abre el diálogo de elegir una carpeta ("" si se cancela).
func (a *API) PickDir(title string) (string, error) {
	p, err := a.d.Dialogs.OpenDir(title)
	return p, userError(err)
}

// SaveFile abre el diálogo de guardar ("" si se cancela).
func (a *API) SaveFile(title, defaultName string) (string, error) {
	p, err := a.d.Dialogs.SaveFile(title, defaultName)
	return p, userError(err)
}

// target es la herramienta y la cuenta ("" = la principal).
func target(tool, account string) app.Target {
	return app.Target{Tool: domain.ToolID(tool), Account: account}
}
