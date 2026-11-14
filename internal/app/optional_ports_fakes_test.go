package app

import (
	"context"

	"copysse/internal/domain"
)

// nativeTool importa con su propia CLI (NativeImporter) y da sus propias
// pistas de reanudación (Resumer).
type nativeTool struct {
	bareTool
	plan    *NativeImportPlan
	planErr error
	runErr  error
	ran     *NativeImportPlan
}

var (
	_ NativeImporter = (*nativeTool)(nil)
	_ Resumer        = (*nativeTool)(nil)
)

func newNativeTool() *nativeTool {
	return &nativeTool{bareTool: bareTool{id: domain.ToolOpenCode, found: true, version: "1.0"},
		plan: &NativeImportPlan{Summary: domain.ImportSummary{DestCwd: "/r"}, State: "opaco",
			Warnings:      []domain.Warning{{Text: "experimental"}},
			Confirmations: []domain.Confirmation{{ID: domain.ConfirmExperimental, Text: "¿Seguir?"}}}}
}

func (n *nativeTool) PlanNativeImport(context.Context, domain.Account, BundleView, ImportRequest) (*NativeImportPlan, error) {
	return n.plan, n.planErr
}
func (n *nativeTool) RunNativeImport(_ context.Context, p *NativeImportPlan) (*NativeImportResult, error) {
	n.ran = p
	if n.runErr != nil {
		return nil, n.runErr
	}
	return &NativeImportResult{Written: []string{"s1"}}, nil
}
func (n *nativeTool) ResumeArgs(acc domain.Account, id string) ([]string, []string) {
	return []string{"opencode", "-s", id}, nil
}

// credTool tiene credenciales nativas.
type credTool struct {
	bareTool
	creds    []domain.Credential
	err      error
	switched []string
	closed   []string
}

var _ CredentialSwitcher = (*credTool)(nil)

func (c *credTool) Credentials(context.Context, domain.Account) ([]domain.Credential, error) {
	return c.creds, c.err
}
func (c *credTool) SwitchCredential(_ context.Context, _ domain.Account, p, id string) error {
	c.switched = append(c.switched, p+"/"+id)
	return c.err
}
func (c *credTool) LogoutCredential(_ context.Context, _ domain.Account, p, id string) error {
	c.closed = append(c.closed, p+"/"+id)
	return c.err
}
