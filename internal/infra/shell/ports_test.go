package shell

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestPortsFunctionsAndRC(t *testing.T) {
	home := sandbox(t)
	i := newIntegration()
	accs := registry(home)
	setDefaultMode(accs, domain.AuthToken)
	fns, err := i.ShellFunctions(accs)
	if err != nil || len(fns) != 3 {
		t.Fatalf("funciones: %+v %v", fns, err)
	}
	if fns[0].Command != "claude" || fns[0].Home != "" || fns[1].Command != "claude2" || fns[1].Home == "" {
		t.Errorf("funciones: %+v", fns)
	}
	if w := i.ShadowWarning("sh"); !strings.Contains(w, "tapará") {
		t.Errorf("sh no avisa: %q", w)
	}
	if w := i.ShadowWarning("no-existe-copysse-xyz"); w != "" {
		t.Errorf("aviso inesperado: %q", w)
	}

	rc := filepath.Join(home, ".bashrc")
	i.RC = rc
	if got, err := i.DefaultRC(); err != nil || got != rc {
		t.Fatalf("DefaultRC = %q %v", got, err)
	}
	ctx := context.Background()
	p, err := i.PlanRC(ctx, rc)
	if err != nil || p.Current || p.Present || p.Shell != "bash" || !strings.Contains(p.Line, Marker) {
		t.Fatalf("plan: %+v %v", p, err)
	}
	r, err := i.ApplyRC(ctx, p)
	if err != nil || !r.Changed || r.Backup != "" {
		t.Fatalf("apply: %+v %v", r, err)
	}
	if b, _ := os.ReadFile(rc); !strings.Contains(string(b), p.Line) {
		t.Fatalf("rc: %q", b)
	}
	if p, _ = i.PlanRC(ctx, rc); !p.Current {
		t.Fatalf("segunda vez: %+v", p)
	}
	if _, err := i.ApplyRC(ctx, &app.RCPlan{}); err == nil {
		t.Fatal("plan sin estado sin error")
	}
}
