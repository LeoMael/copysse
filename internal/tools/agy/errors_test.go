package agy

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// unreadable quita los permisos de p durante la prueba (se omite donde los
// permisos Unix no se aplican o como root).
func unreadable(t *testing.T, p string) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("hace falta poder quitar permisos de lectura")
	}
	if err := os.Chmod(p, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(p, 0o700) })
}

func hasWarning(ws []domain.Warning, code, sub string) bool {
	for _, w := range ws {
		if w.Code == code && strings.Contains(w.Text, sub) {
			return true
		}
	}
	return false
}

// Una caché JSON rota no aborta nada pero se avisa al exportar (antes se
// perdían el título y el espacio de trabajo sin decir nada).
func TestPlanExportWarnsOnBrokenCache(t *testing.T) {
	dir := fakeStore(t, "/home/u/proyecto", "/home/u/otro")
	write(t, filepath.Join(dir, "cache", "conversation_metadata.json"), "{roto")
	plan, err := New().PlanExport(bg, account(dir), app.ExportRequest{IDs: []string{id2}})
	if err != nil {
		t.Fatal(err)
	}
	if !hasWarning(plan.Warnings, domain.WarnPartial, "conversation_metadata.json") {
		t.Fatalf("falta el aviso de la caché: %+v", plan.Warnings)
	}
	list, warns, err := New().ListSessions(bg, account(dir), app.SessionQuery{All: true})
	if err != nil || len(list) != 2 {
		t.Fatalf("el listado sigue funcionando: %v %v", list, err)
	}
	if !hasWarning(warns, domain.WarnPartial, "conversation_metadata.json") {
		t.Fatalf("ListSessions no avisa de la caché: %+v", warns)
	}
}

// Sin poder leer annotations/ exportar perdería las anotaciones: es un error.
func TestPlanExportFailsOnUnreadableAnnotations(t *testing.T) {
	dir := fakeStore(t, "/home/u/proyecto", "/home/u/otro")
	unreadable(t, filepath.Join(dir, "annotations"))
	if _, err := New().PlanExport(bg, account(dir), app.ExportRequest{IDs: []string{id1}}); err == nil ||
		!strings.Contains(err.Error(), "anotaciones") {
		t.Fatalf("err = %v", err)
	}
}

// Lo que brain/ tiene y no se copia (enlaces) se avisa.
func TestPlanExportWarnsOnBrainLinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("enlaces simbólicos")
	}
	dir := fakeStore(t, "/home/u/proyecto", "/home/u/otro")
	if err := os.Symlink("plan.md", filepath.Join(dir, "brain", id1, "enlace.md")); err != nil {
		t.Fatal(err)
	}
	plan, err := New().PlanExport(bg, account(dir), app.ExportRequest{IDs: []string{id1}})
	if err != nil {
		t.Fatal(err)
	}
	if !hasWarning(plan.Warnings, domain.WarnPartial, "1 enlace o archivo especial que no se copia") {
		t.Fatalf("falta el aviso del enlace: %+v", plan.Warnings)
	}
	for _, e := range plan.Entries {
		if strings.HasSuffix(e.Dst, "enlace.md") {
			t.Fatalf("se exportó el enlace: %+v", e)
		}
	}
}

// Un -wal que existe pero no es un archivo normal no se omite en silencio.
func TestPlanExportFailsOnOddWAL(t *testing.T) {
	dir := fakeStore(t, "/home/u/proyecto", "/home/u/otro")
	if err := os.Mkdir(filepath.Join(dir, "conversations", id1+".db-wal"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := New().PlanExport(bg, account(dir), app.ExportRequest{IDs: []string{id1}}); err == nil ||
		!strings.Contains(err.Error(), "no es un archivo normal") {
		t.Fatalf("err = %v", err)
	}
}

func TestPlanCancelled(t *testing.T) {
	dir := fakeStore(t, "/home/u/proyecto", "/home/u/otro")
	ctx, cancel := context.WithCancel(bg)
	cancel()
	if _, err := New().PlanExport(ctx, account(dir), app.ExportRequest{IDs: []string{id1}}); !errors.Is(err, context.Canceled) {
		t.Fatalf("PlanExport cancelado: %v", err)
	}
	if _, _, err := New().ListSessions(ctx, account(dir), app.SessionQuery{All: true}); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListSessions cancelado: %v", err)
	}
}

// Sin poder leer el destino, PlanImport no supone que la conversación es
// nueva: falla.
func TestPlanImportFailsOnUnreadableDest(t *testing.T) {
	src := fakeStore(t, "/home/u/proyecto", "/home/u/otro")
	view := exportBundle(t, account(src), id1)
	dst := emptyAccount(t)
	if err := os.MkdirAll(filepath.Join(filepath.Join(dst.Home, "antigravity-cli"), "annotations"), 0o700); err != nil {
		t.Fatal(err)
	}
	unreadable(t, filepath.Join(filepath.Join(dst.Home, "antigravity-cli"), "annotations"))
	if _, err := New().PlanImport(bg, dst, view, app.ImportRequest{}); err == nil ||
		!strings.Contains(err.Error(), "anotaciones") {
		t.Fatalf("err = %v", err)
	}
	ctx, cancel := context.WithCancel(bg)
	cancel()
	if _, err := New().PlanImport(ctx, emptyAccount(t), view, app.ImportRequest{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("PlanImport cancelado: %v", err)
	}
}

func TestStoreCheckDirPermission(t *testing.T) {
	parent := t.TempDir()
	s := store{dir: filepath.Join(parent, "agy")}
	if err := os.Mkdir(s.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	unreadable(t, parent)
	if err := s.checkDir(); err == nil || errors.Is(err, ErrNoDir) {
		t.Fatalf("un error de permisos no es ErrNoDir: %v", err)
	}
}
