package domain

import (
	"fmt"
	"strings"
	"testing"
)

func TestExtEnumsValid(t *testing.T) {
	kinds := []ExtKind{ExtSkill, ExtCommand, ExtAgent, ExtRule, ExtMCP, ExtPlugin, ExtMarketplace, ExtHook}
	origins := []ExtOrigin{OriginUser, OriginProject, OriginPlugin, OriginSynced, OriginBuiltin, OriginManaged}
	scopes := []ExtScope{ScopeAccount, ScopeMachine, ScopeProject}
	modes := []TransferMode{TransferFiles, TransferMerge, TransferReference, TransferInfo}
	for _, k := range kinds {
		if !k.Valid() {
			t.Errorf("ExtKind %q debería ser válido", k)
		}
	}
	for _, o := range origins {
		if !o.Valid() {
			t.Errorf("ExtOrigin %q debería ser válido", o)
		}
	}
	for _, s := range scopes {
		if !s.Valid() {
			t.Errorf("ExtScope %q debería ser válido", s)
		}
	}
	for _, m := range modes {
		if !m.Valid() {
			t.Errorf("TransferMode %q debería ser válido", m)
		}
	}
	if ExtKind("").Valid() || ExtKind("Skill").Valid() || ExtOrigin("x").Valid() ||
		ExtScope("").Valid() || TransferMode("copy").Valid() || MCPTransport("sse").Valid() {
		t.Error("valores desconocidos no deben ser válidos")
	}
	if !MCPStdio.Valid() || !MCPHTTP.Valid() {
		t.Error("stdio y http deben ser válidos")
	}
}

func TestExtKey(t *testing.T) {
	cases := []struct {
		kind ExtKind
		name string
		want string
	}{
		{ExtSkill, "Mi-Skill", "skill:mi-skill"},
		{ExtSkill, "ＭＩ-ＳＫＩＬＬ", "skill:mi-skill"},
		{ExtMCP, "GitHub", "mcp:github"},
		{ExtSkill, "é", "skill:é"},
		{ExtSkill, "É", "skill:é"},
		{ExtPlugin, "Foo@Market", "plugin:foo@market"},
		{ExtSkill, "", "skill:"},
	}
	for _, c := range cases {
		if got := ExtKey(c.kind, c.name); got != c.want {
			t.Errorf("ExtKey(%q, %q) = %q, se esperaba %q", c.kind, c.name, got, c.want)
		}
	}
	if ExtKey(ExtSkill, "x") == ExtKey(ExtCommand, "x") {
		t.Error("el tipo debe formar parte de la clave")
	}
	ref := ExtRef{Kind: ExtAgent, Name: "Rev"}
	if ref.Key() != "agent:rev" {
		t.Errorf("ExtRef.Key = %q", ref.Key())
	}
}

func TestPayloadFileExecutable(t *testing.T) {
	cases := map[uint32]bool{0o644: false, 0o600: false, 0o755: true, 0o700: true, 0o645: true, 0o654: true}
	for mode, want := range cases {
		if got := (PayloadFile{Mode: mode}).Executable(); got != want {
			t.Errorf("Executable(%#o) = %v, se esperaba %v", mode, got, want)
		}
	}
}

func TestSecretRefHidesValue(t *testing.T) {
	s := SecretRef{Name: "TOKEN", Value: "valor-secreto"}
	outs := []string{s.String(), s.GoString(), fmt.Sprintf("%v", s), fmt.Sprintf("%+v", s), fmt.Sprintf("%#v", s)}
	for _, o := range outs {
		if strings.Contains(o, "valor-secreto") {
			t.Errorf("filtra el valor: %q", o)
		}
	}
	if s.String() != "${TOKEN}" {
		t.Errorf("String = %q", s.String())
	}
}

func TestIsInstructionsName(t *testing.T) {
	for name, want := range map[string]bool{
		ExtNameInstructions: true, "Instructions": true, "CLAUDE.md": true, "agents.md": true, "GEMINI": true, "gemini.md": true,
		"instructions-override": false, "AGENTS.override.md": false, "config-GEMINI.md": false, "estilo": false, "": false,
	} {
		if got := IsInstructionsName(name); got != want {
			t.Errorf("IsInstructionsName(%q) = %v", name, got)
		}
	}
}
