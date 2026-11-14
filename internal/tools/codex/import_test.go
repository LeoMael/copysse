package codex

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/app/contracttest"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/installer"
)

// exportTo exporta ids de acc con un paquete en carpeta y lo devuelve extraído.
func exportTo(t *testing.T, tool *Tool, acc domain.Account, ids ...string) app.BundleView {
	t.Helper()
	ctx := context.Background()
	plan, err := tool.PlanExport(ctx, acc, app.ExportRequest{IDs: ids})
	if err != nil {
		t.Fatal(err)
	}
	bio := contracttest.NewDirBundles(t)
	dst := filepath.Join(t.TempDir(), "s.copysse")
	m := app.Manifest{Tool: domain.ToolCodex, Project: plan.Project, Sessions: plan.Sessions,
		Source: app.SourceHost{OS: runtime.GOOS, Home: os.Getenv("HOME")}}
	if _, err := bio.Write(ctx, dst, m, plan.Entries); err != nil {
		t.Fatal(err)
	}
	b, err := bio.Extract(ctx, dst)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func apply(t *testing.T, plan *app.ImportPlan) *fsplan.Result {
	t.Helper()
	res, err := installer.Installer{}.Apply(context.Background(), plan.Install, fsplan.ApplyOptions{BackupRoot: filepath.Join(t.TempDir(), "respaldo")})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestImportRoundTrip(t *testing.T) {
	base := env(t)
	homeA, cwdA := fakeHome(t, base)
	tool, ctx := &Tool{}, context.Background()
	b := exportTo(t, tool, account("default", homeA), idMain)
	homeB, cwdB := filepath.Join(base, "codexB"), filepath.Join(base, "dest", "aqui")
	mkdir(t, homeB)
	mkdir(t, cwdB)
	accB := account("destino", homeB)
	plan, err := tool.PlanImport(ctx, accB, b, app.ImportRequest{DestCwd: cwdB})
	if err != nil {
		t.Fatal(err)
	}
	s := plan.Summary
	if len(plan.Install.Ops) != 3 || len(s.Sessions) != 1 || s.Sessions[0].ID != idMain || s.DestCwd != cwdB ||
		s.RewriteFrom != cwdA || s.RewriteTo != cwdB || len(s.Replace) != 0 || s.DestFromManifest || len(plan.Confirmations) != 0 {
		t.Fatalf("plan de importación: %+v", plan)
	}
	if len(s.Items) != 1 || s.Items[0].Kind != domain.ItemIndex || !hasWarning(plan.Warnings, domain.WarnSessionRunning) {
		t.Errorf("índice: %+v %v", s.Items, plan.Warnings)
	}
	before := time.Now().Add(-time.Second)
	if res := apply(t, plan); len(res.Written) != 3 || res.Stats.Changed == 0 {
		t.Errorf("resultado: %+v", res)
	}
	dst := filepath.Join(homeB, SessionsDir, filepath.FromSlash(relMain))
	got := read(t, dst)
	checkRewritten(t, got, cwdA, cwdB)
	if fi, _ := os.Stat(dst); fi.ModTime().Before(before) || (runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600) {
		t.Errorf("mtime %v / permisos %v", fi.ModTime(), fi.Mode().Perm())
	}
	if entries, _ := os.ReadDir(homeB); len(entries) != 2 {
		t.Errorf("no deben quedar temporales ni sqlite en el destino: %v", entries)
	}
	if idx := read(t, filepath.Join(homeB, IndexFile)); idx != js(indexEntry{idMain, "Arreglar tests", "2026-11-08T00:00:00Z"})+"\n" {
		t.Errorf("índice de destino: %q", idx)
	}
	l, _, err := tool.ListSessions(ctx, accB, app.SessionQuery{Cwd: cwdB})
	if err != nil || len(l) != 1 || l[0].ID != idMain || l[0].FirstPrompt != "arregla el test" || l[0].Title != "Arreglar tests" {
		t.Errorf("List en destino: %+v %v", l, err)
	}
	if sub, _ := tool.FindSession(ctx, accB, idSub); len(sub) != 1 || sub[0].Cwd != cwdB {
		t.Errorf("subagente importado: %+v", sub)
	}
	reimport(t, tool, accB, b, cwdB, got)
}

func checkRewritten(t *testing.T, got, cwdA, cwdB string) {
	t.Helper()
	for _, k := range []string{`"cwd":"`, `"path":"`, `["`, `"file://`} {
		if strings.Contains(got, k+cwdA) {
			t.Errorf("quedan rutas de origen sin traducir (%s):\n%s", k, got)
		}
	}
	if !strings.Contains(got, `["ls","`+cwdA+`"]`) || !strings.Contains(got, `"file://`+cwdB+`/sub"`) {
		t.Errorf("los textos libres no deben tocarse y los URI sí:\n%s", got)
	}
}

// reimport: sin Force falla; con Force respalda y reemplaza.
func reimport(t *testing.T, tool *Tool, acc domain.Account, b app.BundleView, cwd, want string) {
	t.Helper()
	ctx := context.Background()
	if _, err := tool.PlanImport(ctx, acc, b, app.ImportRequest{DestCwd: cwd}); err == nil {
		t.Fatal("importar dos veces sin Force debería fallar")
	}
	plan, err := tool.PlanImport(ctx, acc, b, app.ImportRequest{DestCwd: cwd, Force: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Summary.Replace) != 2 {
		t.Errorf("Replace = %v", plan.Summary.Replace)
	}
	if !hasWarningText(plan.Warnings, "no puedo saber si Codex tiene abierta") {
		t.Errorf("falta el aviso de sesión que puede estar abierta: %v", plan.Warnings)
	}
	res := apply(t, plan)
	if len(res.MovedToBackup) != 2 {
		t.Errorf("reimportación: %+v", res)
	}
	if got := read(t, filepath.Join(acc.Home, SessionsDir, filepath.FromSlash(relMain))); got != want {
		t.Error("la reimportación debería dejar el mismo contenido")
	}
}

func TestImportForceArchivedExisting(t *testing.T) {
	base := env(t)
	homeA, _ := fakeHome(t, base)
	tool, acc := &Tool{}, account("default", homeA)
	b := exportTo(t, tool, acc, idArch)
	plan, err := tool.PlanImport(context.Background(), acc, b, app.ImportRequest{DestCwd: base, Force: true})
	if err != nil {
		t.Fatal(err)
	}
	archived := filepath.Join(homeA, ArchivedDir, nameArch)
	if mv, ok := plan.Install.Ops[0].(fsplan.MoveToBackup); !ok || mv.Path != archived || len(plan.Summary.Replace) != 1 {
		t.Fatalf("plan: %+v", plan)
	}
	res := apply(t, plan)
	if len(res.MovedToBackup) != 1 {
		t.Errorf("resultado: %+v", res)
	}
	if _, err := os.Stat(archived); err == nil {
		t.Error("la copia archivada debería estar en el respaldo")
	}
	if found, _ := tool.FindSession(context.Background(), acc, idArch); len(found) != 1 || found[0].Archived {
		t.Errorf("tras importar: %+v", found)
	}
}

func goodManifest() app.Manifest {
	return app.Manifest{Tool: domain.ToolCodex, Project: domain.Project{Cwd: "/a/p", Root: "/a/p"},
		Sessions: []domain.Session{{ID: idMain, Title: "Arreglar tests"}}}
}

func TestImportBundleIndex(t *testing.T) {
	base := env(t)
	home := filepath.Join(base, "codexB")
	write(t, filepath.Join(home, IndexFile), `{"id":"otro","thread_name":"x","updated_at":"y"}`) // sin salto final
	line := js(indexEntry{idMain, "Arreglar <tests>?", "2026-11-08T00:00:00Z"})
	line = strings.ReplaceAll(line, `\u003c`, "<")
	line = strings.ReplaceAll(line, `\u003e`, ">")
	// Las líneas del paquete se validan, se sanean y se reescriben (gana la
	// última de cada ID; los campos extra no pasan).
	bundled := `{"id":"` + strings.ToUpper(idMain) + `","thread_name":"vieja","updated_at":"t","x":1}` + "\n" +
		js(indexEntry{idMain, "Arreglar <tests>\x1b", "2026-11-08T00:00:00Z"}) + "\n"
	b := newTestBundle(t, goodManifest(), map[string]string{
		"codex/sessions/" + relMain: rolloutNew(idMain, "/a/p", "x"), bundleIndex: bundled})
	plan, err := (&Tool{}).PlanImport(context.Background(), account("default", home), b, app.ImportRequest{DestCwd: base})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Summary.Items) != 1 || plan.Summary.Items[0].Kind != domain.ItemIndex {
		t.Errorf("plan: %+v", plan)
	}
	if !hasWarning(plan.Warnings, domain.WarnSessionRunning) {
		t.Errorf("falta el aviso de cerrar Codex: %v", plan.Warnings)
	}
	apply(t, plan)
	if idx := read(t, filepath.Join(home, IndexFile)); !strings.HasSuffix(idx, "\"updated_at\":\"y\"}\n"+line+"\n") {
		t.Errorf("índice: %q", idx)
	}
}

func TestImportIndexFromManifest(t *testing.T) {
	base := env(t)
	home := filepath.Join(base, "codexB")
	mkdir(t, home)
	m := goodManifest()
	m.Sessions[0].ModTime = time.Date(2026, 11, 8, 1, 2, 3, 0, time.UTC)
	b := newTestBundle(t, m, map[string]string{"codex/sessions/" + relMain: rolloutNew(idMain, "/a/p", "x")})
	plan, err := (&Tool{}).PlanImport(context.Background(), account("default", home), b, app.ImportRequest{DestCwd: base})
	if err != nil {
		t.Fatal(err)
	}
	apply(t, plan)
	if idx := read(t, filepath.Join(home, IndexFile)); idx != js(indexEntry{idMain, "Arreglar tests", "2026-11-08T01:02:03Z"})+"\n" {
		t.Errorf("índice desde el manifiesto: %q", idx)
	}
}

func TestImportRejects(t *testing.T) {
	base := env(t)
	home := filepath.Join(base, "codexB")
	mkdir(t, home)
	good := rolloutNew(idMain, "/a/p", "x")
	sess := "codex/sessions/" + relMain
	noRoot := goodManifest()
	noRoot.Project.Root = ""
	cases := map[string]struct {
		m     app.Manifest
		files map[string]string
	}{
		"sin raíz":           {noRoot, map[string]string{sess: good}},
		"archivo extraño":    {goodManifest(), map[string]string{sess: good, "codex/state_5.sqlite": "x"}},
		"ruta sin fecha":     {goodManifest(), map[string]string{"codex/sessions/" + filepath.Base(relMain): good}},
		"falta el rollout":   {goodManifest(), map[string]string{}},
		"id distinto":        {goodManifest(), map[string]string{sess: rolloutNew(idSub, "/a/p", "x")}},
		"sin session_meta":   {goodManifest(), map[string]string{sess: `{"type":"turn_context"}` + "\n"}},
		"índice con extraño": {goodManifest(), map[string]string{sess: good, bundleIndex: `{"id":"` + idSub + `"}`}},
		"índice dañado":      {goodManifest(), map[string]string{sess: good, bundleIndex: `{"id":`}},
	}
	for name, c := range cases {
		b := newTestBundle(t, c.m, c.files)
		_, err := (&Tool{}).PlanImport(context.Background(), account("default", home), b, app.ImportRequest{DestCwd: base})
		if err == nil {
			t.Errorf("%s: debería fallar", name)
		}
		t.Logf("%s: %v", name, err)
	}
	b := newTestBundle(t, goodManifest(), map[string]string{sess: good})
	if _, err := (&Tool{}).PlanImport(context.Background(), account("x", filepath.Join(base, "nada")), b, app.ImportRequest{DestCwd: base}); err == nil {
		t.Error("un CODEX_HOME inexistente debería fallar")
	}
	m := goodManifest()
	m.Sessions[0].Title = "malo\x1b[31m"
	plan, err := (&Tool{}).PlanImport(context.Background(), account("default", home), newTestBundle(t, m, map[string]string{sess: good}),
		app.ImportRequest{DestCwd: base})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Summary.Sessions[0].Title != "malo?[31m" {
		t.Errorf("título sin sanear: %q", plan.Summary.Sessions[0].Title)
	}
}

// El destino lo resuelve y confirma app: el adaptador lo exige y solo
// calcula la raíz (sin git si la carpeta no existe).
func TestImportConfirmedDest(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("rutas Unix")
	}
	base := env(t)
	home := filepath.Join(base, "codexB")
	mkdir(t, home)
	m := goodManifest()
	m.Project = domain.Project{Cwd: "/home/origen/src/repo/sub", Root: "/home/origen/src/repo"}
	b := newTestBundle(t, m, map[string]string{"codex/sessions/" + relMain: rolloutNew(idMain, m.Project.Cwd, "x")})
	if _, err := (&Tool{}).PlanImport(context.Background(), account("default", home), b, app.ImportRequest{}); !errors.Is(err, app.ErrMisconfig) {
		t.Fatalf("sin DestCwd: %v", err)
	}
	want := filepath.Join(base, "home", "src", "repo", "sub")
	plan, err := (&Tool{}).PlanImport(context.Background(), account("default", home), b,
		app.ImportRequest{DestCwd: want, DestFromManifest: true})
	if err != nil {
		t.Fatal(err)
	}
	s := plan.Summary
	if s.DestCwd != want || s.DestRoot != filepath.Join(base, "home", "src", "repo") || !s.DestFromManifest {
		t.Errorf("destino: %+v", s)
	}
	if len(plan.Confirmations) != 0 {
		t.Errorf("la confirmación del destino es de app: %+v", plan.Confirmations)
	}
	if !hasWarning(plan.Warnings, domain.WarnGeneric) {
		t.Errorf("falta el aviso de carpeta inexistente: %v", plan.Warnings)
	}
}

func hasWarningText(ws []domain.Warning, sub string) bool {
	for _, w := range ws {
		if strings.Contains(w.Text, sub) {
			return true
		}
	}
	return false
}
