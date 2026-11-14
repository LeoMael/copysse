package app

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

func TestAuthExportWarningsInPreview(t *testing.T) {
	e := newAuthEnv()
	e.tool.payloadWs = []domain.Warning{{Text: "se omite el perfil X"}}
	ctx := context.Background()
	res, err := e.svc.Export(ctx, Target{Tool: domain.ToolClaude}, domain.AuthToken, "x", e.cf)
	if err != nil || len(res.Preview.Warnings) != 1 {
		t.Fatalf("export: %+v, %v", res, err)
	}
	r, err := e.svc.Send(ctx, Target{Tool: domain.ToolClaude}, domain.AuthToken, Remote{Host: "h", Bin: "copysse"}, e.cf)
	if err != nil || len(r.Preview.Warnings) != 1 {
		t.Fatalf("send: %+v, %v", r, err)
	}
}

func TestLoginGuideNeedsLoginGuider(t *testing.T) {
	e := newAuthEnv()
	e.svc.d.Tools = apptest.Source[Tool]{&bareTool{id: domain.ToolClaude}}
	if _, err := e.svc.LoginGuide(context.Background(), Target{Tool: domain.ToolClaude}); !errors.Is(err, ErrUnsupported) {
		t.Errorf("sin LoginGuider: %v", err)
	}
}

func TestExportEntryValidate(t *testing.T) {
	bad := []ExportEntry{{Dst: "a"}, {Src: "/x", Data: []byte("x"), Dst: "a"}, {Src: "/x"}}
	for i, e := range bad {
		if e.Validate() == nil {
			t.Errorf("caso %d: se esperaba error", i)
		}
	}
	for _, e := range []ExportEntry{{Src: "/x", Dst: "a"}, {Data: []byte{}, Dst: "a"}} {
		if err := e.Validate(); err != nil {
			t.Errorf("%+v: %v", e, err)
		}
	}
}

func TestExportCleanupAlwaysRuns(t *testing.T) {
	ctx := context.Background()
	tg := Target{Tool: domain.ToolClaude}
	cases := []struct {
		name  string
		setup func(e *sessionsEnv)
		ok    bool
	}{
		{"éxito", func(*sessionsEnv) {}, true},
		{"cancelado", func(e *sessionsEnv) { e.conf.Deny = map[string]bool{domain.ConfirmCreate: true} }, false},
		{"falla al escribir", func(e *sessionsEnv) { e.bundles.writeErr = errFake }, false},
		{"entrada inválida", func(e *sessionsEnv) { e.tool.exportPlan.Entries[0].Data = []byte("x") }, false},
		{"error del adaptador", func(e *sessionsEnv) { e.tool.exportErr = errFake }, false},
	}
	for _, c := range cases {
		e := newSessionsEnv()
		e.tool.exportPlan = exportPlan()
		calls := 0
		e.tool.exportPlan.Cleanup = func() error { calls++; return nil }
		c.setup(e)
		_, err := e.svc.ExportSessions(ctx, tg, ExportRequest{}, e.cf)
		if (err == nil) != c.ok || calls != 1 {
			t.Errorf("%s: err=%v, Cleanup llamado %d veces", c.name, err, calls)
		}
	}
	e := newSessionsEnv()
	e.tool.exportPlan = exportPlan()
	e.tool.exportPlan.Cleanup = func() error { return errFake }
	if _, err := e.svc.ExportSessions(ctx, tg, ExportRequest{}, e.cf); !errors.Is(err, errFake) {
		t.Errorf("el error de Cleanup no se une: %v", err)
	}
}

func nativeEnv() (*sessionsEnv, *nativeTool) {
	e := importEnv()
	n := newNativeTool()
	e.bundles.view.m.Tool = domain.ToolOpenCode
	e.svc.d.Tools = apptest.Source[Tool]{n}
	return e, n
}

func TestImportSessionsNative(t *testing.T) {
	e, n := nativeEnv()
	ctx := context.Background()
	res, err := e.svc.ImportSessions(ctx, "x", Target{}, ImportRequest{}, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if n.ran == nil || n.ran.State != "opaco" || len(e.fs.Plans) != 0 || res.Native == nil {
		t.Errorf("no ejecutó la importación nativa: %+v", res)
	}
	if got := e.conf.AskedIDs(); !reflect.DeepEqual(got, []string{domain.ConfirmExperimental, domain.ConfirmApply}) {
		t.Errorf("preguntas = %v", got)
	}
	want := ResumeHint{SessionID: "s1", Cwd: "/r", Argv: []string{"opencode", "-s", "s1"}}
	if len(res.Resume) != 1 || !reflect.DeepEqual(res.Resume[0], want) {
		t.Errorf("pistas = %+v", res.Resume)
	}
	if res.Preview.Native == nil || len(res.Preview.Plan.Warnings) != 1 {
		t.Errorf("vista previa = %+v", res.Preview)
	}
}

func TestImportSessionsNativeDryRunAndErrors(t *testing.T) {
	ctx := context.Background()
	e, n := nativeEnv()
	res, err := e.svc.ImportSessions(ctx, "x", Target{}, ImportRequest{DryRun: true}, e.cf)
	if err != nil || !res.DryRun || n.ran != nil || len(e.fs.Plans) != 0 {
		t.Errorf("dry-run: %+v, %v", res, err)
	}
	e, n = nativeEnv()
	n.runErr = errFake
	if _, err := e.svc.ImportSessions(ctx, "x", Target{}, ImportRequest{}, e.cf); !errors.Is(err, errFake) {
		t.Errorf("fallo nativo: %v", err)
	}
	e, n = nativeEnv()
	n.plan = nil
	if _, err := e.svc.ImportSessions(ctx, "x", Target{}, ImportRequest{}, e.cf); err == nil {
		t.Error("plan nativo nil sin error")
	}
	e, _ = nativeEnv()
	e.svc.d.Tools = apptest.Source[Tool]{&bareTool{id: domain.ToolOpenCode}}
	if _, err := e.svc.ImportSessions(ctx, "x", Target{}, ImportRequest{}, e.cf); !errors.Is(err, ErrUnsupported) {
		t.Errorf("sin importador: %v", err)
	}
}

func TestImportWithoutResumer(t *testing.T) {
	e := importEnv()
	e.svc.d.Tools = apptest.Source[Tool]{noResume{e.tool}}
	res, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{DestCwd: "/r"}, e.cf)
	if err != nil || res.Resume != nil {
		t.Errorf("sin Resumer no hay pistas: %+v, %v", res, err)
	}
}

// noResume es fullTool sin Resumer.
type noResume struct{ SessionImporter }

func (n noResume) ID() domain.ToolID                         { return domain.ToolClaude }
func (n noResume) Detect(ctx context.Context) (string, bool) { return "2.0", true }
func (n noResume) Layout() AccountLayout                     { return testLayout("FAKE_DIR") }

func credEnv() (*accountsEnv, *credTool) {
	e := newAccountsEnv()
	c := &credTool{bareTool: bareTool{id: domain.ToolCodex}, creds: []domain.Credential{{Provider: "openai", ID: "1", Active: true}}}
	e.build(apptest.Source[Tool]{c, e.tool}, e.shell)
	return e, c
}

func TestCredentials(t *testing.T) {
	ctx := context.Background()
	e, c := credEnv()
	tg := Target{Tool: domain.ToolCodex}
	l, err := e.creds.List(ctx, tg)
	if err != nil || len(l.Credentials) != 1 || l.Account.Name != domain.DefaultAccount {
		t.Fatalf("lista: %+v, %v", l, err)
	}
	if err := e.creds.Switch(ctx, tg, "openai", "2"); err != nil || c.switched[0] != "openai/2" {
		t.Errorf("switch: %v %v", err, c.switched)
	}
	if err := e.creds.Logout(ctx, tg, "openai", "1", e.cf); err != nil || c.closed[0] != "openai/1" {
		t.Errorf("logout: %v %v", err, c.closed)
	}
	e.conf.Deny = map[string]bool{domain.ConfirmLogoutCred: true}
	if err := e.creds.Logout(ctx, tg, "openai", "1", e.cf); !errors.Is(err, ErrCanceled) || len(c.closed) != 1 {
		t.Errorf("logout cancelado: %v", err)
	}
	if err := e.creds.Switch(ctx, tg, "", "1"); err == nil {
		t.Error("sin proveedor")
	}
	if err := e.creds.Logout(ctx, tg, "openai", "", e.cf); err == nil {
		t.Error("sin credencial")
	}
	c.err = errFake
	if _, err := e.creds.List(ctx, tg); !errors.Is(err, errFake) {
		t.Errorf("error del adaptador: %v", err)
	}
	if err := e.creds.Switch(ctx, tg, "openai", "2"); !errors.Is(err, errFake) {
		t.Errorf("error al cambiar: %v", err)
	}
	if _, err := e.creds.List(ctx, Target{Tool: domain.ToolClaude}); !errors.Is(err, ErrUnsupported) {
		t.Errorf("sin CredentialSwitcher: %v", err)
	}
	if caps := Capabilities(c); !caps.Credentials {
		t.Errorf("capacidades = %+v", caps)
	}
	if caps := Capabilities(newNativeTool()); !caps.Import || !caps.NativeImport {
		t.Errorf("capacidades nativas = %+v", caps)
	}
}
