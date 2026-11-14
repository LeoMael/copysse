//go:build windows

package sys

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

// TestRunPTYWindows: un programa en la ConPTY escribe y RunPTY lo lee. Se
// salta si este Windows no tiene ConPTY (anterior a 10 1809, o CI sin ella).
func TestRunPTYWindows(t *testing.T) {
	var out strings.Builder
	err := Runner{}.RunPTY(context.Background(), Cmd{Bin: "cmd.exe", Args: []string{"/c", "echo hola-pty"}, Timeout: 30 * time.Second},
		func(chunk string, _ io.Writer) error {
			out.WriteString(chunk)
			return nil
		})
	if errors.Is(err, ErrPTYUnavailable) {
		t.Skipf("sin ConPTY: %v", err)
	}
	if err != nil {
		t.Fatalf("RunPTY: %v", err)
	}
	if !strings.Contains(out.String(), "hola-pty") {
		t.Errorf("salida: %q", out.String())
	}
}
