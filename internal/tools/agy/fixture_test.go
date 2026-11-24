package agy

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/app/contracttest"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/installer"
)

const (
	id1 = "2b4ec200-db4d-448a-8de1-aa036c6d2229"
	id2 = "3db42c4e-549f-4cd7-88e1-9050998c6cc2"
)

var bg = context.Background()

func write(t testing.TB, p, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func fileURI(p string) string {
	p = filepath.ToSlash(p)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return "file://" + p
}

// fakeStore crea una carpeta de agy sintética con dos conversaciones: id1
// (más antigua, con brain y anotación, espacio de trabajo ws1 según
// last_conversations.json) e id2 (con -wal, espacio de trabajo ws2 según
// los metadatos). Devuelve la carpeta.
func fakeStore(t testing.TB, ws1, ws2 string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "antigravity-cli")
	write(t, filepath.Join(dir, "conversations", id1+".db"), "SQLite format 3\x00 uno")
	write(t, filepath.Join(dir, "conversations", id2+".db"), "SQLite format 3\x00 dos dos")
	write(t, filepath.Join(dir, "conversations", id2+".db-wal"), "wal")
	write(t, filepath.Join(dir, "conversations", "no-es-uuid.db"), "x")
	write(t, filepath.Join(dir, "brain", id1, "scratch", "notas.md"), "notas")
	write(t, filepath.Join(dir, "brain", id1, "plan.md"), "plan!")
	if err := os.MkdirAll(filepath.Join(dir, "brain", id2, "scratch"), 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "annotations", id1+".pbtxt"), "a: 1")
	write(t, filepath.Join(dir, "annotations", "a8214482-04b2-4b27-8aa1-ce97d228af89.pbtxt"), "otra")
	write(t, filepath.Join(dir, "cache", "last_conversations.json"),
		`{"`+strings.ReplaceAll(ws1, `\`, `\\`)+`": "`+id1+`", "/home/u/raro": "../../etc"}`)
	write(t, filepath.Join(dir, "cache", "conversation_metadata.json"),
		`{"conversations": {"`+id2+`": {"last_modified_time": "x", "summary": {"Title": "Título\u001b[31m", "WorkspaceURIs": ["`+fileURI(ws2)+`"]}},
		  "`+id1+`": {"summary": {"Title": "Primera", "WorkspaceURIs": ["file:///home/u/ignorado"]}}}}`)
	write(t, filepath.Join(dir, "settings.json"), "{}")
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "conversations", id1+".db"), old, old); err != nil {
		t.Fatal(err)
	}
	return dir
}

func account(dir string) domain.Account {
	return domain.Account{Tool: domain.ToolAgy, Name: domain.DefaultAccount, Home: filepath.Dir(dir), IsDefault: true}
}

// emptyAccount crea una carpeta de agy vacía (agy ya usado, sin conversaciones).
func emptyAccount(t testing.TB) domain.Account {
	dir := filepath.Join(t.TempDir(), "antigravity-cli")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return account(dir)
}

func TestContract(t *testing.T) {
	contracttest.TestAll(t, func(t testing.TB) (app.Tool, domain.Account, contracttest.Fixture) {
		cwd := filepath.Join(t.TempDir(), "proyecto")
		return New(), account(fakeStore(t, cwd, cwd)), contracttest.Fixture{
			SessionIDs: []string{id1, id2},
			Cwd:        cwd,
			NewTarget:  emptyAccount,
		}
	})
}

// snapshot devuelve ruta→contenido de todos los archivos de dir.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	m := map[string]string{}
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			b, _ := os.ReadFile(p)
			rel, _ := filepath.Rel(dir, p)
			m[filepath.ToSlash(rel)] = string(b)
		}
		return nil
	})
	return m
}

// exportBundle exporta ids de src a un paquete en carpeta y lo devuelve extraído.
func exportBundle(t *testing.T, src domain.Account, ids ...string) app.BundleView {
	t.Helper()
	plan, err := New().PlanExport(bg, src, app.ExportRequest{IDs: ids})
	if err != nil {
		t.Fatal(err)
	}
	bio := contracttest.NewDirBundles(t)
	m := app.Manifest{Tool: domain.ToolAgy, Project: plan.Project, Sessions: plan.Sessions}
	out := filepath.Join(t.TempDir(), "p.copysse")
	if _, err := bio.Write(bg, out, m, plan.Entries); err != nil {
		t.Fatal(err)
	}
	b, err := bio.Extract(bg, out)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// apply instala el plan con fsx y devuelve el resultado.
func apply(t *testing.T, p *app.ImportPlan) (*fsplan.Result, string) {
	t.Helper()
	backup := filepath.Join(t.TempDir(), "respaldo")
	r, err := installer.Installer{}.Apply(bg, p.Install, fsplan.ApplyOptions{BackupRoot: backup})
	if err != nil {
		t.Fatal(err)
	}
	return r, backup
}
