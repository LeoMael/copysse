package agy

import (
	"context"
	"path/filepath"
	"testing"

	"copysse/internal/domain"
)

// Lo de agy es del equipo en la cuenta principal y de la cuenta en las demás.
func TestRemovableRoots(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "config")
	tool := &Tool{ConfigDir: cfg}
	for name, want := range map[string]domain.ExtScope{domain.DefaultAccount: domain.ScopeMachine, "otra": domain.ScopeAccount} {
		roots, err := tool.RemovableRoots(context.Background(), domain.Account{Tool: domain.ToolAgy, Name: name})
		if err != nil || len(roots) != 2 {
			t.Fatalf("%v %v", roots, err)
		}
		for _, r := range roots {
			if r.Scope != want || filepath.Dir(r.Dir) != cfg || r.Kind == domain.ExtRule {
				t.Errorf("%s: %+v", name, r)
			}
		}
	}
}
