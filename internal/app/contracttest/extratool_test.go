package contracttest

import (
	"context"
	"os"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// extraTool exporta como fakeTool pero importa con NativeImporter, tiene
// credenciales nativas (CredentialSwitcher) y sus propias pistas de
// reanudación (Resumer).
type extraTool struct{ fake *fakeTool }

var (
	_ app.NativeImporter     = (*extraTool)(nil)
	_ app.CredentialSwitcher = (*extraTool)(nil)
	_ app.Resumer            = (*extraTool)(nil)
)

func (e *extraTool) ID() domain.ToolID                     { return domain.ToolCodex }
func (e *extraTool) Detect(context.Context) (string, bool) { return "1.0", true }
func (e *extraTool) Layout() app.AccountLayout             { return nil }
func (e *extraTool) ResumeArgs(acc domain.Account, id string) ([]string, []string) {
	return []string{acc.Launcher(), "-s", id}, nil
}

func (e *extraTool) ListSessions(ctx context.Context, acc domain.Account, q app.SessionQuery) ([]domain.Session, []domain.Warning, error) {
	return e.fake.ListSessions(ctx, acc, q)
}
func (e *extraTool) FindSession(ctx context.Context, acc domain.Account, id string) ([]domain.Session, error) {
	return e.fake.FindSession(ctx, acc, id)
}
func (e *extraTool) PlanExport(ctx context.Context, acc domain.Account, req app.ExportRequest) (*app.ExportPlan, error) {
	return e.fake.PlanExport(ctx, acc, req)
}

func (e *extraTool) PlanNativeImport(_ context.Context, acc domain.Account, src app.BundleView, _ app.ImportRequest) (*app.NativeImportPlan, error) {
	if e.fake.broken == "native-writes" {
		_ = os.MkdirAll(acc.Home, 0o700)
		_ = os.WriteFile(filepath.Join(acc.Home, "basura"), []byte("x"), 0o600)
	}
	return &app.NativeImportPlan{Summary: domain.ImportSummary{Sessions: src.Manifest().Sessions}, State: src.Root()}, nil
}
func (e *extraTool) RunNativeImport(context.Context, *app.NativeImportPlan) (*app.NativeImportResult, error) {
	return &app.NativeImportResult{}, nil
}

func (e *extraTool) Credentials(context.Context, domain.Account) ([]domain.Credential, error) {
	if e.fake.broken == "cred-empty" {
		return []domain.Credential{{Provider: "x"}}, nil
	}
	return []domain.Credential{{Provider: "x", ID: "1", Active: true}, {Provider: "x", ID: "2"}}, nil
}
func (e *extraTool) SwitchCredential(context.Context, domain.Account, string, string) error {
	return nil
}
func (e *extraTool) LogoutCredential(context.Context, domain.Account, string, string) error {
	return nil
}
