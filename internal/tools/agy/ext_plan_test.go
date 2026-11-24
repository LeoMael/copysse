package agy

import (
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

func plan(t *testing.T, g gem, req app.ExtInstallRequest, ps ...domain.ExtPayload) *app.ExtInstallPlan {
	t.Helper()
	p, err := New().PlanExtensionInstall(bg, g.acc, ps, req)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

const claudeSkill = "---\nname: otro-nombre\ndescription: Hace cosas\nallowed-tools: Read, Bash\nmodel: opus\n---\n" +
	"Mira ~/.claude/skills/x y ${CLAUDE_PLUGIN_ROOT}/bin/run.\n"

func TestExtWriteClaudeSkill(t *testing.T) {
	g := newGem(t)
	p := foreignPayload(domain.ToolClaude, domain.ExtSkill, "hace-cosas",
		pfile("SKILL.md", claudeSkill), pfile("ref/notas.md", "texto"), pfile("agents/openai.yaml", "x: 1"))
	pl := plan(t, g, app.ExtInstallRequest{}, p)
	it, _ := itemFor(pl, "skill:hace-cosas")
	if it.Action != app.ExtInstall || it.Dest != g.cfg("skills", "hace-cosas") {
		t.Fatalf("item = %+v", it)
	}
	if !strings.Contains(it.Reason, "perfil principal de agy") {
		t.Errorf("la razón debe decir que es compartida: %q", it.Reason)
	}
	for _, sub := range []string{"allowed-tools, model", ".claude, CLAUDE_PLUGIN_ROOT", "pasa a \"hace-cosas\"", "openai.yaml"} {
		if !hasWarn(pl.Warnings, domain.WarnLossy, sub) {
			t.Errorf("falta aviso WarnLossy con %q: %v", sub, pl.Warnings)
		}
	}
	if !hasWarn(pl.Warnings, domain.WarnShared, "perfil principal de agy") {
		t.Errorf("el plan debe avisar de que es compartido: %v", pl.Warnings)
	}
	applyExt(t, pl)
	got := readFile(t, g.cfg("skills", "hace-cosas", "SKILL.md"))
	for _, sub := range []string{"name: hace-cosas", "description: Hace cosas", "allowed-tools: Read, Bash", "model: opus", "~/.claude/skills/x"} {
		if !strings.Contains(got, sub) {
			t.Errorf("SKILL.md instalada sin %q:\n%s", sub, got)
		}
	}
	if readFile(t, g.cfg("skills", "hace-cosas", "ref", "notas.md")) != "texto" {
		t.Error("el resto del árbol se copia tal cual")
	}
	list, _ := New().ListExtensions(bg, g.acc, app.ExtQuery{})
	if e, ok := rowByKey(list.Items, "skill:hace-cosas"); !ok || len(e.Warnings) != 1 {
		t.Errorf("la skill instalada debe ser válida para agy: %+v", e)
	}
}

func TestExtWriteInjectsName(t *testing.T) {
	g := newGem(t)
	p := foreignPayload(domain.ToolCodex, domain.ExtSkill, "sin-nombre", pfile("SKILL.md", "---\ndescription: d\n---\ncuerpo\n"))
	pl := plan(t, g, app.ExtInstallRequest{}, p)
	applyExt(t, pl)
	if got := readFile(t, g.cfg("skills", "sin-nombre", "SKILL.md")); !strings.Contains(got, "name: sin-nombre") {
		t.Errorf("name inyectado: %s", got)
	}
	for _, w := range pl.Warnings {
		if w.Code == domain.WarnLossy {
			t.Errorf("inyectar el name no pierde nada: %v", w)
		}
	}
}

func TestExtWriteSkillWithoutDescription(t *testing.T) {
	g := newGem(t)
	bad := []domain.ExtPayload{
		foreignPayload(domain.ToolClaude, domain.ExtSkill, "a", pfile("SKILL.md", "---\nname: a\n---\ncuerpo")),
		foreignPayload(domain.ToolClaude, domain.ExtSkill, "b", pfile("SKILL.md", "sin frontmatter")),
		foreignPayload(domain.ToolClaude, domain.ExtSkill, "c", pfile("SKILL.md", "---\nname: c\ndescription: d\n")),
		foreignPayload(domain.ToolClaude, domain.ExtSkill, "d", pfile("otro.md", "x")),
	}
	pl := plan(t, g, app.ExtInstallRequest{}, bad...)
	if len(pl.Install.Ops) != 0 || len(pl.Summary.Items) != 4 {
		t.Fatalf("no se instala nada: %+v", pl)
	}
	for _, it := range pl.Summary.Items {
		if it.Action != app.ExtUnsupported || it.Reason == "" {
			t.Errorf("%s debe ser ExtUnsupported con motivo: %+v", it.Key, it)
		}
	}
	if !strings.Contains(pl.Summary.Items[0].Reason, "no inventa") {
		t.Errorf("motivo: %q", pl.Summary.Items[0].Reason)
	}
}

func TestExtWriteCommandBecomesSkill(t *testing.T) {
	g := newGem(t)
	cmd := "---\ndescription: Revisa un PR\nargument-hint: <pr>\nallowed-tools: Bash(gh:*)\n---\nRevisa el PR $ARGUMENTS y el $1.\n!`git status`\n"
	p := foreignPayload(domain.ToolClaude, domain.ExtCommand, "revisar", pfile("revisar.md", cmd))
	pl := plan(t, g, app.ExtInstallRequest{}, p)
	it, _ := itemFor(pl, "command:revisar")
	if it.Action != app.ExtInstall || it.Dest != g.cfg("skills", "revisar") || !strings.Contains(it.Reason, "skill /revisar") {
		t.Fatalf("item = %+v", it)
	}
	for _, sub := range []string{"$ARGUMENTS, $1", "!`comando`", "argument-hint, allowed-tools"} {
		if !hasWarn(pl.Warnings, domain.WarnLossy, sub) {
			t.Errorf("falta aviso con %q: %v", sub, pl.Warnings)
		}
	}
	applyExt(t, pl)
	got := readFile(t, g.cfg("skills", "revisar", "SKILL.md"))
	if !strings.Contains(got, "name: revisar") || !strings.Contains(got, "Revisa el PR $ARGUMENTS") {
		t.Errorf("SKILL.md:\n%s", got)
	}
}

func TestExtWriteCommandWithoutDescription(t *testing.T) {
	g := newGem(t)
	p := foreignPayload(domain.ToolCodex, domain.ExtCommand, "x", pfile("x.md", "solo texto $1"))
	pl := plan(t, g, app.ExtInstallRequest{}, p)
	if it, _ := itemFor(pl, "command:x"); it.Action != app.ExtUnsupported || len(pl.Install.Ops) != 0 {
		t.Fatalf("un command sin description no se instala: %+v", pl)
	}
}

func TestExtWriteRunsCodeConfirmation(t *testing.T) {
	g := newGem(t)
	exec := domain.PayloadFile{Path: "bin/run", Mode: 0o755, Data: []byte("#!/bin/sh")}
	p := foreignPayload(domain.ToolClaude, domain.ExtSkill, "corre", pfile("SKILL.md", skillMD("corre", "d")), exec)
	pl := plan(t, g, app.ExtInstallRequest{}, p)
	var found bool
	for _, c := range pl.Confirmations {
		found = found || (c.ID == domain.ConfirmRunsCode && c.Danger)
	}
	if !found || !hasWarn(pl.Warnings, domain.WarnRunsCode, "corre") {
		t.Errorf("debe pedir confirmación de código: %+v %v", pl.Confirmations, pl.Warnings)
	}
	puts := pl.Install.Ops
	if put := puts[1].(fsplan.Put); put.Perm != 0o755 || put.Policy != fsplan.KeepExisting || put.Data == nil {
		t.Errorf("el ejecutable conserva el bit y va en línea: %+v", put)
	}
}

func TestExtWriteExistingSameKeepReplace(t *testing.T) {
	g := newGem(t)
	p := foreignPayload(domain.ToolClaude, domain.ExtSkill, "s", pfile("SKILL.md", skillMD("s", "uno")), pfile("viejo.txt", "v1"))
	applyExt(t, plan(t, g, app.ExtInstallRequest{}, p))

	same := plan(t, g, app.ExtInstallRequest{}, p)
	if it, _ := itemFor(same, "skill:s"); it.Action != app.ExtSame || len(same.Install.Ops) != 0 {
		t.Fatalf("idéntica: %+v", it)
	}
	p2 := foreignPayload(domain.ToolClaude, domain.ExtSkill, "s", pfile("SKILL.md", skillMD("s", "dos")), pfile("nuevo.txt", "v2"))
	keep := plan(t, g, app.ExtInstallRequest{}, p2)
	if it, _ := itemFor(keep, "skill:s"); it.Action != app.ExtKeep || len(keep.Install.Ops) != 0 {
		t.Fatalf("distinta sin Replace: %+v", it)
	}
	rep := plan(t, g, app.ExtInstallRequest{Replace: true}, p2)
	if it, _ := itemFor(rep, "skill:s"); it.Action != app.ExtReplace {
		t.Fatalf("Replace: %+v", it)
	}
	var moved bool
	for _, c := range rep.Confirmations {
		moved = moved || c.ID == domain.ConfirmReplace
	}
	if !moved {
		t.Errorf("reemplazar pide ConfirmReplace: %+v", rep.Confirmations)
	}
	_, backup := applyExt(t, rep)
	if got := readFile(t, g.cfg("skills", "s", "SKILL.md")); !strings.Contains(got, "description: dos") {
		t.Errorf("SKILL.md no reemplazada: %s", got)
	}
	if exists2(g.cfg("skills", "s", "viejo.txt")) || readFile(t, g.cfg("skills", "s", "nuevo.txt")) != "v2" {
		t.Error("la carpeta debe quedar como la del origen")
	}
	if !exists2(backup) {
		t.Error("lo reemplazado va al respaldo")
	}
}

func TestExtWriteReservedAndHostile(t *testing.T) {
	g := newGem(t)
	for _, name := range []string{"builtin", "mcp", ".oculta"} {
		pl := plan(t, g, app.ExtInstallRequest{}, foreignPayload(domain.ToolClaude, domain.ExtSkill, name, pfile("SKILL.md", skillMD(name, "d"))))
		if it, _ := itemFor(pl, "skill:"+name); it.Action != app.ExtUnsupported || len(pl.Install.Ops) != 0 {
			t.Errorf("%s: %+v", name, it)
		}
	}
	bad := foreignPayload(domain.ToolClaude, domain.ExtSkill, "ok", pfile("SKILL.md", skillMD("ok", "d")), pfile("../fuera", "x"))
	if _, err := New().PlanExtensionInstall(bg, g.acc, []domain.ExtPayload{bad}, app.ExtInstallRequest{}); err == nil {
		t.Error("una ruta que sale de la carpeta debe ser un error")
	}
}

func TestExtWriteOtherKindsAndScopes(t *testing.T) {
	g := newGem(t)
	mcp := foreignPayload(domain.ToolClaude, domain.ExtMCP, "m")
	synced := foreignPayload(domain.ToolClaude, domain.ExtSkill, "cloud", pfile("SKILL.md", skillMD("cloud", "d")))
	synced.Ext.Origin = domain.OriginSynced
	pl := plan(t, g, app.ExtInstallRequest{}, mcp, synced)
	for _, it := range pl.Summary.Items {
		if it.Action != app.ExtUnsupported {
			t.Errorf("%s no se instala: %+v", it.Key, it)
		}
	}
	skill := foreignPayload(domain.ToolClaude, domain.ExtSkill, "s", pfile("SKILL.md", skillMD("s", "d")))
	pl = plan(t, g, app.ExtInstallRequest{Scope: domain.ScopeProject, Project: filepath.Join(g.root, "p")}, skill)
	if it, _ := itemFor(pl, "skill:s"); it.Action != app.ExtUnsupported || len(pl.Install.Ops) != 0 {
		t.Errorf("instalar en proyecto aún no se admite: %+v", it)
	}
}

func TestExtWriteDuplicateDestinationInBatch(t *testing.T) {
	g := newGem(t)
	skill := foreignPayload(domain.ToolClaude, domain.ExtSkill, "x", pfile("SKILL.md", skillMD("x", "d")))
	cmd := foreignPayload(domain.ToolClaude, domain.ExtCommand, "x", pfile("x.md", "---\ndescription: d\n---\ncuerpo"))
	pl := plan(t, g, app.ExtInstallRequest{}, skill, cmd)
	if it, _ := itemFor(pl, "command:x"); it.Action != app.ExtKeep {
		t.Errorf("el segundo con el mismo destino se conserva: %+v", it)
	}
	seen := map[string]bool{}
	for _, op := range pl.Install.Ops {
		d := op.(fsplan.Put).Dst
		if seen[d] {
			t.Errorf("destino repetido %s", d)
		}
		seen[d] = true
	}
}
