package app

import (
	"context"
	"testing"

	"copysse/internal/domain"
)

// account list recuerda el email que da el estado y, cuando la cuenta usa
// el token y el estado no lo dice, muestra el último conocido.
func TestOverviewRemembersEmail(t *testing.T) {
	e := newAccountsEnv()
	e.homes.existing["/home/u/.fake"] = true
	e.homes.existing["/home/u/.fake-alfa"] = true
	e.tool.status = map[string]domain.AuthStatus{
		"default": {Verified: true, LoggedIn: true, Method: "claude.ai", Email: "ana@x.es"},
		"alfa":    {Verified: true, LoggedIn: true, Method: "oauth_token", ViaToken: true, Email: "luis@x.es", EmailSource: domain.EmailFromStored},
	}
	ctx := context.Background()
	rows, err := e.ov.Overview(ctx, domain.ToolClaude)
	if err != nil || len(rows) != 3 {
		t.Fatalf("Overview = %+v, %v", rows, err)
	}
	if st := rows[0].Status; st.Email != "ana@x.es" || st.EmailSource != domain.EmailFromStatus {
		t.Errorf("principal = %+v", st)
	}
	if st := rows[1].Status; st.Email != "luis@x.es" || st.EmailSource != domain.EmailFromStored {
		t.Errorf("alfa = %+v", st)
	}
	if e.repo.Emails["claude/default"] != "ana@x.es" || e.repo.Emails["claude/alfa"] != "luis@x.es" || len(e.repo.Emails) != 2 {
		t.Fatalf("recordados = %v", e.repo.Emails)
	}

	// Ahora las dos usan un token sin email: se usa el recordado, que no se
	// vuelve a guardar.
	e.repo.Emails = nil
	e.tool.status = map[string]domain.AuthStatus{
		"default": {Verified: true, LoggedIn: true, Method: "oauth_token", ViaToken: true},
		"alfa":    {Verified: true, LoggedIn: true, Method: "oauth_token", ViaToken: true},
	}
	rows, err = e.ov.Overview(ctx, domain.ToolClaude)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows[:2] {
		if r.Status.EmailSource != domain.EmailFromRemembered || r.Status.Email == "" {
			t.Errorf("%s = %+v", r.Account.Name, r.Status)
		}
	}
	if len(e.repo.Emails) != 0 {
		t.Errorf("se volvió a guardar: %v", e.repo.Emails)
	}
}

// Sin token (p. ej. una clave de API) o sin sesión no se usa el recordado;
// un email que no parece una dirección no se guarda.
func TestEmailMemoryRules(t *testing.T) {
	e := newAccountsEnv()
	m := emailMemory{tools: e.src, rec: e.repo}
	acc := domain.Account{Tool: domain.ToolClaude, Name: "alfa", Email: "viejo@x.es"}
	for _, st := range []domain.AuthStatus{
		{Verified: true, LoggedIn: true, Method: "api_key"},
		{Verified: true, LoggedIn: false, ViaToken: true},
		{Verified: false, LoggedIn: true, ViaToken: true},
	} {
		got := st
		m.complete(acc, &got)
		if got.Email != "" || got.EmailSource != domain.EmailNone {
			t.Errorf("%+v → %+v", st, got)
		}
	}
	m.remember(context.Background(), acc, domain.AuthStatus{Verified: true, LoggedIn: true, Email: "no es email", EmailSource: domain.EmailFromStatus})
	m.remember(context.Background(), acc, domain.AuthStatus{Verified: true, LoggedIn: false, Email: "a@b.c", EmailSource: domain.EmailFromStatus})
	m.remember(context.Background(), acc, domain.AuthStatus{Verified: true, LoggedIn: true, Email: "viejo@x.es", EmailSource: domain.EmailFromStatus})
	agy := domain.Account{Tool: domain.ToolAgy, Name: domain.DefaultAccount, IsDefault: true}
	m.remember(context.Background(), agy, domain.AuthStatus{Verified: true, LoggedIn: true, Email: "a@b.c", EmailSource: domain.EmailFromStatus})
	if len(e.repo.Emails) != 0 {
		t.Errorf("guardados = %v", e.repo.Emails)
	}
	// Sin registro no completa con nada.
	st := domain.AuthStatus{Verified: true, LoggedIn: true, ViaToken: true}
	emailMemory{tools: e.src}.complete(acc, &st)
	if st.Email != "" {
		t.Errorf("sin registro: %+v", st)
	}
}

// auth status y la verificación tras instalar un token también recuerdan
// el email (AuthDeps.Emails) y usan el recordado.
func TestAuthRemembersEmail(t *testing.T) {
	e := newAuthEnv()
	repo := newRepo()
	e.deps.Emails = repo
	e.rebuild()
	ctx := context.Background()
	e.tool.status = map[string]domain.AuthStatus{"default": {Verified: true, LoggedIn: true, Email: "ana@x.es"}}
	rows, err := e.svc.Status(ctx, Target{Tool: domain.ToolClaude}, false)
	if err != nil || rows[0].Status.EmailSource != domain.EmailFromStatus || repo.Emails["claude/default"] != "ana@x.es" {
		t.Fatalf("Status = %+v, %v; recordados %v", rows, err, repo.Emails)
	}
	e.tool.status = map[string]domain.AuthStatus{"trabajo": {Verified: true, LoggedIn: true, ViaToken: true, Email: "luis@x.es",
		EmailSource: domain.EmailFromStored}}
	res, err := e.svc.InstallToken(ctx, Target{Tool: domain.ToolClaude, Account: "trabajo"}, "tok-1")
	if err != nil || res.Status == nil || res.Status.Email != "luis@x.es" || repo.Emails["claude/trabajo"] != "luis@x.es" {
		t.Fatalf("InstallToken = %+v, %v; recordados %v", res, err, repo.Emails)
	}
	// La cuenta ya trae su email recordado (Account.Email).
	e.deps.Accounts = fakeResolver{accs: map[string]domain.Account{"default": {Name: "default", IsDefault: true, Email: "ana@x.es"}}}
	e.rebuild()
	e.tool.status = map[string]domain.AuthStatus{"default": {Verified: true, LoggedIn: true, ViaToken: true}}
	rows, err = e.svc.Status(ctx, Target{Tool: domain.ToolClaude}, false)
	if err != nil || rows[0].Status.Email != "ana@x.es" || rows[0].Status.EmailSource != domain.EmailFromRemembered {
		t.Fatalf("recordado = %+v, %v", rows, err)
	}
}

// Instalar un secreto (token o credenciales) borra el email recordado de la
// cuenta salvo que la verificación dé uno, que pasa a ser el recordado.
func TestInstallForgetsOldEmail(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name   string
		status domain.AuthStatus
		want   string
	}{
		{"sin email", domain.AuthStatus{Verified: true, LoggedIn: true, ViaToken: true}, ""},
		{"sin sesión", domain.AuthStatus{Verified: true}, ""},
		{"email nuevo", domain.AuthStatus{Verified: true, LoggedIn: true, Email: "nuevo@x.es"}, "nuevo@x.es"},
		{"mismo email", domain.AuthStatus{Verified: true, LoggedIn: true, Email: "viejo@x.es"}, "viejo@x.es"},
	} {
		e := newAuthEnv()
		repo := newRepo(domain.Account{Tool: domain.ToolClaude, Name: "trabajo", Home: "/home/u/.fake-trabajo", Email: "viejo@x.es"})
		e.deps.Emails = repo
		e.deps.Accounts = fakeResolver{accs: map[string]domain.Account{
			"trabajo": {Name: "trabajo", Home: "/home/u/.fake-trabajo", Email: "viejo@x.es"}}}
		e.rebuild()
		e.tool.status = map[string]domain.AuthStatus{"trabajo": c.status}
		res, err := e.svc.InstallToken(ctx, Target{Tool: domain.ToolClaude, Account: "trabajo"}, "tok-1")
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := repo.Accs[0].Email; got != c.want {
			t.Errorf("%s: recordado = %q, quería %q", c.name, got, c.want)
		}
		if res.Status != nil && res.Status.EmailSource == domain.EmailFromRemembered {
			t.Errorf("%s: la verificación usó el email viejo: %+v", c.name, res.Status)
		}
	}
}
