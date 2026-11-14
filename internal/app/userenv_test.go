package app

import (
	"context"
	"strings"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// fakeUserEnv es app.UserEnv en memoria.
type fakeUserEnv struct {
	vars map[string]string
	sets int
}

func (u *fakeUserEnv) Supported() bool { return true }
func (u *fakeUserEnv) Lookup(n string) (string, bool, error) {
	v, ok := u.vars[n]
	return v, ok, nil
}
func (u *fakeUserEnv) Set(n, v string) (string, error) {
	bk := ""
	if _, ok := u.vars[n]; ok {
		bk = "/respaldo/" + n
	}
	u.vars[n] = v
	u.sets++
	return bk, nil
}
func (u *fakeUserEnv) Unset(n string) (string, error) {
	if _, ok := u.vars[n]; !ok {
		return "", nil
	}
	delete(u.vars, n)
	return "/respaldo/" + n, nil
}

// envTool es shapeTool con la variable de su llave.
type envTool struct{ *shapeTool }

func (envTool) TokenEnvVar() string { return "FAKE_TOKEN" }

// valTokens es un TokenStore con valores.
type valTokens struct {
	apptest.Tokens
	val map[string]string
}

func (v *valTokens) Token(_ context.Context, _ domain.ToolID, a string) (string, error) {
	return v.val[a], nil
}
func (v *valTokens) SetToken(_ context.Context, _ domain.ToolID, a, tok string) error {
	v.val[a], v.Has[a] = tok, true
	return nil
}

func userEnvAuth(t *testing.T) (*authEnv, *fakeUserEnv, *valTokens, *apptest.Installer) {
	t.Helper()
	e := newAuthEnv()
	ue := &fakeUserEnv{vars: map[string]string{}}
	toks := &valTokens{Tokens: apptest.Tokens{Has: map[string]bool{}}, val: map[string]string{}}
	fs := &apptest.Installer{}
	e.deps.Tools = apptest.Source[Tool]{envTool{&shapeTool{fullTool: e.tool}}}
	e.deps.UserEnv, e.deps.Tokens, e.deps.FS = ue, toks, fs
	e.rebuild()
	return e, ue, toks, fs
}

// TestTokenUserEnv: la llave de la principal se ofrece para todo Windows,
// se escribe solo tras confirmar (pregunta de peligro) y auth forget la quita.
func TestTokenUserEnv(t *testing.T) {
	e, ue, toks, fs := userEnvAuth(t)
	ctx := context.Background()
	tg := Target{Tool: domain.ToolClaude}
	res, err := e.svc.InstallToken(ctx, tg, "LLAVE-PRINCIPAL1")
	if err != nil || !res.UserEnvOffer || ue.sets != 0 {
		t.Fatalf("InstallToken = %+v, %v (sets %d)", res, err, ue.sets)
	}
	// La marca de bienvenida de la principal (KeepExisting).
	if len(fs.Plans) != 1 || fs.Plans[0].Ops[0].(fsplan.Put).Policy != fsplan.KeepExisting {
		t.Errorf("planes = %+v", fs.Plans)
	}
	_ = toks.SetToken(ctx, domain.ToolClaude, domain.DefaultAccount, "LLAVE-PRINCIPAL1")
	// "No": nada escrito.
	e.conf.DenyAll = true
	if _, err := e.svc.TokenUserEnv(ctx, tg, e.cf); err == nil || ue.sets != 0 {
		t.Fatalf("con No: %v (sets %d)", err, ue.sets)
	}
	e.conf.DenyAll = false
	r, err := e.svc.TokenUserEnv(ctx, tg, e.cf)
	if err != nil || r.Var != "FAKE_TOKEN" || ue.vars["FAKE_TOKEN"] != "LLAVE-PRINCIPAL1" {
		t.Fatalf("TokenUserEnv = %+v, %v", r, err)
	}
	last := e.conf.Asked[len(e.conf.Asked)-1]
	if last.ID != ConfirmUserEnv || !last.Danger || !strings.Contains(last.Text, "cualquier programa") ||
		strings.Contains(last.Text, "LLAVE-") {
		t.Errorf("pregunta = %+v", last)
	}
	// Ya está: no se vuelve a ofrecer.
	if res, _ := e.svc.InstallToken(ctx, tg, "LLAVE-PRINCIPAL1"); res.UserEnvOffer {
		t.Error("se ofrece aunque ya está")
	}
	// Una cuenta extra no la usa nunca.
	if _, err := e.svc.TokenUserEnv(ctx, Target{Tool: domain.ToolClaude, Account: "w"}, e.cf); err == nil {
		t.Error("TokenUserEnv en una cuenta extra")
	}
	// auth forget de la principal la quita (con respaldo).
	toks.Has[domain.DefaultAccount] = true
	fr, err := e.svc.Forget(ctx, tg, e.cf)
	if err != nil || fr.UserEnvBackup == "" || len(ue.vars) != 0 {
		t.Fatalf("Forget = %+v, %v (%v)", fr, err, ue.vars)
	}
}

func TestDoctorTokenUserEnv(t *testing.T) {
	e := newDoctorEnv()
	st := envTool{&shapeTool{fullTool: e.tool.fullTool}}
	src := apptest.Source[Tool]{st}
	e.build(src, e.sh)
	e.files.st["/home/u/.fake"] = FileStat{IsDir: true, Perm: 0o700}
	ue := &fakeUserEnv{vars: map[string]string{}}
	toks := &shapeTokens{Tokens: apptest.Tokens{Has: map[string]bool{"default": true}},
		val: map[string]string{"default": "LLAVE-PRINCIPAL1"}}
	d, err := NewDoctor(DoctorDeps{Tools: src, Accounts: e.res, Repo: e.repo, Registry: e.reg, TokenPaths: toks,
		Lister: e.sh, Status: e.sh, RC: e.sh, Files: e.files, Tokens: toks, UserEnv: ue,
		Getenv: func(k string) string { return ue.vars[k] }})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	check := func() DoctorCheck {
		t.Helper()
		rep, _ := d.Run(ctx, "")
		for _, c := range rep.Checks {
			if c.Kind == KindTokenUserEnv {
				return c
			}
		}
		t.Fatal("sin token.userenv")
		return DoctorCheck{}
	}
	if c := check(); c.Level != CheckWarn || c.Fix == nil || c.Fix.ID != FixTokenUserEnvID {
		t.Fatalf("ausente: %+v", c)
	}
	ue.vars["FAKE_TOKEN"] = "LLAVE-VIEJA0000"
	c := check()
	if c.Level != CheckWarn || !strings.Contains(c.Msg, "desactualizada") || strings.Contains(c.Msg, "LLAVE-") {
		t.Fatalf("desactualizada: %+v", c)
	}
	if _, err := d.Fix(ctx, DoctorRequest{}, c.Fix.ID, &apptest.Confirmer{}); err != nil || ue.vars["FAKE_TOKEN"] != "LLAVE-PRINCIPAL1" {
		t.Fatalf("Fix: %v %v", err, ue.vars)
	}
	if c := check(); c.Level != CheckOK {
		t.Fatalf("al día: %+v", c)
	}
	// La variable del entorno es la llave de la principal: no es un aviso.
	rep, _ := d.Run(ctx, "")
	for _, ch := range rep.Checks {
		if ch.Kind == "env.token" && ch.Level != CheckOK {
			t.Errorf("env.token = %+v", ch)
		}
	}
	// Sin llave guardada: se ofrece quitarla.
	toks.val["default"], toks.Has["default"] = "", false
	if c := check(); c.Fix == nil || c.Fix.Kind != FixTokenUserEnvUnset {
		t.Fatalf("sin llave: %+v", c)
	}
}
