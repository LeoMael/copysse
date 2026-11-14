package app

import (
	"context"
	"errors"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

// genTool sabe generar tokens.
type genTool struct {
	*fullTool
	gen []domain.Account
	err error
}

func (g *genTool) GenerateToken(_ context.Context, a domain.Account) error {
	g.gen = append(g.gen, a)
	return g.err
}
func (g *genTool) TokenSetupIntro(a domain.Account) string { return "intro " + a.Name }

type fakeFiles struct{ removed []string }

func (f *fakeFiles) Remove(_ context.Context, p string) error {
	f.removed = append(f.removed, p)
	return nil
}

type recorder struct{ modes []domain.AuthMode }

func (r *recorder) RecordAuthMode(_ context.Context, _ domain.Account, m domain.AuthMode) ([]string, error) {
	r.modes = append(r.modes, m)
	return []string{"/s.sh"}, nil
}

func TestInstallTokenAndGenerate(t *testing.T) {
	e := newAuthEnv()
	rec := &recorder{}
	e.svc.d.Modes = rec
	e.tool.status = map[string]domain.AuthStatus{"default": {Verified: true, LoggedIn: true}}
	ctx := context.Background()
	tg := Target{Tool: domain.ToolClaude}
	res, err := e.svc.InstallToken(ctx, tg, "  tok-1 \n")
	if err != nil || res.Status == nil || len(res.ShellFiles) != 1 || rec.modes[0] != domain.AuthToken {
		t.Fatalf("InstallToken = %+v, %v", res, err)
	}
	if p := e.tool.installed[0]; p.Data != "tok-1" || p.Mode != domain.AuthToken || len(e.conf.Asked) != 0 {
		t.Errorf("carga = %v, preguntas %v", p, e.conf.Asked)
	}
	if _, err := e.svc.InstallToken(ctx, tg, " "); err == nil {
		t.Error("token vacío aceptado")
	}
	if _, err := e.svc.TokenTarget(ctx, tg); !errors.Is(err, ErrUnsupported) {
		t.Errorf("sin generador: %v", err)
	}
	g := &genTool{fullTool: e.tool}
	e.svc.d.Tools = apptest.Source[Tool]{g}
	if ts, err := e.svc.TokenTarget(ctx, tg); err != nil || ts.Account.Name != "default" || ts.Intro != "intro default" {
		t.Errorf("TokenTarget = %+v, %v", ts, err)
	}
	if err := e.svc.GenerateToken(ctx, tg); err != nil || len(g.gen) != 1 {
		t.Errorf("GenerateToken: %v", err)
	}
	g.err = errFake
	if err := e.svc.GenerateToken(ctx, tg); !errors.Is(err, errFake) {
		t.Errorf("error del generador: %v", err)
	}
}

func TestForgetAndRemoveFile(t *testing.T) {
	e := newAuthEnv()
	rec := &recorder{}
	tokens := &apptest.Tokens{Has: map[string]bool{"trabajo": true}}
	e.svc.d.Modes, e.svc.d.Tokens = rec, tokens
	ctx := context.Background()
	res, err := e.svc.Forget(ctx, Target{Tool: domain.ToolClaude, Account: "trabajo"}, e.cf)
	if err != nil || res.Account.Name != "trabajo" || len(tokens.Deleted) != 1 || len(rec.modes) != 0 {
		t.Fatalf("Forget = %+v, %v (modos %v)", res, err, rec.modes)
	}
	if _, err := e.svc.Forget(ctx, Target{Tool: domain.ToolClaude}, e.cf); err == nil {
		t.Error("sin token: se esperaba error")
	}
	e.conf.Deny = map[string]bool{domain.ConfirmApply: true}
	if _, err := e.svc.Forget(ctx, Target{Tool: domain.ToolClaude, Account: "trabajo"}, e.cf); !errors.Is(err, ErrCanceled) {
		t.Errorf("cancelado: %v", err)
	}
	files := &fakeFiles{}
	e.svc.d.Files = files
	if ok, err := e.svc.RemoveFile(ctx, "/usb/x", e.conf); ok || err != nil || len(files.removed) != 0 {
		t.Errorf("no borrar: %v %v", ok, err)
	}
	if ok, err := e.svc.RemoveFile(ctx, "/usb/x", &fakeConfirmer{}); !ok || err != nil || files.removed[0] != "/usb/x" {
		t.Errorf("borrar: %v %v", ok, err)
	}
	if _, err := e.svc.RemoveFile(ctx, "/x", nil); !errors.Is(err, ErrMisconfig) {
		t.Errorf("sin confirmador: %v", err)
	}
}

func TestImportCredsWarnsAboutToken(t *testing.T) {
	e := newAuthEnv()
	e.svc.d.Tokens = &apptest.Tokens{Has: map[string]bool{"trabajo": true}}
	p := validPayload("trabajo")
	p.Mode, p.Data = domain.AuthCreds, `{"x":1}`
	e.tr.recv = p
	res, err := e.svc.Receive(context.Background(), Target{})
	if err != nil || len(res.Result.Warnings) != 1 || res.Result.Warnings[0].Code != domain.WarnTokenOverride {
		t.Fatalf("Receive = %+v, %v", res, err)
	}
}
