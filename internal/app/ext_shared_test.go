package app_test

import (
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/apptest/exttest"
	"copysse/internal/domain"
)

var agyAccounts = exttest.Accounts{Names: map[domain.ToolID][]string{domain.ToolAgy: {"y"}, domain.ToolClaude: {"work"}}}

func machineSkill(name, data string) domain.ExtPayload {
	p := exttest.Skill(name, data)
	p.Ext.Scope = domain.ScopeMachine
	return p
}

func agyTool(items ...domain.ExtPayload) *exttest.Tool {
	t := exttest.New(domain.ToolAgy)
	t.Machine = map[domain.ExtKind]bool{domain.ExtSkill: true}
	t.Accounts["default"] = items
	t.Accounts["y"] = items
	return t
}

func agyToAgy(sel app.ExtSelection) app.ExtTransferRequest {
	return app.ExtTransferRequest{From: app.Target{Tool: domain.ToolAgy}, To: app.Target{Tool: domain.ToolAgy, Account: "y"}, Select: sel}
}

func TestTransferSameToolMachineScopeIsAnError(t *testing.T) {
	e := exttest.NewEnv(t, agyAccounts, agyTool(machineSkill("a", "a")))
	_, err := e.Svc.Transfer(ctx, agyToAgy(app.ExtSelection{Refs: refs("skill:a")}), e.Conf)
	want := "las extensiones de agy son del equipo, las comparten todas las cuentas: no hay nada que pasar entre cuentas"
	if err == nil || err.Error() != want {
		t.Fatalf("error = %v, quiero %q", err, want)
	}
	if len(e.FS.Plans) != 0 || len(e.Conf.Asked) != 0 {
		t.Errorf("no debe planificar ni preguntar: planes %d, preguntas %v", len(e.FS.Plans), e.Conf.AskedIDs())
	}
	_, err = e.Svc.Transfer(ctx, agyToAgy(app.ExtSelection{Kinds: []domain.ExtKind{domain.ExtSkill}}), e.Conf)
	if err == nil || !strings.Contains(err.Error(), "son del equipo") {
		t.Errorf("por tipo: %v", err)
	}
}

func TestTransferSameToolSkipsMachineItemsAndWarns(t *testing.T) {
	tool := claudeTool(map[string][]domain.ExtPayload{
		"default": {exttest.Skill("mia", "m"), machineSkill("global", "g")}, "work": {}})
	e := exttest.NewEnv(t, agyAccounts, tool)
	res, err := e.Svc.Transfer(ctx, transferReq(app.ExtSelection{Kinds: []domain.ExtKind{domain.ExtSkill}}), e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Preview.Items) != 1 || res.Preview.Items[0].Key != "skill:mia" {
		t.Fatalf("elegidas = %+v", res.Preview.Items)
	}
	if got := tool.Planned[0].Payloads; len(got) != 1 || got[0].Ext.Key != "skill:mia" {
		t.Errorf("el escritor no debe recibir lo del equipo: %+v", got)
	}
	var warned bool
	for _, w := range res.Preview.Warnings {
		warned = warned || w.Code == domain.WarnMachineScope && strings.Contains(w.Text, "skill:global")
	}
	if !warned {
		t.Errorf("falta el aviso de lo omitido: %+v", res.Preview.Warnings)
	}
}

func TestTransferAcrossToolsKeepsMachineItems(t *testing.T) {
	e := exttest.NewEnv(t, agyAccounts, agyTool(machineSkill("a", "a")), claudeTool(nil))
	req := app.ExtTransferRequest{From: app.Target{Tool: domain.ToolAgy}, To: app.Target{Tool: domain.ToolClaude},
		Select: app.ExtSelection{Refs: refs("skill:a")}}
	if _, err := e.Svc.Transfer(ctx, req, e.Conf); err != nil {
		t.Errorf("de agy a otra herramienta sí tiene sentido: %v", err)
	}
}

func TestMatrixSameToolOnlyMachineIsAnError(t *testing.T) {
	e := exttest.NewEnv(t, agyAccounts, agyTool(machineSkill("a", "a")))
	_, err := e.Svc.Matrix(ctx, []app.Target{{Tool: domain.ToolAgy}, {Tool: domain.ToolAgy, Account: "y"}}, app.ExtQuery{})
	if err == nil || !strings.Contains(err.Error(), "las extensiones de agy son del equipo") {
		t.Fatalf("error = %v", err)
	}
	// Una sola cuenta, o agy con otra herramienta, sigue funcionando.
	if _, err := e.Svc.Matrix(ctx, []app.Target{{Tool: domain.ToolAgy}}, app.ExtQuery{}); err != nil {
		t.Errorf("una sola cuenta: %v", err)
	}
}

// El aviso de "se instala en el equipo" solo nombra lo que se escribe, no lo
// que no se admite, se conserva o ya está igual.
func TestMachineWarningOnlyForInstalledItems(t *testing.T) {
	src := claudeTool(map[string][]domain.ExtPayload{"default": {exttest.Skill("nueva", "n"), exttest.Skill("igual", "i"),
		exttest.Skill("vieja", "v1"), exttest.MCP("m", "x")}})
	dst := exttest.New(domain.ToolAgy)
	dst.Machine = map[domain.ExtKind]bool{domain.ExtSkill: true, domain.ExtMCP: true}
	dst.Unsupported = map[domain.ExtKind]bool{domain.ExtMCP: true}
	dst.Accounts["default"] = []domain.ExtPayload{exttest.Skill("igual", "i"), exttest.Skill("vieja", "v0")}
	e := exttest.NewEnv(t, agyAccounts, src, dst)
	req := app.ExtTransferRequest{From: app.Target{Tool: domain.ToolClaude}, To: app.Target{Tool: domain.ToolAgy},
		Select: app.ExtSelection{Refs: refs("skill:nueva", "skill:igual", "skill:vieja", "mcp:m")}}
	res, err := e.Svc.Transfer(ctx, req, e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	var text string
	for _, w := range res.Preview.Warnings {
		if w.Code == domain.WarnMachineScope {
			text = w.Text
		}
	}
	if !strings.Contains(text, "skill:nueva") {
		t.Fatalf("falta el aviso de lo que se instala: %+v", res.Preview.Warnings)
	}
	for _, other := range []string{"skill:igual", "skill:vieja", "mcp:m"} {
		if strings.Contains(text, other) {
			t.Errorf("el aviso nombra %s, que no se instala: %q", other, text)
		}
	}
	// Con todo sin instalar no hay aviso.
	req.Select = app.ExtSelection{Refs: refs("skill:igual", "mcp:m")}
	res, err = e.Svc.Transfer(ctx, req, e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range res.Preview.Warnings {
		if w.Code == domain.WarnMachineScope {
			t.Errorf("sin nada que instalar no hay aviso de equipo: %q", w.Text)
		}
	}
}
