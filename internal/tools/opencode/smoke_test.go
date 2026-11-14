package opencode

import (
	"os"
	"path/filepath"
	"testing"

	"copysse/internal/app"
)

// sandboxEnv aísla opencode en root (HOME y XDG_* dentro de root).
func sandboxEnv(root string) []string {
	return []string{
		"HOME=" + filepath.Join(root, "home"),
		"XDG_DATA_HOME=" + filepath.Join(root, "data"),
		"XDG_CONFIG_HOME=" + filepath.Join(root, "config"),
		"XDG_STATE_HOME=" + filepath.Join(root, "state"),
		"XDG_CACHE_HOME=" + filepath.Join(root, "cache"),
		"OPENCODE_DB=" + filepath.Join(root, "data", "opencode", "opencode.db"),
	}
}

// TestSmokeSandbox prueba el opencode real entre dos carpetas aisladas, nunca
// con los datos del usuario. Se activa con COPYSSE_OPENCODE_SMOKE_SRC (raíz
// aislada con al menos una sesión en SRC/proj y alguna credencial falsa) y
// COPYSSE_OPENCODE_SMOKE_DST (raíz aislada de destino, puede estar vacía).
func TestSmokeSandbox(t *testing.T) {
	src, dst := os.Getenv("COPYSSE_OPENCODE_SMOKE_SRC"), os.Getenv("COPYSSE_OPENCODE_SMOKE_DST")
	if src == "" || dst == "" {
		t.Skip("COPYSSE_OPENCODE_SMOKE_SRC/DST no definidos")
	}
	home, _ := os.UserHomeDir()
	for _, r := range []string{src, dst} {
		if r == home || !filepath.IsAbs(r) {
			t.Fatalf("la raíz aislada no puede ser HOME ni relativa: %s", r)
		}
	}
	s := New(&Client{Env: sandboxEnv(src)})
	d := New(&Client{Env: sandboxEnv(dst)})
	plan, err := s.PlanExport(bg, defaultAcc, app.ExportRequest{Latest: true, ProjectCwd: filepath.Join(src, "proj")})
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dst, "proj2")
	if err := os.MkdirAll(target, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "s.json")
	if err := os.WriteFile(file, plan.Entries[0].Data, 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := d.Client.ImportSession(bg, file, target)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("import: %+v", r)
	got, _, err := d.ListSessions(bg, defaultAcc, app.SessionQuery{Cwd: target})
	if err != nil || len(got) == 0 || got[0].ID != plan.Sessions[0].ID {
		t.Fatalf("en destino: %v, %v", got, err)
	}
	p, _, err := s.Export(bg, defaultAcc, "creds")
	if err != nil {
		t.Fatal(err)
	}
	ar, err := d.Import(bg, defaultAcc, p)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("auth import: %+v", ar)
}
