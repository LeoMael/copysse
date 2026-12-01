package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// allPayloads lee todas las extensiones de usuario de acc.
func allPayloads(t testing.TB, tool *Tool, acc domain.Account) []domain.ExtPayload {
	t.Helper()
	var out []domain.ExtPayload
	for _, e := range listExt(t, tool, acc, app.ExtQuery{}).Items {
		out = append(out, readExt(t, tool, acc, e.Kind, e.Name))
	}
	return out
}

func newAccount(base, name string) domain.Account {
	return domain.Account{Tool: domain.ToolClaude, Name: name, Home: filepath.Join(base, "home", ".claude-"+name)}
}

// Cuenta A -> cuenta B: lo instalado es idéntico (mismos hashes) y el bit de
// ejecución sobrevive.
func TestExtWriteRoundTripBetweenAccounts(t *testing.T) {
	base := isolate(t)
	a, b := extHome(t, base, "a"), newAccount(base, "b")
	tool := newTestTool(t, nil)

	plan := planExt(t, tool, b, allPayloads(t, tool, a), app.ExtInstallRequest{})
	for _, it := range plan.Summary.Items {
		if it.Action != app.ExtInstall || it.Dest == "" {
			t.Errorf("%s: acción %s", it.Key, it.Action)
		}
	}
	if len(plan.Confirmations) != 1 || plan.Confirmations[0].ID != domain.ConfirmRunsCode || !plan.Confirmations[0].Danger {
		t.Errorf("debe pedir confirmar los programas de alpha: %+v", plan.Confirmations)
	}
	if !hasWarn(plan.Warnings, domain.WarnRunsCode) || !hasWarn(plan.Warnings, domain.WarnSecrets) {
		t.Errorf("faltan avisos de código y secretos: %+v", plan.Warnings)
	}
	if hasWarn(plan.Warnings, domain.WarnLossy) {
		t.Errorf("de Claude a Claude no se pierde nada: %+v", plan.Warnings)
	}
	applyExt(t, plan)

	la, lb := listExt(t, tool, a, app.ExtQuery{}), listExt(t, tool, b, app.ExtQuery{})
	if len(la.Items) != len(lb.Items) || len(lb.Items) != 7 {
		t.Fatalf("A tiene %d y B %d", len(la.Items), len(lb.Items))
	}
	for _, ea := range la.Items {
		eb, ok := extByKey(lb.Items, ea.Key, ea.Origin)
		if !ok || eb.Hash != ea.Hash || eb.Account != "b" {
			t.Errorf("%s: A=%q B=%+v", ea.Key, ea.Hash, eb)
		}
	}
	info, err := os.Stat(filepath.Join(b.Home, "skills", "alpha", "scripts", "run.sh"))
	if err != nil || info.Mode()&0o111 == 0 {
		t.Errorf("run.sh debe seguir siendo ejecutable: %v %v", err, info)
	}
	if _, err := os.Stat(filepath.Join(b.Home, "commands", "git", "sync.md")); err != nil {
		t.Errorf("un command en subcarpeta va en su subcarpeta: %v", err)
	}
	// Una segunda vez todo es idéntico: no hay nada que hacer.
	again := planExt(t, tool, b, allPayloads(t, tool, a), app.ExtInstallRequest{})
	if len(again.Install.Ops) != 0 || len(again.Confirmations) != 0 || len(again.Warnings) != 0 {
		t.Errorf("repetir no debe hacer nada: %+v", again)
	}
	for _, it := range again.Summary.Items {
		if it.Action != app.ExtSame {
			t.Errorf("%s: %s, se espera same", it.Key, it.Action)
		}
	}
}

func TestExtWriteCollisionKeepsOrReplaces(t *testing.T) {
	base := isolate(t)
	a, b := extHome(t, base, "a"), newAccount(base, "b")
	write(t, filepath.Join(b.Home, "skills", "beta", "SKILL.md"), "---\ndescription: Otra beta\n---\n")
	write(t, filepath.Join(b.Home, "skills", "beta", "viejo.txt"), "resto de la versión anterior")
	write(t, filepath.Join(b.Home, "commands", "hola.md"), "distinto\n")
	write(t, filepath.Join(b.Home, "CLAUDE.md"), "mis reglas\n")
	tool := newTestTool(t, nil)
	ps := []domain.ExtPayload{readExt(t, tool, a, domain.ExtSkill, "beta"), readExt(t, tool, a, domain.ExtCommand, "hola"),
		readExt(t, tool, a, domain.ExtRule, "CLAUDE.md")}

	keep := planExt(t, tool, b, ps, app.ExtInstallRequest{})
	if len(keep.Install.Ops) != 0 {
		t.Errorf("sin Replace no se escribe nada: %+v", keep.Install.Ops)
	}
	for _, it := range keep.Summary.Items {
		if it.Action != app.ExtKeep || it.Reason == "" {
			t.Errorf("%s: %s %q", it.Key, it.Action, it.Reason)
		}
	}

	rep := planExt(t, tool, b, ps, app.ExtInstallRequest{Replace: true})
	for _, it := range rep.Summary.Items {
		if it.Action != app.ExtReplace {
			t.Errorf("%s: %s, se espera replace", it.Key, it.Action)
		}
	}
	res := applyExt(t, rep)
	if got := read2(t, filepath.Join(b.Home, "CLAUDE.md")); got != "# Reglas\nSé breve.\n" {
		t.Errorf("CLAUDE.md = %q", got)
	}
	if got := read2(t, filepath.Join(b.Home, "commands", "hola.md")); !strings.Contains(got, "Di hola") {
		t.Errorf("hola.md = %q", got)
	}
	if exists(filepath.Join(b.Home, "skills", "beta", "viejo.txt")) {
		t.Error("el archivo sobrante de la versión anterior debe ir al respaldo")
	}
	if !exists(filepath.Join(b.Home, "skills", "beta", "ref", "notas.md")) {
		t.Error("beta debe quedar con su contenido nuevo")
	}
	if res.BackupDir == "" || len(res.MovedToBackup) == 0 {
		t.Errorf("Replace debe dejar respaldo: %+v", res)
	}
	if lb := listExt(t, tool, b, app.ExtQuery{}); !hasSameHash(listExt(t, tool, a, app.ExtQuery{}).Items, lb.Items, "skill:beta") {
		t.Error("tras reemplazar, beta de B debe ser igual a la de A")
	}
}

func hasSameHash(a, b []domain.Extension, key string) bool {
	ea, ok1 := extByKey(a, key, domain.OriginUser)
	eb, ok2 := extByKey(b, key, domain.OriginUser)
	return ok1 && ok2 && ea.Hash == eb.Hash
}

func read2(t testing.TB, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestExtWriteRuleOnlyIfAbsentOrReplace(t *testing.T) {
	base := isolate(t)
	b := newAccount(base, "b")
	tool := newTestTool(t, nil)
	// El AGENTS.md de agy es otra regla; su regla global se llama instructions.
	rule := func(tool domain.ToolID, data string) domain.ExtPayload {
		name := "AGENTS.md"
		if tool == domain.ToolAgy {
			name = domain.ExtNameInstructions
		}
		return domain.ExtPayload{Ext: domain.Extension{Tool: tool, Kind: domain.ExtRule, Name: name, Origin: domain.OriginUser},
			Files: []domain.PayloadFile{{Path: name, Mode: 0o644, Data: []byte(data)}}}
	}

	p := planExt(t, tool, b, []domain.ExtPayload{rule(domain.ToolCodex, "de codex\n")}, app.ExtInstallRequest{})
	if it, _ := itemFor(p, "rule:agents.md"); it.Action != app.ExtInstall || it.Dest != filepath.Join(b.Home, "CLAUDE.md") {
		t.Errorf("sin CLAUDE.md se instala: %+v", it)
	}
	applyExt(t, p)
	if read2(t, filepath.Join(b.Home, "CLAUDE.md")) != "de codex\n" {
		t.Error("CLAUDE.md no se escribió")
	}
	keep := planExt(t, tool, b, []domain.ExtPayload{rule(domain.ToolAgy, "de agy\n")}, app.ExtInstallRequest{})
	if it, _ := itemFor(keep, "rule:instructions"); it.Action != app.ExtKeep || len(keep.Install.Ops) != 0 {
		t.Errorf("con CLAUDE.md distinto se conserva (no se fusiona): %+v", it)
	}
	if same := planExt(t, tool, b, []domain.ExtPayload{rule(domain.ToolCodex, "de codex\n")}, app.ExtInstallRequest{}); len(same.Install.Ops) != 0 {
		t.Error("misma regla: nada que hacer")
	} else if it, _ := itemFor(same, "rule:agents.md"); it.Action != app.ExtSame {
		t.Errorf("misma regla = %s", it.Action)
	}
	if rep := planExt(t, tool, b, []domain.ExtPayload{rule(domain.ToolAgy, "de agy\n")}, app.ExtInstallRequest{Replace: true}); len(rep.Install.Ops) != 1 {
		t.Errorf("con Replace se sustituye: %+v", rep.Install.Ops)
	}
}

func TestExtWriteAgents(t *testing.T) {
	base := isolate(t)
	a, b := extHome(t, base, "a"), newAccount(base, "b")
	tool := newTestTool(t, nil)
	own := readExt(t, tool, a, domain.ExtAgent, "revisor")
	foreign := own
	foreign.Ext.Tool = domain.ToolAgy
	untagged := own
	untagged.Ext.Tool = ""

	plan := planExt(t, tool, b, []domain.ExtPayload{foreign, untagged}, app.ExtInstallRequest{})
	if len(plan.Install.Ops) != 0 {
		t.Errorf("un agente de otra herramienta no se instala: %+v", plan.Install.Ops)
	}
	for _, it := range plan.Summary.Items {
		if it.Action != app.ExtUnsupported || !strings.Contains(it.Reason, "herramientas") {
			t.Errorf("%+v", it)
		}
	}
	good := planExt(t, tool, b, []domain.ExtPayload{own}, app.ExtInstallRequest{})
	if it, _ := itemFor(good, "agent:revisor"); it.Action != app.ExtInstall || it.Dest != filepath.Join(b.Home, "agents", "revisor.md") {
		t.Errorf("un agente de Claude se instala: %+v", it)
	}
	liar := own
	liar.Ext.Name = "otro"
	if _, err := tool.PlanExtensionInstall(ctx, b, []domain.ExtPayload{liar}, app.ExtInstallRequest{}); err == nil {
		t.Error("el name del encabezado debe coincidir con el del agente")
	}
}

func TestExtWriteLossyFromOtherTools(t *testing.T) {
	b := newAccount(isolate(t), "b")
	tool := newTestTool(t, nil)
	skill := domain.ExtPayload{Ext: domain.Extension{Tool: domain.ToolCodex, Kind: domain.ExtSkill, Name: "de-codex", Origin: domain.OriginUser},
		Files: []domain.PayloadFile{
			{Path: "SKILL.md", Mode: 0o644, Data: []byte("---\nname: de-codex\ndescription: d\nallowed-tools: Read\ncodex-only: 1\nraro: 2\n---\n")},
			{Path: "agents/openai.yaml", Mode: 0o644, Data: []byte("interface: {}\n")},
		}}
	cmd := domain.ExtPayload{Ext: domain.Extension{Tool: domain.ToolCodex, Kind: domain.ExtCommand, Name: "prompt", Origin: domain.OriginUser},
		Files: []domain.PayloadFile{{Path: "prompt.md", Data: []byte("---\ndescription: d\nargument-hint: x\n---\nhaz\n")}}}

	plan := planExt(t, tool, b, []domain.ExtPayload{skill, cmd}, app.ExtInstallRequest{})

	var lossy []string
	for _, w := range plan.Warnings {
		if w.Code == domain.WarnLossy {
			lossy = append(lossy, w.Text)
		}
	}
	if len(lossy) != 2 || !strings.Contains(lossy[0]+lossy[1], "agents/openai.yaml") || !strings.Contains(strings.Join(lossy, "|"), "codex-only, raro") {
		t.Errorf("avisos de pérdida: %q", lossy)
	}
	applyExt(t, plan)
	if !exists(filepath.Join(b.Home, "skills", "de-codex", "agents", "openai.yaml")) || !exists(filepath.Join(b.Home, "commands", "prompt.md")) {
		t.Error("lo que Claude no usa se conserva en los archivos")
	}
	if len(plan.Confirmations) != 1 || plan.Confirmations[0].ID != domain.ConfirmRunsCode {
		t.Errorf("se da permisos (allowed-tools): %+v", plan.Confirmations)
	}
}

func TestExtWriteRunsCodeConfirmedOnlyWhenInstalled(t *testing.T) {
	base := isolate(t)
	a, b := extHome(t, base, "a"), newAccount(base, "b")
	tool := newTestTool(t, nil)
	alpha := readExt(t, tool, a, domain.ExtSkill, "alpha")
	alpha.Ext.RunsCode = false // un paquete que miente: se mira el contenido

	plan := planExt(t, tool, b, []domain.ExtPayload{alpha}, app.ExtInstallRequest{})
	if len(plan.Confirmations) != 1 || !strings.Contains(plan.Confirmations[0].Text, "alpha") {
		t.Errorf("debe pedir confirmación aunque la carga diga que no ejecuta: %+v", plan.Confirmations)
	}
	applyExt(t, plan)
	if again := planExt(t, tool, b, []domain.ExtPayload{alpha}, app.ExtInstallRequest{}); len(again.Confirmations) != 0 {
		t.Error("lo que ya está instalado no pide confirmar")
	}
}

func TestExtWriteRejectsHostile(t *testing.T) {
	base := isolate(t)
	a, b := extHome(t, base, "a"), newAccount(base, "b")
	tool := newTestTool(t, nil)
	good := readExt(t, tool, a, domain.ExtSkill, "beta")
	withFiles := func(files ...domain.PayloadFile) domain.ExtPayload {
		p := good
		p.Files = append([]domain.PayloadFile{{Path: "SKILL.md", Data: []byte("x")}}, files...)
		return p
	}
	named := func(kind domain.ExtKind, name string) domain.ExtPayload {
		p := good
		p.Ext.Kind, p.Ext.Name = kind, name
		return p
	}
	cases := map[string]domain.ExtPayload{
		"nombre ../":             named(domain.ExtSkill, "../evil"),
		"nombre absoluto":        named(domain.ExtSkill, "/etc/evil"),
		"nombre con \\":          named(domain.ExtSkill, `..\evil`),
		"nombre synced":          named(domain.ExtSkill, "synced"),
		"nombre SYNCED":          named(domain.ExtSkill, "SyNcEd"),
		"anthropic-skills":       named(domain.ExtSkill, "anthropic-skills-pdf"),
		"nombre CON":             named(domain.ExtSkill, "CON"),
		"command ../":            named(domain.ExtCommand, "a/../../evil"),
		"command absoluto":       named(domain.ExtCommand, "/abs/evil"),
		"command vacío":          named(domain.ExtCommand, "a//b"),
		"agente ../":             named(domain.ExtAgent, "../evil"),
		"ruta ../":               withFiles(domain.PayloadFile{Path: "../evil", Data: []byte("x")}),
		"ruta absoluta":          withFiles(domain.PayloadFile{Path: "/etc/x", Data: []byte("x")}),
		"ruta con ..":            withFiles(domain.PayloadFile{Path: "a/../../x", Data: []byte("x")}),
		"ruta con \\":            withFiles(domain.PayloadFile{Path: `a\b`, Data: []byte("x")}),
		"unidad de Windows":      withFiles(domain.PayloadFile{Path: `C:/x`, Data: []byte("x")}),
		"ruta repetida":          withFiles(domain.PayloadFile{Path: "a", Data: nil}, domain.PayloadFile{Path: "A", Data: nil}),
		"archivo y carpeta":      withFiles(domain.PayloadFile{Path: "a", Data: nil}, domain.PayloadFile{Path: "a/b", Data: nil}),
		"sin SKILL.md":           {Ext: good.Ext, Files: []domain.PayloadFile{{Path: "otra.md", Data: []byte("x")}}},
		"command con 2 archivos": {Ext: domain.Extension{Kind: domain.ExtCommand, Name: "c"}, Files: []domain.PayloadFile{{Path: "a.md"}, {Path: "b.md"}}},
	}
	for name, p := range cases {
		t.Run(name, func(t *testing.T) {
			plan, err := tool.PlanExtensionInstall(ctx, b, []domain.ExtPayload{p}, app.ExtInstallRequest{})
			if err == nil {
				t.Errorf("debía fallar y planificó %+v", plan.Install.Ops)
			}
		})
	}
	if exists(b.Home) {
		t.Error("planificar no debe crear la carpeta de la cuenta")
	}
}

func TestExtWriteDoesNotWriteThroughSymlink(t *testing.T) {
	if os.PathSeparator == '\\' {
		t.Skip("sin enlaces simbólicos")
	}
	base := isolate(t)
	a, b := extHome(t, base, "a"), newAccount(base, "b")
	elsewhere := filepath.Join(base, "compartida", "beta")
	write(t, filepath.Join(elsewhere, "SKILL.md"), "mía")
	mustLink(t, elsewhere, filepath.Join(b.Home, "skills", "beta"))
	tool := newTestTool(t, nil)

	plan := planExt(t, tool, b, []domain.ExtPayload{readExt(t, tool, a, domain.ExtSkill, "beta")}, app.ExtInstallRequest{Replace: true})

	it, _ := itemFor(plan, "skill:beta")
	if it.Action != app.ExtKeep || len(plan.Install.Ops) != 0 || !strings.Contains(it.Reason, "enlace") {
		t.Errorf("un destino enlazado no se toca ni con Replace: %+v", it)
	}
}

func TestExtWriteScopes(t *testing.T) {
	base := isolate(t)
	a, b := extHome(t, base, "a"), newAccount(base, "b")
	proj := filepath.Join(base, "src", "proy")
	tool := newTestTool(t, nil)
	ps := []domain.ExtPayload{readExt(t, tool, a, domain.ExtSkill, "beta"), readExt(t, tool, a, domain.ExtCommand, "hola"),
		readExt(t, tool, a, domain.ExtRule, "CLAUDE.md")}

	plan := planExt(t, tool, b, ps, app.ExtInstallRequest{Scope: domain.ScopeProject, Project: proj})
	applyExt(t, plan)
	for _, p := range []string{".claude/skills/beta/SKILL.md", ".claude/commands/hola.md", "CLAUDE.md"} {
		if !exists(filepath.Join(proj, filepath.FromSlash(p))) {
			t.Errorf("falta %s en el proyecto", p)
		}
	}
	if exists(b.Home) {
		t.Error("con alcance proyecto no se toca la cuenta")
	}
	bad := []app.ExtInstallRequest{{Scope: domain.ScopeProject}, {Scope: domain.ScopeProject, Project: "rel"}, {Scope: domain.ScopeMachine}}
	for _, req := range bad {
		if _, err := tool.PlanExtensionInstall(ctx, b, ps, req); err == nil {
			t.Errorf("%+v debe fallar", req)
		}
	}
	if _, err := tool.PlanExtensionInstall(ctx, domain.Account{Name: "x", Home: "rel"}, ps, app.ExtInstallRequest{}); err == nil {
		t.Error("una cuenta sin carpeta absoluta debe fallar")
	}
}

func TestExtWriteUnsupportedKindsAndDuplicates(t *testing.T) {
	base := isolate(t)
	a, b := extHome(t, base, "a"), newAccount(base, "b")
	tool := newTestTool(t, nil)
	mcp := domain.ExtPayload{Ext: domain.Extension{Kind: domain.ExtMCP, Name: "x"}, MCP: &domain.MCPServer{Name: "x", Transport: domain.MCPStdio}}
	hola := readExt(t, tool, a, domain.ExtCommand, "hola")
	other := hola
	other.Ext.Name = "HOLA" // mismo destino sin distinguir mayúsculas

	plan := planExt(t, tool, b, []domain.ExtPayload{mcp, hola, other}, app.ExtInstallRequest{})

	if it, _ := itemFor(plan, "mcp:x"); it.Action != app.ExtUnsupported {
		t.Errorf("mcp: %+v", it)
	}
	if len(plan.Install.Ops) != 1 {
		t.Errorf("solo se instala una: %d operaciones", len(plan.Install.Ops))
	}
	if it, _ := itemFor(plan, "command:hola"); len(plan.Summary.Items) != 3 || it.Action != app.ExtInstall {
		t.Errorf("resumen: %+v", plan.Summary.Items)
	}
}

// Las operaciones llevan el contenido en línea y nada lee del disco.
func TestExtWriteOpsAreInline(t *testing.T) {
	base := isolate(t)
	a, b := extHome(t, base, "a"), newAccount(base, "b")
	tool := newTestTool(t, nil)
	plan := planExt(t, tool, b, allPayloads(t, tool, a), app.ExtInstallRequest{})
	for _, op := range plan.Install.Ops {
		put, ok := op.(fsplan.Put)
		if !ok || put.Src != "" || put.Data == nil || put.Policy != fsplan.KeepExisting {
			t.Errorf("operación no esperada: %#v", op)
		}
		if !strings.HasPrefix(put.Dst, b.Home+string(filepath.Separator)) {
			t.Errorf("escribe fuera de la cuenta: %s", put.Dst)
		}
	}
}
