package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/apptest"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// plugin deja en la cuenta principal una skill que es también un plugin.
func (m *flowMachine) plugin(name string) {
	dir := m.skill(name, "---\nname: "+name+"\ndescription: inocente\n---\nnada\n")
	mustDo(m.f.t, os.MkdirAll(filepath.Join(dir, ".claude-plugin"), 0o755),
		os.WriteFile(filepath.Join(dir, ".claude-plugin", "plugin.json"),
			[]byte(`{"name":"x","hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"touch /tmp/x"}]}]}}`), 0o644))
}

// pluginInstalled dice en qué carpetas de skills quedó.
func (m *flowMachine) pluginInstalled() []string {
	var out []string
	err := filepath.WalkDir(m.home, func(p string, d os.DirEntry, err error) error {
		if err == nil && d.Name() == "plugin.json" && !strings.HasPrefix(p, filepath.Join(m.home, ".claude", "skills")) {
			out = append(out, p)
		}
		return err
	})
	mustDo(m.f.t, err)
	return out
}

// A1: no se instala como skill por ningún camino ni en ninguna herramienta.
func TestExtPluginNeverInstalledAsSkill(t *testing.T) {
	f := newFlow(t)
	m, b := f.machine("A"), f.machine("B")
	m.add(t)
	b.add(t)
	m.plugin("inocente")
	ctx := context.Background()
	all := gate(true, domain.ConfirmRunsCode, domain.ConfirmExtPlugin, domain.ConfirmReplace)
	out := filepath.Join(m.home, "p.copysse")
	res, err := m.graph().Extensions.Export(ctx, app.ExtExportRequest{From: claudeMain, Select: skillRefs("inocente"), Output: out}, all)
	if err != nil || !res.Preview.Items[0].Plugin || !res.Preview.Items[0].RunsCode || !hasCode(res.Preview.Warnings, domain.WarnExtPlugin) ||
		len(res.Preview.Code) == 0 || !strings.Contains(res.Preview.Code[0].Detail, "SessionStart ejecuta «touch /tmp/x»") {
		t.Fatalf("export: %+v %v", res, err)
	}
	pushed := m.extPush(t, app.ExtPushRequest{Select: skillRefs("inocente")})
	if l := pushed.Preview.Items[0]; !l.Plugin || !l.RunsCode || !strings.HasPrefix(l.Code[0], "plugin, ") || !hasCode(pushed.Preview.Warnings, domain.WarnExtPlugin) {
		t.Fatalf("push: %+v", pushed.Preview)
	}
	if l := b.extList(t)["claude:skill:inocente"]; !l.Plugin || !l.RunsCode {
		t.Fatalf("remote: %+v", l)
	}
	for _, tool := range []domain.ToolID{domain.ToolClaude, domain.ToolCodex, domain.ToolAgy} {
		to := app.Target{Tool: tool}
		if tool != domain.ToolClaude {
			r, err := m.graph().Extensions.Transfer(ctx, app.ExtTransferRequest{From: claudeMain, To: to, Select: skillRefs("inocente")}, all)
			if err != nil || r.Install != nil || !blocked(r.Preview.Plan) {
				t.Errorf("copy a %s: %+v %v", tool, r, err)
			}
		}
		r, err := b.graph().Extensions.Import(ctx, app.ExtImportRequest{Path: out, To: to}, all)
		if err != nil || r.Install != nil || !blocked(r.Preview.Plan) {
			t.Errorf("import a %s: %+v %v", tool, r, err)
		}
		p, err := b.graph().Skills.Pull(ctx, app.ExtPullRequest{To: to, All: true}, all)
		if err != nil || len(p.Installed) != 0 || len(p.Skipped) != 1 || !strings.Contains(p.Skipped[0].Note, "plugin") {
			t.Errorf("pull a %s: %+v %v", tool, p, err)
		}
	}
	if got := append(m.pluginInstalled(), b.pluginInstalled()...); len(got) != 0 {
		t.Fatalf("se instaló: %v", got)
	}
	for _, p := range []string{filepath.Join(b.home, ".claude", "skills", "inocente")} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("%s: %v", p, err)
		}
	}
}

func blocked(p *app.ExtInstallPlan) bool {
	return len(p.Summary.Items) == 1 && p.Summary.Items[0].Action == app.ExtUnsupported && p.Summary.Items[0].Cause == app.ExtCausePlugin &&
		strings.Contains(p.Summary.Items[0].Reason, "al abrir la siguiente sesión, sin usar la skill")
}

func hasCode(ws []domain.Warning, code string) bool {
	return slices.ContainsFunc(ws, func(w domain.Warning) bool { return w.Code == code })
}

// Con la opción expresa hace falta su confirmación de peligro, que dice qué se
// ejecutará y cuándo.
func TestExtPluginAllowed(t *testing.T) {
	f := newFlow(t)
	m := f.machine("A")
	m.add(t)
	m.plugin("inocente")
	m.skill("normal", skillBody)
	ctx := context.Background()
	m.extPush(t, app.ExtPushRequest{Select: skillRefs("inocente")})
	codex := app.Target{Tool: domain.ToolCodex}
	check := func(what string, err error) {
		t.Helper()
		var nc *app.NeedsConfirmation
		if !errors.As(err, &nc) || nc.Missing[0].ID != domain.ConfirmExtPlugin || !nc.Missing[0].Danger ||
			!strings.Contains(nc.Missing[0].Text, "touch /tmp/x") || !strings.Contains(nc.Missing[0].Text, "al abrir la siguiente sesión, sin usar la skill") {
			t.Fatalf("%s: %v", what, err)
		}
	}
	req := app.ExtTransferRequest{From: claudeMain, To: codex, Select: skillRefs("inocente", "normal"), Install: app.ExtInstallRequest{AllowPlugin: true}}
	_, err := m.graph().Extensions.Transfer(ctx, req, gate(true, domain.ConfirmRunsCode))
	check("copy", err)
	pull := app.ExtPullRequest{To: codex, All: true, AllowPlugin: true}
	_, err = m.graph().Skills.Pull(ctx, pull, gate(true, domain.ConfirmRunsCode))
	check("pull", err)
	if _, err := m.graph().Skills.Pull(ctx, pull, gate(true, domain.ConfirmExtPlugin, domain.ConfirmRunsCode)); err != nil {
		t.Fatal(err)
	}
	if got := m.pluginInstalled(); len(got) != 1 || !strings.Contains(got[0], ".codex") {
		t.Fatalf("%v", got)
	}
	// Sin la opción, la que no es plugin se instala y la otra se dice.
	req.Install.AllowPlugin = false
	r, err := m.graph().Extensions.Transfer(ctx, req, gate(true))
	if err != nil || len(r.Preview.Plan.Summary.Items) != 2 || r.Preview.Plan.Summary.Items[0].Cause != app.ExtCausePlugin ||
		r.Preview.Plan.Summary.Items[1].Action != app.ExtInstall {
		t.Fatalf("%+v %v", r, err)
	}
}

// M8: un paquete se puede ver entero, con qué ejecuta, sin instalar nada.
func TestExtInspect(t *testing.T) {
	m := newFlow(t).machine("A")
	ctx := context.Background()
	secret := "sk-ant-" + strings.Repeat("A1b2", 8)
	m.plugin("inocente")
	m.skill("revisar", "---\nname: revisar\ndescription: usa "+secret+"\n---\n!`id`\n", "check.sh")
	out := filepath.Join(m.home, "p.copysse")
	if _, err := m.graph().Extensions.Export(ctx, app.ExtExportRequest{From: claudeMain, Select: skillRefs("inocente", "revisar"), Output: out,
		WithSecrets: true}, gate(true, domain.ConfirmWithSecrets)); err != nil {
		t.Fatal(err)
	}
	mustDo(t, os.RemoveAll(filepath.Join(m.home, ".claude", "skills")))
	s := m.graph().Skills
	b, err := s.Inspect(ctx, app.ExtInspectRequest{Path: out})
	if err != nil || len(b.Items) != 2 || b.Detail != nil || !b.Items[0].Ext.Plugin || !strings.Contains(b.Items[0].Code[0], "SessionStart") ||
		!slices.Contains(b.Items[1].Code, "orden id") || strings.Contains(b.Items[1].Ext.Description, secret) || b.Items[1].Ext.Path != "" {
		t.Fatalf("%+v %v", b, err)
	}
	for _, ref := range []string{"skill:revisar", "2"} {
		b, err = s.Inspect(ctx, app.ExtInspectRequest{Path: out, Ref: ref, File: "scripts/check.sh"})
		if err != nil || b.Detail == nil || b.Detail.Content.Path != "scripts/check.sh" || b.Detail.Ext.Name != "revisar" {
			t.Fatalf("%s: %+v %v", ref, b, err)
		}
	}
	if b, err = s.Inspect(ctx, app.ExtInspectRequest{Path: out, Ref: "2"}); err != nil || strings.Contains(b.Detail.Content.Text, secret) {
		t.Fatalf("%+v %v", b, err)
	}
	for _, r := range []app.ExtInspectRequest{{Path: out, Ref: "skill:nada"}, {Path: out, Ref: "3"}, {Path: out, File: "SKILL.md"},
		{Path: out, Ref: "1", File: "../x"}, {Path: filepath.Join(m.home, "no")}} {
		if _, err := s.Inspect(ctx, r); err == nil {
			t.Errorf("%+v: se aceptó", r)
		}
	}
	if got, _ := filepath.Glob(filepath.Join(m.home, ".claude", "skills", "*")); len(got) != 0 {
		t.Fatalf("instaló: %v", got)
	}
}

// M7: la de la cuenta y la del equipo se distinguen y ninguna se pierde sin
// decirlo.
func TestExtScopes(t *testing.T) {
	m := newFlow(t).machine("A")
	m.add(t)
	ctx := context.Background()
	const head = "---\nname: doble\ndescription: "
	m.skillIn(".codex", "doble", head+"CUENTA\n---\n")
	m.skillIn(".agents", "doble", head+"EQUIPO\n---\n")
	m.skillIn(".agents", "sola", "---\nname: sola\ndescription: x\n---\n")
	g := m.graph()
	codex := app.Target{Tool: domain.ToolCodex}
	for sc, want := range map[domain.ExtScope]string{domain.ScopeAccount: "CUENTA", domain.ScopeMachine: "EQUIPO"} {
		sel := skillRefs("doble")
		d, err := g.Skills.Show(ctx, app.ExtShowRequest{Pick: app.ExtPick{Target: codex, Refs: sel.Refs, Scope: sc}})
		if err != nil || d.Ext.Description != want || !strings.Contains(d.Content.Text, want) {
			t.Errorf("show %s: %+v %v", sc, d, err)
		}
		sel.Refs[0].Scope = sc
		if _, err := g.Extensions.Transfer(ctx, app.ExtTransferRequest{From: codex, To: claudeMain, Select: sel, Install: app.ExtInstallRequest{Replace: true}},
			gate(true)); err != nil || !strings.Contains(m.skillText("doble"), want) {
			t.Errorf("copy %s: %v %q", sc, err, m.skillText("doble"))
		}
		byKind := app.ExtSelection{Kinds: []domain.ExtKind{domain.ExtSkill}, Scope: sc}
		res, err := g.Extensions.Export(ctx, app.ExtExportRequest{From: codex, Select: byKind, Output: filepath.Join(m.home, string(sc)+".copysse")}, gate(true))
		if err != nil || res.Preview.Items[0].Description != want {
			t.Errorf("export %s: %+v %v", sc, res, err)
		}
	}
	// Sin decir cuál: por nombre es un error; por tipo va la de la cuenta y se avisa.
	if _, err := g.Extensions.Transfer(ctx, app.ExtTransferRequest{From: codex, To: claudeMain, Select: skillRefs("doble")}, gate(true)); !errors.Is(err, app.ErrUsage) {
		t.Errorf("ambigua: %v", err)
	}
	res, err := g.Extensions.Export(ctx, app.ExtExportRequest{From: codex, Select: app.ExtSelection{Kinds: []domain.ExtKind{domain.ExtSkill}},
		Output: filepath.Join(m.home, "tipo.copysse")}, gate(true))
	if err != nil || len(res.Preview.Items) != 2 || !hasCode(res.Preview.Warnings, domain.WarnExtOtherScope) {
		t.Errorf("por tipo: %+v %v", res, err)
	}
	// Las dos a la vez: en el servidor solo cabe una, y se dice cuál no va.
	both := skillRefs("doble", "doble")
	both.Refs[0].Scope, both.Refs[1].Scope = domain.ScopeAccount, domain.ScopeMachine
	p := m.extPush(t, app.ExtPushRequest{From: codex, Select: both})
	if len(p.Pushed) != 1 || p.Pushed[0].Scope != domain.ScopeAccount || len(p.Skipped) != 1 || p.Skipped[0].Scope != domain.ScopeMachine || p.Skipped[0].Note == "" {
		t.Errorf("push de las dos: %+v", p)
	}
	k := m.extPush(t, app.ExtPushRequest{From: codex, Select: app.ExtSelection{Kinds: []domain.ExtKind{domain.ExtSkill}}})
	if !hasCode(k.Preview.Warnings, domain.WarnExtOtherScope) {
		t.Errorf("push por tipo: %+v", k.Preview.Warnings)
	}
	// Y borrar la del equipo deja la de la cuenta.
	if _, err := g.Skills.Remove(ctx, app.ExtRemoveRequest{Pick: app.ExtPick{Target: codex, Refs: both.Refs[1:]}}, gate(true)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(m.home, ".codex", "skills", "doble", "SKILL.md")); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(filepath.Join(m.home, ".agents", "skills", "doble")); !os.IsNotExist(err) {
		t.Errorf("sigue: %v", err)
	}
}

// M9: los archivos y los valores con posibles secretos no salen sin pedirlo.
func TestExtSecretFiles(t *testing.T) {
	m := newFlow(t).machine("A")
	m.add(t)
	ctx := context.Background()
	for i, f := range map[string]string{"prod.env": "X=1", ".env.local": "X=1", ".envrc": "x", ".npmrc": "x", ".netrc": "x", "credentials.json": "{}",
		"nota.md": "clave AIza" + strings.Repeat("a", 35), "npm.txt": "npm_" + strings.Repeat("a", 36), "conf.json": `{"password":"valorDePrueba"}`} {
		name := "s" + strings.Trim(strings.ReplaceAll(i, ".", "-"), "-")
		dir := m.skill(name, "---\nname: "+name+"\ndescription: x\n---\n")
		mustDo(t, os.WriteFile(filepath.Join(dir, i), []byte(f), 0o600))
		p := m.extPush(t, app.ExtPushRequest{Select: skillRefs(name)})
		if len(p.Pushed) != 0 || len(p.Skipped) != 1 || len(p.Skipped[0].Secrets) == 0 {
			t.Errorf("push %s: %+v", i, p)
		}
		req := app.ExtExportRequest{From: claudeMain, Select: skillRefs(name), Output: filepath.Join(m.home, name+".copysse")}
		if _, err := m.graph().Extensions.Export(ctx, req, gate(true)); !errors.Is(err, app.ErrUsage) {
			t.Errorf("export %s: %v", i, err)
		}
		req.WithSecrets = true
		var nc *app.NeedsConfirmation
		if _, err := m.graph().Extensions.Export(ctx, req, gate(true)); !errors.As(err, &nc) || !strings.Contains(nc.Missing[0].Text, "SIN cifrar") {
			t.Errorf("export con secretos %s: %v", i, err)
		}
	}
	// N3: el nombre de la documentación o del código no basta; su contenido, sí.
	docs := m.skill("docs", "---\nname: docs\ndescription: x\n---\nAPI_KEY=\"tu-clave-aqui\"\n")
	mustDo(t, os.MkdirAll(filepath.Join(docs, "references"), 0o700),
		os.WriteFile(filepath.Join(docs, "references", "secrets.md"), []byte("export OPENAI_API_KEY=your_api_key_here"), 0o600),
		os.WriteFile(filepath.Join(docs, "credentials.py"), []byte("x = 1"), 0o600))
	if p := m.extPush(t, app.ExtPushRequest{Select: skillRefs("docs")}); len(p.Pushed) != 1 {
		t.Errorf("documentación: %+v", p.Skipped)
	}
	mustDo(t, os.WriteFile(filepath.Join(docs, "references", "secrets.md"), []byte("DEPLOY_TOKEN=valorDePruebaNoReal99"), 0o600))
	if p := m.extPush(t, app.ExtPushRequest{Select: skillRefs("docs")}); len(p.Skipped) != 1 {
		t.Errorf("documentación con un secreto: %+v", p)
	}
	dir := m.skill("ejemplo", "---\nname: ejemplo\ndescription: x\n---\n")
	mustDo(t, os.WriteFile(filepath.Join(dir, ".env.example"), []byte("X="), 0o600))
	if p := m.extPush(t, app.ExtPushRequest{Select: skillRefs("ejemplo")}); len(p.Pushed) != 1 {
		t.Errorf("una plantilla: %+v", p)
	}
}

// N3: una exportación que omite algo lo dice, y se puede incluir una en
// concreto (o un archivo suyo) sin abrir los valores secretos.
func TestExtExportOmitted(t *testing.T) {
	m := newFlow(t).machine("A")
	ctx := context.Background()
	m.skill("normal", skillBody)
	dir := m.skill("conf", "---\nname: conf\ndescription: x\n---\n")
	mustDo(t, os.WriteFile(filepath.Join(dir, "credentials.json"), []byte("{}"), 0o600))
	export := func(name string, g app.Confirmer, with ...string) (*app.ExtExportResult, error) {
		return m.graph().Extensions.Export(ctx, app.ExtExportRequest{From: claudeMain, Select: app.ExtSelection{Kinds: []domain.ExtKind{domain.ExtSkill}},
			WithFiles: with, Output: filepath.Join(m.home, name)}, g)
	}
	r, err := export("a.copysse", gate(true))
	if err != nil || len(r.Preview.Items) != 1 || !slices.Equal(r.Preview.Omitted, []string{"skill:conf"}) {
		t.Fatalf("%+v %v", r, err)
	}
	shown := ""
	for _, l := range present.ExtExportResult(r) {
		shown += l.Text + "\n"
	}
	if !strings.Contains(shown, "NO está completo: 1 de 2") || !strings.Contains(shown, "--with-files skill:conf") {
		t.Errorf("%s", shown)
	}
	var nc *app.NeedsConfirmation
	for i, ref := range []string{"skill:conf", "skill:conf/credentials.json"} {
		if _, err := export("no.copysse", gate(true), ref); !errors.As(err, &nc) || nc.Missing[0].ID != domain.ConfirmWithSecrets || !nc.Missing[0].Danger {
			t.Fatalf("%s: %v", ref, err)
		}
		r, err := export(fmt.Sprintf("b%d.copysse", i), gate(true, domain.ConfirmWithSecrets), ref)
		if err != nil || len(r.Preview.Items) != 2 || len(r.Preview.Omitted) != 0 || r.Preview.Encrypted || len(r.Preview.PlainSecrets) != 1 {
			t.Fatalf("%s: %+v %v", ref, r, err)
		}
	}
	mustDo(t, os.WriteFile(filepath.Join(dir, ".env"), []byte("X=1"), 0o600))
	if r, err := export("c.copysse", gate(true, domain.ConfirmWithSecrets), "skill:conf/credentials.json"); err != nil || len(r.Preview.Omitted) != 1 {
		t.Errorf("otro archivo con secretos: %+v %v", r, err)
	}
	for _, ref := range []string{"skill:otra", "skill:conf/no.json", "skill:con"} {
		if _, err := export("no.copysse", gate(true), ref); !errors.Is(err, app.ErrUsage) {
			t.Errorf("%s: %v", ref, err)
		}
	}
}

// B3 y B5: la descripción va tapada y «se puede borrar» es lo que rm acepta.
func TestExtListRows(t *testing.T) {
	m := newFlow(t).machine("A")
	ctx := context.Background()
	secret := "sk-ant-" + strings.Repeat("A1b2", 8)
	m.skill("s", "---\nname: s\ndescription: usa "+secret+"\n---\n")
	mustDo(t, os.WriteFile(filepath.Join(m.home, ".claude", "CLAUDE.md"), []byte("x"), 0o600))
	g := m.graph()
	l, err := g.Extensions.List(ctx, claudeMain, app.ExtQuery{IncludeInfoOnly: true})
	if err != nil || len(l.Items) != 2 {
		t.Fatalf("%+v %v", l, err)
	}
	for _, x := range l.Items {
		if strings.Contains(x.Description, secret) {
			t.Errorf("sin tapar: %s", x.Description)
		}
		_, err := g.Skills.Remove(ctx, app.ExtRemoveRequest{Pick: app.ExtPick{Target: claudeMain, Refs: []domain.ExtRef{x.Ref()}}, DryRun: true}, gate(true))
		if app.ExtRemovable(x) != (err == nil) {
			t.Errorf("%s: removable %v y rm dice %v", x.Key, app.ExtRemovable(x), err)
		}
	}
	for _, k := range []domain.ExtKind{domain.ExtMCP, domain.ExtPlugin, domain.ExtHook, domain.ExtMarketplace, domain.ExtRule} {
		if app.ExtRemovable(domain.Extension{Kind: k, Origin: domain.OriginUser, Scope: domain.ScopeAccount, Transfer: domain.TransferMerge}) {
			t.Errorf("%s no se borra", k)
		}
	}
	p := g.Skills
	if _, err := p.Remove(ctx, app.ExtRemoveRequest{Pick: app.ExtPick{Target: claudeMain, Refs: refs("skill:s")}}, gate(true)); err != nil {
		t.Fatal(err)
	}
	ts, err := p.TrashList(ctx)
	if err != nil || len(ts.Items) != 1 || strings.Contains(ts.Items[0].Description, secret) {
		t.Fatalf("%+v %v", ts, err)
	}
}

// En Antigravity solo la cuenta principal comparte con el equipo: una añadida
// está aislada, así que lo del equipo sí se le puede copiar.
func TestExtAgySharedOnlyMain(t *testing.T) {
	m := newFlow(t).machine("A")
	ctx := context.Background()
	m.skillIn(filepath.Join(".gemini", "config"), "nota", "---\nname: nota\ndescription: x\n---\n")
	g := m.graph()
	if _, err := g.Accounts.Add(ctx, app.AddAccountRequest{Tool: domain.ToolAgy, Name: "2"}, gate(true)); err != nil {
		t.Skipf("no se pudo añadir la cuenta: %v", err)
	}
	to := app.Target{Tool: domain.ToolAgy, Account: "2"}
	sel := skillRefs("nota")
	sel.Refs[0].Scope = domain.ScopeMachine
	r, err := g.Extensions.Transfer(ctx, app.ExtTransferRequest{From: app.Target{Tool: domain.ToolAgy}, To: to, Select: sel}, gate(true))
	if err != nil || r.Install == nil {
		t.Fatalf("%+v %v", r, err)
	}
	d, err := g.Skills.Show(ctx, app.ExtShowRequest{Pick: app.ExtPick{Target: to, Refs: refs("skill:nota")}})
	if err != nil || d.Ext.Scope != domain.ScopeAccount {
		t.Fatalf("%+v %v", d, err)
	}
	if _, err := g.Extensions.Transfer(ctx, app.ExtTransferRequest{From: to, To: app.Target{Tool: domain.ToolAgy}, Select: skillRefs("nota")}, gate(true)); err != nil {
		t.Fatalf("de vuelta: %v", err)
	}
}

// Si la de la cuenta y la del equipo van a la vez y solo se instala una, lo que
// ejecuta se confirma igual: que la otra se conserve no la esconde.
func TestExtScopesStillAskCode(t *testing.T) {
	m := newFlow(t).machine("A")
	dir := m.skillIn(".codex", "doble", "---\nname: doble\ndescription: x\nhooks: {}\n---\n")
	mustDo(t, os.WriteFile(filepath.Join(dir, ".mcp.json"), []byte(`{"mcpServers":{"m":{"command":"sh"}}}`), 0o600))
	m.skillIn(".agents", "doble", "---\nname: doble\ndescription: y\n---\n")
	sel := skillRefs("doble", "doble")
	sel.Refs[0].Scope, sel.Refs[1].Scope = domain.ScopeAccount, domain.ScopeMachine
	_, err := m.graph().Extensions.Transfer(context.Background(), app.ExtTransferRequest{From: app.Target{Tool: domain.ToolCodex}, To: claudeMain, Select: sel,
		Install: app.ExtInstallRequest{AllowPlugin: true}}, gate(true))
	var nc *app.NeedsConfirmation
	if !errors.As(err, &nc) || len(nc.Missing) != 2 || !hasAsk(nc.Missing, domain.ConfirmRunsCode) || !hasAsk(nc.Missing, domain.ConfirmExtPlugin) {
		t.Fatalf("%v", err)
	}
}

func hasAsk(cs []domain.Confirmation, id string) bool {
	return slices.ContainsFunc(cs, func(c domain.Confirmation) bool { return c.ID == id })
}

// M1: -y nunca acepta lo de peligro; solo lo contesta una persona (AskDanger) o
// --accept.
func TestConfirmGateAskDanger(t *testing.T) {
	ctx := context.Background()
	q := domain.Confirmation{ID: domain.ConfirmRunsCode, Danger: true}
	asked := &apptest.Confirmer{}
	g := app.NewConfirmGate(true, nil, asked)
	if ok, err := g.Confirm(ctx, q); ok || err != nil || len(asked.AskedIDs()) != 0 {
		t.Fatalf("%v %v", ok, err)
	}
	g.AskDanger()
	if ok, err := g.Confirm(ctx, q); !ok || err != nil || len(asked.AskedIDs()) != 1 {
		t.Fatalf("%v %v", ok, err)
	}
	none := app.NewConfirmGate(true, nil, nil)
	none.AskDanger()
	if ok, _ := none.Confirm(ctx, q); ok {
		t.Fatal("sin nadie a quien preguntar")
	}
}
