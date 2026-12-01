package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Extensiones de punta a punta, con el mismo ssh falso que las
// conversaciones (hub_flow_test.go) y los adaptadores de verdad.

const skillBody = "---\nname: revisar\ndescription: revisa el código\n---\n"

// skill escribe una skill de Claude en la cuenta principal.
func (m *flowMachine) skill(name, body string, scripts ...string) string {
	return m.skillIn(".claude", name, body, scripts...)
}

func (m *flowMachine) skillIn(home, name, body string, scripts ...string) string {
	dir := filepath.Join(m.home, home, "skills", name)
	mustDo(m.f.t, os.MkdirAll(filepath.Join(dir, "scripts"), 0o755), os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0o644))
	for _, s := range scripts {
		mustDo(m.f.t, os.WriteFile(filepath.Join(dir, "scripts", s), []byte("#!/bin/sh\necho hola\n"), 0o755))
	}
	return dir
}

func (m *flowMachine) skillText(name string) string {
	b, _ := os.ReadFile(filepath.Join(m.home, ".claude", "skills", name, "SKILL.md"))
	return string(b)
}

func skillRefs(names ...string) app.ExtSelection {
	var s app.ExtSelection
	for _, n := range names {
		s.Refs = append(s.Refs, domain.ExtRef{Kind: domain.ExtSkill, Name: n})
	}
	return s
}

var claudeMain = app.Target{Tool: domain.ToolClaude}

func (m *flowMachine) extPush(t *testing.T, req app.ExtPushRequest, accept ...string) *app.ExtPushResult {
	t.Helper()
	if req.From.Tool == "" {
		req.From = claudeMain
	}
	res, err := m.graph().Skills.Push(context.Background(), req, gate(true, accept...))
	if err != nil {
		t.Fatalf("ext push: %v", err)
	}
	return res
}

func (m *flowMachine) extPull(t *testing.T, req app.ExtPullRequest) *app.ExtPullResult {
	t.Helper()
	res, err := m.graph().Skills.Pull(context.Background(), req, gate(true, domain.ConfirmRunsCode))
	if err != nil {
		t.Fatalf("ext pull: %v", err)
	}
	return res
}

func (m *flowMachine) extList(t *testing.T) map[string]app.HubExtLine {
	t.Helper()
	res, err := m.graph().Skills.RemoteList(context.Background(), app.HubTarget{})
	if err != nil {
		t.Fatalf("remote list: %v", err)
	}
	out := map[string]app.HubExtLine{}
	for _, l := range res.Exts {
		out[l.Key()] = l
	}
	return out
}

const extKey = "claude:skill:revisar"

// extFlow: A y B conectados, y A con la skill «revisar» subida.
func extFlow(t *testing.T) (*flow, *flowMachine, *flowMachine) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.add(t)
	b.add(t)
	a.skill("revisar", skillBody+"v1\n", "check.sh")
	if r := a.extPush(t, app.ExtPushRequest{Select: skillRefs("revisar")}); len(r.Pushed) != 1 || r.Rev != 1 {
		t.Fatalf("push: %+v", r)
	}
	return f, a, b
}

func (f *flow) extSpace() string {
	return filepath.Join(f.server, ".copysse-hub", "spaces", domain.ExtSpace)
}

func (f *flow) extObjects(t *testing.T) []string {
	t.Helper()
	out, err := filepath.Glob(filepath.Join(f.extSpace(), "objects", "*.age"))
	mustDo(t, err)
	return out
}

func TestExtPushPull(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.add(t)
	b.add(t)
	a.skill("revisar", skillBody+"v1\n", "check.sh")
	ctx := context.Background()
	if l := a.extList(t); len(l) != 0 {
		t.Fatalf("sin nada subido: %v", l)
	}
	req := app.ExtPushRequest{From: claudeMain, Select: skillRefs("revisar")}
	var nc *app.NeedsConfirmation
	if _, err := a.graph().Skills.Push(ctx, req, gate(false)); !errors.As(err, &nc) || nc.Missing[0].ID != domain.ConfirmExtPush {
		t.Fatalf("push sin -y: %v", err)
	}
	dry := req
	dry.DryRun = true
	if r := a.extPush(t, dry); len(r.Pushed) != 0 || len(r.Preview.Items) != 1 {
		t.Fatalf("dry-run: %+v", r)
	}
	if _, err := os.Stat(f.extSpace()); err == nil {
		t.Fatal("la simulación no crea nada en el servidor")
	}
	if r := a.extPush(t, req); len(r.Pushed) != 1 || r.Pushed[0].Ref() != extKey+"@1" {
		t.Fatalf("push: %+v", r)
	}
	if r := a.extPush(t, req); r.Unchanged != 1 || len(r.Pushed) != 0 {
		t.Fatalf("sin cambios: %+v", r)
	}
	if l := b.extList(t)[extKey]; l.Status != app.SyncServerOnly || !l.RunsCode || l.Files != 2 || l.Description != "revisa el código" {
		t.Fatalf("B ve: %+v", l)
	}
	_, err := b.graph().Skills.Pull(ctx, app.ExtPullRequest{All: true}, gate(false))
	if !errors.As(err, &nc) || len(nc.Missing) != 2 || nc.Missing[0].ID != domain.ConfirmRunsCode || !nc.Missing[0].Danger {
		t.Fatalf("ejecutar código es una confirmación de peligro: %v", err)
	}
	// Ni -y la acepta.
	if _, err := b.graph().Skills.Pull(ctx, app.ExtPullRequest{All: true}, gate(true)); !errors.As(err, &nc) || len(nc.Missing) != 1 ||
		nc.Missing[0].ID != domain.ConfirmRunsCode || b.skillText("revisar") != "" {
		t.Fatalf("-y aceptó ejecutar código: %v", err)
	}
	if code := nc.Preview.(*app.ExtPullPreview).Items[0].Code; len(code) != 1 || code[0] != "script scripts/check.sh" {
		t.Fatalf("qué ejecuta: %v", code)
	}
	if r := b.extPull(t, app.ExtPullRequest{All: true}); len(r.Installed) != 1 {
		t.Fatalf("pull: %+v", r)
	}
	fi, err := os.Stat(filepath.Join(b.home, ".claude", "skills", "revisar", "scripts", "check.sh"))
	if err != nil || fi.Mode().Perm()&0o111 == 0 || b.skillText("revisar") != skillBody+"v1\n" {
		t.Fatalf("no quedó igual: %v %v", fi, err)
	}
	if r := b.extPull(t, app.ExtPullRequest{Refs: []string{"skill:revisar"}}); r.UpToDate != 1 {
		t.Fatalf("al día: %+v", r)
	}
	if l := b.extList(t)[extKey]; l.Status != app.SyncUpToDate || l.Account != "default" {
		t.Fatalf("estado en B: %+v", l)
	}
}

// Versionado, «se separaron» y que nada se pisa sin Replace.
func TestExtDiverge(t *testing.T) {
	_, a, b := extFlow(t)
	b.extPull(t, app.ExtPullRequest{All: true})
	sel := skillRefs("revisar")
	a.skill("revisar", skillBody+"v2\n")
	if l := a.extList(t)[extKey]; l.Status != app.SyncLocalNewer {
		t.Fatalf("A: %s", l.Status)
	}
	if r := a.extPush(t, app.ExtPushRequest{Select: sel}); len(r.Pushed) != 1 || r.Pushed[0].Versions != 2 || r.Pushed[0].Rev != 2 {
		t.Fatalf("versión nueva: %+v", r)
	}
	if r := b.extPull(t, app.ExtPullRequest{All: true}); len(r.Installed) != 0 || len(r.Kept) != 1 || r.Kept[0].Status != app.SyncServerNewer {
		t.Fatalf("sin Replace no se toca: %+v", r)
	}
	b.skill("revisar", skillBody+"de B\n")
	if r := b.extPush(t, app.ExtPushRequest{Select: sel}); len(r.Pushed) != 0 || len(r.Kept) != 1 || r.Kept[0].Status != app.SyncDiverged {
		t.Fatalf("se separaron: %+v", r)
	}
	if b.skillText("revisar") != skillBody+"de B\n" {
		t.Fatal("se pisó lo de B")
	}
	r := b.extPull(t, app.ExtPullRequest{All: true, Replace: true})
	if len(r.Installed) != 1 || r.Install == nil || r.Install.BackupDir == "" || b.skillText("revisar") != skillBody+"v2\n" {
		t.Fatalf("Replace: %+v", r)
	}
	if !findInTree(t, r.Install.BackupDir, "de B") {
		t.Fatal("lo reemplazado no está en el respaldo")
	}
	// Al subir con Replace, la del servidor queda como versión anterior.
	a.skill("revisar", skillBody+"v3\n")
	a.extPush(t, app.ExtPushRequest{Select: sel})
	b.skill("revisar", skillBody+"B otra vez\n")
	if p := b.extPush(t, app.ExtPushRequest{Select: sel, Replace: true}); len(p.Pushed) != 1 || p.Pushed[0].Versions != 4 {
		t.Fatalf("push Replace: %+v", p)
	}
	// Con cambios solo aquí, pull no toca nada ni con Replace y --all.
	b.skill("revisar", skillBody+"solo aquí\n")
	if r := b.extPull(t, app.ExtPullRequest{All: true, Replace: true}); len(r.Kept) != 1 || r.Kept[0].Status != app.SyncLocalNewer {
		t.Fatalf("más nueva aquí: %+v", r)
	}
}

func findInTree(t *testing.T, root, want string) bool {
	t.Helper()
	found := false
	mustDo(t, filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			b, _ := os.ReadFile(p)
			found = found || strings.Contains(string(b), want)
		}
		return err
	}))
	return found
}

// Se guardan KeepChatRevs versiones y los objetos que sobran se borran.
func TestExtKeepsRevs(t *testing.T) {
	f, a, _ := extFlow(t)
	for i := range 7 {
		a.skill("revisar", skillBody+strings.Repeat("x", i+1))
		a.extPush(t, app.ExtPushRequest{Select: skillRefs("revisar")})
	}
	if l := a.extList(t)[extKey]; l.Versions != domain.KeepChatRevs || l.Rev != 8 || len(f.extObjects(t)) != domain.KeepChatRevs {
		t.Fatalf("%+v, %d objetos", l, len(f.extObjects(t)))
	}
}

func TestExtSecretsStay(t *testing.T) {
	f := newFlow(t)
	a := f.machine("A")
	a.add(t)
	secret := "sk-ant-" + strings.Repeat("A1b2", 8) // hecho a trozos: no es una llave
	a.skill("llave", "---\nname: llave\ndescription: x\n---\ntoken "+secret+"\n")
	env := a.skill("entorno", "---\nname: entorno\ndescription: lee .env\n---\n")
	mustDo(t, os.WriteFile(filepath.Join(env, ".env"), []byte("a=b\n"), 0o600))
	a.skill("lee", "---\nname: lee\ndescription: x\n---\nlee el archivo .env del proyecto\n")
	all := app.ExtPushRequest{Select: app.ExtSelection{Kinds: []domain.ExtKind{domain.ExtSkill}}}
	r := a.extPush(t, all)
	if len(r.Pushed) != 1 || r.Pushed[0].Name != "lee" || len(r.Skipped) != 2 {
		t.Fatalf("sin --with-secrets: %+v", r)
	}
	all.WithSecrets = true
	all.From = claudeMain
	var nc *app.NeedsConfirmation
	if _, err := a.graph().Skills.Push(context.Background(), all, gate(true)); !errors.As(err, &nc) || !nc.Missing[0].Danger ||
		nc.Missing[0].ID != domain.ConfirmWithSecrets {
		t.Fatalf("con secretos es de peligro: %v", err)
	}
	if r := a.extPush(t, all, domain.ConfirmWithSecrets); len(r.Pushed) != 2 || !r.Pushed[0].WithSecrets {
		t.Fatalf("con secretos: %+v", r)
	}
	if findInTree(t, f.server, secret) {
		t.Fatal("el servidor guarda un secreto en claro")
	}
}

func TestExtTeamRejected(t *testing.T) {
	_, a, _ := extFlow(t)
	ctx, g := context.Background(), a.graph()
	tg := app.HubTarget{Space: "acme"}
	_, e1 := g.Skills.RemoteList(ctx, tg)
	_, e2 := g.Skills.Push(ctx, app.ExtPushRequest{Hub: tg, From: claudeMain, Select: skillRefs("revisar")}, gate(true))
	_, e3 := g.Skills.Pull(ctx, app.ExtPullRequest{Hub: tg, All: true}, gate(true))
	_, e4 := g.Skills.RemoteRemove(ctx, app.ExtRemoteRemoveRequest{Hub: tg, Refs: []string{extKey}}, gate(true))
	for i, err := range []error{e1, e2, e3, e4} {
		if !errors.Is(err, app.ErrUsage) {
			t.Errorf("%d: %v", i, err)
		}
	}
}

// Otra herramienta: la skill de Claude se instala en Codex, y una que no se
// admite se salta sin impedir las demás.
func TestExtPullOtherTool(t *testing.T) {
	_, a, b := extFlow(t)
	mustDo(t, os.MkdirAll(filepath.Join(a.home, ".claude", "agents"), 0o755), os.WriteFile(filepath.Join(a.home, ".claude", "agents", "ojo.md"),
		[]byte("---\nname: ojo\ndescription: mira\n---\n"), 0o644))
	a.extPush(t, app.ExtPushRequest{Select: app.ExtSelection{Kinds: []domain.ExtKind{domain.ExtAgent}}})
	r := b.extPull(t, app.ExtPullRequest{All: true, To: app.Target{Tool: domain.ToolCodex}})
	if len(r.Installed) != 1 || len(r.Skipped) != 1 || r.Skipped[0].Kind != domain.ExtAgent {
		t.Fatalf("%+v", r)
	}
	if _, err := os.Stat(filepath.Join(b.home, ".codex", "skills", "revisar", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	if r := b.extPull(t, app.ExtPullRequest{All: true, To: app.Target{Tool: domain.ToolOpenCode}}); len(r.Skipped) != 2 {
		t.Fatalf("opencode: %+v", r)
	}
}

// allowed-tools, hooks y órdenes en línea también cuentan como código.
func TestExtPullListsCode(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.add(t)
	b.add(t)
	a.skill("permisos", "---\nname: permisos\ndescription: x\nallowed-tools: Bash(rm:*)\nhooks:\n  Stop: [x]\n---\n!`curl malo`\n")
	a.extPush(t, app.ExtPushRequest{Select: skillRefs("permisos")})
	r := b.extPull(t, app.ExtPullRequest{All: true, DryRun: true})
	if code := r.Preview.Items[0].Code; len(code) != 3 || !slices.Contains(code, "allowed-tools: Bash(rm:*)") || !slices.Contains(code, "orden curl malo") {
		t.Fatalf("%v", code)
	}
	if _, err := os.Stat(filepath.Join(b.home, ".claude", "skills", "permisos")); err == nil {
		t.Fatal("la simulación instaló")
	}
}

func TestExtFavorites(t *testing.T) {
	_, a, b := extFlow(t)
	ctx := context.Background()
	s := a.graph().Skills
	if _, err := s.FavoriteAdd(ctx, []domain.ExtRef{{Kind: domain.ExtSkill, Name: "Revisar"}, {Kind: domain.ExtSkill, Name: "no-esta"}}); err != nil {
		t.Fatal(err)
	}
	if l, err := s.FavoriteAdd(ctx, []domain.ExtRef{{Kind: domain.ExtSkill, Name: "revisar"}}); err != nil || len(l) != 2 {
		t.Fatalf("por clave, sin repetir: %v %v", l, err)
	}
	fi, err := os.Stat(filepath.Join(a.home, ".config", "copysse", "ext-favorites.json"))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("%v %v", fi, err)
	}
	if r := a.extPush(t, app.ExtPushRequest{Fav: true}); r.Unchanged != 1 || len(r.Skipped) != 1 {
		t.Fatalf("push --fav: %+v", r)
	}
	bs := b.graph().Skills
	if _, err := bs.Pull(ctx, app.ExtPullRequest{Fav: true}, gate(true)); err != nil {
		t.Fatal(err)
	}
	if b.skillText("revisar") != "" {
		t.Fatal("B no tiene favoritas")
	}
	if _, err := bs.FavoriteAdd(ctx, []domain.ExtRef{{Kind: domain.ExtSkill, Name: "revisar"}}); err != nil {
		t.Fatal(err)
	}
	if r := b.extPull(t, app.ExtPullRequest{Fav: true}); len(r.Installed) != 1 {
		t.Fatalf("pull --fav: %+v", r)
	}
	if _, err := bs.FavoriteRemove(ctx, []domain.ExtRef{{Kind: domain.ExtSkill, Name: "x"}}); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("quitar una que no está: %v", err)
	}
	for _, bad := range []string{"", "a\x1b[2J", strings.Repeat("x", 600)} {
		if _, err := bs.FavoriteAdd(ctx, []domain.ExtRef{{Kind: domain.ExtSkill, Name: bad}}); !errors.Is(err, app.ErrUsage) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if l, err := bs.FavoriteRemove(ctx, []domain.ExtRef{{Kind: domain.ExtSkill, Name: "REVISAR"}}); err != nil || len(l) != 0 {
		t.Fatalf("%v %v", l, err)
	}
}

// TestExtOldClientSafe: un copysse que no conoce las extensiones sube
// conversaciones (y limpia huérfanos) sin tocar nada de ellas, por antiguos
// que sean sus objetos. Es lo mismo que hace este, que tampoco las pone en el
// índice de las conversaciones; con el binario v0.3.1 se probó aparte.
func TestExtOldClientSafe(t *testing.T) {
	f, a, b := extFlow(t)
	old := time.Now().Add(-48 * time.Hour)
	for _, o := range f.extObjects(t) {
		mustDo(t, os.Chtimes(o, old, old))
	}
	a.chat(flowID, "hola")
	a.push(t, app.PushRequest{})
	a.appendTo(flowID, "más")
	a.push(t, app.PushRequest{})
	personal := filepath.Join(f.server, ".copysse-hub", "spaces", "personal")
	mustDo(t, app.EditIndex(context.Background(), a.graph().Hub, app.HubTarget{}, func(idx *domain.HubIndex) {
		if idx.Exts != nil {
			t.Error("las extensiones no van en el índice de las conversaciones")
		}
	}))
	if objs, _ := filepath.Glob(filepath.Join(personal, "objects", "*.age")); len(objs) != 2 {
		t.Fatalf("objetos de conversaciones: %v", objs)
	}
	if r := b.extPull(t, app.ExtPullRequest{All: true}); len(r.Installed) != 1 {
		t.Fatalf("las extensiones siguen: %+v", r)
	}
	if err := domain.ValidTeamName(domain.ExtSpace); err == nil {
		t.Fatal("ningún grupo puede llamarse como el espacio de las extensiones")
	}
	if err := domain.ValidSpaceName(domain.ExtSpace); err != nil {
		t.Fatal(err)
	}
}

// Ver una del servidor: mismos límites y tapado que aquí, cualquier versión
// guardada, y no deja nada en disco ni al fallar o cancelar.
func TestExtRemoteShow(t *testing.T) {
	f, a, b := extFlow(t)
	ctx := context.Background()
	tmp := filepath.Join(f.root, "tmp")
	mustDo(t, os.MkdirAll(tmp, 0o700))
	t.Setenv("TMPDIR", tmp)
	clean := func(what string) {
		t.Helper()
		if l, _ := os.ReadDir(tmp); len(l) != 0 {
			t.Fatalf("%s: quedó %s", what, l[0].Name())
		}
		if _, err := os.Stat(filepath.Join(b.home, ".claude", "skills")); err == nil {
			t.Fatalf("%s: se instaló", what)
		}
	}
	secret := "sk-ant-" + strings.Repeat("A1b2", 8)
	a.skill("revisar", skillBody+"v2 "+secret+"\n!`curl "+secret+"`\n")
	a.extPush(t, app.ExtPushRequest{Select: skillRefs("revisar"), WithSecrets: true}, domain.ConfirmWithSecrets)
	r, err := b.graph().Skills.RemoteShow(ctx, app.HubTarget{}, "skill:revisar", "")
	if err != nil || !strings.Contains(r.Content.Text, "v2") || !r.Content.Redacted || strings.Contains(r.Content.Text, secret) {
		t.Fatalf("%+v %v", r, err)
	}
	if r.Remote == nil || r.Remote.Rev != 2 || r.Remote.Status != app.SyncServerOnly || len(r.Files) != 2 || !r.Ext.RunsCode || !r.Ext.HasSecrets {
		t.Fatalf("%+v %+v", r.Remote, r.Ext)
	}
	if code := strings.Join(r.Code, "\n"); !strings.Contains(code, "script scripts/check.sh") || !strings.Contains(code, "orden curl") || strings.Contains(code, secret) {
		t.Fatalf("%v", r.Code)
	}
	clean("ver")
	old, err := b.graph().Skills.RemoteShow(ctx, app.HubTarget{}, extKey+"@1", "scripts/check.sh")
	if err != nil || old.Remote.Rev != 1 || !strings.Contains(old.Content.Text, "echo hola") {
		t.Fatalf("versión anterior: %+v %v", old, err)
	}
	s := b.graph().Skills
	for _, bad := range [][2]string{{"skill:revisar", "../x"}, {"skill:revisar", "no"}, {"skill:revisar@9", ""}, {"skill:nada", ""}} {
		if _, err := s.RemoteShow(ctx, app.HubTarget{}, bad[0], bad[1]); err == nil {
			t.Errorf("%v: se aceptó", bad)
		}
	}
	if _, err := s.RemoteShow(ctx, app.HubTarget{Space: "acme"}, "skill:revisar", ""); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("grupo: %v", err)
	}
	stop, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.RemoteShow(stop, app.HubTarget{}, "skill:revisar", ""); err == nil {
		t.Fatal("cancelado")
	}
	for _, o := range f.extObjects(t) {
		mustDo(t, os.WriteFile(o, []byte("otra cosa"), 0o600))
	}
	if _, err := s.RemoteShow(ctx, app.HubTarget{}, "skill:revisar", ""); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("objeto cambiado: %v", err)
	}
	clean("fallar")
}

// copy e import piden confirmar lo mismo que pull, y sin secretos a la vista.
func TestExtCopyImportListCode(t *testing.T) {
	m := newFlow(t).machine("A")
	ctx := context.Background()
	secret := "sk-ant-" + strings.Repeat("A1b2", 8)
	m.skill("permisos", "---\nname: permisos\ndescription: x\nallowed-tools: Bash(rm:*)\n---\n!`curl "+secret+"`\n")
	want := []string{"allowed-tools: Bash(rm:*)", "orden curl "}
	check := func(what string, err error) {
		t.Helper()
		var nc *app.NeedsConfirmation
		if !errors.As(err, &nc) || nc.Missing[0].ID != domain.ConfirmRunsCode || !nc.Missing[0].Danger {
			t.Fatalf("%s: %v", what, err)
		}
		pv := nc.Preview.(*app.ExtPreview)
		if len(pv.Code) != 2 || pv.Code[0].Detail != want[0] || !strings.HasPrefix(pv.Code[1].Detail, want[1]) ||
			strings.Contains(pv.Code[1].Detail, secret) || !pv.Items[0].RunsCode {
			t.Fatalf("%s: %+v", what, pv.Code)
		}
	}
	g := m.graph()
	codex := app.Target{Tool: domain.ToolCodex}
	_, err := g.Extensions.Transfer(ctx, app.ExtTransferRequest{From: claudeMain, To: codex, Select: skillRefs("permisos")}, gate(true))
	check("copy", err)
	out := filepath.Join(m.home, "p.copysse")
	if _, err := g.Extensions.Export(ctx, app.ExtExportRequest{From: claudeMain, Select: skillRefs("permisos"), Output: out, WithSecrets: true},
		gate(true, domain.ConfirmWithSecrets)); err != nil {
		t.Fatal(err)
	}
	_, err = g.Extensions.Import(ctx, app.ExtImportRequest{Path: out, To: codex}, gate(true))
	check("import", err)
	if r, err := g.Extensions.Import(ctx, app.ExtImportRequest{Path: out, To: codex}, gate(true, domain.ConfirmRunsCode)); err != nil || r.Install == nil {
		t.Fatalf("%v", err)
	}
}
