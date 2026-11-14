package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

func TestDiscardedOnInstallerError(t *testing.T) {
	e := newAccountsEnv()
	e.tool.provision = &ProvisionPlan{Install: fsplan.Plan{}}
	e.fs.Err = errFake
	if _, err := e.svc.Add(context.Background(), AddAccountRequest{Tool: domain.ToolClaude, Name: "n", Copy: []string{"x"}}, e.cf); err == nil {
		t.Fatal("se esperaba error")
	}
	if len(e.homes.discarded) != 1 {
		t.Errorf("descartadas: %v", e.homes.discarded)
	}
}

// checkingBundles es un BundleIO que además dice si la salida existe.
type checkingBundles struct {
	*fakeBundles
	exists bool
}

func (c checkingBundles) Exists(context.Context, string) (bool, error) { return c.exists, nil }

func TestExportOutputExists(t *testing.T) {
	e := newSessionsEnv()
	e.tool.exportPlan = exportPlan()
	cleaned := 0
	e.tool.exportPlan.Cleanup = func() error { cleaned++; return nil }
	rc := reviewingConfirmer{fakeConfirmer: e.conf}
	e.cf = rc
	e.svc.d.Output = checkingBundles{fakeBundles: e.bundles, exists: true}
	_, err := e.svc.ExportSessions(context.Background(), Target{Tool: domain.ToolClaude}, ExportRequest{Output: "x.copysse"}, e.cf)
	if err == nil || !strings.Contains(err.Error(), "ya existe") || len(e.conf.Asked) != 0 || cleaned != 1 {
		t.Fatalf("err=%v preguntas=%v cleanup=%d", err, e.conf.Asked, cleaned)
	}
	if pv, ok := rc.reviewed[0].(*ExportPreview); !ok || !pv.OutputExists || len(e.bundles.wrote) != 0 {
		t.Errorf("revisado = %+v", rc.reviewed)
	}
	e.svc.d.Output = checkingBundles{fakeBundles: e.bundles}
	if _, err := e.svc.ExportSessions(context.Background(), Target{Tool: domain.ToolClaude}, ExportRequest{Output: "y.copysse"}, e.cf); err != nil {
		t.Errorf("salida libre: %v", err)
	}
}

func TestImportSessionsPartialFailure(t *testing.T) {
	e := importEnv()
	e.fs.Res = &fsplan.Result{Written: []string{"/a"}, MovedToBackup: []string{"/b"}, BackupDir: "/bk"}
	e.fs.Err = errFake
	res, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{}, e.cf)
	if !errors.Is(err, errFake) {
		t.Fatalf("err = %v", err)
	}
	if res == nil || res.Install == nil || res.Install.BackupDir != "/bk" || res.Resume != nil {
		t.Errorf("resultado parcial = %+v", res)
	}
}

func TestImportSessionsErrors(t *testing.T) {
	ctx := context.Background()
	cases := map[string]func(e *sessionsEnv) (Target, error){
		"extract": func(e *sessionsEnv) (Target, error) { e.bundles.extractErr = errFake; return Target{}, errFake },
		"tool mismatch": func(e *sessionsEnv) (Target, error) {
			return Target{Tool: domain.ToolCodex}, nil
		},
		"unknown tool": func(e *sessionsEnv) (Target, error) { e.bundles.view.m.Tool = "vim"; return Target{}, nil },
		"unregistered": func(e *sessionsEnv) (Target, error) {
			e.bundles.view.m.Tool = domain.ToolCodex
			return Target{}, ErrUnknownTool
		},
		"plan error": func(e *sessionsEnv) (Target, error) { e.tool.importErr = errFake; return Target{}, errFake },
		"nil plan":   func(e *sessionsEnv) (Target, error) { e.tool.importPlan = nil; return Target{}, nil },
		"close": func(e *sessionsEnv) (Target, error) {
			e.bundles.view.closeErr = errFake
			return Target{}, errFake
		},
	}
	for name, setup := range cases {
		e := importEnv()
		tg, want := setup(e)
		_, err := e.svc.ImportSessions(ctx, "x", tg, ImportRequest{}, e.cf)
		if err == nil || (want != nil && !errors.Is(err, want)) {
			t.Errorf("%s: err = %v, quiero %v", name, err, want)
		}
		if name != "extract" && name != "close" && !e.bundles.view.closed {
			t.Errorf("%s: no cerró el paquete", name)
		}
	}
	e := importEnv()
	d := e.svc.d
	d.FS = nil
	if _, err := NewSessions(d); !errors.Is(err, ErrMisconfig) {
		t.Errorf("sin Installer: %v", err)
	}
	if _, err := e.svc.ImportSessions(ctx, "x", Target{}, ImportRequest{}, nil); !errors.Is(err, ErrMisconfig) {
		t.Errorf("sin Confirmer: %v", err)
	}
}

func TestImportSessionsContextCanceled(t *testing.T) {
	e := importEnv()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := e.svc.ImportSessions(ctx, "x", Target{}, ImportRequest{}, e.cf); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v", err)
	}
	if len(e.fs.Plans) != 0 {
		t.Error("instaló con el contexto cancelado")
	}
}
