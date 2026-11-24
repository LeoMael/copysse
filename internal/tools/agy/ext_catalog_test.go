package agy

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

func rowByKey(items []domain.Extension, key string) (domain.Extension, bool) {
	for _, e := range items {
		if e.Key == key {
			return e, true
		}
	}
	return domain.Extension{}, false
}

func TestExtCatalogUserRows(t *testing.T) {
	g := newGem(t)
	fillGem(t, g)
	list, err := New().ListExtensions(bg, g.acc, app.ExtQuery{})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range list.Items {
		if e.Scope != domain.ScopeMachine || e.Account != "" || e.Origin != domain.OriginUser || e.Tool != domain.ToolAgy {
			t.Errorf("%s: alcance/cuenta/origen incorrectos: %+v", e.Key, e)
		}
		if !hasWarn(e.Warnings, domain.WarnShared, "compartida con sus otras aplicaciones") {
			t.Errorf("%s no dice que es compartida: %v", e.Key, e.Warnings)
		}
	}
	for _, k := range []string{"skill:alpha", "rule:estilo", "rule:instructions", "agent:revisor"} {
		if _, ok := rowByKey(list.Items, k); !ok {
			t.Errorf("falta %s: %+v", k, list.Items)
		}
	}
	alpha, _ := rowByKey(list.Items, "skill:alpha")
	if alpha.Description != "Hace alfa" || !alpha.RunsCode || alpha.Hash == "" || len(alpha.Warnings) != 1 {
		t.Errorf("fila de alpha: %+v", alpha)
	}
}

func TestExtCatalogExcludesBuiltin(t *testing.T) {
	g := newGem(t)
	fillGem(t, g)
	write(t, g.cfg("skills", ".oculta", skillFile), skillMD(".oculta", "x"))
	list, err := New().ListExtensions(bg, g.acc, app.ExtQuery{IncludeInfoOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range list.Items {
		if e.Kind == domain.ExtSkill && e.Name != "alpha" {
			t.Errorf("no debería listarse la skill %q", e.Name)
		}
	}
}

func TestExtCatalogInvalidSkills(t *testing.T) {
	g := newGem(t)
	write(t, g.cfg("skills", "otra-carpeta", skillFile), skillMD("distinto", "d"))
	write(t, g.cfg("skills", "sin-desc", skillFile), "---\nname: sin-desc\n---\ncuerpo")
	write(t, g.cfg("skills", "sin-front", skillFile), "solo cuerpo")
	write(t, g.cfg("skills", "sin-name", skillFile), "---\ndescription: d\n---\ncuerpo")
	write(t, g.cfg("skills", "roto", skillFile), "---\nname: roto\ndescription: d\n")
	write(t, g.cfg("skills", "sin-skillmd", "otro.txt"), "x")
	list, err := New().ListExtensions(bg, g.acc, app.ExtQuery{})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"skill:otra-carpeta": "no coincide con la carpeta",
		"skill:sin-desc":     "falta description",
		"skill:sin-front":    "falta description",
		"skill:sin-name":     "no declara name",
		"skill:roto":         "frontmatter",
		"skill:sin-skillmd":  "no tiene SKILL.md",
	}
	for k, sub := range want {
		e, ok := rowByKey(list.Items, k)
		if !ok {
			t.Errorf("la fila %s debe salir, con aviso", k)
			continue
		}
		if !hasWarn(e.Warnings, domain.WarnDiscarded, "descartaría") || !hasWarn(e.Warnings, domain.WarnDiscarded, sub) {
			t.Errorf("%s: avisos %v, se espera «descartaría» y %q", k, e.Warnings, sub)
		}
	}
}

func TestExtCatalogRules(t *testing.T) {
	g := newGem(t)
	write(t, g.cfg("rules", "bien.md"), ruleMD("glob"))
	write(t, g.cfg("rules", "sin-front.md"), "Solo texto")
	write(t, g.cfg("rules", "sin-trigger.md"), "---\ndescription: x\n---\ncuerpo")
	write(t, g.cfg("rules", "raro.md"), ruleMD("siempre"))
	write(t, g.cfg("rules", "grande.md"), ruleMD("always_on")+strings.Repeat("x", 25<<10))
	write(t, g.cfg("rules", "notas.txt"), "no es .md")
	write(t, g.cfg("AGENTS.md"), "config suelto")
	list, err := New().ListExtensions(bg, g.acc, app.ExtQuery{Kinds: []domain.ExtKind{domain.ExtRule}})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := rowByKey(list.Items, "rule:notas"); ok {
		t.Error("un .txt no es una regla")
	}
	if e, ok := rowByKey(list.Items, "rule:config-agents.md"); !ok || len(e.Warnings) != 1 {
		t.Errorf("AGENTS.md de config/ debe listarse sin descartes: %+v", e)
	}
	for k, sub := range map[string]string{"rule:sin-front": "no tiene trigger", "rule:sin-trigger": "no tiene trigger", "rule:raro": "desconocido"} {
		e, _ := rowByKey(list.Items, k)
		if !hasWarn(e.Warnings, domain.WarnDiscarded, sub) {
			t.Errorf("%s: %v", k, e.Warnings)
		}
	}
	if e, _ := rowByKey(list.Items, "rule:bien"); len(e.Warnings) != 1 {
		t.Errorf("rule:bien no debe tener descartes: %v", e.Warnings)
	}
	if e, _ := rowByKey(list.Items, "rule:grande"); !hasWarn(e.Warnings, domain.WarnLossy, "24 KB") {
		t.Errorf("rule:grande debe avisar del límite: %v", e.Warnings)
	}
}

func TestExtCatalogProjectAliases(t *testing.T) {
	g := newGem(t)
	proj := filepath.Join(t.TempDir(), "repo")
	for alias, name := range map[string]string{".agents": "uno", ".agent": "dos", "_agents": "tres", "_agent": "cuatro"} {
		write(t, filepath.Join(proj, alias, "skills", name, skillFile), skillMD(name, "d"))
	}
	write(t, filepath.Join(proj, ".agent", "skills", "uno", skillFile), skillMD("uno", "repetida"))
	tool := New()
	none, err := tool.ListExtensions(bg, g.acc, app.ExtQuery{})
	if err != nil || len(none.Items) != 0 {
		t.Fatalf("sin Project no hay skills de proyecto: %+v, %v", none, err)
	}
	list, err := tool.ListExtensions(bg, g.acc, app.ExtQuery{Project: proj})
	if err != nil || len(list.Items) != 4 {
		t.Fatalf("ListExtensions = %+v, %v", list.Items, err)
	}
	for _, e := range list.Items {
		if e.Scope != domain.ScopeProject || e.Origin != domain.OriginProject || e.Project != proj || e.Account != "" {
			t.Errorf("fila de proyecto: %+v", e)
		}
	}
	if !hasWarn(list.Warnings, domain.WarnPartial, "repetida") {
		t.Errorf("la skill repetida en un alias debe avisar: %v", list.Warnings)
	}
	ps, _, err := tool.ReadExtensions(bg, g.acc, []domain.ExtRef{{Kind: domain.ExtSkill, Name: "cuatro", Origin: domain.OriginProject, Project: proj}})
	if err != nil || len(ps) != 1 || ps[0].Ext.Scope != domain.ScopeProject {
		t.Fatalf("ReadExtensions de proyecto: %+v, %v", ps, err)
	}
}

func TestExtReader(t *testing.T) {
	g := newGem(t)
	fillGem(t, g)
	tool := New()
	refs := []domain.ExtRef{
		{Kind: domain.ExtSkill, Name: "alpha"}, {Kind: domain.ExtRule, Name: "GEMINI.md"}, {Kind: domain.ExtAgent, Name: "revisor"},
	}
	ps, _, err := tool.ReadExtensions(bg, g.acc, refs)
	if err != nil || len(ps) != 3 {
		t.Fatalf("ReadExtensions = %v, %v", ps, err)
	}
	if len(ps[0].Files) != 2 || extkit.HashTree(ps[0].Files) != ps[0].Ext.Hash {
		t.Errorf("la skill es su árbol y el hash concuerda: %+v", ps[0])
	}
	if len(ps[1].Files) != 1 || ps[1].Files[0].Path != domain.ExtInstructionsFile {
		t.Errorf("la regla suelta es un archivo: %+v", ps[1].Files)
	}
	_, _, err = tool.ReadExtensions(bg, g.acc, []domain.ExtRef{{Kind: domain.ExtSkill, Name: "builtin"}})
	if !errors.Is(err, ErrExtNotFound) {
		t.Errorf("una skill builtin no se puede leer: %v", err)
	}
	_, _, err = tool.ReadExtensions(bg, g.acc, []domain.ExtRef{{Kind: domain.ExtSkill, Name: "../x"}})
	if !errors.Is(err, ErrExtNotFound) {
		t.Errorf("un nombre hostil no existe: %v", err)
	}
}

func TestExtConfigDirInjection(t *testing.T) {
	g := newGem(t)
	other := filepath.Join(t.TempDir(), "otra-config")
	write(t, filepath.Join(other, "skills", "z", skillFile), skillMD("z", "d"))
	write(t, g.cfg("skills", "alpha", skillFile), skillMD("alpha", "d"))
	list, err := (&Tool{ConfigDir: other}).ListExtensions(bg, g.acc, app.ExtQuery{})
	if err != nil || len(list.Items) != 1 || list.Items[0].Name != "z" {
		t.Fatalf("ConfigDir manda sobre la carpeta hermana: %+v, %v", list.Items, err)
	}
}

func TestExtNoConfigDir(t *testing.T) {
	g := newGem(t)
	list, err := New().ListExtensions(bg, g.acc, app.ExtQuery{})
	if err != nil || len(list.Items) != 0 || len(list.Warnings) != 0 {
		t.Fatalf("sin config no hay nada y no es un error: %+v, %v", list, err)
	}
}
