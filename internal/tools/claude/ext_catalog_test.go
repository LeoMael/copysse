package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

func TestExtCatalogUserExtensions(t *testing.T) {
	base := isolate(t)
	acc := extHome(t, base, "a")
	tool := newTestTool(t, nil)

	l := listExt(t, tool, acc, app.ExtQuery{})

	want := map[string]bool{"skill:alpha": true, "skill:beta": true, "command:hola": true, "command:git/sync": true,
		"agent:revisor": true, "agent:con-mcp": true, "rule:instructions": true}
	if len(l.Items) != len(want) {
		t.Errorf("hay %d extensiones, se esperan %d: %+v", len(l.Items), len(want), l.Items)
	}
	for _, e := range l.Items {
		if !want[e.Key] || e.Origin != domain.OriginUser || e.Scope != domain.ScopeAccount || e.Transfer != domain.TransferFiles {
			t.Errorf("fila inesperada %s (%s, %s, %s)", e.Key, e.Origin, e.Scope, e.Transfer)
		}
		if e.Account != "a" || e.Tool != domain.ToolClaude || e.Hash == "" || e.Path == "" {
			t.Errorf("%s: datos incompletos %+v", e.Key, e)
		}
	}
	checkRow := func(key, desc string, runs, secrets bool) {
		t.Helper()
		e, ok := extByKey(l.Items, key, domain.OriginUser)
		if !ok {
			t.Fatalf("falta %s", key)
		}
		if e.Description != desc || e.RunsCode != runs || e.HasSecrets != secrets {
			t.Errorf("%s: desc=%q runs=%v secrets=%v", key, e.Description, e.RunsCode, e.HasSecrets)
		}
	}
	checkRow("skill:alpha", "Hace alfa", true, false)
	checkRow("skill:beta", "Hace beta", false, false)
	checkRow("command:git/sync", "Sincroniza", false, false)
	checkRow("agent:revisor", "Revisa código", false, false)
	checkRow("agent:con-mcp", "Usa MCP", false, true)
	e, _ := extByKey(l.Items, "agent:con-mcp", domain.OriginUser)
	if !hasWarn(e.Warnings, domain.WarnSecrets) {
		t.Errorf("el agente con mcpServers debe avisar de secretos: %+v", e.Warnings)
	}
}

// Lo que no es del usuario no sale como skill de usuario: ni synced, ni la
// papelera, ni las skills de un plugin.
func TestExtCatalogExcludesSyncedTrashAndPlugins(t *testing.T) {
	acc := extHome(t, isolate(t), "a")
	tool := newTestTool(t, nil)

	for _, q := range []app.ExtQuery{{}, {IncludeInfoOnly: true}} {
		l := listExt(t, tool, acc, q)
		for _, name := range []string{"vieja", "delplugin", "docs"} {
			if e, ok := extByKey(l.Items, "skill:"+name, domain.OriginUser); ok {
				t.Errorf("%s no es una skill de usuario: %+v", name, e)
			}
		}
		for _, e := range l.Items {
			if e.Origin == domain.OriginPlugin || strings.Contains(e.Path, ".trash") {
				t.Errorf("no debe listarse %+v", e)
			}
		}
	}
	if l := listExt(t, tool, acc, app.ExtQuery{}); len(l.Items) != 7 {
		t.Errorf("sin IncludeInfoOnly hay %d filas, se esperan 7", len(l.Items))
	}
}

func TestExtCatalogSyncedInfoOnly(t *testing.T) {
	acc := extHome(t, isolate(t), "a")
	// Un segundo bucket más reciente con la misma skill y otra más.
	write(t, filepath.Join(acc.Home, "skills", "synced", "b2_u2", "manifest.json"),
		`{"lastUpdated":99,"skills":[{"name":"docs","description":"Más nueva","updatedAt":"2026-11-10"},`+
			`{"name":"pdf","description":"Pdf","updatedAt":"2026-11-02"},{"name":"../mala","description":"x"}]}`)
	tool := newTestTool(t, nil)

	l := listExt(t, tool, acc, app.ExtQuery{IncludeInfoOnly: true})

	docs, ok := extByKey(l.Items, "skill:docs", domain.OriginSynced)
	if !ok || docs.Description != "Más nueva" || docs.Version != "2026-11-10" {
		t.Fatalf("docs synced: %+v", docs)
	}
	if docs.Transfer != domain.TransferInfo || docs.Hash != "" || docs.Scope != domain.ScopeAccount || docs.Account != "a" {
		t.Errorf("una skill synced es solo informativa: %+v", docs)
	}
	if !hasWarn(docs.Warnings, domain.WarnInfoOnly) {
		t.Error("debe avisar de que es informativa")
	}
	if _, ok := extByKey(l.Items, "skill:pdf", domain.OriginSynced); !ok {
		t.Error("falta skill:pdf")
	}
	if !hasWarn(l.Warnings, domain.WarnNotIncluded) {
		t.Errorf("el nombre ../mala debe omitirse con aviso: %+v", l.Warnings)
	}
	if only := listExt(t, tool, acc, app.ExtQuery{IncludeInfoOnly: true, Origins: []domain.ExtOrigin{domain.OriginUser}}); len(only.Items) != 7 {
		t.Errorf("con Origins=user no deben salir las synced: %d filas", len(only.Items))
	}
}

func TestExtCatalogOddNamesAreSkippedWithWarning(t *testing.T) {
	acc := extHome(t, isolate(t), "a")
	skills := filepath.Join(acc.Home, "skills")
	for _, n := range []string{"anthropic-skills-x", "CON", "con.txt", "con espacio ", "angulo<x>", "ok-‮evil"} {
		write(t, filepath.Join(skills, n, "SKILL.md"), "---\ndescription: x\n---\n")
	}
	write(t, filepath.Join(skills, "sin-skillmd", "README.md"), "x")
	write(t, filepath.Join(skills, "suelto.txt"), "x")
	write(t, filepath.Join(acc.Home, "commands", "synced", "x.md"), "x")
	write(t, filepath.Join(acc.Home, "commands", "sub dir ", "x.md"), "x")
	write(t, filepath.Join(acc.Home, "agents", "sin-nombre.md"), "---\ndescription: d\n---\n")
	write(t, filepath.Join(acc.Home, "agents", "sin-desc.md"), "---\nname: sd\n---\n")
	write(t, filepath.Join(acc.Home, "agents", "sin-fm.md"), "solo texto\n")
	write(t, filepath.Join(acc.Home, "agents", "roto.md"), "---\nname: [\n---\n")
	write(t, filepath.Join(acc.Home, "agents", "mala.md"), "---\nname: ../mala\ndescription: d\n---\n")
	write(t, filepath.Join(acc.Home, "agents", "sub", "dup.md"), "---\nname: revisor\ndescription: d\n---\n")
	tool := newTestTool(t, nil)

	l := listExt(t, tool, acc, app.ExtQuery{})

	if len(l.Items) != 7 {
		var keys []string
		for _, e := range l.Items {
			keys = append(keys, e.Key)
		}
		t.Errorf("solo deben quedar las 7 válidas: %v", keys)
	}
	if len(l.Warnings) < 12 {
		t.Errorf("faltan avisos (%d): %+v", len(l.Warnings), l.Warnings)
	}
}

func TestExtCatalogProjectScope(t *testing.T) {
	base := isolate(t)
	acc := extHome(t, base, "a")
	proj := filepath.Join(base, "src", "mi-proyecto")
	write(t, filepath.Join(proj, ".claude", "skills", "local", "SKILL.md"), "---\ndescription: Local\n---\n")
	write(t, filepath.Join(proj, ".claude", "commands", "build.md"), "---\ndescription: Compila\n---\n")
	write(t, filepath.Join(proj, ".claude", "agents", "p.md"), "---\nname: pa\ndescription: d\n---\n")
	write(t, filepath.Join(proj, "CLAUDE.md"), "no se lista\n")
	tool := newTestTool(t, nil)

	if l := listExt(t, tool, acc, app.ExtQuery{}); hasKey(l.Items, "skill:local") {
		t.Error("sin Project no se listan las de proyecto")
	}
	l := listExt(t, tool, acc, app.ExtQuery{Project: proj})
	for _, k := range []string{"skill:local", "command:build", "agent:pa"} {
		e, ok := extByKey(l.Items, k, domain.OriginProject)
		if !ok {
			t.Fatalf("falta %s", k)
		}
		if e.Scope != domain.ScopeProject || e.Project != proj || e.Account != "" || e.Transfer != domain.TransferFiles {
			t.Errorf("%s: %+v", k, e)
		}
	}
	if _, ok := extByKey(l.Items, "rule:instructions", domain.OriginProject); ok {
		t.Error("la regla de proyecto no se lista en la fase 1")
	}
	if _, err := tool.ListExtensions(ctx, acc, app.ExtQuery{Project: "relativo/x"}); err == nil {
		t.Error("un proyecto relativo debe fallar")
	}
	if kinds := listExt(t, tool, acc, app.ExtQuery{Project: proj, Kinds: []domain.ExtKind{domain.ExtCommand}}); len(kinds.Items) != 3 {
		t.Errorf("Kinds=command: %d filas, se esperan 3 (hola, git/sync, build)", len(kinds.Items))
	}
}

func hasKey(items []domain.Extension, key string) bool {
	for _, e := range items {
		if e.Key == key {
			return true
		}
	}
	return false
}

func TestExtCatalogSymlinksOutsideAreNotFollowed(t *testing.T) {
	if os.PathSeparator == '\\' {
		t.Skip("sin enlaces simbólicos")
	}
	base := isolate(t)
	acc := extHome(t, base, "a")
	secret := filepath.Join(base, "secreto.txt")
	write(t, secret, "CLAVE")
	mustLink(t, secret, filepath.Join(acc.Home, "skills", "alpha", "robo.txt"))
	mustLink(t, secret, filepath.Join(acc.Home, "commands", "robo.md"))
	mustLink(t, secret, filepath.Join(acc.Home, "agents", "robo.md"))
	// El enlace a un archivo de dentro sí se lee.
	mustLink(t, filepath.Join(acc.Home, "commands", "hola.md"), filepath.Join(acc.Home, "commands", "alias.md"))
	tool := newTestTool(t, nil)

	l := listExt(t, tool, acc, app.ExtQuery{})

	if hasKey(l.Items, "command:robo") || hasKey(l.Items, "agent:robo") {
		t.Error("un enlace que sale de la carpeta no debe listarse")
	}
	if !hasKey(l.Items, "command:alias") {
		t.Error("un enlace a un archivo de dentro sí se lee")
	}
	alpha, _ := extByKey(l.Items, "skill:alpha", domain.OriginUser)
	if !hasWarn(alpha.Warnings, domain.WarnNotIncluded) {
		t.Errorf("la skill debe avisar del enlace omitido: %+v", alpha.Warnings)
	}
	p := readExt(t, tool, acc, domain.ExtSkill, "alpha")
	for _, f := range p.Files {
		if strings.Contains(string(f.Data), "CLAVE") || f.Path == "robo.txt" {
			t.Errorf("se coló el archivo de fuera: %s", f.Path)
		}
	}
	if extkit.HashTree(p.Files) != alpha.Hash {
		t.Error("el hash del catálogo no es el de la lectura")
	}
}

func TestExtCatalogRuleSymlinkOutside(t *testing.T) {
	if os.PathSeparator == '\\' {
		t.Skip("sin enlaces simbólicos")
	}
	base := isolate(t)
	acc := extHome(t, base, "a")
	secret := filepath.Join(base, "dotfiles", "CLAUDE.md")
	write(t, secret, "otra")
	if err := os.Remove(filepath.Join(acc.Home, "CLAUDE.md")); err != nil {
		t.Fatal(err)
	}
	mustLink(t, secret, filepath.Join(acc.Home, "CLAUDE.md"))

	l := listExt(t, newTestTool(t, nil), acc, app.ExtQuery{Kinds: []domain.ExtKind{domain.ExtRule}})

	if len(l.Items) != 0 || !hasWarn(l.Warnings, domain.WarnNotIncluded) {
		t.Errorf("la regla enlazada fuera no se lee y se avisa: %+v", l)
	}
}

func mustLink(t testing.TB, target, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("no se pueden crear enlaces: %v", err)
	}
}

func TestExtCatalogEmptyAndInvalidAccount(t *testing.T) {
	tool := newTestTool(t, nil)
	acc := domain.Account{Tool: domain.ToolClaude, Name: "x", Home: filepath.Join(t.TempDir(), "no-existe")}
	if l := listExt(t, tool, acc, app.ExtQuery{IncludeInfoOnly: true}); len(l.Items) != 0 || len(l.Warnings) != 0 {
		t.Errorf("una cuenta sin carpeta no tiene extensiones ni avisos: %+v", l)
	}
	for _, home := range []string{"", "relativa/x"} {
		if _, err := tool.ListExtensions(ctx, domain.Account{Name: "x", Home: home}, app.ExtQuery{}); err == nil {
			t.Errorf("Home %q debe fallar", home)
		}
	}
}
