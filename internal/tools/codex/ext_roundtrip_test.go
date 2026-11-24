package codex

import (
	"path/filepath"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Leer de una cuenta, planificar en otra y aplicar da la misma extensión
// (mismo hash), y repetir la instalación sale como idéntica.
func TestExtRoundTripBetweenAccounts(t *testing.T) {
	src := newExtEnv(t)
	root := filepath.Join(src.acc.Home, "skills")
	putSkill(t, root, "viaje", "viaje")
	write(t, filepath.Join(root, "viaje", "agents", "openai.yaml"), "interface:\n  display_name: Viaje\n")
	write(t, filepath.Join(root, "viaje", "scripts", "go.sh"), "#!/bin/sh\n")
	write(t, filepath.Join(src.acc.Home, "prompts", "p.md"), "---\ndescription: d\n---\n$1\n")
	write(t, filepath.Join(src.acc.Home, "AGENTS.md"), "# a\n")
	refs := []domain.ExtRef{userRef(domain.ExtSkill, "viaje"), userRef(domain.ExtCommand, "p"), userRef(domain.ExtRule, "AGENTS.md")}
	ps, _ := src.read(t, refs...)

	dst := src
	dst.acc = account("destino", filepath.Join(src.base, "codexB"))
	mkdir(t, dst.acc.Home)
	plan := dst.plan(t, app.ExtInstallRequest{}, ps...)
	if len(plan.Confirmations) != 1 {
		t.Errorf("la skill con scripts pide confirmación: %+v", plan.Confirmations)
	}
	applyExt(t, plan)

	got, _ := dst.read(t, refs...)
	for i := range ps {
		if got[i].Ext.Hash != ps[i].Ext.Hash || got[i].Ext.Key != ps[i].Ext.Key {
			t.Errorf("%s: hash %q != %q", ps[i].Ext.Key, got[i].Ext.Hash, ps[i].Ext.Hash)
		}
	}
	again := dst.plan(t, app.ExtInstallRequest{}, ps...)
	for _, it := range again.Summary.Items {
		if it.Action != app.ExtSame {
			t.Errorf("%s: %s, se espera same", it.Key, it.Action)
		}
	}
	if len(again.Install.Ops) != 0 || len(again.Confirmations) != 0 {
		t.Errorf("repetir no debe hacer nada: %d ops, %d confirmaciones", len(again.Install.Ops), len(again.Confirmations))
	}
}

// Un command de Claude llega a Codex como prompt y, al leerlo de vuelta,
// vuelve a ser un command con el mismo nombre y su description.
func TestExtRoundTripClaudeCommand(t *testing.T) {
	e := newExtEnv(t)
	applyExt(t, e.plan(t, app.ExtInstallRequest{}, claudeCommand("revisar", claudeCmd)))
	ps, _ := e.read(t, userRef(domain.ExtCommand, "revisar"))
	if ps[0].Ext.Key != "command:revisar" || ps[0].Ext.Description != "Revisa un archivo" || ps[0].Files[0].Path != "revisar.md" {
		t.Errorf("carga = %+v", ps[0])
	}
	e2 := e.plan(t, app.ExtInstallRequest{}, ps[0])
	if item(t, e2, "command:revisar").Action != app.ExtSame {
		t.Errorf("reinstalar: %+v", e2.Summary.Items)
	}
}

// Una skill de Claude sin scripts ni claves ajenas se instala y se lee igual.
func TestExtRoundTripClaudeSkillToSharedDir(t *testing.T) {
	e := newExtEnv(t)
	p := skillPayload(domain.ToolClaude, "ruta", map[string]string{"SKILL.md": skillMd("ruta", "d"), "assets/x.txt": "x"})
	req := app.ExtInstallRequest{Options: map[string]bool{app.OptCodexAgentsDir: true}}
	applyExt(t, e.plan(t, req, p))
	got := e.list(t, app.ExtQuery{})
	row, ok := findExt(got.Items, "skill:ruta", domain.ScopeMachine)
	if !ok || row.Account != "" {
		t.Fatalf("filas = %+v", got.Items)
	}
	if again := e.plan(t, req, p); item(t, again, "skill:ruta").Action != app.ExtSame {
		t.Errorf("reinstalar: %+v", again.Summary.Items)
	}
}
