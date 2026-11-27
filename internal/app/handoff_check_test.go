package app_test

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/gitsnap"
	"copysse/internal/infra/handoff"
)

// TestHandoffIgnored: la vista previa dice lo que no viaja (el .env sin
// seguimiento), salvo lo que va con --with-file.
func TestHandoffIgnored(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	ctx := context.Background()
	req := app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj, Auth: "none", DryRun: true}
	hf.a.use()
	res, err := hf.local.Start(ctx, req, gate(true))
	if err != nil || !slices.Equal(res.Preview.Ignored, []string{".env"}) {
		t.Fatalf("ignorados: %+v %v", res, err)
	}
	req.Files = []string{filepath.Join(hf.a.proj, ".env")}
	res, err = hf.local.Start(ctx, req, gate(true))
	if err != nil || res.Preview.Ignored == nil || len(res.Preview.Ignored) != 0 {
		t.Fatalf("con --with-file .env: %+v %v", res, err)
	}
}

// TestHandoffBusyWithOthers: CheckFailed.Busy mira todos los fallos. Con el
// proyecto ya en el servidor es el código 7 (ErrHubLocked); si además falta
// algo (tmux antiguo, que sale antes), sigue siendo Busy y es el 6. El fallo
// lleva lo que no viaja, y las pistas de la CLI van en CLIHint, no en Detail.
func TestHandoffBusyWithOthers(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	ctx := context.Background()
	req := app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj, Auth: "none"}
	hf.a.use()
	if _, err := hf.local.Start(ctx, req, gate(true)); err != nil {
		t.Fatal(err)
	}
	_, err := hf.local.Start(ctx, req, gate(true))
	var cf *app.CheckFailed
	if !errorsAs(err, &cf) || !cf.Busy || !errorsIs(err, app.ErrHubLocked) || errorsIs(err, app.ErrEnvIncomplete) ||
		!slices.Equal(cf.Ignored, []string{".env"}) {
		t.Fatalf("solo ya en marcha: %v", err)
	}
	for _, c := range cf.Checks {
		if c.Kind == app.CheckBusy && (c.Detail != "" || !strings.Contains(c.CLIHint, "--replace")) {
			t.Errorf("pista de busy: %+v", c)
		}
	}
	f, _ := fakeFacts{}.Probe(ctx, domain.Server{})
	f.Versions["tmux"] = "tmux 1.8"
	old, err := app.NewHandoff(app.HandoffDeps{Hub: hf.a.graph().Hub, Prober: factsOf(*f), Link: hf.link,
		Snapshots: gitsnap.Snapshots{}, Records: handoff.Records{Dir: t.TempDir()}, Runtimes: fakeRuntimes{},
		Version: "test", Rand: func() string { return "0000" }})
	mustDo(t, err)
	_, err = old.Start(ctx, req, gate(true))
	if !errorsAs(err, &cf) || !cf.Busy || !errorsIs(err, app.ErrHubLocked) || !errorsIs(err, app.ErrEnvIncomplete) ||
		!strings.Contains(cf.First, "tmux") {
		t.Fatalf("ya en marcha y con tmux antiguo: %v", err)
	}
}

// TestHandoffHints: los errores que nombran órdenes de la CLI llevan aparte
// lo que pasó (Base, sin ellas) y los pasos para la app.
func TestHandoffHints(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	ctx := context.Background()
	hf.a.use()
	_, err := hf.local.Back(ctx, app.HandoffBackRequest{ID: "h-20200101-0000-0000"}, gate(true))
	var he *app.HintError
	if !errorsIs(err, app.ErrUsage) || !strings.Contains(err.Error(), "copysse handoff status --all") || !errorsAs(err, &he) ||
		strings.Contains(he.Base, "copysse") || !slices.Equal(he.Steps, []app.NextStep{app.StepHandoffs}) {
		t.Fatalf("traspaso que no está: %v", err)
	}
	_, err = hf.local.Start(ctx, app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj, Auth: "token"}, gate(true))
	if !errorsIs(err, app.ErrUsage) || !strings.Contains(err.Error(), "--auth none") || !errorsAs(err, &he) ||
		strings.Contains(he.Base, "--") || strings.Contains(he.Base, "copysse ") || !slices.Contains(he.Steps, app.StepHandoffLogin) {
		t.Fatalf("sin llave guardada: %v", err)
	}
}
