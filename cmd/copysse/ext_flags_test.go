package main

import (
	"reflect"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestSplitList(t *testing.T) {
	for in, want := range map[string][]string{
		"":              nil,
		"a":             {"a"},
		" a , b,,a ,c ": {"a", "b", "c"},
	} {
		if got := splitList(in); !reflect.DeepEqual(got, want) {
			t.Errorf("splitList(%q) = %v, quería %v", in, got, want)
		}
	}
}

func TestParseKinds(t *testing.T) {
	got, err := parseKinds("skill, RULE,skill")
	if err != nil || !reflect.DeepEqual(got, []domain.ExtKind{domain.ExtSkill, domain.ExtRule}) {
		t.Errorf("parseKinds = %v, %v", got, err)
	}
	for _, bad := range []string{"skills", "mcp", "plugin", "x"} {
		if _, err := parseKinds(bad); err == nil {
			t.Errorf("parseKinds(%q) sin error", bad)
		}
	}
}

func TestParseEnd(t *testing.T) {
	for in, want := range map[string]app.Target{
		"claude":         {Tool: domain.ToolClaude},
		"claude:trabajo": {Tool: domain.ToolClaude, Account: "trabajo"},
		" codex:default": {Tool: domain.ToolCodex, Account: "default"},
	} {
		if got, err := parseEnd("--from", in); err != nil || got != want {
			t.Errorf("parseEnd(%q) = %+v, %v", in, got, err)
		}
	}
	for _, bad := range []string{"", "  ", "claude:", ":trabajo", "nada", "nada:x"} {
		if _, err := parseEnd("--to", bad); err == nil {
			t.Errorf("parseEnd(%q) sin error", bad)
		}
	}
}

func TestSelection(t *testing.T) {
	sel, err := (&selFlags{all: true}).selection(true)
	if err != nil || !reflect.DeepEqual(sel.Kinds, cliExtKinds) || len(sel.Refs) != 0 {
		t.Errorf("--all: %+v %v", sel, err)
	}
	sel.Kinds[0] = "x"
	if cliExtKinds[0] != domain.ExtSkill {
		t.Error("--all comparte la lista de tipos")
	}
	sel, err = (&selFlags{names: "skill:a, command:b"}).selection(true)
	want := []domain.ExtRef{{Kind: domain.ExtSkill, Name: "a"}, {Kind: domain.ExtCommand, Name: "b"}}
	if err != nil || !reflect.DeepEqual(sel.Refs, want) || len(sel.Kinds) != 0 {
		t.Errorf("--name: %+v %v", sel, err)
	}
	sel, err = (&selFlags{kinds: "rule", names: "instructions"}).selection(true)
	if err != nil || len(sel.Refs) != 1 || sel.Refs[0].Key() != "rule:instructions" {
		t.Errorf("--name con --kind: %+v %v", sel, err)
	}
	if sel, err = (&selFlags{}).selection(false); err != nil || len(sel.Refs)+len(sel.Kinds) != 0 {
		t.Errorf("sin nada y opcional: %+v %v", sel, err)
	}
	if _, err = (&selFlags{}).selection(true); err != errNeedSelection {
		t.Errorf("sin nada y obligatoria: %v", err)
	}
}
