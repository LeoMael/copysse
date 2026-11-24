package agy

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestIsolatedAccountDataAndCredentials(t *testing.T) {
	a := domain.Account{Tool: domain.ToolAgy, Name: "2", Home: t.TempDir(), Command: "agy2"}
	b := domain.Account{Tool: domain.ToolAgy, Name: "3", Home: t.TempDir(), Command: "agy3"}
	tool := New()
	write(t, filepath.Join(a.Home, "antigravity-cli", tokenFile), `{"token":{"access_token":"synthetic-a","refresh_token":"synthetic-refresh"},"id_token_email":"a@example.test"}`)
	st, err := tool.Status(bg, a)
	if err != nil || !st.LoggedIn || !st.FormatOnly || st.Email != "a@example.test" {
		t.Fatalf("status: %+v, %v", st, err)
	}
	st, err = tool.Status(bg, b)
	if err != nil || st.LoggedIn {
		t.Fatalf("account B inherited A's identity: %+v %v", st, err)
	}
	write(t, filepath.Join(a.Home, "config", "skills", "alpha", "SKILL.md"), skillMD("alpha", "only A"))
	list, err := tool.ListExtensions(bg, a, app.ExtQuery{})
	if err != nil || len(list.Items) != 1 || list.Items[0].Scope != domain.ScopeAccount || list.Items[0].Account != "2" {
		t.Fatalf("extensions: %+v %v", list, err)
	}
	list, err = tool.ListExtensions(bg, b, app.ExtQuery{})
	if err != nil || len(list.Items) != 0 {
		t.Fatalf("B inherited A's extensions: %+v %v", list, err)
	}
	if l := tool.AccountLaunch(a); len(l.Args) != 1 || l.Args[0] != "--gemini_dir="+a.Home || !strings.Contains(strings.Join(l.Env, "\n"), ForceFileEnv+"=1") {
		t.Fatalf("unsafe launch: %+v", l)
	}
	main := tool.AccountLaunch(domain.Account{IsDefault: true})
	if len(main.Args)+len(main.Env)+len(main.Unset) != 0 {
		t.Fatal("native main account changed")
	}
}

func TestStoredStatusRejectsInvalidAndNeverEchoesSecrets(t *testing.T) {
	for _, s := range []string{`not-json synthetic-secret`, `null`, `{}`, `{"token":"synthetic-secret"}`, `{"token":{"access_token":123}}`} {
		_, err := storedStatus([]byte(s))
		if err == nil || strings.Contains(err.Error(), "synthetic-secret") {
			t.Fatalf("invalid credential was accepted or disclosed: %v", err)
		}
	}
}

type loginUI struct {
	urls []string
	code string
}

func (u *loginUI) OpenURL(_ context.Context, s string) error           { u.urls = append(u.urls, s); return nil }
func (u *loginUI) Input(context.Context, string, bool) (string, error) { return u.code, nil }
func (*loginUI) Progress(context.Context, string)                      {}

func TestLoginFlowChunkedURLAndCode(t *testing.T) {
	u := &loginUI{code: "synthetic-code"}
	f := loginFlow{ctx: bg, ui: u}
	var in bytes.Buffer
	for _, s := range []string{"https://accounts.google.com/o/oauth2/", "auth?state=test", "\nThen paste the authorization code, or the full URL of the page you land on, and press Enter:\n"} {
		if err := f.handle(s, &in); err != nil {
			t.Fatal(err)
		}
	}
	if len(u.urls) != 1 || !strings.HasSuffix(u.urls[0], "state=test") || in.String() != "synthetic-code\r" {
		t.Fatalf("flow: urls=%v input=%q", u.urls, in.String())
	}
	u = &loginUI{}
	f = loginFlow{ctx: bg, ui: u}
	_ = f.handle("https://evil.example/auth\n", io.Discard)
	if len(u.urls) != 0 {
		t.Fatal("untrusted login URL offered")
	}
}

func TestAccountVersionRequirement(t *testing.T) {
	for _, v := range []string{"1.5.15", "bad", "1.5", "1.5.16-dev"} {
		if supportsAccounts(v) {
			t.Errorf("accepted %s", v)
		}
	}
	for _, v := range []string{"1.5.16", "1.6.0", "2.0.0"} {
		if !supportsAccounts(v) {
			t.Errorf("rejected %s", v)
		}
	}
}

// Opt-in smoke test against the installed CLI: only reads synthetic MCP
// configuration, never starts a server or uses credentials/network.
func TestInstalledAgyProfileIsolation(t *testing.T) {
	bin := os.Getenv("COPYSSE_TEST_AGY_BIN")
	if bin == "" {
		t.Skip("set COPYSSE_TEST_AGY_BIN to verify the installed CLI")
	}
	for _, name := range []string{"alpha", "beta"} {
		root := t.TempDir()
		write(t, filepath.Join(root, "config", "mcp_config.json"), `{"mcpServers":{"`+name+`":{"command":"false","disabled":true}}}`)
		acc := domain.Account{Tool: domain.ToolAgy, Name: name, Home: root}
		lc := New().AccountLaunch(acc)
		cmd := exec.Command(bin, append(lc.Args, "mcp", "list")...)
		cmd.Env = append(os.Environ(), lc.Env...)
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), name) {
			t.Fatalf("profile %s: %v %s", name, err, out)
		}
	}
}

func TestLoginAutoSavesOnlySelectedAccount(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	root := t.TempDir()
	bin := filepath.Join(root, "agy")
	script := `#!/bin/sh
if [ "$1" = "--version" ]; then echo 1.5.16; exit 0; fi
[ "$AGY_CLI_FORCE_FILE_TOKEN_STORAGE" = 1 ] || exit 3
[ -z "$GEMINI_API_KEY" ] || exit 4
dir=${2#--gemini-dir=}
printf 'https://accounts.google.com/o/oauth2/auth?state=test\nThen paste the authorization code, or the full URL of the page you land on, and press Enter:\n'
read code
[ "$code" = synthetic-code ] || exit 5
mkdir -p "$dir/antigravity-cli"
printf '%s\n' '{"token":{"refresh_token":"synthetic"},"id_token_email":"test@example.test"}' > "$dir/antigravity-cli/antigravity-oauth-token"
`
	if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GEMINI_API_KEY", "must-not-inherit")
	a := domain.Account{Tool: domain.ToolAgy, Name: "2", Home: filepath.Join(root, "profile"), Command: "agy2"}
	u := &loginUI{code: "synthetic-code"}
	email, err := (&Tool{Bin: bin}).LoginAuto(bg, a, u)
	if err != nil || email != "test@example.test" {
		t.Fatalf("login: %q %v", email, err)
	}
}
