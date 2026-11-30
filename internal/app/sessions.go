package app

import (
	"context"
	"fmt"
	"sort"
	"time"

	"copysse/internal/domain"
)

// SessionsDeps son las dependencias de Sessions. Todas son obligatorias
// salvo Clock (nil = la hora del sistema) y Secrets (nil = no se puede
// exportar para otra persona).
type SessionsDeps struct {
	Tools    ToolSource
	Accounts AccountLookup
	Bundles  BundleIO
	Output   OutputChecker // ¿ya existe la salida? (antes de confirmar)
	Host     LocalHost     // este equipo, para el destino de un ProjectImporter
	FS       Installer
	Secrets  SecretScanner // posibles secretos de lo que es para otra persona
	Clock    func() time.Time
}

// Sessions agrupa los casos de uso de sesiones: listar, exportar e importar.
// Se construye con NewSessions.
type Sessions struct{ d SessionsDeps }

// NewSessions valida las dependencias y construye el servicio.
func NewSessions(d SessionsDeps) (*Sessions, error) {
	err := requireDeps("Sessions", has("Tools", d.Tools != nil), has("Accounts", d.Accounts != nil),
		has("Bundles", d.Bundles != nil), has("Output", d.Output != nil), has("Host", d.Host != nil),
		has("FS", d.FS != nil))
	if err != nil {
		return nil, err
	}
	return &Sessions{d: d}, nil
}

// SessionList es el resultado de ListSessions.
type SessionList struct {
	Account  domain.Account
	Query    SessionQuery
	Sessions []domain.Session
	Warnings []domain.Warning // lo que el catálogo omitió (no fatal)
}

// ListSessions lista las sesiones de una cuenta, de la más reciente a la más antigua.
func (s *Sessions) ListSessions(ctx context.Context, tg Target, q SessionQuery) (*SessionList, error) {
	_, cat, err := port[SessionCatalog](s.d.Tools, tg.Tool, "listar sesiones")
	if err != nil {
		return nil, err
	}
	acc, err := s.resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return nil, err
	}
	list, ws, err := cat.ListSessions(ctx, acc, q)
	if err != nil {
		return nil, fmt.Errorf("listar sesiones de %s: %w", tg.Tool, err)
	}
	list = normalizeSessions(tg.Tool, list)
	if q.Limit > 0 && len(list) > q.Limit {
		list = list[:q.Limit]
	}
	return &SessionList{Account: acc, Query: q, Sessions: list, Warnings: ws}, nil
}

// normalizeSessions fija la herramienta y garantiza el orden por fecha
// descendente (el ID desempata para que el orden sea estable).
func normalizeSessions(tool domain.ToolID, list []domain.Session) []domain.Session {
	out := make([]domain.Session, len(list))
	copy(out, list)
	for i := range out {
		if out[i].Tool == "" {
			out[i].Tool = tool
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].ModTime.Equal(out[j].ModTime) {
			return out[i].ModTime.After(out[j].ModTime)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func (s *Sessions) resolve(ctx context.Context, tool domain.ToolID, name string) (domain.Account, error) {
	acc, err := s.d.Accounts.Resolve(ctx, tool, name)
	if err != nil {
		return domain.Account{}, fmt.Errorf("cuenta de %s: %w", tool, err)
	}
	return acc, nil
}

func (s *Sessions) now() time.Time { return clockNow(s.d.Clock) }
