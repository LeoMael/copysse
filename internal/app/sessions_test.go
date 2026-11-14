package app

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

type sessionsEnv struct {
	tool    *fullTool
	bundles *fakeBundles
	fs      *apptest.Installer
	conf    *fakeConfirmer
	cf      Confirmer
	svc     *Sessions
}

func newSessionsEnv() *sessionsEnv {
	e := &sessionsEnv{tool: newFullTool(), bundles: &fakeBundles{}, fs: &apptest.Installer{}, conf: &fakeConfirmer{}}
	e.cf = reviewingConfirmer{fakeConfirmer: e.conf}
	svc, err := NewSessions(SessionsDeps{Tools: apptest.Source[Tool]{e.tool}, Accounts: defaultResolver(), Bundles: e.bundles,
		Output: e.bundles, Host: apptest.Host{}, FS: e.fs, Clock: apptest.Clock})
	if err != nil {
		panic(err)
	}
	e.svc = svc
	return e
}

func sess(id string, age time.Duration) domain.Session {
	return domain.Session{ID: id, Title: "t-" + id, Size: 100, ModTime: apptest.T0.Add(-age)}
}

func TestListSessionsSortsAndLimits(t *testing.T) {
	e := newSessionsEnv()
	e.tool.sessions = []domain.Session{sess("b", 2*time.Hour), sess("a", time.Hour), sess("c", 3*time.Hour), sess("a2", time.Hour)}
	got, err := e.svc.ListSessions(context.Background(), Target{Tool: domain.ToolClaude}, SessionQuery{Limit: 3})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, s := range got.Sessions {
		ids = append(ids, s.ID)
		if s.Tool != domain.ToolClaude {
			t.Errorf("Tool = %q", s.Tool)
		}
	}
	if want := []string{"a", "a2", "b"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("orden = %v, quiero %v", ids, want)
	}
	if got.Account.Name != "default" {
		t.Errorf("cuenta = %q", got.Account.Name)
	}
	if e.tool.sessions[0].ID != "b" {
		t.Error("ListSessions modificó el slice del adaptador")
	}
}

func TestListSessionsErrors(t *testing.T) {
	e := newSessionsEnv()
	ctx := context.Background()
	if _, err := e.svc.ListSessions(ctx, Target{Tool: domain.ToolCodex}, SessionQuery{}); !errors.Is(err, ErrUnknownTool) {
		t.Errorf("herramienta sin registrar: %v", err)
	}
	e.svc.d.Tools = apptest.Source[Tool]{&bareTool{id: domain.ToolAgy}}
	if _, err := e.svc.ListSessions(ctx, Target{Tool: domain.ToolAgy}, SessionQuery{}); !errors.Is(err, ErrUnsupported) {
		t.Errorf("sin catálogo: %v", err)
	}
	e = newSessionsEnv()
	e.tool.listErr = errFake
	if _, err := e.svc.ListSessions(ctx, Target{Tool: domain.ToolClaude}, SessionQuery{}); !errors.Is(err, errFake) {
		t.Errorf("error del adaptador sin envolver: %v", err)
	}
	if _, err := e.svc.ListSessions(ctx, Target{Tool: domain.ToolClaude, Account: "nadie"}, SessionQuery{}); err == nil {
		t.Error("cuenta inexistente sin error")
	}
	d := e.svc.d
	d.Accounts = nil
	if _, err := NewSessions(d); !errors.Is(err, ErrMisconfig) || !strings.Contains(err.Error(), "Accounts") {
		t.Errorf("sin resolver: %v", err)
	}
}

func exportPlan() *ExportPlan {
	return &ExportPlan{
		Sessions: []domain.Session{sess("s1", 0)},
		Entries:  []ExportEntry{{Src: "/home/u/.fake/s1.jsonl", Dst: "claude/s1.jsonl", CutPartialLine: true}},
		Project:  domain.Project{Cwd: "/home/u/mi proyecto"},
		Warnings: []domain.Warning{{Code: domain.WarnSessionRunning, Text: "abierta"}},
	}
}

func TestExportSessionsWritesBundle(t *testing.T) {
	e := newSessionsEnv()
	e.tool.exportPlan = exportPlan()
	res, err := e.svc.ExportSessions(context.Background(), Target{Tool: domain.ToolClaude}, ExportRequest{IDs: []string{"s1"}}, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if want := "conversaciones-mi_proyecto-20261113-1030.copysse"; res.Bundle.Path != want || e.bundles.wroteTo[0] != want {
		t.Errorf("ruta = %q, quiero %q", res.Bundle.Path, want)
	}
	m := e.bundles.wrote[0]
	if m.Tool != domain.ToolClaude || m.ToolVersion != "2.0" || !m.CreatedAt.Equal(apptest.T0) || len(m.Sessions) != 1 {
		t.Errorf("manifiesto = %+v", m)
	}
	if !reflect.DeepEqual(e.bundles.entries[0], e.tool.exportPlan.Entries) {
		t.Errorf("entradas = %+v", e.bundles.entries[0])
	}
	if got := e.conf.AskedIDs(); !reflect.DeepEqual(got, []string{domain.ConfirmCreate}) {
		t.Errorf("preguntas = %v", got)
	}
	if len(e.conf.reviewed) != 1 {
		t.Fatalf("revisiones = %d", len(e.conf.reviewed))
	}
	if pv, ok := e.conf.reviewed[0].(*ExportPreview); !ok || pv.Output != res.Bundle.Path {
		t.Errorf("revisión = %#v", e.conf.reviewed[0])
	}
}

func TestExportSessionsCancelAndErrors(t *testing.T) {
	ctx := context.Background()
	e := newSessionsEnv()
	e.tool.exportPlan = exportPlan()
	e.conf.Deny = map[string]bool{domain.ConfirmCreate: true}
	if _, err := e.svc.ExportSessions(ctx, Target{Tool: domain.ToolClaude}, ExportRequest{Output: "x.copysse"}, e.cf); !errors.Is(err, ErrCanceled) {
		t.Errorf("cancelar: %v", err)
	}
	if len(e.bundles.wrote) != 0 {
		t.Error("escribió el paquete tras cancelar")
	}
	e = newSessionsEnv()
	e.tool.exportPlan = &ExportPlan{}
	if _, err := e.svc.ExportSessions(ctx, Target{Tool: domain.ToolClaude}, ExportRequest{}, e.cf); !errors.Is(err, ErrNoSessions) {
		t.Errorf("plan vacío: %v", err)
	}
	e = newSessionsEnv()
	e.tool.exportPlan = &ExportPlan{Sessions: []domain.Session{sess("s", 0)}}
	if _, err := e.svc.ExportSessions(ctx, Target{Tool: domain.ToolClaude}, ExportRequest{}, e.cf); err == nil {
		t.Error("plan sin entradas sin error")
	}
	e = newSessionsEnv()
	e.tool.exportErr = errFake
	if _, err := e.svc.ExportSessions(ctx, Target{Tool: domain.ToolClaude}, ExportRequest{}, e.cf); !errors.Is(err, errFake) {
		t.Errorf("error del adaptador: %v", err)
	}
	e = newSessionsEnv()
	e.tool.exportPlan = exportPlan()
	e.bundles.writeErr = errFake
	if _, err := e.svc.ExportSessions(ctx, Target{Tool: domain.ToolClaude}, ExportRequest{}, e.cf); !errors.Is(err, errFake) {
		t.Errorf("error al escribir: %v", err)
	}
	if _, err := NewSessions(SessionsDeps{}); !errors.Is(err, ErrMisconfig) || !strings.Contains(err.Error(), "Bundles") {
		t.Errorf("sin BundleIO: %v", err)
	}
	if _, err := e.svc.ExportSessions(ctx, Target{Tool: domain.ToolClaude}, ExportRequest{}, nil); !errors.Is(err, ErrMisconfig) {
		t.Errorf("sin Confirmer: %v", err)
	}
}

func TestDefaultBundleName(t *testing.T) {
	cases := map[string]string{
		"/home/u/proyecto/":             "conversaciones-proyecto-20261113-1030.copysse",
		`C:\Users\u\Mi Repo`:            "conversaciones-Mi_Repo-20261113-1030.copysse",
		"/":                             "conversaciones-proyecto-20261113-1030.copysse",
		"/x/\x1b[31m":                   "conversaciones-31m-20261113-1030.copysse",
		"/x/..":                         "conversaciones-proyecto-20261113-1030.copysse",
		"/x/.oculto":                    "conversaciones-oculto-20261113-1030.copysse",
		"/x/--rm":                       "conversaciones-rm-20261113-1030.copysse",
		"/x/año-ñ_1.2":                  "conversaciones-año-ñ_1.2-20261113-1030.copysse",
		"/x/a;rm -rf $HOME`id`":         "conversaciones-a_rm_-rf__HOME_id-20261113-1030.copysse",
		"/x/" + strings.Repeat("a", 60): "conversaciones-" + strings.Repeat("a", 40) + "-20261113-1030.copysse",
	}
	for in, want := range cases {
		if got := DefaultBundleName(in, apptest.T0); got != want {
			t.Errorf("DefaultBundleName(%q) = %q, quiero %q", in, got, want)
		}
	}
}

func importEnv() *sessionsEnv {
	e := newSessionsEnv()
	e.bundles.view = &fakeView{m: Manifest{Tool: domain.ToolClaude, ToolVersion: "1.9",
		Sessions: []domain.Session{sess("s1", 0)}}}
	e.tool.importPlan = &ImportPlan{
		Install:       fsplan.Plan{Ops: []fsplan.Op{fsplan.Put{Dst: "/home/u/.fake/s1.jsonl", Src: "/tmp/extraido/s1.jsonl"}}},
		Summary:       domain.ImportSummary{DestCwd: "/home/u/repo", DestFromManifest: true},
		Confirmations: []domain.Confirmation{{ID: domain.ConfirmDestCwd, Text: "¿Usar /home/u/repo?", Danger: true}},
	}
	return e
}

func TestImportSessionsHappyPath(t *testing.T) {
	e := importEnv()
	req := ImportRequest{DestCwd: ""}
	res, err := e.svc.ImportSessions(context.Background(), "x.copysse", Target{Account: "trabajo"}, req, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if !e.bundles.view.closed {
		t.Error("no cerró el paquete extraído")
	}
	if got := e.conf.AskedIDs(); !reflect.DeepEqual(got, []string{domain.ConfirmDestCwd, domain.ConfirmApply}) {
		t.Errorf("preguntas = %v", got)
	}
	if len(e.fs.Plans) != 1 || e.fs.Opts[0].DryRun || !e.fs.Opts[0].Now.Equal(apptest.T0) {
		t.Errorf("Apply = %+v / %+v", e.fs.Plans, e.fs.Opts)
	}
	if e.tool.gotView != e.bundles.view {
		t.Error("el adaptador no recibió la vista del paquete")
	}
	pv := res.Preview
	if pv.Account.Name != "trabajo" || pv.LocalVersion != "2.0" || !pv.LocalFound || pv.Manifest.ToolVersion != "1.9" {
		t.Errorf("preview = %+v", pv)
	}
	want := []ResumeHint{{SessionID: "s1", Cwd: "/home/u/repo", Argv: []string{"fake-trabajo", "--resume", "s1"},
		Env: []string{"FAKE_DIR=/home/u/.fake-trabajo"}}}
	if !reflect.DeepEqual(res.Resume, want) {
		t.Errorf("reanudar = %+v", res.Resume)
	}
	if len(e.conf.reviewed) != 1 {
		t.Errorf("revisiones = %d", len(e.conf.reviewed))
	}
}

func TestImportSessionsCancelDoesNotInstall(t *testing.T) {
	for _, id := range []string{domain.ConfirmDestCwd, domain.ConfirmApply} {
		e := importEnv()
		e.conf.Deny = map[string]bool{id: true}
		_, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{}, e.cf)
		if !errors.Is(err, ErrCanceled) || !strings.Contains(err.Error(), id) {
			t.Errorf("negar %s: %v", id, err)
		}
		if len(e.fs.Plans) != 0 || !e.bundles.view.closed {
			t.Errorf("negar %s: instaló=%d cerrado=%v", id, len(e.fs.Plans), e.bundles.view.closed)
		}
	}
	e := importEnv()
	e.cf = reviewingConfirmer{fakeConfirmer: e.conf, err: errFake}
	if _, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{}, e.cf); !errors.Is(err, errFake) {
		t.Errorf("revisión fallida: %v", err)
	}
	if len(e.conf.Asked) != 0 || len(e.fs.Plans) != 0 {
		t.Error("siguió tras fallar la revisión")
	}
}

func TestImportSessionsDryRun(t *testing.T) {
	e := importEnv()
	res, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{DryRun: true}, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if !res.DryRun || len(e.fs.Opts) != 1 || !e.fs.Opts[0].DryRun {
		t.Errorf("dry-run: res=%+v opts=%+v", res, e.fs.Opts)
	}
	if len(e.conf.Asked) != 0 {
		t.Errorf("dry-run preguntó %v", e.conf.AskedIDs())
	}
	if !res.Preview.DryRun || len(e.conf.reviewed) != 1 {
		t.Error("dry-run sin revisión del plan")
	}
	e = importEnv()
	e.fs.Err = errFake
	if _, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{DryRun: true}, e.cf); !errors.Is(err, errFake) {
		t.Errorf("dry-run con error: %v", err)
	}
}

func TestResumeHintsFallbacks(t *testing.T) {
	pv := &ImportPreview{Account: domain.Account{Tool: domain.ToolClaude}, Manifest: Manifest{Sessions: []domain.Session{{ID: "m1"}}},
		Plan: &ImportPlan{Summary: domain.ImportSummary{DestCwd: "/r"}}}
	got := resumeHints(newFullTool(), pv)
	if len(got) != 1 || got[0].Cwd != "/r" || !reflect.DeepEqual(got[0].Argv, []string{"claude", "--resume", "m1"}) {
		t.Errorf("hints = %+v", got)
	}
	if got := resumeHints(emptyResumer{}, pv); len(got) != 0 {
		t.Errorf("sin orden no hay pistas: %+v", got)
	}
}

type emptyResumer struct{}

func (emptyResumer) ResumeArgs(domain.Account, string) ([]string, []string) { return nil, nil }
