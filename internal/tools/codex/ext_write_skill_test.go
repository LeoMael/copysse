package codex

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

const claudeSkillMd = "---\nname: revisor\ndescription: revisa código\nallowed-tools: Bash, Read\nmodel: opus\ncontext: fork\n---\ncuerpo\n"

// Por defecto la skill va a $CODEX_HOME/skills/<n>/ (aislada por cuenta), con
// un Put en línea por archivo, sin pisar lo que haya y con el aviso de la
// ruta obsoleta. Lo ajeno de Claude se conserva y se avisa.
func TestExtWriteSkillDefault(t *testing.T) {
	e := newExtEnv(t)
	p := skillPayload(domain.ToolClaude, "revisor", map[string]string{
		"SKILL.md": claudeSkillMd, "references/guia.md": "guía", "scripts/run.sh": "#!/bin/sh\n",
	})
	plan := e.plan(t, app.ExtInstallRequest{}, p)
	dir := filepath.Join(e.acc.Home, "skills", "revisor")
	it := item(t, plan, "skill:revisor")
	if it.Action != app.ExtInstall || it.Dest != dir {
		t.Errorf("item = %+v", it)
	}
	puts := putOps(plan)
	if len(puts) != 3 {
		t.Fatalf("ops = %d", len(puts))
	}
	for _, o := range puts {
		if o.Data == nil || o.Src != "" || o.Policy != fsplan.KeepExisting || !strings.HasPrefix(o.Dst, dir+string(filepath.Separator)) {
			t.Errorf("Put inesperado: %+v", o)
		}
		if strings.HasSuffix(o.Dst, "run.sh") && o.Perm != 0o755 {
			t.Errorf("run.sh pierde el bit de ejecución: %v", o.Perm)
		}
	}
	if !hasWarn(plan.Warnings, domain.WarnLossy, "allowed-tools, context, model") {
		t.Errorf("falta el aviso de claves ajenas: %+v", plan.Warnings)
	}
	if !hasWarn(plan.Warnings, domain.WarnGeneric, "obsoleta") {
		t.Errorf("falta el aviso de ruta obsoleta: %+v", plan.Warnings)
	}
	if len(plan.Confirmations) != 1 || plan.Confirmations[0].ID != domain.ConfirmRunsCode || !plan.Confirmations[0].Danger {
		t.Errorf("confirmaciones = %+v", plan.Confirmations)
	}
	applyExt(t, plan)
	if got := read(t, filepath.Join(dir, "SKILL.md")); got != claudeSkillMd {
		t.Errorf("SKILL.md cambió:\n%s", got)
	}
}

// Con la opción codex-agents-dir (o alcance machine) va a ~/.agents/skills y
// se avisa de que la comparten todas las cuentas; con alcance proyecto, al repo.
func TestExtWriteSkillDestinations(t *testing.T) {
	e := newExtEnv(t)
	p := skillPayload(domain.ToolClaude, "s", map[string]string{"SKILL.md": skillMd("s", "d")})
	for _, req := range []app.ExtInstallRequest{
		{Options: map[string]bool{app.OptCodexAgentsDir: true}},
		{Scope: domain.ScopeMachine},
	} {
		plan := e.plan(t, req, p)
		want := filepath.Join(e.shared, "s")
		if it := item(t, plan, "skill:s"); it.Dest != want {
			t.Errorf("destino = %s, se espera %s", it.Dest, want)
		}
		if !hasWarn(plan.Warnings, domain.WarnShared, "todas las cuentas") || hasWarn(plan.Warnings, domain.WarnGeneric, "obsoleta") {
			t.Errorf("avisos = %+v", plan.Warnings)
		}
	}
	plan := e.plan(t, app.ExtInstallRequest{Scope: domain.ScopeProject, Project: e.project}, p)
	if it := item(t, plan, "skill:s"); it.Dest != filepath.Join(e.project, ".agents", "skills", "s") {
		t.Errorf("destino de proyecto = %s", it.Dest)
	}
	if _, err := e.tool.PlanExtensionInstall(t.Context(), e.acc, []domain.ExtPayload{p}, app.ExtInstallRequest{Scope: domain.ScopeProject}); err == nil {
		t.Error("alcance proyecto sin proyecto debe fallar")
	}
}

// Colisiones: igual = same, distinta = keep (sin operaciones) y con Replace se
// respalda y lo que sobra del destino va al respaldo.
func TestExtWriteSkillCollisions(t *testing.T) {
	e := newExtEnv(t)
	root := filepath.Join(e.acc.Home, "skills")
	files := map[string]string{"SKILL.md": skillMd("c", "d"), "nuevo.txt": "n"}
	p := skillPayload(domain.ToolCodex, "c", files)
	applyExt(t, e.plan(t, app.ExtInstallRequest{}, p))

	plan := e.plan(t, app.ExtInstallRequest{}, p)
	if it := item(t, plan, "skill:c"); it.Action != app.ExtSame || len(plan.Install.Ops) != 0 {
		t.Errorf("igual: %+v ops=%d", it, len(plan.Install.Ops))
	}
	write(t, filepath.Join(root, "c", "viejo.txt"), "sobra")
	write(t, filepath.Join(root, "c", "sub", "otro.txt"), "sobra")
	plan = e.plan(t, app.ExtInstallRequest{}, p)
	if it := item(t, plan, "skill:c"); it.Action != app.ExtKeep || len(plan.Install.Ops) != 0 || !strings.Contains(it.Reason, "se conserva") {
		t.Errorf("distinta: %+v ops=%d", it, len(plan.Install.Ops))
	}
	plan = e.plan(t, app.ExtInstallRequest{Replace: true}, p)
	if it := item(t, plan, "skill:c"); it.Action != app.ExtReplace {
		t.Errorf("replace: %+v", it)
	}
	var moved []string
	for _, op := range plan.Install.Ops {
		switch o := op.(type) {
		case fsplan.Put:
			if o.Policy != fsplan.Replace {
				t.Errorf("Put con política %v", o.Policy)
			}
		case fsplan.MoveToBackup:
			moved = append(moved, filepath.ToSlash(strings.TrimPrefix(o.Path, filepath.Join(root, "c")+string(filepath.Separator))))
		}
	}
	if strings.Join(moved, ",") != "sub/otro.txt,viejo.txt" && strings.Join(moved, ",") != "viejo.txt,sub/otro.txt" {
		t.Errorf("a respaldo = %v", moved)
	}
	applyExt(t, plan)
	if _, err := os.Stat(filepath.Join(root, "c", "viejo.txt")); err == nil {
		t.Error("viejo.txt debería haberse apartado")
	}
}

// La skill existente se encuentra por su name aunque su carpeta se llame
// distinto, y las mayúsculas no importan.
func TestExtWriteSkillFindsByName(t *testing.T) {
	e := newExtEnv(t)
	putSkill(t, filepath.Join(e.acc.Home, "skills"), "otra-carpeta", "Mi-Skill")
	p := skillPayload(domain.ToolCodex, "mi-skill", map[string]string{"SKILL.md": skillMd("mi-skill", "distinta")})
	plan := e.plan(t, app.ExtInstallRequest{}, p)
	it := item(t, plan, "skill:mi-skill")
	if it.Action != app.ExtKeep || it.Dest != filepath.Join(e.acc.Home, "skills", "otra-carpeta") {
		t.Errorf("item = %+v", it)
	}
}

// SKILL.md sin name o sin description: se arregla o se avisa.
func TestExtWriteSkillFrontmatter(t *testing.T) {
	e := newExtEnv(t)
	sin := skillPayload(domain.ToolClaude, "sin-name", map[string]string{"SKILL.md": "---\ndescription: hace cosas\n---\ncuerpo\n"})
	plan := e.plan(t, app.ExtInstallRequest{}, sin)
	if got := string(putOps(plan)[0].Data); !strings.Contains(got, "name: sin-name") || !strings.Contains(got, "description: hace cosas") || !strings.HasSuffix(got, "cuerpo\n") {
		t.Errorf("SKILL.md = %q", got)
	}
	if !hasWarn(plan.Warnings, domain.WarnGeneric, "no tenía name") {
		t.Errorf("avisos = %+v", plan.Warnings)
	}
	if string(sin.Files[0].Data) != "---\ndescription: hace cosas\n---\ncuerpo\n" {
		t.Error("no debe modificar la carga original")
	}
	nodesc := skillPayload(domain.ToolAgy, "sin-desc", map[string]string{"SKILL.md": "---\nname: sin-desc\n---\nx\n"})
	if plan = e.plan(t, app.ExtInstallRequest{}, nodesc); !hasWarn(plan.Warnings, domain.WarnDiscarded, "no tiene description") {
		t.Errorf("avisos = %+v", plan.Warnings)
	}
	roto := skillPayload(domain.ToolAgy, "roto", map[string]string{"SKILL.md": "---\nname: [x\n---\n"})
	if plan = e.plan(t, app.ExtInstallRequest{}, roto); !hasWarn(plan.Warnings, domain.WarnDiscarded, "frontmatter no válido") || len(putOps(plan)) != 1 {
		t.Errorf("avisos = %+v", plan.Warnings)
	}
	nomd := skillPayload(domain.ToolAgy, "sin-md", map[string]string{"README.md": "x"})
	if plan = e.plan(t, app.ExtInstallRequest{}, nomd); item(t, plan, "skill:sin-md").Action != app.ExtUnsupported || len(plan.Install.Ops) != 0 {
		t.Errorf("sin SKILL.md: %+v", plan.Summary.Items)
	}
}

// Entre cuentas de Codex no hay avisos de claves ajenas (agents/openai.yaml viaja).
func TestExtWriteSkillCodexToCodex(t *testing.T) {
	e := newExtEnv(t)
	p := skillPayload(domain.ToolCodex, "x", map[string]string{"SKILL.md": "---\nname: x\ndescription: d\nextra: 1\n---\n", "agents/openai.yaml": "interface: {}\n"})
	plan := e.plan(t, app.ExtInstallRequest{}, p)
	if hasWarn(plan.Warnings, domain.WarnLossy, "") || len(putOps(plan)) != 2 {
		t.Errorf("plan = %+v", plan)
	}
}

// Nombres y rutas hostiles se rechazan; .system nunca se escribe; lo que es
// de otra forma (namespace, otro tipo) se marca como no admitido.
func TestExtWriteHostile(t *testing.T) {
	e := newExtEnv(t)
	ok := map[string]string{"SKILL.md": skillMd("x", "d")}
	for _, name := range []string{"../evil", "a/../../evil", "/abs/evil", `..\evil`, "CON", "synced", ".system", ".oculta", "", "con.txt", "a\x00b"} {
		_, err := e.tool.PlanExtensionInstall(t.Context(), e.acc, []domain.ExtPayload{skillPayload(domain.ToolClaude, name, ok)}, app.ExtInstallRequest{})
		if err == nil {
			t.Errorf("el nombre %q debe rechazarse", name)
		}
	}
	for _, path := range []string{"../../evil", "/etc/passwd", "a/../../b", `a\b`, "./x", "a//b"} {
		bad := skillPayload(domain.ToolClaude, "x", map[string]string{"SKILL.md": skillMd("x", "d"), path: "x"})
		if _, err := e.tool.PlanExtensionInstall(t.Context(), e.acc, []domain.ExtPayload{bad}, app.ExtInstallRequest{}); err == nil {
			t.Errorf("la ruta %q debe rechazarse", path)
		}
	}
	clash := skillPayload(domain.ToolClaude, "x", map[string]string{"SKILL.md": skillMd("x", "d"), "a": "1", "a/b": "2"})
	if _, err := e.tool.PlanExtensionInstall(t.Context(), e.acc, []domain.ExtPayload{clash}, app.ExtInstallRequest{}); err == nil {
		t.Error("archivo y carpeta con el mismo nombre deben rechazarse")
	}
	dup := skillPayload(domain.ToolClaude, "x", map[string]string{"SKILL.md": skillMd("x", "d"), "R.md": "1", "r.md": "2"})
	if _, err := e.tool.PlanExtensionInstall(t.Context(), e.acc, []domain.ExtPayload{dup}, app.ExtInstallRequest{}); err == nil {
		t.Error("rutas que solo difieren en mayúsculas deben rechazarse")
	}
}

// Un namespace o un tipo que Codex no tiene no es un error: se avisa.
func TestExtWriteUnsupported(t *testing.T) {
	e := newExtEnv(t)
	ns := skillPayload(domain.ToolClaude, "plug:skill", map[string]string{"SKILL.md": skillMd("x", "d")})
	agent := payloadOf(domain.ToolClaude, domain.ExtAgent, "revisor", map[string]string{"revisor.md": "x"})
	mcp := domain.ExtPayload{Ext: domain.Extension{Kind: domain.ExtMCP, Name: "m", Transfer: domain.TransferMerge}}
	plan := e.plan(t, app.ExtInstallRequest{}, ns, agent, mcp)
	if len(plan.Install.Ops) != 0 {
		t.Errorf("no debe haber operaciones: %+v", plan.Install.Ops)
	}
	for _, key := range []string{"skill:plug:skill", "agent:revisor", "mcp:m"} {
		if it := item(t, plan, key); it.Action != app.ExtUnsupported || it.Reason == "" {
			t.Errorf("%s: %+v", key, it)
		}
	}
	if !strings.Contains(item(t, plan, "agent:revisor").Reason, "Codex no tiene agents") {
		t.Error("el motivo del agent debe decirlo")
	}
}

// Dos extensiones del lote con el mismo nombre no se pisan.
func TestExtWriteBatchCollision(t *testing.T) {
	e := newExtEnv(t)
	a := skillPayload(domain.ToolClaude, "Dup", map[string]string{"SKILL.md": skillMd("Dup", "a")})
	b := skillPayload(domain.ToolClaude, "dup", map[string]string{"SKILL.md": skillMd("dup", "b")})
	plan := e.plan(t, app.ExtInstallRequest{}, a, b)
	if len(putOps(plan)) != 1 || plan.Summary.Items[0].Action != app.ExtInstall || plan.Summary.Items[1].Action != app.ExtUnsupported {
		t.Errorf("resumen = %+v", plan.Summary.Items)
	}
}

// El destino que es un enlace simbólico no se toca (no se escribe a través).
func TestExtWriteSymlinkDest(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("los enlaces simbólicos necesitan permisos en Windows")
	}
	e := newExtEnv(t)
	fuera := filepath.Join(e.base, "fuera")
	mkdir(t, fuera)
	mkdir(t, filepath.Join(e.acc.Home, "skills"))
	if err := os.Symlink(fuera, filepath.Join(e.acc.Home, "skills", "s")); err != nil {
		t.Fatal(err)
	}
	p := skillPayload(domain.ToolClaude, "s", map[string]string{"SKILL.md": skillMd("s", "d")})
	for _, replace := range []bool{false, true} {
		plan := e.plan(t, app.ExtInstallRequest{Replace: replace}, p)
		if it := item(t, plan, "skill:s"); it.Action != app.ExtUnsupported || len(plan.Install.Ops) != 0 {
			t.Errorf("replace=%v: %+v", replace, it)
		}
	}
	// Un archivo de dentro que es un enlace: tampoco.
	dir := filepath.Join(e.acc.Home, "skills", "t")
	putSkill(t, filepath.Join(e.acc.Home, "skills"), "t", "t")
	if err := os.Symlink(filepath.Join(fuera, "x"), filepath.Join(dir, "enlace.txt")); err != nil {
		t.Fatal(err)
	}
	q := skillPayload(domain.ToolClaude, "t", map[string]string{"SKILL.md": skillMd("t", "d"), "enlace.txt": "x"})
	if plan := e.plan(t, app.ExtInstallRequest{Replace: true}, q); item(t, plan, "skill:t").Action != app.ExtUnsupported {
		t.Errorf("enlace dentro del destino: %+v", plan.Summary.Items)
	}
}

// El destino ocupado por un archivo (no carpeta) no se pisa.
func TestExtWriteDestIsFile(t *testing.T) {
	e := newExtEnv(t)
	write(t, filepath.Join(e.acc.Home, "skills", "f"), "soy un archivo")
	p := skillPayload(domain.ToolClaude, "f", map[string]string{"SKILL.md": skillMd("f", "d")})
	if plan := e.plan(t, app.ExtInstallRequest{Replace: true}, p); item(t, plan, "skill:f").Action != app.ExtUnsupported {
		t.Errorf("%+v", plan.Summary.Items)
	}
}

// Los avisos de lo que se pierde al traducir y el de ~/.agents/skills solo
// salen si la extensión se instala o se reemplaza: lo que ya está igual o se
// conserva no se escribe y no hay nada que avisar.
func TestExtWriteWarningsOnlyWhenWritten(t *testing.T) {
	e := newExtEnv(t)
	shared := app.ExtInstallRequest{Options: map[string]bool{app.OptCodexAgentsDir: true}}
	skill := skillPayload(domain.ToolClaude, "revisor", map[string]string{"SKILL.md": claudeSkillMd})
	cmd := claudeCommand("hola", "---\ndescription: d\nallowed-tools: Bash\n---\ncuerpo $ARGUMENTS\n")

	// Nada instalado: se instalan y avisan.
	plan := e.plan(t, shared, skill, cmd)
	if !hasWarn(plan.Warnings, domain.WarnShared, "todas las cuentas") || !hasWarn(plan.Warnings, domain.WarnLossy, "allowed-tools") {
		t.Fatalf("al instalar faltan avisos: %+v", plan.Warnings)
	}
	applyExt(t, plan)

	// Ya igual: se omite y no avisa de nada.
	plan = e.plan(t, shared, skill, cmd)
	if item(t, plan, "skill:revisor").Action != app.ExtSame {
		t.Fatalf("debía estar igual: %+v", plan.Summary.Items)
	}
	for _, w := range plan.Warnings {
		if w.Code == domain.WarnShared || w.Code == domain.WarnLossy {
			t.Errorf("avisa de algo que no se escribe: %+v", w)
		}
	}

	// Existe distinta: se conserva sin avisar; con Replace avisa.
	write(t, filepath.Join(e.shared, "revisor", "extra.txt"), "x")
	plan = e.plan(t, shared, skill)
	if item(t, plan, "skill:revisor").Action != app.ExtKeep || hasWarn(plan.Warnings, domain.WarnShared, "") || hasWarn(plan.Warnings, domain.WarnLossy, "") {
		t.Errorf("keep avisa: %+v", plan.Warnings)
	}
	shared.Replace = true
	plan = e.plan(t, shared, skill)
	if item(t, plan, "skill:revisor").Action != app.ExtReplace || !hasWarn(plan.Warnings, domain.WarnShared, "todas las cuentas") ||
		!hasWarn(plan.Warnings, domain.WarnLossy, "allowed-tools") {
		t.Errorf("replace no avisa: %+v", plan.Warnings)
	}
}
