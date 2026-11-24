package claude

import (
	"context"
	"path/filepath"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

func TestExtReadShapes(t *testing.T) {
	acc := extHome(t, isolate(t), "a")
	tool := newTestTool(t, nil)

	skill := readExt(t, tool, acc, domain.ExtSkill, "alpha")
	if len(skill.Files) != 2 || !skill.Ext.RunsCode {
		t.Fatalf("la skill trae el árbol entero y ejecuta código: %+v", skill.Files)
	}
	run, ok := extkit.FindFile(skill.Files, "scripts/run.sh")
	if !ok || !run.Executable() {
		t.Errorf("scripts/run.sh debe conservar el bit de ejecución: %+v", run)
	}
	if beta := readExt(t, tool, acc, domain.ExtSkill, "beta"); len(beta.Files) != 2 || beta.Ext.RunsCode {
		t.Errorf("beta: %+v", beta.Files)
	}

	cmd := readExt(t, tool, acc, domain.ExtCommand, "git/sync")
	if len(cmd.Files) != 1 || cmd.Files[0].Path != "sync.md" || cmd.Ext.Name != "git/sync" || cmd.Ext.Key != "command:git/sync" {
		t.Errorf("command: %+v", cmd)
	}
	ag := readExt(t, tool, acc, domain.ExtAgent, "revisor")
	if len(ag.Files) != 1 || ag.Files[0].Path != "revisor.md" || ag.Ext.Description != "Revisa código" {
		t.Errorf("agent: %+v", ag)
	}
	rule := readExt(t, tool, acc, domain.ExtRule, "lo-que-sea")
	if len(rule.Files) != 1 || rule.Files[0].Path != domain.ExtInstructionsFile || string(rule.Files[0].Data) != "# Reglas\nSé breve.\n" {
		t.Errorf("rule: %+v", rule)
	}
	for _, p := range []domain.ExtPayload{skill, cmd, ag, rule} {
		if extkit.HashTree(p.Files) != p.Ext.Hash {
			t.Errorf("%s: el hash no es el de sus archivos", p.Ext.Key)
		}
	}
}

func TestExtReadErrors(t *testing.T) {
	base := isolate(t)
	acc := extHome(t, base, "a")
	tool := newTestTool(t, nil)
	cases := map[string]domain.ExtRef{
		"no existe":      {Kind: domain.ExtSkill, Name: "nada", Origin: domain.OriginUser},
		"synced":         {Kind: domain.ExtSkill, Name: "docs", Origin: domain.OriginSynced},
		"plugin":         {Kind: domain.ExtSkill, Name: "delplugin", Origin: domain.OriginPlugin},
		"papelera":       {Kind: domain.ExtSkill, Name: "vieja", Origin: domain.OriginUser},
		"ruta":           {Kind: domain.ExtSkill, Name: "../a2", Origin: domain.OriginUser},
		"absoluta":       {Kind: domain.ExtSkill, Name: filepath.Join(acc.Home, "skills", "alpha"), Origin: domain.OriginUser},
		"command ..":     {Kind: domain.ExtCommand, Name: "git/../hola", Origin: domain.OriginUser},
		"reservado":      {Kind: domain.ExtSkill, Name: "synced", Origin: domain.OriginUser},
		"mcp":            {Kind: domain.ExtMCP, Name: "x", Origin: domain.OriginUser},
		"proyecto vacío": {Kind: domain.ExtSkill, Name: "alpha", Origin: domain.OriginProject},
		"agente":         {Kind: domain.ExtAgent, Name: "nadie", Origin: domain.OriginUser},
	}
	for name, ref := range cases {
		t.Run(name, func(t *testing.T) {
			if got, _, err := tool.ReadExtensions(context.Background(), acc, []domain.ExtRef{ref}); err == nil {
				t.Errorf("debía fallar y devolvió %d cargas", len(got))
			}
		})
	}
}

func TestExtReadProjectAndOrder(t *testing.T) {
	base := isolate(t)
	acc := extHome(t, base, "a")
	proj := filepath.Join(base, "proy")
	write(t, filepath.Join(proj, ".claude", "skills", "alpha", "SKILL.md"), "---\ndescription: del proyecto\n---\n")
	tool := newTestTool(t, nil)

	refs := []domain.ExtRef{
		{Kind: domain.ExtSkill, Name: "alpha", Origin: domain.OriginProject, Project: proj},
		{Kind: domain.ExtSkill, Name: "alpha"}, // origen vacío = usuario
		{Kind: domain.ExtCommand, Name: "hola", Origin: domain.OriginUser},
	}
	ps, _, err := tool.ReadExtensions(context.Background(), acc, refs)
	if err != nil || len(ps) != 3 {
		t.Fatalf("ReadExtensions: %v (%d)", err, len(ps))
	}
	if ps[0].Ext.Scope != domain.ScopeProject || ps[0].Ext.Description != "del proyecto" || ps[0].Ext.Project != proj {
		t.Errorf("la primera es la del proyecto: %+v", ps[0].Ext)
	}
	if ps[1].Ext.Scope != domain.ScopeAccount || ps[1].Ext.Description != "Hace alfa" || ps[2].Ext.Key != "command:hola" {
		t.Errorf("orden o ámbito incorrectos: %+v %+v", ps[1].Ext, ps[2].Ext)
	}
}

func TestExtReadCancelled(t *testing.T) {
	acc := extHome(t, isolate(t), "a")
	c, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := newTestTool(t, nil).ReadExtensions(c, acc, []domain.ExtRef{{Kind: domain.ExtSkill, Name: "alpha"}}); err == nil {
		t.Error("con el contexto cancelado debe fallar")
	}
}
