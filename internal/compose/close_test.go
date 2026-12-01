package compose

import (
	"context"
	"os"
	"runtime"
	"testing"
	"time"

	"copysse/internal/infra/sys"
)

// Close no vuelve hasta que las órdenes canceladas han terminado sus
// programas y borrado sus carpetas temporales.
func TestCloseWaits(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("usa sleep")
	}
	dir, done, err := hubScratch(t.TempDir())()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_, _ = sys.Runner{}.Run(ctx, sys.Cmd{Bin: "sleep", Args: []string{"60"}})
		time.Sleep(50 * time.Millisecond) // lo que tarda en limpiar
		_ = done()
	}()
	for end := time.Now().Add(5 * time.Second); sys.Running() == 0 && time.Now().Before(end); {
		time.Sleep(time.Millisecond)
	}
	if sys.Running() != 1 {
		t.Fatalf("en marcha: %d", sys.Running())
	}
	cancel()
	(&Graph{}).Close()
	if _, err := os.Stat(dir); !os.IsNotExist(err) || sys.Running() != 0 {
		t.Errorf("Close volvió antes: %v, %d en marcha", err, sys.Running())
	}
	<-finished
}
