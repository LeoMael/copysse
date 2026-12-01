package handoff

import (
	"context"
	"io"
	"testing"
	"time"

	"copysse/internal/domain"
)

// hungShell manda algo que no vale y no termina hasta que se cancela.
type hungShell struct{}

func (hungShell) ExecShared(ctx context.Context, _ domain.Server, _ []string, _ io.Reader, out io.Writer) (int, error) {
	_, _ = io.WriteString(out, domain.HandoffMark+"\nesto no es un tar, ni lo parece"+string(make([]byte, 4096)))
	<-ctx.Done()
	return 0, ctx.Err()
}

// Si lo que llega no vale, Pack corta la orden del servidor en vez de esperar
// a que termine sola.
func TestPackStopsServerOnBadReply(t *testing.T) {
	done := make(chan error, 1)
	go func() {
		_, err := Link{SSH: hungShell{}}.Pack(context.Background(), domain.Server{Name: "vps", Target: "u@h"}, "", testID, t.TempDir())
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Error("dio por buena una vuelta rota")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Pack no volvió")
	}
}
