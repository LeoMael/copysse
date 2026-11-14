//go:build windows

package sys

import (
	"context"
	"testing"
)

// TestRunnerHidesConsole: los subprocesos no interactivos del Runner nunca
// abren una ventana de consola (CREATE_NO_WINDOW y HideWindow).
func TestRunnerHidesConsole(t *testing.T) {
	cmd := Runner{}.command(context.Background(), Cmd{Bin: "claude.exe", Args: []string{"auth", "status"}})
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.HideWindow || cmd.SysProcAttr.CreationFlags&createNoWindow == 0 {
		t.Fatalf("SysProcAttr = %+v", cmd.SysProcAttr)
	}
}
