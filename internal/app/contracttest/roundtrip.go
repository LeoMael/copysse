package contracttest

import (
	"context"
	"path/filepath"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/installer"
)

// TestRoundTrip exporta las sesiones con app.Sessions, las importa en otra
// cuenta a través de un paquete real (Fixture.Bundles o DirBundles) e
// instala con infra/installer; después el catálogo de destino debe verlas, y una segunda
// importación sin Force no puede duplicarlas.
func TestRoundTrip(t testing.TB, newTool NewToolFunc) {
	tool, acc, fx := newTool(t)
	checkRoundTrip(t, tool, acc, fx)
}

func checkRoundTrip(t testing.TB, tool app.Tool, acc domain.Account, fx Fixture) {
	t.Helper()
	cat, ok := app.As[app.SessionCatalog](tool)
	if !ok || fx.NewTarget == nil {
		t.Skip("hace falta SessionCatalog y Fixture.NewTarget")
	}
	target := fx.NewTarget(t)
	svc := newSessions(t, tool, fixedAccounts{"origen": acc, "destino": target}, fx)
	ctx := context.Background()
	out := filepath.Join(t.TempDir(), "ida"+app.BundleExt)
	ex, err := svc.ExportSessions(ctx, app.Target{Tool: tool.ID(), Account: "origen"},
		app.ExportRequest{IDs: fx.SessionIDs, ProjectCwd: fx.Cwd, Output: out}, yes{})
	if err != nil {
		t.Fatalf("ExportSessions: %v", err)
	}
	req := app.ImportRequest{DestCwd: fx.destCwd()}
	res, err := svc.ImportSessions(ctx, ex.Bundle.Path, app.Target{Account: "destino"}, req, yes{})
	if err != nil {
		t.Fatalf("ImportSessions: %v", err)
	}
	if res.Install == nil || len(res.Install.Written) == 0 {
		t.Fatal("la importación no escribió nada")
	}
	first := countIDs(t, cat, target, fx.SessionIDs)
	_, _ = svc.ImportSessions(ctx, ex.Bundle.Path, app.Target{Account: "destino"}, req, yes{})
	second := countIDs(t, cat, target, fx.SessionIDs)
	for _, id := range fx.SessionIDs {
		if first[id] == 0 {
			t.Errorf("tras importar, el destino no tiene la sesión %s", id)
		}
		if second[id] != first[id] {
			t.Errorf("reimportar sin Force cambió las copias de %s: %d → %d", id, first[id], second[id])
		}
	}
}

func countIDs(t testing.TB, cat app.SessionCatalog, acc domain.Account, ids []string) map[string]int {
	t.Helper()
	list, err := listIDs(context.Background(), cat, acc, app.SessionQuery{All: true})
	if err != nil {
		t.Fatalf("ListSessions en destino: %v", err)
	}
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	n := map[string]int{}
	for _, s := range list {
		if want[s.ID] {
			n[s.ID]++
		}
	}
	return n
}

type singleTool struct{ t app.Tool }

func (s singleTool) Get(id domain.ToolID) (app.Tool, bool) { return s.t, id == s.t.ID() }
func (s singleTool) All() []app.Tool                       { return []app.Tool{s.t} }

type fixedAccounts map[string]domain.Account

func (f fixedAccounts) Resolve(_ context.Context, _ domain.ToolID, name string) (domain.Account, error) {
	if a, ok := f[name]; ok {
		return a, nil
	}
	return domain.Account{}, app.ErrUnsupported
}

func (f fixedAccounts) ListAccounts(context.Context, domain.ToolID) ([]domain.Account, error) {
	return []domain.Account{f["origen"], f["destino"]}, nil
}

type backupInstaller struct{ backup string }

func (i backupInstaller) Apply(ctx context.Context, p fsplan.Plan, o fsplan.ApplyOptions) (*fsplan.Result, error) {
	if o.BackupRoot == "" {
		o.BackupRoot = i.backup
	}
	return installer.Installer{}.Apply(ctx, p, o)
}

type yes struct{}

func (yes) Confirm(context.Context, domain.Confirmation) (bool, error) { return true, nil }
