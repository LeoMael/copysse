package codex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

const claudeCmd = "---\ndescription: Revisa un archivo\nargument-hint: <archivo>\nallowed-tools: Bash(git diff:*)\nmodel: haiku\n---\nRevisa $ARGUMENTS y $FILE. Cuesta $$5.\n"

// El command de Claude pasa a prompt de Codex: conserva description y
// argument-hint, quita lo que Codex no tiene y avisa de lo que cambia de sentido.
func TestExtWriteCommandFromClaude(t *testing.T) {
	e := newExtEnv(t)
	plan := e.plan(t, app.ExtInstallRequest{}, claudeCommand("revisar", claudeCmd))
	it := item(t, plan, "command:revisar")
	dst := filepath.Join(e.acc.Home, "prompts", "revisar.md")
	if it.Action != app.ExtInstall || it.Dest != dst {
		t.Fatalf("item = %+v", it)
	}
	puts := putOps(plan)
	if len(puts) != 1 || puts[0].Dst != dst || puts[0].Policy != fsplan.KeepExisting || puts[0].Data == nil {
		t.Fatalf("ops = %+v", puts)
	}
	got := string(puts[0].Data)
	for _, want := range []string{"description: Revisa un archivo", "argument-hint: <archivo>", "Revisa $ARGUMENTS y $FILE. Cuesta $$5."} {
		if !strings.Contains(got, want) {
			t.Errorf("falta %q en:\n%s", want, got)
		}
	}
	if strings.Contains(got, "allowed-tools") || strings.Contains(got, "model") {
		t.Errorf("las claves de Claude deben quitarse:\n%s", got)
	}
	if !hasWarn(plan.Warnings, domain.WarnLossy, "allowed-tools, model") {
		t.Errorf("falta el aviso de claves: %+v", plan.Warnings)
	}
	if !hasWarn(plan.Warnings, domain.WarnLossy, "$NOMBRE") {
		t.Errorf("falta el aviso de $NOMBRE y $$: %+v", plan.Warnings)
	}
	if !hasWarn(plan.Warnings, domain.WarnGeneric, "obsoletos") {
		t.Errorf("falta el aviso de obsoleto: %+v", plan.Warnings)
	}
}

// Sin $NOMBRE ni claves ajenas no hay avisos de pérdida y el archivo no cambia.
func TestExtWriteCommandPlain(t *testing.T) {
	e := newExtEnv(t)
	content := "---\ndescription: simple\n---\nHaz $1 con $ARGUMENTS\n"
	plan := e.plan(t, app.ExtInstallRequest{}, claudeCommand("simple", content))
	if hasWarn(plan.Warnings, domain.WarnLossy, "") || string(putOps(plan)[0].Data) != content {
		t.Errorf("plan = %+v", plan.Warnings)
	}
	nofm := e.plan(t, app.ExtInstallRequest{}, claudeCommand("sinfm", "solo cuerpo !`git status`\n"))
	if !hasWarn(nofm.Warnings, domain.WarnLossy, "!`") {
		t.Errorf("falta el aviso de !`: %+v", nofm.Warnings)
	}
}

// Un command de subcarpeta no tiene equivalente; un nombre hostil es un error.
func TestExtWriteCommandNamespace(t *testing.T) {
	e := newExtEnv(t)
	for _, name := range []string{"git/commit", "git:commit", "a/b/c"} {
		p := payloadOf(domain.ToolClaude, domain.ExtCommand, name, map[string]string{name + ".md": "x"})
		plan := e.plan(t, app.ExtInstallRequest{}, p)
		it := item(t, plan, domain.ExtKey(domain.ExtCommand, name))
		if it.Action != app.ExtUnsupported || !strings.Contains(it.Reason, "namespace") || len(plan.Install.Ops) != 0 {
			t.Errorf("%s: %+v", name, it)
		}
	}
	for _, name := range []string{"../x", "a/../x", "/abs", "a//b", ".oculto", "CON", ""} {
		p := payloadOf(domain.ToolClaude, domain.ExtCommand, name, map[string]string{"x.md": "x"})
		if _, err := e.tool.PlanExtensionInstall(t.Context(), e.acc, []domain.ExtPayload{p}, app.ExtInstallRequest{}); err == nil {
			t.Errorf("el nombre %q debe rechazarse", name)
		}
	}
	two := payloadOf(domain.ToolClaude, domain.ExtCommand, "dos", map[string]string{"dos.md": "x", "otro.md": "y"})
	if plan := e.plan(t, app.ExtInstallRequest{}, two); item(t, plan, "command:dos").Action != app.ExtUnsupported {
		t.Error("un command de varios archivos no se admite")
	}
	p := claudeCommand("fuera", "x")
	if plan := e.plan(t, app.ExtInstallRequest{Scope: domain.ScopeMachine}, p); item(t, plan, "command:fuera").Action != app.ExtUnsupported {
		t.Error("los prompts solo existen en la cuenta")
	}
}

// Colisiones de prompt: igual, distinto y reemplazo; respeta mayúsculas del existente.
func TestExtWritePromptCollisions(t *testing.T) {
	e := newExtEnv(t)
	existing := filepath.Join(e.acc.Home, "prompts", "Revisar.md")
	write(t, existing, "versión vieja\n")
	p := claudeCommand("revisar", "versión nueva\n")
	plan := e.plan(t, app.ExtInstallRequest{}, p)
	if it := item(t, plan, "command:revisar"); it.Action != app.ExtKeep || it.Dest != existing || len(plan.Install.Ops) != 0 {
		t.Errorf("keep: %+v", it)
	}
	plan = e.plan(t, app.ExtInstallRequest{Replace: true}, p)
	puts := putOps(plan)
	if it := item(t, plan, "command:revisar"); it.Action != app.ExtReplace || len(puts) != 1 || puts[0].Policy != fsplan.Replace || puts[0].Dst != existing {
		t.Errorf("replace: %+v %+v", it, puts)
	}
	write(t, existing, "versión nueva\n")
	if it := item(t, e.plan(t, app.ExtInstallRequest{}, p), "command:revisar"); it.Action != app.ExtSame {
		t.Errorf("same: %+v", it)
	}
	dup := e.plan(t, app.ExtInstallRequest{}, claudeCommand("Otro", "a"), claudeCommand("otro", "b"))
	if dup.Summary.Items[1].Action != app.ExtUnsupported {
		t.Errorf("duplicado en el lote: %+v", dup.Summary.Items)
	}
}

// Un prompt de Codex a otra cuenta de Codex se copia byte a byte, con todo su frontmatter.
func TestExtWritePromptCodexToCodex(t *testing.T) {
	e := newExtEnv(t)
	content := "---\ndescription: d\nargument-hint: X\nextra: raro\n---\n$FILE y $$\n"
	p := payloadOf(domain.ToolCodex, domain.ExtCommand, "p", map[string]string{"p.md": content})
	plan := e.plan(t, app.ExtInstallRequest{}, p)
	if string(putOps(plan)[0].Data) != content || hasWarn(plan.Warnings, domain.WarnLossy, "") {
		t.Errorf("plan = %+v", plan.Warnings)
	}
}

// El destino que es un enlace simbólico no se toca.
func TestExtWritePromptSymlinkDest(t *testing.T) {
	e := newExtEnv(t)
	fuera := filepath.Join(e.base, "fuera.md")
	write(t, fuera, "ajeno")
	mkdir(t, filepath.Join(e.acc.Home, "prompts"))
	if err := os.Symlink(fuera, filepath.Join(e.acc.Home, "prompts", "p.md")); err != nil {
		t.Skip("sin enlaces simbólicos:", err)
	}
	plan := e.plan(t, app.ExtInstallRequest{Replace: true}, claudeCommand("p", "nuevo"))
	if item(t, plan, "command:p").Action != app.ExtUnsupported || len(plan.Install.Ops) != 0 {
		t.Errorf("%+v", plan.Summary.Items)
	}
}

func rulePayload(tool domain.ToolID, name, content string) domain.ExtPayload {
	return payloadOf(tool, domain.ExtRule, name, map[string]string{name: content})
}

// La regla va a AGENTS.md solo si no existe o con Replace.
func TestExtWriteRule(t *testing.T) {
	e := newExtEnv(t)
	dst := filepath.Join(e.acc.Home, "AGENTS.md")
	p := rulePayload(domain.ToolClaude, "CLAUDE.md", "# reglas de Claude\n")
	plan := e.plan(t, app.ExtInstallRequest{}, p)
	puts := putOps(plan)
	if it := item(t, plan, "rule:claude.md"); it.Action != app.ExtInstall || it.Dest != dst || len(puts) != 1 || puts[0].Dst != dst || puts[0].Policy != fsplan.KeepExisting {
		t.Fatalf("nueva: %+v %+v", it, puts)
	}
	write(t, dst, "# las mías\n")
	plan = e.plan(t, app.ExtInstallRequest{}, p)
	if it := item(t, plan, "rule:claude.md"); it.Action != app.ExtKeep || len(plan.Install.Ops) != 0 {
		t.Errorf("existe: %+v", it)
	}
	plan = e.plan(t, app.ExtInstallRequest{Replace: true}, p)
	if it := item(t, plan, "rule:claude.md"); it.Action != app.ExtReplace || putOps(plan)[0].Policy != fsplan.Replace {
		t.Errorf("replace: %+v", it)
	}
	write(t, dst, "# reglas de Claude\n")
	if it := item(t, e.plan(t, app.ExtInstallRequest{}, p), "rule:claude.md"); it.Action != app.ExtSame {
		t.Errorf("igual: %+v", it)
	}
}

func TestExtWriteRuleWarnings(t *testing.T) {
	e := newExtEnv(t)
	big := rulePayload(domain.ToolClaude, "CLAUDE.md", strings.Repeat("x", 33<<10))
	if plan := e.plan(t, app.ExtInstallRequest{}, big); !hasWarn(plan.Warnings, domain.WarnLossy, "32 KiB") {
		t.Errorf("falta el aviso de 32 KiB: %+v", plan.Warnings)
	}
	write(t, filepath.Join(e.acc.Home, "AGENTS.override.md"), "manda\n")
	if plan := e.plan(t, app.ExtInstallRequest{}, rulePayload(domain.ToolClaude, "CLAUDE.md", "x")); !hasWarn(plan.Warnings, domain.WarnDiscarded, "tiene prioridad") {
		t.Errorf("falta el aviso del override: %+v", plan.Warnings)
	}
	ov := e.plan(t, app.ExtInstallRequest{}, rulePayload(domain.ToolCodex, "AGENTS.override.md", "manda\n"))
	if it := item(t, ov, "rule:agents.override.md"); it.Action != app.ExtSame || it.Dest != filepath.Join(e.acc.Home, "AGENTS.override.md") {
		t.Errorf("override: %+v", it)
	}
	two := e.plan(t, app.ExtInstallRequest{}, rulePayload(domain.ToolClaude, "CLAUDE.md", "a"), rulePayload(domain.ToolAgy, "GEMINI.md", "b"))
	if two.Summary.Items[1].Action != app.ExtUnsupported {
		t.Errorf("dos reglas a AGENTS.md: %+v", two.Summary.Items)
	}
	if _, err := e.tool.PlanExtensionInstall(t.Context(), e.acc, []domain.ExtPayload{rulePayload(domain.ToolClaude, "../x", "a")}, app.ExtInstallRequest{}); err == nil {
		t.Error("regla con nombre hostil")
	}
}
