//go:build !windows

package claude

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/secretwrite"
	"copysse/internal/infra/sys"
)

// countingClaude es un `claude` falso que anota cada ejecución.
func countingClaude(t *testing.T) (bin, calls string) {
	t.Helper()
	dir := t.TempDir()
	calls = filepath.Join(dir, "calls")
	bin = filepath.Join(dir, "claude")
	script := "#!/bin/sh\necho \"$1\" >> \"" + calls + "\"\n" +
		"if [ \"$1\" = --version ]; then echo '2.1.0 (Claude Code)'; exit 0; fi\n" +
		"echo '{\"loggedIn\":true,\"authMethod\":\"claude.ai\",\"email\":\"ana@example.com\"}'\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin, calls
}

func countCalls(t *testing.T, calls string) int {
	t.Helper()
	b, _ := os.ReadFile(calls)
	return strings.Count(string(b), "\n")
}

// TestStatusCache: con StatusTTL, el estado y la versión no repiten el
// subproceso hasta que caducan o se vacía la caché.
func TestStatusCache(t *testing.T) {
	base := isolate(t)
	bin, calls := countingClaude(t)
	tool := New(Options{Tokens: newTokens(), Bin: bin, StatusTTL: time.Minute,
		Secrets: secretwrite.Writer{Backup: sys.NewBackupDir}})
	tool.kc = keychain{enabled: false}
	ctx := context.Background()
	acc := domain.Account{Tool: domain.ToolClaude, Name: "w", Home: filepath.Join(base, "home", ".claude-w")}
	for i := 0; i < 3; i++ {
		if st, err := tool.Status(ctx, acc); err != nil || !st.LoggedIn {
			t.Fatalf("Status = %+v, %v", st, err)
		}
		if _, ok := tool.Detect(ctx); !ok {
			t.Fatal("Detect")
		}
	}
	if n := countCalls(t, calls); n != 2 {
		t.Fatalf("subprocesos con caché = %d; quiero 2 (status + version)", n)
	}
	tool.InvalidateStatus()
	_, _ = tool.Status(ctx, acc)
	if n := countCalls(t, calls); n != 3 {
		t.Fatalf("tras vaciar la caché = %d; quiero 3", n)
	}
	// Sin StatusTTL no hay caché.
	plain := newTestTool(t, newTokens())
	plain.opt.Bin = bin
	_, _ = plain.Status(ctx, acc)
	_, _ = plain.Status(ctx, acc)
	if n := countCalls(t, calls); n != 5 {
		t.Fatalf("sin caché = %d; quiero 5", n)
	}
}
