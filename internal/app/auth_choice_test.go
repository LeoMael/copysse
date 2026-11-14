package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// fakeChooser elige pick (y anota cada elección) además de confirmar y revisar.
type fakeChooser struct {
	reviewingConfirmer
	pick string
	err  error
	got  []domain.Choice
}

func (f *fakeChooser) Choose(_ context.Context, ch domain.Choice) (string, error) {
	f.got = append(f.got, ch)
	return f.pick, f.err
}

// emailTool es fullTool que sabe el email de la carga (PayloadEmailer).
type emailTool struct {
	*fullTool
	email string
}

func (t emailTool) PayloadEmail(domain.SecretPayload) string { return t.email }

// choiceEnv es un Auth cuyo Creator es un Accounts de verdad (con fakes
// debajo) y cuya cuenta principal ya tiene sesión con a@x.
type choiceEnv struct {
	*authEnv
	acc *accountsEnv
}

func newChoiceEnv(wrap func(*fullTool) Tool) *choiceEnv {
	ae := newAccountsEnv()
	ae.tool.status = map[string]domain.AuthStatus{"default": {Verified: true, LoggedIn: true, Email: "a@x"}}
	ae.tool.provision = &ProvisionPlan{Items: []string{"a"},
		Install: fsplan.Plan{Ops: []fsplan.Op{fsplan.Put{Dst: "/home/u/.fake-2/a", Data: []byte("x")}}}}
	var tool Tool = ae.tool
	if wrap != nil {
		tool = wrap(ae.tool)
	}
	ae.build([]Tool{tool}, ae.shell)
	e := newAuthEnv()
	e.tool = ae.tool
	e.deps.Tools, e.deps.Accounts, e.deps.Modes = ae.src, ae.res, ae.svc
	e.deps.Tokens, e.deps.Creator = ae.tokens, ae.svc
	e.vault.Unsealed = validPayload("default")
	e.rebuild()
	return &choiceEnv{authEnv: e, acc: ae}
}

func (e *choiceEnv) chooser(pick string) *fakeChooser {
	return &fakeChooser{reviewingConfirmer: reviewingConfirmer{fakeConfirmer: e.conf}, pick: pick}
}

func TestAuthImportChoiceNew(t *testing.T) {
	e := newChoiceEnv(nil)
	c := e.chooser(domain.OptionNew)
	res, err := e.svc.Import(context.Background(), "x", Target{}, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.got) != 1 || len(e.conf.Asked) != 0 || len(e.conf.reviewed) != 1 {
		t.Fatalf("elecciones=%d preguntas=%v revisiones=%d", len(c.got), e.conf.Asked, len(e.conf.reviewed))
	}
	ch := c.got[0]
	newOpt, _ := ch.Option(domain.OptionNew)
	main, _ := ch.Option(domain.ReplaceOption("default"))
	if rec, _ := ch.Recommended(); rec.ID != domain.OptionNew || !strings.Contains(ch.Text, "a@x") ||
		!strings.Contains(newOpt.Detail, "`claude2` (carpeta /home/u/.fake-2) con la configuración") ||
		newOpt.Label != "Agregar como cuenta nueva (`claude2`)" || main.Label != "Reemplazar `claude` (a@x)" {
		t.Errorf("elección = %+v", ch)
	}
	if pv := e.conf.reviewed[0].(*AuthPreview); pv.Existing == nil || pv.Existing.Email != "a@x" {
		t.Errorf("la revisión no dice que ya tiene sesión: %+v", pv)
	}
	to := e.tool.installTo
	if len(to) != 1 || to[0].Name != "2" || to[0].Command != "claude2" || to[0].Home != "/home/u/.fake-2" {
		t.Fatalf("instalado en %+v", to)
	}
	if res.Choice != domain.OptionNew || res.NewAccount == nil || res.Preview.Account.Name != "2" || res.Preview.NewAccount == nil {
		t.Errorf("resultado = %+v", res)
	}
	if saved := e.acc.repo.Saved; len(saved) != 2 || saved[0].Name != "2" || saved[1].AuthMode != domain.AuthToken {
		t.Errorf("registro de la cuenta 2: %+v", saved)
	}
	// Crear la cuenta (copiar la configuración) corre sin cancelación.
	if len(e.acc.fs.Cancelable) != 1 || e.acc.fs.Cancelable[0] || len(e.acc.tool.gotItems) != 1 {
		t.Errorf("copia: cancelable=%v items=%v", e.acc.fs.Cancelable, e.acc.tool.gotItems)
	}
	if len(e.acc.shell.got) == 0 {
		t.Error("no se regeneraron las funciones de shell")
	}
}

func TestAuthImportChoiceReplaceAndCancel(t *testing.T) {
	e := newChoiceEnv(nil)
	res, err := e.svc.Import(context.Background(), "x", Target{}, e.chooser(domain.ReplaceOption("default")))
	if err != nil {
		t.Fatal(err)
	}
	if len(e.tool.installTo) != 1 || e.tool.installTo[0].Name != "default" || res.Choice != domain.ReplaceOption("default") || res.NewAccount != nil {
		t.Errorf("reemplazar: instalado en %+v, %+v", e.tool.installTo, res)
	}
	if _, ok, _ := e.acc.repo.Get(context.Background(), domain.ToolClaude, "2"); ok {
		t.Error("reemplazar creó una cuenta")
	}
	e = newChoiceEnv(nil)
	if _, err := e.svc.Import(context.Background(), "x", Target{}, e.chooser(domain.OptionCancel)); !errors.Is(err, ErrCanceled) {
		t.Errorf("cancelar: %v", err)
	}
	for _, bad := range []string{"otra", domain.OptionReplace, domain.ReplaceOption("no-existe")} {
		if _, err := e.svc.Import(context.Background(), "x", Target{}, e.chooser(bad)); err == nil {
			t.Errorf("opción %q sin error", bad)
		}
	}
	c := e.chooser("")
	c.err = context.Canceled
	if _, err := e.svc.Import(context.Background(), "x", Target{}, c); !errors.Is(err, context.Canceled) {
		t.Errorf("elección interrumpida: %v", err)
	}
	if len(e.tool.installTo) != 0 || len(e.acc.homes.created) != 0 {
		t.Errorf("se instaló o creó algo sin elegir: %+v %v", e.tool.installTo, e.acc.homes.created)
	}
}

// Con el mismo email en los dos lados, lo recomendado es reemplazar.
func TestAuthImportChoiceSameEmail(t *testing.T) {
	e := newChoiceEnv(func(f *fullTool) Tool { return emailTool{fullTool: f, email: "A@x"} })
	c := e.chooser(domain.ReplaceOption("default"))
	res, err := e.svc.Import(context.Background(), "x", Target{}, c)
	if err != nil {
		t.Fatal(err)
	}
	if rec, _ := c.got[0].Recommended(); rec.ID != domain.ReplaceOption("default") || res.Preview.Payload.Email != "A@x" {
		t.Errorf("recomendada = %+v, email = %q", rec, res.Preview.Payload.Email)
	}
}

// Sin Chooser se confirma la recomendada; sin sesión en el destino, el
// sí/no de siempre; un token guardado cuenta como sesión.
func TestAuthImportChoiceFallbacks(t *testing.T) {
	e := newChoiceEnv(nil)
	if _, err := e.svc.Import(context.Background(), "x", Target{}, e.cf); err != nil {
		t.Fatal(err)
	}
	if ids := e.conf.AskedIDs(); len(ids) != 1 || ids[0] != domain.ChoiceAuthTarget ||
		!strings.Contains(e.conf.Asked[0].Text, "¿Agregar como cuenta nueva (`claude2`)?") || e.tool.installTo[0].Name != "2" {
		t.Errorf("preguntas = %+v, instalado en %+v", e.conf.Asked, e.tool.installTo)
	}
	e = newChoiceEnv(nil)
	e.conf.DenyAll = true
	if _, err := e.svc.Import(context.Background(), "x", Target{}, e.cf); !errors.Is(err, ErrCanceled) {
		t.Errorf("no a la recomendada: %v", err)
	}

	e = newChoiceEnv(nil)
	e.acc.tool.status = nil
	c := e.chooser(domain.OptionNew)
	if _, err := e.svc.Import(context.Background(), "x", Target{}, c); err != nil {
		t.Fatal(err)
	}
	if len(c.got) != 0 || len(e.conf.AskedIDs()) != 1 || e.conf.AskedIDs()[0] != domain.ConfirmInstallAuth {
		t.Errorf("sin sesión: elecciones=%d preguntas=%v", len(c.got), e.conf.AskedIDs())
	}
	e = newChoiceEnv(nil)
	e.acc.tool.status = nil
	e.acc.tokens.Has["default"] = true
	c = e.chooser(domain.ReplaceOption("default"))
	if _, err := e.svc.Import(context.Background(), "x", Target{}, c); err != nil || len(c.got) != 1 {
		t.Errorf("token guardado: elecciones=%d, %v", len(c.got), err)
	}
}

// Receive no pregunta: con la cuenta indicada (como envía Send) reemplaza;
// sin ella, la opción recomendada.
func TestAuthReceiveChoice(t *testing.T) {
	e := newChoiceEnv(nil)
	e.tr.recv = validPayload("default")
	res, err := e.svc.Receive(context.Background(), Target{Account: "default"})
	if err != nil || res.Choice != domain.ReplaceOption("default") || e.tool.installTo[0].Name != "default" {
		t.Fatalf("con cuenta: %v %+v", err, res)
	}
	e = newChoiceEnv(nil)
	e.tr.recv = validPayload("default")
	res, err = e.svc.Receive(context.Background(), Target{})
	if err != nil || res.Choice != domain.OptionNew || e.tool.installTo[0].Name != "2" {
		t.Fatalf("sin cuenta: %v %+v", err, res)
	}
	if len(e.conf.Asked) != 0 || len(e.conf.reviewed) != 0 {
		t.Errorf("Receive preguntó: %v", e.conf.Asked)
	}
}

// Con la cuenta de destino nombrada (CLI --account, escritorio "Elegir la
// cuenta"), lo recomendado es reemplazarla, como en Receive; sin nombrarla,
// agregar la nueva (los emails no se conocen).
func TestAuthImportChoiceExplicitAccount(t *testing.T) {
	for _, orMain := range []bool{false, true} {
		for _, tg := range []Target{{Account: "default"}, {}} {
			e := newChoiceEnv(nil)
			imp := e.svc.Import
			if orMain {
				imp = e.svc.ImportOrMain
			}
			c := e.chooser(domain.OptionCancel)
			if _, err := imp(context.Background(), "x", tg, c); !errors.Is(err, ErrCanceled) || len(c.got) != 1 {
				t.Fatalf("orMain=%v %+v: elecciones=%d, %v", orMain, tg, len(c.got), err)
			}
			want := domain.OptionNew
			if tg.Account != "" {
				want = domain.ReplaceOption("default")
			}
			if rec, _ := c.got[0].Recommended(); rec.ID != want {
				t.Errorf("orMain=%v %+v: recomendada = %s, se esperaba %s", orMain, tg, rec.ID, want)
			}
			// Sin Chooser (como -y) se toma la recomendada.
			e = newChoiceEnv(nil)
			res, err := imp(context.Background(), "x", tg, e.cf)
			if err != nil || res.Choice != want {
				t.Errorf("orMain=%v %+v sin Chooser: %+v, %v", orMain, tg, res, err)
			}
		}
	}
}

// Sin Creator (o si no se puede crear otra cuenta) no hay elección.
func TestAuthImportChoiceWithoutCreator(t *testing.T) {
	e := newChoiceEnv(nil)
	e.deps.Creator = nil
	e.rebuild()
	c := e.chooser(domain.OptionNew)
	if _, err := e.svc.Import(context.Background(), "x", Target{}, c); err != nil || len(c.got) != 0 {
		t.Errorf("sin Creator: elecciones=%d, %v", len(c.got), err)
	}
	if e.tool.installTo[0].Name != "default" {
		t.Errorf("instalado en %+v", e.tool.installTo)
	}
}

func TestChooseNeedsOptions(t *testing.T) {
	if _, err := choose(context.Background(), nil, domain.Choice{ID: "x"}); !errors.Is(err, ErrMisconfig) {
		t.Errorf("sin opciones: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ch := domain.Choice{ID: "x", Options: []domain.ChoiceOption{{ID: "a"}}}
	if _, err := choose(ctx, nil, ch); !errors.Is(err, context.Canceled) {
		t.Errorf("ctx cancelado: %v", err)
	}
	if id, err := choose(context.Background(), nil, ch); err != nil || id != "a" {
		t.Errorf("sin Confirmer: %q %v", id, err)
	}
}

// TestAuthImportChoiceManyAccounts: con 3 cuentas o más, la elección ofrece
// reemplazar cada una (la principal primero, con su email si se sabe),
// agregar la nueva y cancelar; lo recomendado es la cuenta nombrada, si no
// la del mismo email y, si no, la nueva. Reemplazar otra instala en esa.
func TestAuthImportChoiceManyAccounts(t *testing.T) {
	e := newChoiceEnv(func(f *fullTool) Tool { return emailTool{fullTool: f, email: "Z@x"} })
	e.acc.tool.status["zeta"] = domain.AuthStatus{Verified: true, LoggedIn: true, Email: "z@x"}
	c := e.chooser(domain.ReplaceOption("alfa"))
	res, err := e.svc.Import(context.Background(), "x", Target{}, c)
	if err != nil {
		t.Fatal(err)
	}
	ch := c.got[0]
	var ids []string
	for _, o := range ch.Options {
		ids = append(ids, o.ID)
	}
	if len(ids) != 5 || ids[0] != "replace:default" || ids[3] != domain.OptionNew || ids[4] != domain.OptionCancel ||
		!slicesContains(ids, "replace:zeta") || !slicesContains(ids, "replace:alfa") {
		t.Fatalf("opciones = %q", ids)
	}
	zeta, _ := ch.Option("replace:zeta")
	alfa, _ := ch.Option("replace:alfa")
	if rec, _ := ch.Recommended(); rec.ID != "replace:zeta" || zeta.Label != "Reemplazar `fake-zeta` (z@x)" ||
		alfa.Label != "Reemplazar `fake-alfa`" {
		t.Errorf("recomendada = %q; zeta = %q; alfa = %q", rec.ID, zeta.Label, alfa.Label)
	}
	if len(e.tool.installTo) != 1 || e.tool.installTo[0].Name != "alfa" || res.Preview.Account.Name != "alfa" ||
		res.Choice != "replace:alfa" || res.NewAccount != nil {
		t.Errorf("instalado en %+v, resultado %+v", e.tool.installTo, res)
	}

	// Nombrada (con sesión): esa es la recomendada, aunque otro email coincida.
	e = newChoiceEnv(func(f *fullTool) Tool { return emailTool{fullTool: f, email: "z@x"} })
	e.acc.tool.status["zeta"] = domain.AuthStatus{Verified: true, LoggedIn: true, Email: "z@x"}
	e.acc.tool.status["alfa"] = domain.AuthStatus{Verified: true, LoggedIn: true, Email: "al@x"}
	res, err = e.svc.Import(context.Background(), "x", Target{Account: "alfa"}, e.cf)
	if err != nil || res.Choice != "replace:alfa" || e.tool.installTo[0].Name != "alfa" {
		t.Fatalf("nombrada: %v %+v", err, res)
	}

	// Sin emails conocidos que coincidan: la nueva.
	e = newChoiceEnv(nil)
	c = e.chooser(domain.OptionCancel)
	_, _ = e.svc.Import(context.Background(), "x", Target{}, c)
	if rec, _ := c.got[0].Recommended(); rec.ID != domain.OptionNew || len(c.got[0].Options) != 5 {
		t.Errorf("sin email: %+v", c.got[0])
	}
}

func slicesContains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
