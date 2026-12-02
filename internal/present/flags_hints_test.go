package present

import (
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestCLIFlags(t *testing.T) {
	for _, c := range []struct {
		tool domain.ToolID
		acc  string
		want string
	}{
		{"", "", ""},
		{domain.DefaultTool, domain.DefaultAccount, ""},
		{domain.ToolCodex, "", " -t codex"},
		{domain.DefaultTool, "w", " --account w"},
		{domain.ToolCodex, "w", " -t codex --account w"},
		{domain.ToolCodex, "a b", " -t codex --account 'a b'"},
	} {
		if got := CLIFlags(c.tool, c.acc); got != c.want {
			t.Errorf("CLIFlags(%q, %q) = %q", c.tool, c.acc, got)
		}
	}
}

func TestDoctorLines(t *testing.T) {
	r := &app.DoctorReport{Checks: []app.DoctorCheck{{Level: app.CheckOK, Msg: "a"}, {Level: app.CheckWarn, Msg: "b"},
		{Level: app.CheckFail, Msg: "c\x1b[31m"}}}
	got := Doctor(r)
	if len(got) != 3 || got[0].Text != "✓ a" || got[1].Kind != KindWarn || got[2].Text != "✗ c"+san("\x1b[31m") {
		t.Fatalf("%+v", got)
	}
	if Doctor(nil) != nil {
		t.Error("nil")
	}
}

func TestUseHintSwitch(t *testing.T) {
	r := &app.UseResult{Account: domain.Account{Tool: domain.ToolCodex, Name: "w", Active: true}, Launcher: "codex-w",
		Switched: true, ToolCmd: "codex", ShellReady: true, ShellFiles: []string{"/s.zsh"}}
	s := joined(UseHint(r))
	for _, w := range []string{"`codex` a secas abre ahora la cuenta w", "copysse account use default -t codex", "exec $SHELL", "/s.zsh"} {
		if !strings.Contains(s, w) {
			t.Errorf("sin %q:\n%s", w, s)
		}
	}
	r.Account = domain.Account{Tool: domain.ToolClaude, Name: domain.DefaultAccount, IsDefault: true}
	if s = joined(UseHint(r)); !strings.Contains(s, "vuelve a abrir la cuenta principal") {
		t.Errorf("default:\n%s", s)
	}
}

func TestOverviewEmailAndActive(t *testing.T) {
	rows := []app.OverviewRow{{Account: domain.Account{Tool: domain.ToolClaude, Name: "w", Command: "claude-w", Active: true},
		HomeExists: true, Status: &domain.AuthStatus{Verified: true, LoggedIn: true, Method: "claude.ai", Email: "a@b.c"}, Sessions: 2}}
	s := joined(AccountsOverview(rows))
	for _, w := range []string{"EMAIL", "a@b.c", "claude-w, claude (activa)", "copysse account use"} {
		if !strings.Contains(s, w) {
			t.Errorf("sin %q:\n%s", w, s)
		}
	}
}

// Dos cuentas con el mismo email se distinguen por su comando, en la tabla de
// `account list` y en el destino de una instalación.
func TestSameEmailByCommand(t *testing.T) {
	st := &domain.AuthStatus{Verified: true, LoggedIn: true, Email: "ana@x.es"}
	rows := []app.OverviewRow{
		{Account: domain.Account{Tool: domain.ToolClaude, Name: domain.DefaultAccount, IsDefault: true}, HomeExists: true, Status: st},
		{Account: domain.Account{Tool: domain.ToolClaude, Name: "2", Command: "claude2"}, HomeExists: true, Status: st},
	}
	lines := strings.Split(joined(AccountsOverview(rows)), "\n")
	if len(lines) < 3 || !strings.Contains(lines[1], "claude ") || !strings.Contains(lines[2], "claude2") ||
		!strings.Contains(lines[1], "ana@x.es") || !strings.Contains(lines[2], "ana@x.es") {
		t.Errorf("cada fila, con su comando y su email:\n%s", strings.Join(lines, "\n"))
	}
	if got := accountWho(rows[1].Account); !strings.Contains(got, "`claude2`") {
		t.Errorf("accountWho = %q", got)
	}
}

// `account list` dice «sesión cerrada» en AUTH cuando la sesión copiada
// (creds) ya no vale aquí, con la explicación debajo.
func TestOverviewSessionClosed(t *testing.T) {
	rows := []app.OverviewRow{{Account: domain.Account{Tool: domain.ToolCodex, Name: "w", Command: "codex-w", AuthMode: domain.AuthCreds},
		HomeExists: true, Status: &domain.AuthStatus{Verified: true}, Sessions: 0}}
	s := joined(AccountsOverview(rows))
	if !strings.Contains(s, "sesión cerrada") || !strings.Contains(s, "copysse auth import aquí") {
		t.Errorf("sin «sesión cerrada»:\n%s", s)
	}
	rows[0].Account.AuthMode = domain.AuthLogin
	if s = joined(AccountsOverview(rows)); strings.Contains(s, "sesión cerrada") || !strings.Contains(s, "sin sesión") {
		t.Errorf("sin creds no es sesión cerrada:\n%s", s)
	}
}

func joined(l Lines) string {
	var b strings.Builder
	for _, x := range l {
		b.WriteString(x.Text + "\n")
	}
	return b.String()
}

// El email que no sale del token lleva "(vía llave de acceso)"; el del
// propio estado, no.
func TestOverviewEmailViaToken(t *testing.T) {
	row := func(email string, src domain.EmailSource) app.OverviewRow {
		return app.OverviewRow{Account: domain.Account{Tool: domain.ToolClaude, Name: domain.DefaultAccount, IsDefault: true},
			HomeExists: true, Sessions: 1, Status: &domain.AuthStatus{Verified: true, LoggedIn: true, Method: "oauth_token",
				ViaToken: src != domain.EmailFromStatus, Email: email, EmailSource: src}}
	}
	for _, c := range []struct {
		name  string
		row   app.OverviewRow
		want  string
		label bool
	}{
		{"guardada", row("ana@x.es", domain.EmailFromStored), "ana@x.es (vía llave de acceso)", true},
		{"recordado", row("ana@x.es", domain.EmailFromRemembered), "ana@x.es (vía llave de acceso)", true},
		{"estado", row("ana@x.es", domain.EmailFromStatus), "ana@x.es", false},
		{"sin email", row("", domain.EmailNone), "", false},
	} {
		s := joined(AccountsOverview([]app.OverviewRow{c.row}))
		if c.want != "" && !strings.Contains(s, c.want) {
			t.Errorf("%s: sin %q:\n%s", c.name, c.want, s)
		}
		if got := strings.Contains(s, ViaTokenHint); got != c.label {
			t.Errorf("%s: pista = %v:\n%s", c.name, got, s)
		}
		if got := EmailLabel(*c.row.Status); got != c.want {
			t.Errorf("%s: EmailLabel = %q, quería %q", c.name, got, c.want)
		}
	}
	if got := EmailLabel(domain.AuthStatus{Email: "a\x1b[31m@b.c", EmailSource: domain.EmailFromStatus}); strings.Contains(got, "\x1b") {
		t.Errorf("EmailLabel sin sanear: %q", got)
	}
}
