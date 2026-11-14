package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/bundle"
	"copysse/internal/infra/installer"
)

// inspectTool es una herramienta registrada con versión local.
type inspectTool struct{}

func (inspectTool) ID() domain.ToolID                     { return domain.ToolClaude }
func (inspectTool) Detect(context.Context) (string, bool) { return "2.0", true }
func (inspectTool) Layout() app.AccountLayout             { return nil }

type inspectSource struct{ tools []app.Tool }

func (s inspectSource) Get(id domain.ToolID) (app.Tool, bool) {
	for _, t := range s.tools {
		if t.ID() == id {
			return t, true
		}
	}
	return nil, false
}
func (s inspectSource) All() []app.Tool { return s.tools }

type inspectLookup struct{}

func (inspectLookup) Resolve(context.Context, domain.ToolID, string) (domain.Account, error) {
	return domain.Account{}, nil
}
func (inspectLookup) ListAccounts(context.Context, domain.ToolID) ([]domain.Account, error) {
	return nil, nil
}

func inspectSessions(t *testing.T, tmp string, tools ...app.Tool) *app.Sessions {
	t.Helper()
	b := bundle.IO{Version: "test", TempDir: tmp}
	s, err := app.NewSessions(app.SessionsDeps{Tools: inspectSource{tools}, Accounts: inspectLookup{}, Bundles: b,
		Output: b, Host: b, FS: installer.Installer{}})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestInspect lee el manifiesto de un paquete real, no deja nada en la
// carpeta temporal y avisa si la herramienta no está registrada.
func TestInspect(t *testing.T) {
	dir, tmp := t.TempDir(), t.TempDir()
	path := filepath.Join(dir, "p.copysse")
	m := app.Manifest{Tool: domain.ToolClaude, ToolVersion: "1.0", CreatedAt: time.Now().UTC().Truncate(time.Second),
		Sessions: []domain.Session{{ID: "s1", Title: "hola"}}, WithMemory: true}
	w := bundle.IO{Version: "test"}
	if _, err := w.Write(context.Background(), path, m, []app.ExportEntry{{Data: []byte("{}\n"), Dst: "sessions/s1.jsonl"}}); err != nil {
		t.Fatal(err)
	}
	in, err := inspectSessions(t, tmp, inspectTool{}).Inspect(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if !in.Known || in.LocalVersion != "2.0" || in.Manifest.Tool != domain.ToolClaude || len(in.Manifest.Sessions) != 1 ||
		!in.Manifest.WithMemory {
		t.Fatalf("inspección: %+v", in)
	}
	if left, _ := os.ReadDir(tmp); len(left) != 0 {
		t.Errorf("quedó la carpeta temporal: %v", left)
	}
	in, err = inspectSessions(t, tmp).Inspect(context.Background(), path)
	if err != nil || in.Known || len(in.Warnings) == 0 || !strings.Contains(in.Warnings[0].Text, "claude") {
		t.Fatalf("herramienta no registrada: %+v %v", in, err)
	}
	if _, err := inspectSessions(t, tmp).Inspect(context.Background(), filepath.Join(dir, "no.copysse")); err == nil {
		t.Error("inspeccionó un paquete que no existe")
	}
}
