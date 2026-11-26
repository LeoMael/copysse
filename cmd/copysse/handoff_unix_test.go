//go:build !windows

package main

import (
	"bytes"
	"strings"
	"syscall"
	"testing"

	"copysse/internal/domain"
)

// TestHandoffServerSide: las órdenes del servidor empiezan por la marca y
// dan un solo sobre JSON, también al fallar.
func TestHandoffServerSide(t *testing.T) {
	isolate(t)
	prev := syscall.Umask(0o022) // las órdenes del servidor la dejan en 077
	t.Cleanup(func() { syscall.Umask(prev) })
	var out, errb bytes.Buffer
	code := realMain([]string{"handoff", "state", "h-20261124-1830-9f2e"}, &out, &errb)
	first, rest, _ := strings.Cut(out.String(), "\n")
	if code != 0 || first != domain.HandoffMark || !strings.Contains(rest, `"state":"missing"`) {
		t.Fatalf("state: %d %q %s", code, out.String(), errb.String())
	}
	out.Reset()
	code = realMain([]string{"handoff", "pack", "h-20261124-1830-9f2e"}, &out, &errb)
	if first, rest, _ := strings.Cut(out.String(), "\n"); code != 1 || first != domain.HandoffMark || !strings.Contains(rest, `"ok":false`) {
		t.Fatalf("pack de un traspaso que no está: %d %q", code, out.String())
	}
	out.Reset()
	code = realMain([]string{"handoff", "accept"}, &out, &errb)
	if code != 8 || !strings.Contains(out.String(), `"code":"integrity"`) {
		t.Fatalf("accept sin nada en stdin: %d %q", code, out.String())
	}
}
