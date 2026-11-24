package app

import (
	"context"
	"testing"

	"copysse/internal/domain"
)

// fakeExtTool implementa los cuatro puertos de extensiones.
type fakeExtTool struct{}

func (fakeExtTool) ID() domain.ToolID                     { return domain.ToolClaude }
func (fakeExtTool) Detect(context.Context) (string, bool) { return "", true }
func (fakeExtTool) Layout() AccountLayout                 { return nil }
func (fakeExtTool) ListExtensions(context.Context, domain.Account, ExtQuery) (ExtList, error) {
	return ExtList{}, nil
}
func (fakeExtTool) ReadExtensions(context.Context, domain.Account, []domain.ExtRef) ([]domain.ExtPayload, []domain.Warning, error) {
	return nil, nil, nil
}
func (fakeExtTool) PlanExtensionInstall(context.Context, domain.Account, []domain.ExtPayload, ExtInstallRequest) (*ExtInstallPlan, error) {
	return &ExtInstallPlan{}, nil
}
func (fakeExtTool) PlanNativeInstall(context.Context, domain.Account, []domain.ExtPayload, ExtInstallRequest) (*NativeExtInstallPlan, error) {
	return &NativeExtInstallPlan{}, nil
}
func (fakeExtTool) RunNativeInstall(context.Context, *NativeExtInstallPlan) (*NativeExtInstallResult, error) {
	return &NativeExtInstallResult{}, nil
}

// noExtTool no implementa ningún puerto opcional.
type noExtTool struct{}

func (noExtTool) ID() domain.ToolID                     { return domain.ToolClaude }
func (noExtTool) Detect(context.Context) (string, bool) { return "", true }
func (noExtTool) Layout() AccountLayout                 { return nil }

func TestExtensionPortsDiscovery(t *testing.T) {
	var full Tool = fakeExtTool{}
	if _, ok := As[ExtensionCatalog](full); !ok {
		t.Error("ExtensionCatalog no se descubre")
	}
	if _, ok := As[ExtensionReader](full); !ok {
		t.Error("ExtensionReader no se descubre")
	}
	if _, ok := As[ExtensionWriter](full); !ok {
		t.Error("ExtensionWriter no se descubre")
	}
	if _, ok := As[NativeExtensionInstaller](full); !ok {
		t.Error("NativeExtensionInstaller no se descubre")
	}
	var bare Tool = noExtTool{}
	if _, ok := As[ExtensionCatalog](bare); ok {
		t.Error("una herramienta sin puertos no debe descubrirse como catálogo")
	}
	if _, ok := As[NativeExtensionInstaller](bare); ok {
		t.Error("una herramienta sin puertos no debe descubrirse como instalador nativo")
	}
}

func TestCapabilitiesExtensions(t *testing.T) {
	if c := Capabilities(fakeExtTool{}); !c.Extensions || !c.ExtInstall {
		t.Errorf("con los puertos de extensiones = %+v", c)
	}
	if c := Capabilities(noExtTool{}); c.Extensions || c.ExtInstall {
		t.Errorf("sin puertos = %+v", c)
	}
}
