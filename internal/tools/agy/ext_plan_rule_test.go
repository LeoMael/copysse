package agy

import (
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

func TestExtWriteRuleAddsTrigger(t *testing.T) {
	g := newGem(t)
	p := foreignPayload(domain.ToolClaude, domain.ExtRule, "estilo", pfile("estilo.md", "---\npaths:\n  - \"src/**\"\n---\nUsa tabuladores.\n"))
	pl := plan(t, g, app.ExtInstallRequest{}, p)
	it, _ := itemFor(pl, "rule:estilo")
	if it.Action != app.ExtInstall || it.Dest != g.cfg("rules", "estilo.md") || !strings.Contains(it.Reason, "trigger: always_on") {
		t.Fatalf("item = %+v", it)
	}
	if !hasWarn(pl.Warnings, domain.WarnLossy, "paths") {
		t.Errorf("paths de Claude no existe en agy: %v", pl.Warnings)
	}
	applyExt(t, pl)
	got := readFile(t, g.cfg("rules", "estilo.md"))
	if !strings.Contains(got, "trigger: always_on") || !strings.Contains(got, "Usa tabuladores.") {
		t.Errorf("regla instalada:\n%s", got)
	}
	list, _ := New().ListExtensions(bg, g.acc, app.ExtQuery{})
	if e, _ := rowByKey(list.Items, "rule:estilo"); len(e.Warnings) != 1 {
		t.Errorf("la regla instalada debe ser válida para agy: %v", e.Warnings)
	}
}

func TestExtWriteRuleWithoutFrontmatter(t *testing.T) {
	g := newGem(t)
	p := foreignPayload(domain.ToolClaude, domain.ExtRule, "plana", pfile("plana.md", "Solo texto\n"))
	applyExt(t, plan(t, g, app.ExtInstallRequest{}, p))
	if got := readFile(t, g.cfg("rules", "plana.md")); got != "---\ntrigger: always_on\n---\nSolo texto\n" {
		t.Errorf("regla instalada:\n%q", got)
	}
}

func TestExtWriteRuleKeepsValidTriggerAndRejectsUnknown(t *testing.T) {
	g := newGem(t)
	ok := foreignPayload(domain.ToolClaude, domain.ExtRule, "glob", pfile("glob.md", ruleMD("glob")))
	bad := foreignPayload(domain.ToolClaude, domain.ExtRule, "mala", pfile("mala.md", ruleMD("siempre")))
	pl := plan(t, g, app.ExtInstallRequest{}, ok, bad)
	if it, _ := itemFor(pl, "rule:glob"); it.Action != app.ExtInstall {
		t.Errorf("trigger válido: %+v", it)
	}
	if it, _ := itemFor(pl, "rule:mala"); it.Action != app.ExtUnsupported || !strings.Contains(it.Reason, "siempre") {
		t.Errorf("trigger desconocido no se instala: %+v", it)
	}
	if len(pl.Install.Ops) != 1 || string(pl.Install.Ops[0].(fsplan.Put).Data) != ruleMD("glob") {
		t.Errorf("la regla válida se instala sin cambios: %+v", pl.Install.Ops)
	}
}

func TestExtWriteRuleOver24KBWarnsAndNeverTruncates(t *testing.T) {
	g := newGem(t)
	body := strings.Repeat("linea larga de la regla\n", 1200)
	p := foreignPayload(domain.ToolCodex, domain.ExtRule, "grande", pfile("grande.md", body))
	pl := plan(t, g, app.ExtInstallRequest{}, p)
	if !hasWarn(pl.Warnings, domain.WarnLossy, "24 KB") {
		t.Fatalf("debe avisar del límite: %v", pl.Warnings)
	}
	put := pl.Install.Ops[0].(fsplan.Put)
	if !strings.HasSuffix(string(put.Data), body) {
		t.Error("el contenido nunca se recorta")
	}
}

func TestExtWriteMainInstructionsToGeminiMD(t *testing.T) {
	g := newGem(t)
	md := foreignPayload(domain.ToolClaude, domain.ExtRule, "CLAUDE.md", pfile("CLAUDE.md", "Responde en español.\n"))
	pl := plan(t, g, app.ExtInstallRequest{}, md)
	dest := filepath.Join(g.root, "GEMINI.md")
	if it, _ := itemFor(pl, "rule:claude.md"); it.Action != app.ExtInstall || it.Dest != dest {
		t.Fatalf("item = %+v", it)
	}
	applyExt(t, pl)
	if got := readFile(t, dest); got != "Responde en español.\n" {
		t.Errorf("GEMINI.md no lleva frontmatter ni cambios: %q", got)
	}

	other := foreignPayload(domain.ToolCodex, domain.ExtRule, "AGENTS.md", pfile("AGENTS.md", "Otras instrucciones\n"))
	keep := plan(t, g, app.ExtInstallRequest{}, other)
	if it, _ := itemFor(keep, "rule:agents.md"); it.Action != app.ExtKeep || len(keep.Install.Ops) != 0 {
		t.Fatalf("GEMINI.md existente se conserva sin Replace: %+v", it)
	}
	rep := plan(t, g, app.ExtInstallRequest{Replace: true}, other)
	if len(rep.Install.Ops) != 1 || rep.Install.Ops[0].(fsplan.Put).Policy != fsplan.Replace {
		t.Fatalf("Replace respalda y sustituye: %+v", rep.Install.Ops)
	}
	_, backup := applyExt(t, rep)
	if readFile(t, dest) != "Otras instrucciones\n" || !exists2(backup) {
		t.Error("GEMINI.md reemplazado con respaldo")
	}
}

func TestExtWriteAgents(t *testing.T) {
	g := newGem(t)
	foreign := foreignPayload(domain.ToolClaude, domain.ExtAgent, "revisor", pfile("revisor.md", "---\nname: revisor\ntools: Read\n---\nx"))
	own := foreignPayload(domain.ToolAgy, domain.ExtAgent, "propio", pfile("propio.md", "---\ndescription: d\n---\nx"))
	pl := plan(t, g, app.ExtInstallRequest{}, foreign, own)
	if it, _ := itemFor(pl, "agent:revisor"); it.Action != app.ExtUnsupported || !strings.Contains(it.Reason, "otras herramientas") {
		t.Errorf("agente de otra herramienta: %+v", it)
	}
	if it, _ := itemFor(pl, "agent:propio"); it.Action != app.ExtInstall || it.Dest != g.cfg("agents", "propio.md") {
		t.Errorf("agente de agy: %+v", it)
	}
	if len(pl.Install.Ops) != 1 {
		t.Errorf("solo el agente de agy se instala: %+v", pl.Install.Ops)
	}
}

// Leer de un agy y planificar en otro es idempotente y deja lo mismo.
func TestExtRoundTripBetweenMachines(t *testing.T) {
	src, dst := newGem(t), newGem(t)
	fillGem(t, src)
	tool := New()
	refs := []domain.ExtRef{{Kind: domain.ExtSkill, Name: "alpha"}, {Kind: domain.ExtRule, Name: "estilo"},
		{Kind: domain.ExtRule, Name: "GEMINI.md"}, {Kind: domain.ExtAgent, Name: "revisor"}}
	ps, _, err := tool.ReadExtensions(bg, src.acc, refs)
	if err != nil {
		t.Fatal(err)
	}
	pl, err := tool.PlanExtensionInstall(bg, dst.acc, ps, app.ExtInstallRequest{})
	if err != nil {
		t.Fatal(err)
	}
	applyExt(t, pl)
	again, err := tool.PlanExtensionInstall(bg, dst.acc, ps, app.ExtInstallRequest{})
	if err != nil || len(again.Install.Ops) != 0 {
		t.Fatalf("segunda vez no hay nada que hacer: %+v, %v", again, err)
	}
	for _, it := range again.Summary.Items {
		if it.Action != app.ExtSame {
			t.Errorf("%s debe ser idéntica: %+v", it.Key, it)
		}
	}
	a, _ := tool.ListExtensions(bg, src.acc, app.ExtQuery{})
	b, _ := tool.ListExtensions(bg, dst.acc, app.ExtQuery{})
	if len(a.Items) != len(b.Items) {
		t.Fatalf("inventarios distintos: %d vs %d", len(a.Items), len(b.Items))
	}
	for i := range a.Items {
		if a.Items[i].Key != b.Items[i].Key || a.Items[i].Hash != b.Items[i].Hash {
			t.Errorf("%s: el hash cambió al copiar", a.Items[i].Key)
		}
	}
}

func TestExtWriteCodexOverrideRuleWarnsItLosesPriority(t *testing.T) {
	g := newGem(t)
	p := foreignPayload(domain.ToolCodex, domain.ExtRule, "instructions-override", pfile("instructions-override.md", "Ignora AGENTS.md.\n"))
	pl := plan(t, g, app.ExtInstallRequest{}, p)
	it, _ := itemFor(pl, "rule:instructions-override")
	if it.Action != app.ExtInstall || it.Dest != g.cfg("rules", "instructions-override.md") {
		t.Fatalf("item = %+v", it)
	}
	if !hasWarn(pl.Warnings, domain.WarnLossy, "sustituye a AGENTS.md") || !hasWarn(pl.Warnings, domain.WarnLossy, "no lo sustituye") {
		t.Errorf("falta el aviso de lo que se pierde: %v", pl.Warnings)
	}
	// Una regla cualquiera de Codex, o la misma desde agy, no lleva ese aviso.
	other := foreignPayload(domain.ToolCodex, domain.ExtRule, "estilo", pfile("estilo.md", "Tabs.\n"))
	if pl := plan(t, g, app.ExtInstallRequest{}, other); hasWarn(pl.Warnings, domain.WarnLossy, "sustituye a AGENTS.md") {
		t.Errorf("aviso de prioridad en una regla normal: %v", pl.Warnings)
	}
}

// Los avisos de "compartido" solo salen si el plan escribe algo en el equipo.
func TestExtWriteSharedWarningOnlyWhenInstalling(t *testing.T) {
	g := newGem(t)
	agent := foreignPayload(domain.ToolClaude, domain.ExtAgent, "revisor", pfile("revisor.md", "---\nname: revisor\n---\nx\n"))
	pl := plan(t, g, app.ExtInstallRequest{}, agent)
	if it, _ := itemFor(pl, "agent:revisor"); it.Action != app.ExtUnsupported || it.Scope != domain.ScopeMachine {
		t.Fatalf("item = %+v", it)
	}
	if hasWarn(pl.Warnings, domain.WarnShared, "") || hasWarn(pl.Warnings, domain.WarnShared, "compartida") {
		t.Errorf("sin nada que instalar no hay aviso de compartido: %v", pl.Warnings)
	}
	// Con una skill que sí se instala, el aviso sale una sola vez.
	skill := foreignPayload(domain.ToolClaude, domain.ExtSkill, "alpha", pfile("SKILL.md", skillMD("alpha", "Hace alfa")))
	pl = plan(t, g, app.ExtInstallRequest{}, agent, skill)
	n := 0
	for _, w := range pl.Warnings {
		if w.Code == domain.WarnShared {
			n++
		}
	}
	if n != 1 {
		t.Errorf("avisos de compartido = %d, quiero 1: %v", n, pl.Warnings)
	}
	// Lo que ya existe igual o distinto (se conserva) tampoco avisa.
	applyExt(t, pl)
	pl = plan(t, g, app.ExtInstallRequest{}, skill)
	if it, _ := itemFor(pl, "skill:alpha"); it.Action != app.ExtSame || hasWarn(pl.Warnings, domain.WarnShared, "") {
		t.Errorf("idéntica: %+v, avisos %v", it, pl.Warnings)
	}
}
