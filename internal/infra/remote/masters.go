package remote

import (
	"context"
	"sync"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// stopTimeout limita cada `ssh -O stop` (solo habla con un socket local).
const stopTimeout = 2 * time.Second

// Masters son los servidores con los que un proceso abrió (o usó) una
// conexión maestra de ssh, que seguiría viva 60 s después de él. El valor
// cero sirve; se comparte con un puntero.
type Masters struct {
	mu   sync.Mutex
	seen map[string]domain.Server
}

func (m *Masters) add(s domain.Server) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.seen == nil {
		m.seen = map[string]domain.Server{}
	}
	m.seen[s.Target] = s
}

func (m *Masters) take() []domain.Server {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Server
	for _, s := range m.seen {
		out = append(out, s)
	}
	m.seen = nil
	return out
}

// StopMasters pide a las conexiones maestras apuntadas en s.Masters que no
// acepten más órdenes y terminen: si otro copysse tiene una en marcha con
// ella, acaba antes. Nunca conecta ni falla: si ya no están, no hace nada.
func (s SSH) StopMasters(ctx context.Context) {
	if s.Masters == nil || !s.multiplexes() {
		return
	}
	var wg sync.WaitGroup
	for _, srv := range s.Masters.take() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = withAllowedEnv(s.Runner).Run(ctx, sys.Cmd{Bin: s.bin(), Args: s.stopArgs(srv), Timeout: stopTimeout})
		}()
	}
	wg.Wait()
}

func (s SSH) stopArgs(srv domain.Server) []string {
	return []string{"-O", "stop", "-o", "BatchMode=yes", "-o", "ControlPath=" + s.ControlDir + "/%C", "--", srv.Target}
}
