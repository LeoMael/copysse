package codex

import (
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Las skills de la cuenta (ruta antigua) y las de ~/.agents son distintas:
// alcance, cuenta y aviso de compartida. .system y las ocultas no salen, y la
// identidad es el name del frontmatter, no la carpeta.
func TestExtListSkillScopes(t *testing.T) {
	e := newExtEnv(t)
	acc := filepath.Join(e.acc.Home, "skills")
	putSkill(t, acc, "carpeta-a", "Alpha")
	putSkill(t, acc, ".system", "sys")
	putSkill(t, filepath.Join(acc, ".system"), "openai-docs", "openai-docs")
	putSkill(t, acc, ".oculta", "oculta")
	putSkill(t, e.shared, "beta", "beta")
	putSkill(t, e.shared, "alpha", "alpha")
	write(t, filepath.Join(acc, "sin-skill", "README.md"), "x")

	got := e.list(t, app.ExtQuery{})
	if len(got.Items) != 3 {
		t.Fatalf("filas = %d, se esperan 3: %+v", len(got.Items), got.Items)
	}
	a, ok := findExt(got.Items, "skill:alpha", domain.ScopeAccount)
	if !ok || a.Name != "Alpha" || a.Account != domain.DefaultAccount || a.Origin != domain.OriginUser || a.Transfer != domain.TransferFiles {
		t.Errorf("skill de la cuenta = %+v", a)
	}
	if a.Description != "hace Alpha" || a.Hash == "" || a.Path != filepath.Join(acc, "carpeta-a") {
		t.Errorf("descripción, hash o ruta = %+v", a)
	}
	s, ok := findExt(got.Items, "skill:alpha", domain.ScopeMachine)
	if !ok || s.Account != "" || len(s.Warnings) == 0 || !strings.Contains(s.Warnings[0].Text, "todas las cuentas") {
		t.Errorf("skill compartida = %+v", s)
	}
	for _, e := range got.Items {
		if strings.Contains(e.Key, "sys") || strings.Contains(e.Key, "openai-docs") || strings.Contains(e.Key, "oculta") {
			t.Errorf("no debe aparecer %s", e.Key)
		}
	}
}

func TestExtListProjectSkills(t *testing.T) {
	e := newExtEnv(t)
	putSkill(t, filepath.Join(e.project, ".agents", "skills"), "p", "proyecto-x")
	if got := e.list(t, app.ExtQuery{}); len(got.Items) != 0 {
		t.Errorf("sin Project no deben salir las del proyecto: %+v", got.Items)
	}
	got := e.list(t, app.ExtQuery{Project: e.project})
	x, ok := findExt(got.Items, "skill:proyecto-x", domain.ScopeProject)
	if !ok || x.Origin != domain.OriginProject || x.Project != e.project || x.Account != "" {
		t.Fatalf("skill de proyecto = %+v (%v)", x, ok)
	}
	if _, err := e.tool.ListExtensions(t.Context(), e.acc, app.ExtQuery{Project: "relativo/proy"}); err == nil {
		t.Error("un proyecto con ruta relativa debe fallar")
	}
}

// Una skill rota no tumba el listado: se omite con aviso.
func TestExtListBrokenSkills(t *testing.T) {
	e := newExtEnv(t)
	root := filepath.Join(e.acc.Home, "skills")
	putSkill(t, root, "buena", "buena")
	putSkill(t, root, "repetida-1", "dup")
	putSkill(t, root, "repetida-2", "DUP")
	write(t, filepath.Join(root, "mala", "SKILL.md"), "---\nname: [sin cerrar\n---\n")
	write(t, filepath.Join(root, "sinclose", "SKILL.md"), "---\nname: x\n")
	putSkill(t, root, "con-nombre-malo", "con")
	write(t, filepath.Join(root, "sin-name", "SKILL.md"), "---\ndescription: d\n---\n")

	got := e.list(t, app.ExtQuery{})
	keys := map[string]bool{}
	for _, it := range got.Items {
		keys[it.Key] = true
	}
	for _, k := range []string{"skill:buena", "skill:dup", "skill:sin-name"} {
		if !keys[k] {
			t.Errorf("falta %s: %v", k, keys)
		}
	}
	if len(got.Items) != 3 {
		t.Errorf("filas = %d (%v)", len(got.Items), keys)
	}
	for _, w := range []string{"repite el nombre", "frontmatter no válido", "no se cierra", "dispositivo de Windows"} {
		if !hasWarn(got.Warnings, domain.WarnPartial, w) {
			t.Errorf("falta el aviso %q: %+v", w, got.Warnings)
		}
	}
	if !hasWarn(got.Warnings, domain.WarnDiscarded, "no tiene name") {
		t.Errorf("falta el aviso de descarte por falta de name: %+v", got.Warnings)
	}
}

// Los prompts son solo los .md del primer nivel; son obsoletos y se avisa.
func TestExtListPrompts(t *testing.T) {
	e := newExtEnv(t)
	p := filepath.Join(e.acc.Home, "prompts")
	write(t, filepath.Join(p, "review.md"), "---\ndescription: Revisa el código\nargument-hint: FILE\n---\ncuerpo\n")
	write(t, filepath.Join(p, "sin-fm.md"), "solo cuerpo\n")
	write(t, filepath.Join(p, "nota.txt"), "no")
	write(t, filepath.Join(p, ".oculto.md"), "no")
	write(t, filepath.Join(p, "sub", "anidado.md"), "no")
	write(t, filepath.Join(p, "CON.md"), "no")

	got := e.list(t, app.ExtQuery{Kinds: []domain.ExtKind{domain.ExtCommand}})
	if len(got.Items) != 2 {
		t.Fatalf("prompts = %+v", got.Items)
	}
	r, ok := findExt(got.Items, "command:review", domain.ScopeAccount)
	if !ok || r.Description != "Revisa el código" || r.Origin != domain.OriginUser || r.Account != domain.DefaultAccount {
		t.Errorf("prompt = %+v", r)
	}
	if len(r.Warnings) != 1 || !strings.Contains(r.Warnings[0].Text, "obsoletos") {
		t.Errorf("falta el aviso de obsoleto: %+v", r.Warnings)
	}
	if !hasWarn(got.Warnings, domain.WarnPartial, "dispositivo de Windows") {
		t.Errorf("CON.md debe avisar: %+v", got.Warnings)
	}
}

// AGENTS.md y AGENTS.override.md (este solo si no está vacío).
func TestExtListRules(t *testing.T) {
	e := newExtEnv(t)
	if got := e.list(t, app.ExtQuery{}); len(got.Items) != 0 {
		t.Fatalf("sin reglas: %+v", got.Items)
	}
	write(t, filepath.Join(e.acc.Home, "AGENTS.md"), "# a\n")
	write(t, filepath.Join(e.acc.Home, "AGENTS.override.md"), " \n")
	got := e.list(t, app.ExtQuery{Kinds: []domain.ExtKind{domain.ExtRule}})
	if len(got.Items) != 1 || got.Items[0].Key != "rule:instructions" || got.Items[0].Kind != domain.ExtRule {
		t.Fatalf("reglas = %+v", got.Items)
	}
	write(t, filepath.Join(e.acc.Home, "AGENTS.override.md"), "urgente\n")
	got = e.list(t, app.ExtQuery{})
	o, ok := findExt(got.Items, "rule:instructions-override", domain.ScopeAccount)
	if len(got.Items) != 2 || !ok || len(o.Warnings) != 1 || !strings.Contains(o.Warnings[0].Text, "prioridad") {
		t.Errorf("override = %+v (%d filas)", o, len(got.Items))
	}
}

func TestExtListFiltersAndInfoOnly(t *testing.T) {
	e := newExtEnv(t)
	putSkill(t, filepath.Join(e.acc.Home, "skills"), "s", "s")
	putSkill(t, e.shared, "m", "m")
	write(t, filepath.Join(e.acc.Home, "prompts", "p.md"), "x")
	write(t, filepath.Join(e.acc.Home, "AGENTS.md"), "x")
	if n := len(e.list(t, app.ExtQuery{}).Items); n != 4 {
		t.Errorf("sin filtro = %d filas", n)
	}
	if n := len(e.list(t, app.ExtQuery{Kinds: []domain.ExtKind{domain.ExtSkill}}).Items); n != 2 {
		t.Errorf("solo skills = %d filas", n)
	}
	if n := len(e.list(t, app.ExtQuery{Kinds: []domain.ExtKind{domain.ExtAgent, domain.ExtPlugin}}).Items); n != 0 {
		t.Errorf("agents y plugins = %d filas", n)
	}
	if n := len(e.list(t, app.ExtQuery{Origins: []domain.ExtOrigin{domain.OriginPlugin}}).Items); n != 0 {
		t.Errorf("origen plugin = %d filas", n)
	}
	if n := len(e.list(t, app.ExtQuery{IncludeInfoOnly: true}).Items); n != 4 {
		t.Errorf("IncludeInfoOnly no debe añadir filas: %d", n)
	}
}

// Sin carpeta de cuenta el listado falla; con la carpeta vacía no.
func TestExtListNoHome(t *testing.T) {
	e := newExtEnv(t)
	if _, err := e.tool.ListExtensions(t.Context(), domain.Account{Tool: domain.ToolCodex}, app.ExtQuery{}); err == nil {
		t.Error("sin Home debe fallar")
	}
	if got := e.list(t, app.ExtQuery{}); len(got.Items) != 0 || len(got.Warnings) != 0 {
		t.Errorf("cuenta vacía = %+v", got)
	}
}
