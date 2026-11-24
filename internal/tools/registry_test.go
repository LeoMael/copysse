package tools

import (
	"context"
	"reflect"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

type baseTool struct{ id domain.ToolID }

func (b baseTool) ID() domain.ToolID                     { return b.id }
func (b baseTool) Detect(context.Context) (string, bool) { return "", false }
func (b baseTool) Layout() app.AccountLayout             { return nil }

type catalogTool struct{ baseTool }

func (catalogTool) ListSessions(context.Context, domain.Account, app.SessionQuery) ([]domain.Session, []domain.Warning, error) {
	return nil, nil, nil
}
func (catalogTool) FindSession(context.Context, domain.Account, string) ([]domain.Session, error) {
	return nil, nil
}

type layout struct{}

func (layout) Home(string) (string, error) { return "/h", nil }
func (layout) EnvVar() string              { return "X_HOME" }
func (layout) MainHome() (string, error)   { return "/h", nil }
func (accountTool) PlanExport(context.Context, domain.Account, app.ExportRequest) (*app.ExportPlan, error) {
	return nil, nil
}

type accountTool struct{ catalogTool }

func (accountTool) Layout() app.AccountLayout { return layout{} }

func TestRegistry(t *testing.T) {
	agy := baseTool{domain.ToolAgy}
	codex := catalogTool{baseTool{domain.ToolCodex}}
	claude := accountTool{catalogTool{baseTool{domain.ToolClaude}}}
	r, err := New(claude, codex, agy)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.IDs(); !reflect.DeepEqual(got, []domain.ToolID{"claude", "codex", "agy"}) {
		t.Errorf("IDs = %v", got)
	}
	if tool, ok := r.Get(domain.ToolCodex); !ok || tool.ID() != domain.ToolCodex {
		t.Error("Get(codex)")
	}
	if _, ok := r.Get(domain.ToolOpenCode); ok {
		t.Error("Get(opencode) sin registrar")
	}
	if ids := idsOf(r.WithAccounts()); !reflect.DeepEqual(ids, []domain.ToolID{"claude"}) {
		t.Errorf("WithAccounts = %v", ids)
	}
	if len(r.WithAuth())+len(r.WithCredentials()) != 0 {
		t.Error("WithAuth/WithCredentials deberían estar vacíos")
	}
	if c, ok := r.Capabilities(domain.ToolClaude); !ok || !c.Sessions || !c.Export || !c.Accounts || c.Import {
		t.Errorf("Capabilities(claude) = %+v", c)
	}
	if _, ok := r.Capabilities(domain.ToolOpenCode); ok {
		t.Error("Capabilities de una herramienta sin registrar")
	}
}

func TestRegisterRejects(t *testing.T) {
	r := &Registry{}
	if err := r.Register(nil); err == nil {
		t.Error("nil sin error")
	}
	for _, bad := range []domain.ToolID{"", "Vim", "a b", "../x"} {
		if err := r.Register(baseTool{bad}); err == nil {
			t.Errorf("ID no válido %q sin error", bad)
		}
	}
	// El registro es la autoridad: una herramienta nueva se registra sin
	// tocar domain.
	if err := r.Register(baseTool{"nueva-herramienta"}); err != nil {
		t.Errorf("herramienta nueva: %v", err)
	}
	if err := r.Register(baseTool{domain.ToolAgy}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(baseTool{domain.ToolAgy}); err == nil {
		t.Error("duplicado sin error")
	}
	if _, err := New(baseTool{domain.ToolAgy}, baseTool{domain.ToolAgy}); err == nil {
		t.Error("New con duplicado sin error")
	}
}

func idsOf(ts []app.Tool) []domain.ToolID {
	var out []domain.ToolID
	for _, t := range ts {
		out = append(out, t.ID())
	}
	return out
}

type extTool struct{ baseTool }

func (extTool) ListExtensions(context.Context, domain.Account, app.ExtQuery) (app.ExtList, error) {
	return app.ExtList{}, nil
}
func (extTool) PlanExtensionInstall(context.Context, domain.Account, []domain.ExtPayload, app.ExtInstallRequest) (*app.ExtInstallPlan, error) {
	return nil, nil
}

func TestRegistryExtensions(t *testing.T) {
	r, err := New(baseTool{domain.ToolAgy}, extTool{baseTool{domain.ToolClaude}})
	if err != nil {
		t.Fatal(err)
	}
	if ids := idsOf(r.WithExtensions()); !reflect.DeepEqual(ids, []domain.ToolID{"claude"}) {
		t.Errorf("WithExtensions = %v", ids)
	}
	if ids := idsOf(r.WithExtInstall()); !reflect.DeepEqual(ids, []domain.ToolID{"claude"}) {
		t.Errorf("WithExtInstall = %v", ids)
	}
	if c, _ := r.Capabilities(domain.ToolClaude); !c.Extensions || !c.ExtInstall {
		t.Errorf("Capabilities = %+v", c)
	}
}
