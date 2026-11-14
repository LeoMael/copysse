package present

import (
	"errors"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestResumeLine(t *testing.T) {
	cases := []struct {
		cwd       string
		argv, env []string
		sh        domain.Shell
		want      string
	}{
		{"/p q", []string{"claude", "--resume", "id1"}, []string{"CLAUDE_CONFIG_DIR=/h/.c x"}, domain.ShellSh,
			"cd '/p q' && CLAUDE_CONFIG_DIR='/h/.c x' claude --resume id1"},
		{"", []string{"oc", "-s", "a'b"}, nil, domain.ShellSh, `oc -s 'a'\''b'`},
		{`C:\p q`, []string{"codex", "resume", "id1"}, []string{"CODEX_HOME=C:\\h"}, domain.ShellPowerShell,
			`cd 'C:\p q'; $env:CODEX_HOME = 'C:\h'; codex resume id1`},
		{"", []string{"mi cmd", "a’b"}, nil, domain.ShellPowerShell, `& 'mi cmd' 'a’’b'`},
		{"/r", []string{"x"}, []string{"MAL-NOMBRE=1", "SIN"}, domain.ShellSh, "cd /r && x"},
		{"/r", nil, nil, domain.ShellSh, ""},
	}
	for _, c := range cases {
		if got := ResumeLine(c.cwd, c.argv, c.env, c.sh); got != c.want {
			t.Errorf("ResumeLine(%q, %q, %q, %s) = %q, quiero %q", c.cwd, c.argv, c.env, c.sh, got, c.want)
		}
	}
}

func TestResumeHintsMainAccount(t *testing.T) {
	hs := []app.ResumeHint{{Argv: []string{"claude", "--resume", "a"}}, {Argv: nil}}
	out := ResumeHints(hs, domain.Account{Name: domain.DefaultAccount, IsDefault: true}, domain.ShellSh)
	if len(out) != 3 || out[2].Text != "  claude --resume a" {
		t.Errorf("pistas = %q", out.Strings())
	}
	if ResumeHints([]app.ResumeHint{{}}, domain.Account{}, domain.ShellSh) != nil {
		t.Error("sin órdenes no hay pistas")
	}
}

func TestAuthLabelAndDash(t *testing.T) {
	ok := &domain.AuthStatus{Verified: true, LoggedIn: true}
	cases := [][2]string{
		{AuthLabel(nil, nil), "-"}, {AuthLabel(&domain.AuthStatus{}, nil), "?"}, {AuthLabel(ok, errors.New("x")), "?"},
		{AuthLabel(&domain.AuthStatus{Verified: true}, nil), "sin sesión"}, {AuthLabel(ok, nil), "con sesión"},
		{AuthLabel(&domain.AuthStatus{Verified: true, LoggedIn: true, Method: "token"}, nil), "token"},
		{Dash(""), "-"}, {Dash("x"), "x"},
	}
	for _, c := range cases {
		if c[0] != c[1] {
			t.Errorf("%q, quiero %q", c[0], c[1])
		}
	}
}

func TestSessionCLIBuilders(t *testing.T) {
	tg := app.Target{Tool: domain.ToolCodex, Account: "trabajo"}
	got := SessionExportCLI(tg, app.ExportRequest{IDs: []string{"a b"}, ProjectCwd: "/p", WithMemory: true,
		WithCheckpoints: true, Output: " x.copysse "})
	if want := "copysse session export 'a b' --project /p --with-memory --with-checkpoints -o x.copysse -t codex --account trabajo"; got != want {
		t.Errorf("export = %q", got)
	}
	got = SessionImportCLI("/u/p.copysse", app.Target{}, app.ImportRequest{DestCwd: "/r", Force: true, NoRewrite: true, DryRun: true})
	if want := "copysse session import /u/p.copysse --cwd /r --no-rewrite --force --dry-run"; got != want {
		t.Errorf("import = %q", got)
	}
}
