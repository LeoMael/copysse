package claude

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/installer"
	"copysse/internal/infra/secretwrite"
	"copysse/internal/infra/sys"
)

// isolate aísla la prueba: HOME, estado, CLAUDE_CONFIG_DIR y git apuntan a
// carpetas temporales (nunca a ~/.claude ni a credenciales reales). Devuelve
// una carpeta base con la ruta física.
func isolate(t testing.TB) string {
	t.Helper()
	base := realDir(t, t.TempDir())
	t.Setenv("HOME", filepath.Join(base, "home"))
	t.Setenv("USERPROFILE", filepath.Join(base, "home"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(base, "state"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(base, "config"))
	t.Setenv("LOCALAPPDATA", filepath.Join(base, "state"))
	t.Setenv(EnvConfigDir, filepath.Join(base, "no-usar"))
	t.Setenv(EnvToken, "")
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "")
	t.Setenv(KeychainServiceEnv, "")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	mkdir(t, filepath.Join(base, "home"))
	return base
}

// newTestTool crea el adaptador sin Llavero real (aunque se ejecute en un
// Mac) y con respaldos de secretos bajo base.
func newTestTool(t testing.TB, tokens app.TokenStore) *Tool {
	t.Helper()
	tool := New(Options{Tokens: tokens, Secrets: secretwrite.Writer{Backup: sys.NewBackupDir}})
	tool.kc = keychain{enabled: false, bin: "/nonexistent/security", timeout: 5 * time.Second, lineMax: 4000}
	return tool
}

func needGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está instalado")
	}
}

func realDir(t testing.TB, d string) string {
	t.Helper()
	r, err := filepath.EvalSymlinks(d)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func gitInit(t *testing.T, dir string) {
	t.Helper()
	needGit(t)
	mkdir(t, dir)
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
}

func mkdir(t testing.TB, d string) {
	t.Helper()
	if err := os.MkdirAll(d, 0o700); err != nil {
		t.Fatal(err)
	}
}

func write(t testing.TB, path, data string) {
	t.Helper()
	mkdir(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

func enc(p string) string { e, _ := encodeProjectDir(p); return e }

func account(home string) domain.Account {
	return domain.Account{Tool: domain.ToolClaude, Name: "default", Home: home, IsDefault: true}
}

// dirView es un paquete "extraído" hecho a mano (para manifiestos hostiles).
type dirView struct {
	root string
	m    app.Manifest
}

func (v dirView) Manifest() app.Manifest { return v.m }
func (v dirView) Root() string           { return v.root }
func (v dirView) Open(p string) (io.ReadCloser, error) {
	return os.Open(filepath.Join(v.root, filepath.FromSlash(p)))
}

// handBundle arma un paquete a mano con el manifiesto editado y los archivos dados.
func handBundle(t *testing.T, edit func(m *app.Manifest), files map[string]string) dirView {
	t.Helper()
	m := app.Manifest{
		Format: 1, Tool: domain.ToolClaude, CreatedAt: time.Now(),
		Source:   app.SourceHost{OS: "linux", Hostname: "origen", Home: "/home/origen"},
		Project:  domain.Project{Cwd: "/home/origen/repo", Root: "/home/origen/repo"},
		Sessions: []domain.Session{{ID: testID, Size: 1}},
	}
	if edit != nil {
		edit(&m)
	}
	root := t.TempDir()
	if _, ok := files["claude/session/"+testID+".jsonl"]; !ok {
		write(t, filepath.Join(root, "claude", "session", testID+".jsonl"), `{"cwd":"/home/origen/repo"}`+"\n")
	}
	for name, data := range files {
		write(t, filepath.Join(root, filepath.FromSlash(name)), data)
	}
	return dirView{root: root, m: m}
}

// exportBundle planifica la exportación y la escribe con el BundleIO de
// prueba de contracttest; devuelve el paquete extraído.
func exportBundle(t *testing.T, tool *Tool, acc domain.Account, req app.ExportRequest, bundles app.BundleIO) app.ExtractedBundle {
	t.Helper()
	ctx := context.Background()
	plan, err := tool.PlanExport(ctx, acc, req)
	if err != nil {
		t.Fatal(err)
	}
	m := app.Manifest{Tool: domain.ToolClaude, Project: plan.Project, Sessions: plan.Sessions,
		WithMemory: plan.WithMemory, WithCheckpoints: plan.WithCheckpoints,
		Source: app.SourceHost{OS: "linux", Hostname: "origen"}}
	dst := filepath.Join(t.TempDir(), "s"+app.BundleExt)
	if _, err := bundles.Write(ctx, dst, m, plan.Entries); err != nil {
		t.Fatal(err)
	}
	b, err := bundles.Extract(ctx, dst)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func planImport(t *testing.T, tool *Tool, acc domain.Account, b app.BundleView, req app.ImportRequest) *app.ImportPlan {
	t.Helper()
	p, err := tool.PlanImport(context.Background(), acc, b, req)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// apply instala el plan con fsx (respaldos en una carpeta temporal).
func apply(t *testing.T, p *app.ImportPlan) *fsplan.Result {
	t.Helper()
	r, err := installer.Installer{}.Apply(context.Background(), p.Install, fsplan.ApplyOptions{BackupRoot: filepath.Join(t.TempDir(), "respaldo")})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	return r
}

// memTokens es un app.TokenStore en memoria.
type memTokens struct {
	mu sync.Mutex
	m  map[string]string
}

func newTokens() *memTokens { return &memTokens{m: map[string]string{}} }

func (s *memTokens) key(tool domain.ToolID, acc string) string { return string(tool) + "/" + acc }

func (s *memTokens) HasToken(_ context.Context, tool domain.ToolID, acc string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.m[s.key(tool, acc)]
	return ok, nil
}

func (s *memTokens) Token(_ context.Context, tool domain.ToolID, acc string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[s.key(tool, acc)]
	if !ok {
		return "", errors.New("sin token")
	}
	return v, nil
}

func (s *memTokens) SetToken(_ context.Context, tool domain.ToolID, acc, tok string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[s.key(tool, acc)] = tok
	return nil
}

func (s *memTokens) DeleteToken(_ context.Context, tool domain.ToolID, acc string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, s.key(tool, acc))
	return nil
}

func jsonLine(t testing.TB, v map[string]any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b) + "\n"
}

const testID = "11111111-2222-3333-4444-555555555555"
