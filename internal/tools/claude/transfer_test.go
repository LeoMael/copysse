package claude

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/app/contracttest"
	"copysse/internal/domain"
)

// sessionLines genera la sesión con el cwd de primer nivel top (raíz del
// repo) y sub (subcarpeta). Lo anidado siempre apunta a nested.
func sessionLines(top, sub, nested string) string {
	return strings.Join([]string{
		`{"type":"user","cwd":"` + top + `","sessionId":"` + testID + `","version":"2.1.0","message":{"role":"user","content":"hola"}}`,
		`{"type":"assistant","cwd" : "` + sub + `", "message":{"content":[{"type":"text","text":"ok é é"}],"cwd":"` + nested + `"}}`,
		`{"type":"summary","summary":"sin cwd","leafUuid":"x"}`,
		`{"type":"user","cwd":"/otra/parte","message":{"content":"fuera"}}`,
		`{"roto": `,
		`{"type":"system","cwd":"` + top + `"}`,
	}, "\n") + "\n"
}

func agentLines(top string) string {
	return `{"type":"user","isSidechain":true,"cwd":"` + top + `","agentId":"x"}` + "\n"
}

const agentMeta = `{"agentType":"Explore","description":"buscar"}`

type fixture struct {
	base, srcCfg, repo string
	tool               *Tool
	bundle             app.ExtractedBundle
}

// buildSource crea una configuración de Claude de origen con una sesión,
// carpeta hermana, memoria y checkpoints, y la exporta.
func buildSource(t *testing.T, base string) fixture {
	t.Helper()
	f := fixture{base: base, srcCfg: filepath.Join(base, "src", ".claude"), repo: filepath.Join(base, "src", "work", "repo"),
		tool: newTestTool(t, nil)}
	gitInit(t, f.repo)
	proj := filepath.Join(f.srcCfg, "projects", enc(f.repo))
	write(t, filepath.Join(proj, testID+".jsonl"), sessionLines(f.repo, f.repo+"/sub", f.repo))
	write(t, filepath.Join(proj, testID, "subagents", "agent-x.jsonl"), agentLines(f.repo))
	write(t, filepath.Join(proj, testID, "subagents", "agent-x.meta.json"), agentMeta)
	write(t, filepath.Join(proj, "memory", "MEMORY.md"), "- [a](a.md)\n- [b](b.md)\n")
	write(t, filepath.Join(proj, "memory", "a.md"), "memoria a del origen\n")
	write(t, filepath.Join(proj, "memory", "b.md"), "memoria b\n")
	write(t, filepath.Join(f.srcCfg, "file-history", testID, "x"), "v1")
	old := time.Now().Add(-60 * 24 * time.Hour)
	_ = filepath.WalkDir(f.srcCfg, func(p string, _ os.DirEntry, _ error) error { return os.Chtimes(p, old, old) })

	req := app.ExportRequest{IDs: []string{testID, testID}, ProjectCwd: f.repo, WithMemory: true, WithCheckpoints: true}
	plan, err := f.tool.PlanExport(context.Background(), account(f.srcCfg), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Sessions) != 1 || plan.Project.Cwd != f.repo || plan.Project.Root != f.repo || plan.Project.Git == nil {
		t.Fatalf("plan: sesiones=%d proyecto=%+v", len(plan.Sessions), plan.Project)
	}
	if !plan.WithMemory || !plan.WithCheckpoints || !hasEntry(plan, filepath.Join(proj, "memory"), bundleMemory) ||
		!hasEntry(plan, filepath.Join(f.srcCfg, "file-history", testID), "claude/file-history/"+testID) {
		t.Fatalf("faltan memoria o checkpoints: %+v", plan.Entries)
	}
	if e := plan.Entries[0]; !e.CutPartialLine || e.Dst != "claude/session/"+testID+".jsonl" {
		t.Fatalf("entrada de la sesión: %+v", e)
	}
	f.bundle = exportBundle(t, f.tool, account(f.srcCfg), req, contracttest.NewDirBundles(t))
	return f
}

func hasEntry(p *app.ExportPlan, src, dst string) bool {
	return slices.ContainsFunc(p.Entries, func(e app.ExportEntry) bool { return e.Src == src && e.Dst == dst })
}

func TestExportImportEndToEnd(t *testing.T) {
	base := isolate(t)
	f := buildSource(t, base)
	dstCfg := filepath.Join(base, "dst", ".claude")
	dest := filepath.Join(base, "dst", "code", "nuevo-repo")
	gitInit(t, dest)
	destProj := filepath.Join(dstCfg, "projects", enc(dest))
	write(t, filepath.Join(destProj, "memory", "MEMORY.md"), "- [a](a.md)\n")
	write(t, filepath.Join(destProj, "memory", "a.md"), "memoria a del destino\n")
	acc := account(dstCfg)

	p := planImport(t, f.tool, acc, f.bundle, app.ImportRequest{DestCwd: dest, WithMemory: true, WithCheckpoints: true})
	sum := p.Summary
	if sum.DestCwd != dest || sum.DestRoot != dest || sum.RewriteFrom != f.repo || sum.RewriteTo != dest || sum.DestFromManifest {
		t.Fatalf("resumen: %+v", sum)
	}
	if !slices.Contains(sum.Items, domain.ImportItem{Kind: domain.ItemMemory, Dest: filepath.Join(destProj, "memory"), Merge: true}) ||
		!slices.Contains(sum.Items, domain.ImportItem{Kind: domain.ItemCheckpoints, Dest: filepath.Join(dstCfg, "file-history")}) {
		t.Fatalf("items: %+v", sum.Items)
	}
	if len(p.Confirmations) != 0 {
		t.Errorf("con --cwd no hay confirmación extra: %+v", p.Confirmations)
	}
	start := time.Now().Add(-time.Minute)
	r := apply(t, p)

	// Sesión: solo cambia el cwd de primer nivel (la subcarpeta se traduce,
	// lo anidado y las líneas inválidas se conservan byte a byte).
	wantJ := sessionLines(dest, dest+"/sub", f.repo)
	if got := read(t, filepath.Join(destProj, testID+".jsonl")); got != wantJ {
		t.Errorf("jsonl importado:\n%s\nwant:\n%s", got, wantJ)
	}
	if r.Stats.Changed != 4 || r.Stats.Invalid != 1 {
		t.Errorf("Stats = %+v, want 4 cambiadas y 1 inválida", r.Stats)
	}
	if got := read(t, filepath.Join(destProj, testID, "subagents", "agent-x.jsonl")); got != agentLines(dest) {
		t.Errorf("subagente: %s", got)
	}
	if got := read(t, filepath.Join(destProj, testID, "subagents", "agent-x.meta.json")); got != agentMeta {
		t.Errorf("meta.json cambió: %s", got)
	}
	checkMemoryMerged(t, destProj, r.Conflicts, r.CopiedToBackup)
	if got := read(t, filepath.Join(dstCfg, "file-history", testID, "x")); got != "v1" {
		t.Errorf("checkpoint = %q", got)
	}
	for _, w := range r.Written {
		_ = filepath.WalkDir(w, func(path string, _ os.DirEntry, _ error) error {
			if fi, err := os.Stat(path); err != nil || fi.ModTime().Before(start) {
				t.Errorf("mtime viejo en %s", path)
			}
			return nil
		})
	}

	// Reimportar sin Force: error. Con Force: se reemplaza con respaldo.
	if _, err := f.tool.PlanImport(context.Background(), acc, f.bundle, app.ImportRequest{DestCwd: dest}); err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("se esperaba error pidiendo --force, err=%v", err)
	}
	write(t, filepath.Join(destProj, testID+".jsonl"), "{}\n")
	p2 := planImport(t, f.tool, acc, f.bundle, app.ImportRequest{DestCwd: dest, Force: true, WithCheckpoints: true})
	if !slices.Equal(p2.Summary.Replace, []string{testID}) {
		t.Fatalf("Replace = %v", p2.Summary.Replace)
	}
	r2 := apply(t, p2)
	for _, moved := range []string{filepath.Join(destProj, testID+".jsonl"), filepath.Join(destProj, testID), filepath.Join(dstCfg, "file-history", testID)} {
		if !slices.Contains(r2.MovedToBackup, moved) {
			t.Errorf("no se respaldó %s: %v", moved, r2.MovedToBackup)
		}
	}
	if got := read(t, filepath.Join(destProj, testID+".jsonl")); got != wantJ {
		t.Error("tras --force el jsonl no es el importado")
	}
}

func checkMemoryMerged(t *testing.T, destProj string, conflicts, copied []string) {
	t.Helper()
	mem := filepath.Join(destProj, "memory")
	if got := read(t, filepath.Join(mem, "MEMORY.md")); got != "- [a](a.md)\n- [b](b.md)\n" {
		t.Errorf("MEMORY.md = %q", got)
	}
	if got := read(t, filepath.Join(mem, "a.md")); got != "memoria a del destino\n" {
		t.Errorf("a.md se pisó: %q", got)
	}
	if got := read(t, filepath.Join(mem, "b.md")); got != "memoria b\n" {
		t.Errorf("b.md = %q", got)
	}
	if !slices.Contains(conflicts, filepath.Join(mem, "a.md")) || !slices.Contains(copied, filepath.Join(mem, "MEMORY.md")) {
		t.Errorf("conflictos=%v copiados al respaldo=%v", conflicts, copied)
	}
}

func TestImportConflictOtherProject(t *testing.T) {
	base := isolate(t)
	f := buildSource(t, base)
	dstCfg := filepath.Join(base, "dst", ".claude")
	write(t, filepath.Join(dstCfg, "projects", "-otro-proyecto", testID+".jsonl"), `{"cwd":"/otro/proyecto"}`+"\n")
	for _, force := range []bool{false, true} {
		_, err := f.tool.PlanImport(context.Background(), account(dstCfg), f.bundle,
			app.ImportRequest{DestCwd: filepath.Join(base, "dst", "repo"), Force: force})
		if err == nil || !strings.Contains(err.Error(), "otro proyecto") {
			t.Errorf("force=%v: se esperaba error de ID en otro proyecto, err=%v", force, err)
		}
	}
}

func TestImportNoRewriteAndSamePath(t *testing.T) {
	base := isolate(t)
	f := buildSource(t, base)
	srcProj := filepath.Join(f.srcCfg, "projects", enc(f.repo))
	srcJ := read(t, filepath.Join(srcProj, testID+".jsonl"))
	srcA := read(t, filepath.Join(srcProj, testID, "subagents", "agent-x.jsonl"))
	cases := []struct {
		name string
		req  app.ImportRequest
	}{
		{"no-rewrite", app.ImportRequest{NoRewrite: true, DestCwd: filepath.Join(base, "otra", "ruta")}},
		{"misma-ruta", app.ImportRequest{DestCwd: f.repo}},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg := filepath.Join(base, "dst", string(rune('a'+i)), ".claude")
			p := planImport(t, f.tool, account(cfg), f.bundle, c.req)
			if p.Summary.RewriteFrom != "" {
				t.Fatal("no debía reescribir")
			}
			r := apply(t, p)
			proj := filepath.Join(cfg, "projects", enc(c.req.DestCwd))
			if read(t, filepath.Join(proj, testID+".jsonl")) != srcJ || read(t, filepath.Join(proj, testID, "subagents", "agent-x.jsonl")) != srcA {
				t.Error("los bytes cambiaron")
			}
			if r.Stats.Changed != 0 {
				t.Errorf("Stats = %+v", r.Stats)
			}
		})
	}
}

// Sesión abierta en una subcarpeta del repo: la memoria se toma de la raíz
// git y, al importar en una ruta que aún no existe, la raíz se deduce.
func TestLaunchedInSubdir(t *testing.T) {
	base := isolate(t)
	srcCfg := filepath.Join(base, "src", ".claude")
	repo := filepath.Join(base, "src", "repo")
	sub := filepath.Join(repo, "pkg")
	gitInit(t, repo)
	mkdir(t, sub)
	write(t, filepath.Join(srcCfg, "projects", enc(sub), testID+".jsonl"),
		`{"cwd":"`+sub+`"}`+"\n"+`{"cwd":"`+repo+`"}`+"\n"+`{"cwd":"`+sub+`/x"}`+"\n")
	write(t, filepath.Join(srcCfg, "projects", enc(sub), "memory", "MEMORY.md"), "no es esta\n")
	write(t, filepath.Join(srcCfg, "projects", enc(repo), "memory", "MEMORY.md"), "- raíz\n")
	tool := newTestTool(t, nil)
	req := app.ExportRequest{Latest: true, ProjectCwd: sub, WithMemory: true}
	ep, err := tool.PlanExport(context.Background(), account(srcCfg), req)
	if err != nil {
		t.Fatal(err)
	}
	if ep.Project.Cwd != sub || ep.Project.Root != repo || !hasEntry(ep, filepath.Join(srcCfg, "projects", enc(repo), "memory"), bundleMemory) {
		t.Fatalf("proyecto=%+v entradas=%+v", ep.Project, ep.Entries)
	}
	b := exportBundle(t, tool, account(srcCfg), req, contracttest.NewDirBundles(t))

	dstCfg := filepath.Join(base, "dst", ".claude")
	dest := filepath.Join(base, "dst", "nuevo", "pkg") // no existe
	p := planImport(t, tool, account(dstCfg), b, app.ImportRequest{DestCwd: dest, WithMemory: true})
	root := filepath.Join(base, "dst", "nuevo")
	if p.Summary.DestRoot != root || len(p.Warnings) == 0 {
		t.Fatalf("DestRoot = %s, avisos = %v", p.Summary.DestRoot, p.Warnings)
	}
	apply(t, p)
	want := `{"cwd":"` + dest + `"}` + "\n" + `{"cwd":"` + root + `"}` + "\n" + `{"cwd":"` + dest + `/x"}` + "\n"
	if got := read(t, filepath.Join(dstCfg, "projects", enc(dest), testID+".jsonl")); got != want {
		t.Errorf("jsonl:\n%s\nwant:\n%s", got, want)
	}
	if read(t, filepath.Join(dstCfg, "projects", enc(root), "memory", "MEMORY.md")) != "- raíz\n" {
		t.Error("la memoria no fue a la carpeta de la raíz")
	}
}

// Exportar una sesión de una ruta larga (carpeta con hash).
func TestExportLongProjectPath(t *testing.T) {
	base := isolate(t)
	cfg := filepath.Join(base, "c")
	long := filepath.Join(base, strings.Repeat("carpeta-muy-larga/", 14), "repo")
	e, tooLong := encodeProjectDir(long)
	if !tooLong {
		t.Fatal("ruta no suficientemente larga")
	}
	dir := e[:maxProjectDirLen] + "-1a2b3c"
	write(t, filepath.Join(cfg, "projects", dir, testID+".jsonl"), `{"type":"user","cwd":"`+long+`","message":{"content":"hola"}}`+"\n")
	tool := newTestTool(t, nil)
	ep, err := tool.PlanExport(context.Background(), account(cfg), app.ExportRequest{Latest: true, ProjectCwd: long})
	if err != nil {
		t.Fatal(err)
	}
	if ep.Project.Cwd != long || ep.Sessions[0].Extra[ExtraProjectDir] != dir {
		t.Errorf("Cwd=%s carpeta=%s", ep.Project.Cwd, ep.Sessions[0].Extra[ExtraProjectDir])
	}
	_, err = tool.PlanExport(context.Background(), account(cfg), app.ExportRequest{Latest: true, ProjectCwd: long + "-otra"})
	if err == nil || !strings.Contains(err.Error(), "no hay sesiones") {
		t.Errorf("err = %v", err)
	}
}

func TestExportNoSubagentsAndErrors(t *testing.T) {
	base := isolate(t)
	f := buildSource(t, base)
	ctx, acc := context.Background(), account(f.srcCfg)
	plan, err := f.tool.PlanExport(ctx, acc, app.ExportRequest{IDs: []string{testID}, ProjectCwd: f.repo, NoSubagents: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range plan.Entries {
		if strings.Contains(e.Dst, "subagents") || e.Dst == "claude/session/"+testID {
			t.Errorf("con NoSubagents no debe ir %s", e.Dst)
		}
	}
	for _, req := range []app.ExportRequest{{}, {Latest: true}, {IDs: []string{idA}}} {
		if _, err := f.tool.PlanExport(ctx, acc, req); err == nil {
			t.Errorf("%+v: se esperaba error", req)
		}
	}
}
