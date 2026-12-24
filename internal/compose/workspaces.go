package compose

import (
	"copysse/internal/app"
	"copysse/internal/infra/handoff"
	"copysse/internal/infra/hub"
	"copysse/internal/infra/secret"
)

// wireWorkspaces construye los workspaces, lo suelto y el resumen del servidor
// sobre lo mismo que el almacén.
func (g *Graph) wireWorkspaces() (err error) {
	if g.Workspaces, err = g.workspacesOf(g.Hub); err != nil {
		return err
	}
	g.Loose, err = app.NewLoose(app.LooseDeps{Hub: g.Hub, Skills: g.Skills})
	return err
}

func (g *Graph) workspacesOf(h *app.Hub) (*app.Workspaces, error) {
	return app.NewWorkspaces(app.WorkspacesDeps{Hub: h, Admin: g.serversDeps.Admin, Pairs: hub.Client{SSH: g.ssh, LockWait: hubLockWait()}, Codes: secret.Codes{}})
}

// WorkspacesWith es un Workspaces igual que g.Workspaces pero con otras frases
// de paso (como HubWith, para la app de escritorio).
func (g *Graph) WorkspacesWith(p app.Passphrases) (*app.Workspaces, error) {
	_, h, err := g.HubWith(p)
	if err != nil {
		return nil, err
	}
	return g.workspacesOf(h)
}

// LooseWith es un Loose igual que g.Loose pero con otras frases de paso y otro
// Extensions (los de una sola operación).
func (g *Graph) LooseWith(p app.Passphrases, e *app.Extensions) (*app.Loose, error) {
	_, h, err := g.HubWith(p)
	if err != nil {
		return nil, err
	}
	s, err := g.SkillsWith(e)
	if err != nil {
		return nil, err
	}
	return app.NewLoose(app.LooseDeps{Hub: h, Skills: s})
}

func (g *Graph) wireServerOverview() (err error) {
	g.ServerOverview, err = app.NewServerOverview(app.ServerOverviewDeps{Servers: g.Servers, Workspaces: g.Workspaces,
		Sessions: g.ServerSessions, Loose: g.Loose})
	return err
}

// ServerRunsWith es `server run` con otras frases de paso (la de algo suelto);
// con nil, las de siempre.
func (g *Graph) ServerRunsWith(p app.Passphrases) (_ *app.ServerRuns, err error) {
	loose := g.Loose
	if p != nil {
		if loose, err = g.LooseWith(p, g.Extensions); err != nil {
			return nil, err
		}
	}
	return app.NewServerRuns(app.ServerRunDeps{Handoff: g.Handoff, Content: g.Content, Loose: loose, Work: handoff.Space{}})
}
