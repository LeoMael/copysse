package desktop

import (
	"context"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Puertos de la ampliación de UX en los fakes comunes (sin comportamiento:
// las pruebas de este archivo los sustituyen con uxAuth y uxDoctor).

func (f *fakeAuth) Send(context.Context, app.Target, domain.AuthMode, app.Remote, app.Confirmer) (*app.AuthExportResult, error) {
	return nil, app.ErrUnsupported
}
func (f *fakeAuth) TokenTarget(context.Context, app.Target) (*app.TokenSetup, error) {
	return nil, app.ErrUnsupported
}
func (fakeDoctor) RunFor(context.Context, app.DoctorRequest) (*app.DoctorReport, error) {
	return &app.DoctorReport{}, nil
}
func (fakeDoctor) Fix(context.Context, app.DoctorRequest, string, app.Confirmer) (*app.FixResult, error) {
	return nil, app.ErrNoFix
}

// uxDoctor devuelve un informe fijo y aplica el arreglo que conoce tras
// preguntar, como app.Doctor.Fix.
type uxDoctor struct {
	fakeDoctor
	rep     *app.DoctorReport
	gotReq  app.DoctorRequest
	applied []string
}

func (d *uxDoctor) RunFor(_ context.Context, req app.DoctorRequest) (*app.DoctorReport, error) {
	d.gotReq = req
	return d.rep, nil
}
func (d *uxDoctor) Fix(ctx context.Context, req app.DoctorRequest, id string, c app.Confirmer) (*app.FixResult, error) {
	d.gotReq = req
	for _, ch := range d.rep.Checks {
		if ch.Fix == nil || ch.Fix.ID != id {
			continue
		}
		if ok, err := c.Confirm(ctx, domain.Confirmation{ID: app.ConfirmFix, Text: ch.Fix.Text}); err != nil || !ok {
			return nil, app.ErrCanceled
		}
		d.applied = append(d.applied, id)
		return &app.FixResult{Fix: *ch.Fix}, nil
	}
	return nil, app.ErrNoFix
}

type uxAuth struct {
	*fakeAuth
	remote app.Remote
	mode   domain.AuthMode
}

func (a *uxAuth) Send(ctx context.Context, _ app.Target, m domain.AuthMode, r app.Remote, c app.Confirmer) (*app.AuthExportResult, error) {
	a.remote, a.mode = r, m
	if ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmSendSecret, Text: "¿Enviar?"}); err != nil || !ok {
		return nil, app.ErrCanceled
	}
	return &app.AuthExportResult{Preview: &app.AuthPreview{Action: app.AuthSend, Remote: &r}}, nil
}
func (a *uxAuth) TokenTarget(_ context.Context, tg app.Target) (*app.TokenSetup, error) {
	return &app.TokenSetup{Account: domain.Account{Tool: tg.Tool, Name: "default", Home: "/h"},
		Intro: "Dura un año.", Command: []string{"claude", "setup-token"}, HasToken: true}, nil
}

// uxHarness es el puente de newHarness con uxDoctor y uxAuth.
func uxHarness(t *testing.T, rep *app.DoctorReport) (*harness, *uxDoctor, *uxAuth) {
	t.Helper()
	h := newHarness(t)
	doc, auth := &uxDoctor{rep: rep}, &uxAuth{fakeAuth: h.auth}
	d := h.api.d
	d.Doctor, d.Auth = doc, auth
	api, err := New(d)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { Shutdown(api) })
	h.api = api
	return h, doc, auth
}

func TestDoctorChecksAndFix(t *testing.T) {
	fix := &app.DoctorFix{ID: "chmod-700:/home/u/.claude-w", Kind: app.FixChmod, Path: "/home/u/.claude-w", Mode: 0o700,
		Text: "¿Cambiar los permisos?"}
	rep := &app.DoctorReport{Checks: []app.DoctorCheck{
		{Level: app.CheckOK, Msg: "claude 2.0", Kind: "tool", Tool: "claude"},
		{Level: app.CheckInfo, Msg: "copysse no está en el PATH", Kind: app.KindPath, Detail: "Solo\x1b[31m terminal"},
		{Level: app.CheckWarn, Msg: "permisos 755", Kind: "account.perms", Tool: "claude", Account: "w", Fix: fix},
		{Level: app.CheckFail, Msg: "falta", Kind: "account.home"},
	}}
	h, doc, _ := uxHarness(t, rep)
	cs, err := h.api.DoctorChecks()
	if err != nil || len(cs) != 4 || !doc.gotReq.Desktop {
		t.Fatalf("%v %+v (req %+v)", err, cs, doc.gotReq)
	}
	want := []string{"ok", "info", "warn", "error"}
	for i, c := range cs {
		if c.Level != want[i] {
			t.Errorf("nivel %d = %q", i, c.Level)
		}
	}
	if cs[2].FixLabel != "Corregir permisos" || cs[0].FixLabel != "" || fixLabel(app.FixInstallCLI) != "Instalar comando de terminal" {
		t.Errorf("fixLabel: %+v", cs)
	}
	if fixLabelOf(app.DoctorFix{Kind: app.FixInstallLaunchers, Label: "Activar comandos claude2"}) != "Activar comandos claude2" ||
		fixLabelOf(app.DoctorFix{Kind: app.FixUserPath}) != "Añadir al PATH" ||
		fixLabelOf(app.DoctorFix{Kind: app.FixExecPolicy}) != "Permitir scripts de PowerShell" {
		t.Error("etiquetas de los arreglos de los comandos de terminal")
	}
	if cs[2].FixID != fix.ID || cs[2].Tool != "claude" || cs[2].Account != "w" || cs[0].FixID != "" ||
		strings.Contains(cs[1].Detail, "\x1b") || cs[1].ID == cs[2].ID {
		t.Errorf("checks: %+v", cs)
	}
	id, err := h.api.StartFix(cs[2].FixID)
	if err != nil {
		t.Fatal(err)
	}
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	_ = h.api.Answer(id, q.ConfirmID, true)
	done := h.ev.next(t, EventDone).payload.(DoneEvent)
	if len(doc.applied) != 1 || !strings.Contains(jsonOf(t, done.Lines), "permisos 700") {
		t.Fatalf("fix: %v %+v", doc.applied, done)
	}
	if _, err := h.api.StartFix(""); err == nil {
		t.Error("StartFix sin id")
	}
	_, _ = h.api.StartFix("chmod-700:/etc")
	if e := h.ev.next(t, EventError).payload.(ErrorEvent); e.Canceled || !strings.Contains(jsonOf(t, e.Lines), "ya no hace falta") {
		t.Errorf("fix desconocido: %+v", e)
	}
}

func TestTokenSetupInfoAndSend(t *testing.T) {
	h, _, auth := uxHarness(t, &app.DoctorReport{})
	ts, err := h.api.TokenSetupInfo("claude", "")
	if err != nil || ts.Command != "claude setup-token" || !ts.HasToken || !strings.Contains(jsonOf(t, ts.Intro), "Dura un año.") {
		t.Fatalf("%v %+v", err, ts)
	}
	for _, bad := range [][2]string{{"", "token"}, {"user@otro", "x"}} {
		if _, err := h.api.StartAuthSend("claude", "", bad[0], "", bad[1]); err == nil {
			t.Errorf("aceptó host %q modo %q", bad[0], bad[1])
		}
	}
	id, err := h.api.StartAuthSend("claude", "", "user@otro", "work", "token")
	if err != nil {
		t.Fatal(err)
	}
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	_ = h.api.Answer(id, q.ConfirmID, true)
	h.ev.next(t, EventDone)
	if auth.remote != (app.Remote{Host: "user@otro", Account: "work", Bin: "copysse"}) || auth.mode != domain.AuthToken {
		t.Errorf("remote %+v modo %q", auth.remote, auth.mode)
	}
}
