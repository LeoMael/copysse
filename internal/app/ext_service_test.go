package app_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/apptest/exttest"
	"copysse/internal/domain"
)

var ctx = context.Background()

func claudeTool(accounts map[string][]domain.ExtPayload) *exttest.Tool {
	t := exttest.New(domain.ToolClaude)
	t.Accounts = accounts
	return t
}

var twoAccounts = exttest.Accounts{Names: map[domain.ToolID][]string{domain.ToolClaude: {"work"}, domain.ToolCodex: {"work"}}}

func TestNewExtensionsRequiresDeps(t *testing.T) {
	if _, err := app.NewExtensions(app.ExtensionsDeps{}); !errors.Is(err, app.ErrMisconfig) {
		t.Fatalf("sin dependencias: %v", err)
	}
	e := exttest.NewEnv(t, twoAccounts, claudeTool(nil))
	if e.Svc == nil {
		t.Fatal("servicio nil")
	}
}

func TestListSortsByKindOriginName(t *testing.T) {
	cmd := exttest.Skill("zeta", "z")
	cmd.Ext.Kind, cmd.Ext.Key = domain.ExtCommand, domain.ExtKey(domain.ExtCommand, "zeta")
	plug := exttest.Skill("alfa-plugin", "p")
	plug.Ext.Origin, plug.Ext.Transfer = domain.OriginPlugin, domain.TransferInfo
	tool := claudeTool(map[string][]domain.ExtPayload{"default": {
		exttest.MCP("db", "run"), cmd, exttest.Skill("beta", "b"), plug, exttest.Skill("Alfa", "a")}})
	e := exttest.NewEnv(t, twoAccounts, tool)

	got, err := e.Svc.List(ctx, app.Target{Tool: domain.ToolClaude}, app.ExtQuery{IncludeInfoOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, it := range got.Items {
		keys = append(keys, it.Key)
	}
	want := []string{"skill:alfa", "skill:beta", "skill:alfa-plugin", "command:zeta", "mcp:db"}
	if !reflect.DeepEqual(keys, want) {
		t.Errorf("orden = %v, quiero %v", keys, want)
	}
	if tool.Accounts["default"][0].Ext.Key != "mcp:db" {
		t.Error("List reordenó el slice del adaptador")
	}
	noInfo, _ := e.Svc.List(ctx, app.Target{Tool: domain.ToolClaude}, app.ExtQuery{})
	if len(noInfo.Items) != 4 {
		t.Errorf("sin IncludeInfoOnly salieron %d filas, quiero 4", len(noInfo.Items))
	}
	onlyMCP, _ := e.Svc.List(ctx, app.Target{Tool: domain.ToolClaude}, app.ExtQuery{Kinds: []domain.ExtKind{domain.ExtMCP}})
	if len(onlyMCP.Items) != 1 {
		t.Errorf("filtro por tipo: %d filas", len(onlyMCP.Items))
	}
}

func TestListErrors(t *testing.T) {
	tool := claudeTool(nil)
	e := exttest.NewEnv(t, twoAccounts, tool, exttest.Bare{Name: domain.ToolAgy})
	if _, err := e.Svc.List(ctx, app.Target{Tool: domain.ToolAgy}, app.ExtQuery{}); !errors.Is(err, app.ErrUnsupported) {
		t.Errorf("sin catálogo: %v", err)
	}
	if _, err := e.Svc.List(ctx, app.Target{Tool: domain.ToolCodex}, app.ExtQuery{}); !errors.Is(err, app.ErrUnknownTool) {
		t.Errorf("herramienta sin registrar: %v", err)
	}
	if _, err := e.Svc.List(ctx, app.Target{Tool: domain.ToolClaude, Account: "nadie"}, app.ExtQuery{}); !errors.Is(err, app.ErrUnknownAccount) {
		t.Errorf("cuenta desconocida: %v", err)
	}
	tool.ListErr = errors.New("disco roto")
	if _, err := e.Svc.List(ctx, app.Target{Tool: domain.ToolClaude}, app.ExtQuery{}); !errors.Is(err, tool.ListErr) {
		t.Errorf("error del adaptador sin envolver: %v", err)
	}
}
