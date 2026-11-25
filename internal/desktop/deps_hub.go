package desktop

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/compose"
)

// Casos de uso del servidor propio (docs/SERVIDOR.md, fase 1) que usa el
// puente, como interfaces: los cumplen app.Servers y app.Hub y, en las
// pruebas, fakes.

// ServersService es app.Servers.
type ServersService interface {
	List(ctx context.Context) ([]app.ServerEntry, error)
	Check(ctx context.Context, name string, c app.Confirmer) (*app.ServerCheckResult, error)
	Setup(ctx context.Context, req app.ServerSetupRequest, c app.Confirmer) (*app.ServerSetupResult, error)
	Add(ctx context.Context, req app.ServerAddRequest) (*app.ServerAddResult, error)
	Remove(ctx context.Context, name string, purge bool, c app.Confirmer) (*app.ServerRemoveResult, error)
}

// HubService es app.Hub.
type HubService interface {
	List(ctx context.Context, req app.PullRequest) (*app.HubListResult, error)
	Deliveries(ctx context.Context, tg app.HubTarget) ([]app.DeliveryLine, error)
	Push(ctx context.Context, req app.PushRequest, c app.Confirmer) (*app.PushResult, error)
	Pull(ctx context.Context, req app.PullRequest, c app.Confirmer) (*app.PullResult, error)
	PushAccount(ctx context.Context, req app.AccountPushRequest, c app.Confirmer) (*app.AccountPushResult, error)
	PullAccount(ctx context.Context, req app.AccountPullRequest, c app.Confirmer) (*app.AccountPullResult, error)
}

// HubDeps son las dependencias del servidor propio. Servers y Hub sirven
// para las lecturas y para lo que no pide frases; With da los dos con las
// frases de paso de una sola operación (el puente no las guarda).
type HubDeps struct {
	Servers ServersService
	Hub     HubService
	With    func(p app.Passphrases) (ServersService, HubService, error)
}

func (h HubDeps) ok() bool { return h.Servers != nil && h.Hub != nil && h.With != nil }

// hubFromGraph son las dependencias reales del servidor propio.
func hubFromGraph(g *compose.Graph) HubDeps {
	return HubDeps{Servers: g.Servers, Hub: g.Hub, With: func(p app.Passphrases) (ServersService, HubService, error) {
		s, h, err := g.HubWith(p)
		if err != nil {
			return nil, nil, err
		}
		return s, h, nil
	}}
}
