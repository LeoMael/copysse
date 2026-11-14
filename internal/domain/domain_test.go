package domain

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestToolID(t *testing.T) {
	for _, id := range []ToolID{ToolClaude, ToolCodex, ToolOpenCode, ToolAgy, "otra-herramienta"} {
		if !id.Valid() {
			t.Errorf("%s no es válida", id)
		}
		if got, err := ParseToolID(string(id)); err != nil || got != id {
			t.Errorf("ParseToolID(%s) = %q, %v", id, got, err)
		}
	}
	for _, s := range []string{"", "Claude", "1x", "a b", "../x", "x;y"} {
		if _, err := ParseToolID(s); err == nil {
			t.Errorf("ParseToolID(%q) sin error", s)
		}
	}
}

func TestNames(t *testing.T) {
	for _, ok := range []string{"default", "trabajo", "cuenta-2", "a", "0x"} {
		if err := ValidAccountName(ok); err != nil {
			t.Errorf("ValidAccountName(%q): %v", ok, err)
		}
	}
	for _, bad := range []string{"", "-a", "Mayus", "con espacio", "a_b", "../x", strings.Repeat("a", 32)} {
		if ValidAccountName(bad) == nil {
			t.Errorf("ValidAccountName(%q) sin error", bad)
		}
	}
	for _, ok := range []string{"claude2", "claude-trabajo", "_x"} {
		if err := ValidCommandName(ok); err != nil {
			t.Errorf("ValidCommandName(%q): %v", ok, err)
		}
	}
	for _, bad := range []string{"", "2x", "-x", "a b", "a;b", "$(x)"} {
		if ValidCommandName(bad) == nil {
			t.Errorf("ValidCommandName(%q) sin error", bad)
		}
	}
}

func TestSessionAndAccount(t *testing.T) {
	if l := (Session{Title: "t", FirstPrompt: "p"}).Label(); l != "t" {
		t.Errorf("Label = %q", l)
	}
	if l := (Session{FirstPrompt: "p"}).Label(); l != "p" {
		t.Errorf("Label sin título = %q", l)
	}
	if l := (Account{Tool: ToolCodex}).Launcher(); l != "codex" {
		t.Errorf("Launcher = %q", l)
	}
	if l := (Account{Tool: ToolCodex, Command: "codex-w"}).Launcher(); l != "codex-w" {
		t.Errorf("Launcher = %q", l)
	}
	if !AuthCreds.Valid() || AuthMode("x").Valid() {
		t.Error("AuthMode.Valid")
	}
	if !ShellPowerShell.IsPowerShell() || Shell("").IsPowerShell() {
		t.Error("Shell.IsPowerShell")
	}
}

func payload() SecretPayload {
	return SecretPayload{Format: SecretFormat, Tool: ToolClaude, Mode: AuthToken, Account: "default",
		CreatedAt: time.Now(), SourceHost: "h", Data: "sk-secreto"}
}

func TestSecretPayloadValidate(t *testing.T) {
	if err := payload().Validate(); err != nil {
		t.Fatal(err)
	}
	creds := payload()
	creds.Mode, creds.Data = AuthCreds, `{"a": 1}`
	if err := creds.Validate(); err != nil {
		t.Errorf("creds: %v", err)
	}
	bad := map[string]func(p *SecretPayload){
		"formato":  func(p *SecretPayload) { p.Format = 2 },
		"tool":     func(p *SecretPayload) { p.Tool = "X;y" },
		"vacía":    func(p *SecretPayload) { p.Data = "" },
		"espacios": func(p *SecretPayload) { p.Data = " tok" },
		"salto":    func(p *SecretPayload) { p.Data = "a\nb" },
		"modo":     func(p *SecretPayload) { p.Mode = AuthLogin },
	}
	for name, mut := range bad {
		p := payload()
		mut(&p)
		err := p.Validate()
		if err == nil {
			t.Errorf("%s: sin error", name)
		} else if strings.Contains(err.Error(), "sk-secreto") {
			t.Errorf("%s: el error muestra el secreto", name)
		}
	}
}

func TestSecretPayloadHidesData(t *testing.T) {
	p := payload()
	for _, s := range []string{fmt.Sprint(p), fmt.Sprintf("%v", p), fmt.Sprintf("%+v", p), fmt.Sprintf("%#v", p), fmt.Sprintf("%s", &p)} {
		if strings.Contains(s, "sk-secreto") {
			t.Errorf("se filtra el secreto: %s", s)
		}
	}
}

func TestReplaceOption(t *testing.T) {
	id := ReplaceOption("trabajo")
	if id != "replace:trabajo" {
		t.Fatalf("ReplaceOption = %q", id)
	}
	if acc, ok := ReplacedAccount(id); !ok || acc != "trabajo" {
		t.Errorf("ReplacedAccount(%q) = %q, %v", id, acc, ok)
	}
	for _, bad := range []string{"", "replace", "replace:", "new", "xreplace:a"} {
		if _, ok := ReplacedAccount(bad); ok {
			t.Errorf("ReplacedAccount(%q) aceptado", bad)
		}
	}
}
