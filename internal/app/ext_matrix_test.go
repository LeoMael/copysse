package app_test

import (
	"errors"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/apptest/exttest"
	"copysse/internal/domain"
)

func cell(t *testing.T, m *app.ExtMatrix, key string, col int) app.ExtCellState {
	t.Helper()
	for _, r := range m.Rows {
		if r.Key == key {
			return r.Cells[col].State
		}
	}
	t.Fatalf("la matriz no tiene la fila %s", key)
	return ""
}

func TestMatrixStates(t *testing.T) {
	info := exttest.Skill("nube", "n")
	info.Ext.Origin, info.Ext.Transfer = domain.OriginSynced, domain.TransferInfo
	tool := claudeTool(map[string][]domain.ExtPayload{
		"default": {exttest.Skill("igual", "x"), exttest.Skill("cambia", "v1"), exttest.Skill("solo-main", "m"), info},
		"work":    {exttest.Skill("igual", "x"), exttest.Skill("cambia", "v2"), exttest.Skill("solo-work", "w"), info},
	})
	e := exttest.NewEnv(t, twoAccounts, tool)
	targets := []app.Target{{Tool: domain.ToolClaude}, {Tool: domain.ToolClaude, Account: "work"}, {Tool: domain.ToolClaude}}

	m, err := e.Svc.Matrix(ctx, targets, app.ExtQuery{IncludeInfoOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Columns) != 2 || m.Columns[0].Account != "default" || m.Columns[1].Account != "work" {
		t.Fatalf("columnas = %+v (la cuenta repetida no cuenta)", m.Columns)
	}
	want := map[string][2]app.ExtCellState{
		"skill:igual":     {app.CellSame, app.CellSame},
		"skill:cambia":    {app.CellSame, app.CellDiffers},
		"skill:solo-main": {app.CellSame, app.CellMissing},
		"skill:solo-work": {app.CellMissing, app.CellSame},
		"skill:nube":      {app.CellInfo, app.CellInfo},
	}
	for key, w := range want {
		for col := 0; col < 2; col++ {
			if got := cell(t, m, key, col); got != w[col] {
				t.Errorf("%s columna %d = %s, quiero %s", key, col, got, w[col])
			}
		}
	}
	if len(m.Rows) != len(want) {
		t.Errorf("filas = %d, quiero %d", len(m.Rows), len(want))
	}
}

func TestMatrixMachineScopeIsOneColumnPerTool(t *testing.T) {
	shared := exttest.Skill("global", "g")
	shared.Ext.Scope = domain.ScopeMachine
	tool := claudeTool(map[string][]domain.ExtPayload{
		"default": {exttest.Skill("mia", "a"), shared},
		"work":    {exttest.Skill("otra", "b"), shared},
	})
	e := exttest.NewEnv(t, twoAccounts, tool)
	m, err := e.Svc.Matrix(ctx, []app.Target{{Tool: domain.ToolClaude}, {Tool: domain.ToolClaude, Account: "work"}}, app.ExtQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Columns) != 3 || m.Columns[2].Scope != domain.ScopeMachine || m.Columns[2].Account != "" ||
		m.Columns[0].Account != "default" || m.Columns[1].Account != "work" {
		t.Fatalf("columnas = %+v: quiero default, work y una del equipo", m.Columns)
	}
	if got := cell(t, m, "skill:global", 2); got != app.CellSame {
		t.Errorf("la compartida en su columna = %s", got)
	}
	if got := cell(t, m, "skill:global", 0); got != app.CellMissing {
		t.Errorf("la compartida no está en la columna de la cuenta: %s", got)
	}
	var warned int
	for _, w := range m.Warnings {
		if w.Code == domain.WarnMachineScope {
			warned++
		}
	}
	if warned != 1 {
		t.Errorf("avisos de equipo compartido = %d, quiero 1", warned)
	}
}

func TestMatrixOnlyMachineToolHasNoAccountColumn(t *testing.T) {
	g := exttest.Skill("g", "g")
	g.Ext.Scope = domain.ScopeMachine
	agy := exttest.New(domain.ToolAgy)
	agy.Accounts["default"] = []domain.ExtPayload{g}
	e := exttest.NewEnv(t, twoAccounts, claudeTool(map[string][]domain.ExtPayload{"default": {exttest.Skill("a", "a")}}), agy)
	m, err := e.Svc.Matrix(ctx, []app.Target{{Tool: domain.ToolClaude}, {Tool: domain.ToolAgy}}, app.ExtQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Columns) != 2 || m.Columns[1].Tool != domain.ToolAgy || m.Columns[1].Scope != domain.ScopeMachine {
		t.Errorf("columnas = %+v", m.Columns)
	}
}

func TestMatrixSkipsUnsupportedAndFailsWithNone(t *testing.T) {
	e := exttest.NewEnv(t, twoAccounts, claudeTool(map[string][]domain.ExtPayload{"default": {exttest.Skill("a", "a")}}),
		exttest.Bare{Name: domain.ToolAgy})
	m, err := e.Svc.Matrix(ctx, []app.Target{{Tool: domain.ToolClaude}, {Tool: domain.ToolAgy}}, app.ExtQuery{})
	if err != nil || len(m.Columns) != 1 || len(m.Warnings) != 1 || m.Warnings[0].Code != domain.WarnPartial {
		t.Fatalf("omitir la herramienta sin catálogo: %+v %v", m, err)
	}
	if _, err := e.Svc.Matrix(ctx, []app.Target{{Tool: domain.ToolAgy}}, app.ExtQuery{}); !errors.Is(err, app.ErrUnsupported) {
		t.Errorf("ninguna soporta: %v", err)
	}
	if _, err := e.Svc.Matrix(ctx, nil, app.ExtQuery{}); err == nil {
		t.Error("sin cuentas debe fallar")
	}
}
