//go:build !windows

package shell

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCachedExecPolicy: la directiva se consulta una vez por arranque y de
// nuevo solo tras cambiarla.
func TestCachedExecPolicy(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "powershell.exe")
	if err := os.WriteFile(bin, []byte(fakePowerShell), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "state"), []byte("Restricted\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := &CachedExecPolicy{Inner: ExecPolicy{Bin: bin}}
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if p, err := c.ExecutionPolicy(ctx); err != nil || p != "Restricted" {
			t.Fatalf("ExecutionPolicy = %q, %v", p, err)
		}
		if s, _, err := c.PolicyLock(ctx); err != nil || s != "" {
			t.Fatalf("PolicyLock = %q, %v", s, err)
		}
	}
	calls := func() int {
		b, _ := os.ReadFile(filepath.Join(dir, "args"))
		return strings.Count(string(b), "\n")
	}
	if n := calls(); n != 2 {
		t.Fatalf("powershell ejecutado %d veces; quiero 2", n)
	}
	if err := c.AllowLocalScripts(ctx); err != nil {
		t.Fatal(err)
	}
	if p, _ := c.ExecutionPolicy(ctx); p != "RemoteSigned" {
		t.Errorf("tras cambiarla: %q", p)
	}
}
