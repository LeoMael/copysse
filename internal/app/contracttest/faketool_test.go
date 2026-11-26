package contracttest

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/app/apptest"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// fakeTool es un adaptador mínimo sobre disco para probar las pruebas de
// contrato: cada sesión es <home>/sessions/<id>.jsonl con {"cwd","title"}
// en la primera línea.
type fakeTool struct {
	base   string
	broken string // "" = correcto; si no, el defecto que se inyecta
}

func (f *fakeTool) ID() domain.ToolID                     { return domain.ToolCodex }
func (f *fakeTool) Detect(context.Context) (string, bool) { return "1.0", true }
func (f *fakeTool) Layout() app.AccountLayout {
	return apptest.Layout{Dir: filepath.Join(f.base, "home"), Env: "FAKE_HOME"}
}

func (f *fakeTool) ResumeArgs(acc domain.Account, id string) ([]string, []string) {
	return []string{acc.Launcher(), "resume", id}, nil
}

func (f *fakeTool) ListSessions(_ context.Context, acc domain.Account, q app.SessionQuery) ([]domain.Session, []domain.Warning, error) {
	all, err := f.scan(acc)
	if err != nil {
		return nil, nil, err
	}
	var out []domain.Session
	for _, s := range all {
		if q.All || s.Cwd == q.Cwd {
			out = append(out, s)
		}
	}
	if f.broken != "unsorted" {
		sort.Slice(out, func(i, j int) bool { return out[i].ModTime.After(out[j].ModTime) })
	} else {
		sort.Slice(out, func(i, j int) bool { return out[i].ModTime.Before(out[j].ModTime) })
	}
	return out, nil, nil
}

func (f *fakeTool) FindSession(ctx context.Context, acc domain.Account, id string) ([]domain.Session, error) {
	all, _, err := f.ListSessions(ctx, acc, app.SessionQuery{All: true})
	if err != nil {
		return nil, err
	}
	var out []domain.Session
	for _, s := range all {
		if s.ID == id {
			out = append(out, s)
		}
	}
	return out, nil
}

// SessionLog (app.SessionLogger): el archivo de la sesión. "log-outside"
// da uno fuera de la cuenta y "log-unknown" no falla con un id que no existe.
func (f *fakeTool) SessionLog(_ context.Context, acc domain.Account, id string) (string, error) {
	p := filepath.Join(acc.Home, "sessions", id+".jsonl")
	switch {
	case f.broken == "log-outside":
		return filepath.Join(f.base, "fuera.jsonl"), nil
	case f.broken == "log-unknown":
		return p, nil
	}
	if _, err := os.Stat(p); err != nil {
		return "", err
	}
	return p, nil
}

func (f *fakeTool) scan(acc domain.Account) ([]domain.Session, error) {
	dir := filepath.Join(acc.Home, "sessions")
	ents, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []domain.Session
	for _, e := range ents {
		s, err := readFake(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func readFake(p string) (domain.Session, error) {
	fh, err := os.Open(p)
	if err != nil {
		return domain.Session{}, err
	}
	defer fh.Close()
	var meta struct{ Cwd, Title string }
	sc := bufio.NewScanner(fh)
	if sc.Scan() {
		_ = json.Unmarshal(sc.Bytes(), &meta)
	}
	fi, err := fh.Stat()
	if err != nil {
		return domain.Session{}, err
	}
	return domain.Session{Tool: domain.ToolCodex, ID: strings.TrimSuffix(filepath.Base(p), ".jsonl"),
		Title: meta.Title, Cwd: meta.Cwd, Size: fi.Size(), ModTime: fi.ModTime(), Extra: map[string]string{"path": p}}, nil
}

func (f *fakeTool) PlanExport(ctx context.Context, acc domain.Account, req app.ExportRequest) (*app.ExportPlan, error) {
	if f.broken == "export-writes" {
		_ = os.WriteFile(filepath.Join(acc.Home, "basura"), []byte("x"), 0o600)
	}
	ids := req.IDs
	if req.Latest {
		list, _, err := f.ListSessions(ctx, acc, app.SessionQuery{Cwd: req.ProjectCwd})
		if err != nil || len(list) == 0 {
			return nil, fmt.Errorf("no hay sesiones en %s", req.ProjectCwd)
		}
		ids = []string{list[0].ID}
	}
	plan := &app.ExportPlan{Project: domain.Project{Cwd: req.ProjectCwd}}
	for _, id := range ids {
		found, err := f.FindSession(ctx, acc, id)
		if err != nil || len(found) == 0 {
			return nil, fmt.Errorf("no existe la sesión %s", id)
		}
		s := found[0]
		plan.Sessions = append(plan.Sessions, s)
		plan.Entries = append(plan.Entries, app.ExportEntry{Src: s.Extra["path"], Dst: path.Join("fake", id+".jsonl"), CutPartialLine: true})
	}
	meta := app.ExportEntry{Data: []byte("{}\n"), Dst: "fake/meta.json"}
	if f.broken == "export-both" {
		meta.Src = plan.Entries[0].Src
	}
	plan.Entries = append(plan.Entries, meta)
	return plan, nil
}

func (f *fakeTool) PlanImport(_ context.Context, acc domain.Account, src app.BundleView, req app.ImportRequest) (*app.ImportPlan, error) {
	if f.broken == "plan-writes" {
		_ = os.MkdirAll(acc.Home, 0o700)
		_ = os.WriteFile(filepath.Join(acc.Home, "basura"), []byte("x"), 0o600)
	}
	m := src.Manifest()
	plan := &app.ImportPlan{Summary: domain.ImportSummary{Sessions: m.Sessions, DestCwd: req.DestCwd}}
	dstDir := filepath.Join(acc.Home, "sessions")
	if f.broken == "import-outside" {
		dstDir = filepath.Join(f.base, "fuera")
	}
	pol := fsplan.FailIfExists
	if req.Force {
		pol = fsplan.Replace
	}
	for _, s := range m.Sessions {
		plan.Install.Ops = append(plan.Install.Ops, fsplan.Put{
			Dst: filepath.Join(dstDir, s.ID+".jsonl"), Src: filepath.Join(src.Root(), "fake", s.ID+".jsonl"), Policy: pol})
	}
	cache := filepath.Join(acc.Home, "cache")
	if f.broken == "move-outside" {
		cache = filepath.Join(f.base, "otra-cache")
	}
	plan.Install.Ops = append(plan.Install.Ops,
		&fsplan.Put{Dst: filepath.Join(acc.Home, "index.json"), Data: []byte("{}\n"), Policy: fsplan.Replace},
		fsplan.MoveToBackup{Path: cache})
	return plan, nil
}

// newFake prepara dos sesiones en la cuenta principal de un fakeTool.
func newFake(broken string) NewToolFunc {
	return func(t testing.TB) (app.Tool, domain.Account, Fixture) {
		base := t.TempDir()
		f := &fakeTool{base: base, broken: broken}
		home, _ := f.Layout().Home("default")
		acc := domain.Account{Tool: domain.ToolCodex, Name: "default", Home: home, IsDefault: true}
		cwd := filepath.Join(base, "proyecto")
		writeFake(t, home, "s1", cwd, time.Now().Add(-2*time.Hour))
		writeFake(t, home, "s2", cwd, time.Now().Add(-1*time.Hour))
		writeFile(t, filepath.Join(home, "creds.json"), `{"key":"`+fakeSecret+`"}`)
		writeFile(t, filepath.Join(home, "config.json"), "{}")
		return f, acc, Fixture{
			SessionIDs: []string{"s1", "s2"},
			Cwd:        cwd,
			NewTarget: func(t testing.TB) domain.Account {
				h, _ := f.Layout().Home("destino")
				return domain.Account{Tool: domain.ToolCodex, Name: "destino", Home: h}
			},
			Auth: &AuthFixture{Secrets: []string{fakeSecret}},
		}
	}
}

func writeFake(t testing.TB, home, id, cwd string, mt time.Time) {
	t.Helper()
	dir := filepath.Join(home, "sessions")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, id+".jsonl")
	line, _ := json.Marshal(map[string]string{"cwd": cwd, "title": "sesión " + id})
	if err := os.WriteFile(p, append(line, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, mt, mt); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t testing.TB, p, data string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}
