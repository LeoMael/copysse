//go:build !windows

package main

import (
	"context"
	"os"
	"syscall"
	"testing"
	"time"
)

// R8: SIGQUIT cancela el comando como Ctrl-C (los defer borran los paquetes
// en claro) y SIGPIPE no mata el proceso.
func TestNotifySignalsQuitAndPipe(t *testing.T) {
	ctx, stop := notifySignals(context.Background())
	defer stop()
	for _, s := range []syscall.Signal{syscall.SIGPIPE, syscall.SIGQUIT} {
		if err := syscall.Kill(os.Getpid(), s); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("SIGQUIT no canceló el contexto")
	}
}
