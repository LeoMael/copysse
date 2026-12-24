package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

const (
	wsPass  = "frase-de-trabajo-321"
	wsPass2 = "otra-frase-de-trabajo-654"
)

var errPersonal = "elige un workspace"

// connect registra el servidor sin crear nada en él.
func (m *flowMachine) connect(t *testing.T) {
	t.Helper()
	if _, err := m.graph().Servers.Add(context.Background(), app.ServerAddRequest{Server: domain.Server{Name: "vps", Target: "leo@vps"}}, nil); err != nil {
		t.Fatal(err)
	}
}

func (m *flowMachine) spaceNew(t *testing.T, name, pass string) {
	t.Helper()
	req, g := app.WorkspaceNewRequest{Name: name, Encrypted: pass != ""}, gate(false)
	if pass == "" {
		g = gate(false, domain.ConfirmPlainSpace)
	}
	if r, err := m.graph(pass).Workspaces.New(context.Background(), req, g); err != nil || !r.Created {
		t.Fatalf("space new %s: %+v %v", name, r, err)
	}
}

func (m *flowMachine) spaceOpen(name, pass string) (*app.WorkspaceResult, error) {
	return m.graph(pass).Workspaces.Open(context.Background(), app.WorkspaceOpenRequest{Name: name})
}

func (m *flowMachine) spaces(t *testing.T) (map[string]app.WorkspaceLine, *app.WorkspaceListResult) {
	t.Helper()
	res, err := m.graph().Workspaces.List(context.Background(), app.WorkspaceListRequest{Items: true})
	if err != nil {
		t.Fatalf("space ls: %v", err)
	}
	out := map[string]app.WorkspaceLine{}
	for _, l := range res.Workspaces {
		out[l.Name] = l
	}
	return out, res
}

func (f *flow) hub(parts ...string) string {
	return filepath.Join(append([]string{f.server, ".copysse-hub"}, parts...)...)
}

// TestWorkspacesLocked: uno con frase se crea, se usa solo y se abre en otro
// equipo; sus skills van en su propio índice y nada queda en claro.
func TestWorkspacesLocked(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.connect(t)
	b.connect(t)
	ctx := context.Background()
	if _, err := a.graph().Hub.List(ctx, app.PullRequest{ProjectDir: a.proj}); !errors.Is(err, app.ErrUsage) || !strings.Contains(err.Error(), errPersonal) {
		t.Fatalf("sin workspace: %v", err)
	}
	if _, err := a.graph("aaaaaaaaaaaa").Workspaces.New(ctx, app.WorkspaceNewRequest{Name: "trabajo", Encrypted: true}, gate(false)); err == nil {
		t.Fatal("frase débil")
	}
	a.spaceNew(t, "trabajo", wsPass)
	if _, err := b.graph(wsPass).Workspaces.New(ctx, app.WorkspaceNewRequest{Name: "trabajo", Encrypted: true}, gate(false)); !errors.Is(err, app.ErrHubExists) {
		t.Fatalf("ya existe: %v", err)
	}
	a.chat(flowID, "SECRETO del trabajo")
	a.skill("revisar", skillBody+"SECRETO\n")
	if r := a.push(t, app.PushRequest{}); r.Space != "trabajo" || r.Plain || len(r.Pushed) != 1 {
		t.Fatalf("push al último usado: %+v", r)
	}
	if r := a.extPush(t, app.ExtPushRequest{Select: skillRefs("revisar")}); r.Space != "trabajo" || r.Rev != 2 {
		t.Fatalf("la skill va en el mismo índice: %+v", r)
	}
	if dirHas(t, f.server, "SECRETO") || dirHas(t, f.server, "revisar") {
		t.Fatal("algo quedó en claro")
	}
	if _, err := os.Stat(f.extSpace()); err == nil {
		t.Fatal("solo personal tiene un espacio aparte para las skills")
	}
	// Una conversación después de la skill no se la lleva por delante, ni al revés.
	a.appendTo(flowID, "sigue")
	a.push(t, app.PushRequest{})
	ls, res := a.spaces(t)
	if l := ls["trabajo"]; !l.Open || !l.Encrypted || *l.Chats != 1 || *l.Skills != 1 || res.Last != "trabajo" {
		t.Fatalf("lista en A: %+v %+v", l, res)
	}
	testOpenLocked(t, b)
}

func testOpenLocked(t *testing.T, b *flowMachine) {
	ctx, tg := context.Background(), app.HubTarget{Workspace: "trabajo"}
	if ls, _ := b.spaces(t); ls["trabajo"].Open || ls["trabajo"].Chats != nil {
		t.Fatalf("lista en B sin abrir: %+v", ls)
	}
	_, err := b.graph().Hub.Pull(ctx, app.PullRequest{Hub: tg, ProjectDir: b.proj}, gate(true))
	if !errors.Is(err, app.ErrNotConnected) || !strings.Contains(err.Error(), "space open trabajo") {
		t.Fatalf("sin abrir: %v", err)
	}
	if _, err := b.spaceOpen("trabajo", wsPass2); !errors.Is(err, app.ErrWrongPassphrase) {
		t.Fatalf("otra frase: %v", err)
	}
	if _, err := b.spaceOpen("nada", wsPass); !errors.Is(err, app.ErrHubMissing) {
		t.Fatalf("no existe: %v", err)
	}
	if r, err := b.spaceOpen("trabajo", wsPass); err != nil || !r.Opened || r.Already {
		t.Fatalf("abrir: %+v %v", r, err)
	}
	if r, err := b.spaceOpen("trabajo", ""); err != nil || r.Opened || !r.Already {
		t.Fatalf("ya abierto no pide nada: %+v %v", r, err)
	}
	if r := b.pull(t, app.PullRequest{}); len(r.Installed) != 1 || !b.has("sigue") {
		t.Fatalf("bajar: %+v", r)
	}
	if r := b.extPull(t, app.ExtPullRequest{All: true}); len(r.Installed) != 1 || !strings.Contains(b.skillText("revisar"), "SECRETO") {
		t.Fatalf("bajar la skill: %+v", r)
	}
}

// TestWorkspacePlain: uno sin cifrar avisa al crearlo y en la primera subida de
// cada equipo, va en claro y no pide ninguna frase.
func TestWorkspacePlain(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.connect(t)
	b.connect(t)
	ctx := context.Background()
	var nc *app.NeedsConfirmation
	_, err := a.graph().Workspaces.New(ctx, app.WorkspaceNewRequest{Name: "notas"}, gate(true))
	if !errors.As(err, &nc) || !nc.Missing[0].Danger || nc.Missing[0].ID != domain.ConfirmPlainSpace {
		t.Fatalf("crear sin --accept: %v", err)
	}
	if _, err := os.Stat(f.hub("spaces", "notas")); err == nil {
		t.Fatal("se creó sin confirmar")
	}
	if _, err := a.graph().Workspaces.New(ctx, app.WorkspaceNewRequest{Name: domain.PersonalSpace}, gate(true, domain.ConfirmPlainSpace)); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("personal va siempre con frase: %v", err)
	}
	a.spaceNew(t, "notas", "")
	a.chat(flowID, "hola en claro")
	a.skill("revisar", skillBody)
	if r := a.push(t, app.PushRequest{}); !r.Plain || r.Space != "notas" || len(r.Pushed) != 1 {
		t.Fatalf("subir: %+v", r)
	}
	a.extPush(t, app.ExtPushRequest{Select: skillRefs("revisar")})
	if objs, _ := filepath.Glob(f.hub("spaces", "notas", "objects", "*.copysse")); len(objs) != 2 {
		t.Fatalf("objetos: %v", objs)
	}
	tg := app.HubTarget{Workspace: "notas"}
	r := b.pull(t, app.PullRequest{Hub: tg})
	if len(r.Installed) != 1 || !b.has("hola en claro") || len(r.Preview.Warnings) != 1 || r.Preview.Warnings[0].Code != domain.WarnPlainUnverified {
		t.Fatalf("bajar: %+v %+v", r, r.Preview)
	}
	b.appendTo(flowID, "desde B")
	if _, err := b.graph().Hub.Push(ctx, app.PushRequest{ProjectDir: b.proj}, gate(true)); !errors.As(err, &nc) || nc.Missing[0].ID != domain.ConfirmPlainSpace {
		t.Fatalf("la primera subida de B avisa: %v", err)
	}
	if _, err := b.graph().Hub.Push(ctx, app.PushRequest{ProjectDir: b.proj}, gate(true, domain.ConfirmPlainSpace)); err != nil {
		t.Fatal(err)
	}
	b.appendTo(flowID, "otra vez")
	b.push(t, app.PushRequest{}) // ya aceptado: no vuelve a preguntar
	testPlainAccount(t, f, a, b)
	testPlainTamper(t, f, a)
}

// testPlainAccount: una cuenta en uno sin cifrar lleva siempre su frase.
func testPlainAccount(t *testing.T, f *flow, a, b *flowMachine) {
	t.Helper()
	installToken(t, a)
	ctx, ok := context.Background(), gate(true, domain.ConfirmAccountShare, domain.ConfirmNoDeliveryPass)
	req := app.AccountPushRequest{Local: claudeMain}
	bad := req
	bad.NoPassphrase = true
	if _, err := a.graph().Hub.PushAccount(ctx, bad, ok); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("sin frase: %v", err)
	}
	r, err := a.graph(flowDeliv).Hub.PushAccount(ctx, req, ok)
	if err != nil || !r.Delivery.PassOnly() {
		t.Fatalf("subir la cuenta: %+v %v", r, err)
	}
	if dirHas(t, f.server, "FLOWxTOKEN") {
		t.Fatal("el token está en claro")
	}
	if _, err := b.graph(wsPass).Hub.PullAccount(ctx, app.AccountPullRequest{}, ok); !errors.Is(err, app.ErrWrongPassphrase) {
		t.Fatalf("otra frase: %v", err)
	}
	if got, err := b.graph(flowDeliv).Hub.PullAccount(ctx, app.AccountPullRequest{}, ok); err != nil || !got.Delivery.Consumed {
		t.Fatalf("bajar la cuenta: %+v %v", got, err)
	}
}

// testPlainTamper: un objeto cambiado no coincide con el índice.
func testPlainTamper(t *testing.T, f *flow, a *flowMachine) {
	t.Helper()
	objs, _ := filepath.Glob(f.hub("spaces", "notas", "objects", "*.copysse"))
	for _, o := range objs {
		mustDo(t, os.WriteFile(o, []byte("otra cosa"), 0o600))
	}
	if _, err := a.graph().Hub.Pull(context.Background(), app.PullRequest{ProjectDir: a.proj}, gate(true)); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("objeto cambiado: %v", err)
	}
}

// TestWorkspaceDowngrade: uno que este equipo vio con frase no se usa si el
// servidor lo da ahora sin cifrar, tenga o no su llave.
func TestWorkspaceDowngrade(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.connect(t)
	b.connect(t)
	a.spaceNew(t, "trabajo", wsPass)
	a.chat(flowID, "hola")
	a.push(t, app.PushRequest{})
	b.spaces(t) // B solo lo ha visto en la lista
	// El servidor lo cambia por uno sin cifrar con el mismo nombre.
	mustDo(t, os.RemoveAll(f.hub("spaces", "trabajo")))
	f.machine("malo").connect(t)
	f.machine("malo").spaceNew(t, "trabajo", "")
	b.chat(flowOther, "de B")
	for n, m := range map[string]*flowMachine{"con llave": a, "visto": b} {
		req := app.PushRequest{Hub: app.HubTarget{Workspace: "trabajo"}, ProjectDir: m.proj, All: true}
		_, err := m.graph().Hub.Push(context.Background(), req, gate(true, domain.ConfirmPlainSpace))
		if !errors.Is(err, app.ErrSpaceDowngrade) || !errors.Is(err, app.ErrIntegrity) {
			t.Errorf("%s: push: %v", n, err)
		}
		if _, err := m.spaceOpen("trabajo", wsPass); !errors.Is(err, app.ErrSpaceDowngrade) {
			t.Errorf("%s: abrir: %v", n, err)
		}
		if ls, _ := m.spaces(t); ls["trabajo"].Open || !ls["trabajo"].Downgraded {
			t.Errorf("%s: lista: %+v", n, ls["trabajo"])
		}
	}
	if objs, _ := os.ReadDir(f.hub("spaces", "trabajo", "objects")); len(objs) != 0 {
		t.Fatal("subió algo en claro")
	}
}

// TestWorkspaceRelabeled: solo cambiar lo que dice space.json, con lo cifrado
// aún dentro, también es una degradación.
func TestWorkspaceRelabeled(t *testing.T) {
	f := newFlow(t)
	a := f.machine("A")
	a.connect(t)
	a.spaceNew(t, "trabajo", wsPass)
	a.chat(flowID, "hola")
	a.push(t, app.PushRequest{})
	info := f.hub("spaces", "trabajo", "space.json")
	data, err := os.ReadFile(info)
	mustDo(t, err)
	mustDo(t, os.WriteFile(info, []byte(strings.Replace(string(data), `"encrypted":true`, `"encrypted":false`, 1)), 0o600))
	a.appendTo(flowID, "más")
	_, err = a.graph().Hub.Push(context.Background(), app.PushRequest{ProjectDir: a.proj, All: true}, gate(true, domain.ConfirmPlainSpace))
	if !errors.Is(err, app.ErrSpaceDowngrade) {
		t.Fatalf("push: %v", err)
	}
}

// TestWorkspaceRemove: se borra entero para todos; otro equipo lo sabe, y si se
// vuelve a crear con frase se abre otra vez con la nueva.
func TestWorkspaceRemove(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.connect(t)
	b.connect(t)
	a.spaceNew(t, "trabajo", wsPass)
	a.chat(flowID, "hola")
	a.push(t, app.PushRequest{})
	a.appendTo(flowID, "más")
	a.push(t, app.PushRequest{})
	if _, err := b.spaceOpen("trabajo", wsPass); err != nil {
		t.Fatal(err)
	}
	b.pull(t, app.PullRequest{})
	ctx, req := context.Background(), app.WorkspaceRemoveRequest{Name: "trabajo"}
	dry := req
	dry.DryRun = true
	if r, err := a.graph().Workspaces.Remove(ctx, dry, gate(false)); err != nil || *r.Preview.Line.Chats != 1 {
		t.Fatalf("simulación: %+v %v", r, err)
	}
	var nc *app.NeedsConfirmation
	if _, err := a.graph().Workspaces.Remove(ctx, req, gate(true)); !errors.As(err, &nc) || !nc.Missing[0].Danger {
		t.Fatalf("sin --accept: %v", err)
	}
	if r, err := a.graph().Workspaces.Remove(ctx, req, gate(false, domain.ConfirmSpaceRm)); err != nil || !r.LocalKeyRemoved || r.Freed == 0 {
		t.Fatalf("borrar: %+v %v", r, err)
	}
	if ls, res := a.spaces(t); len(ls) != 0 || res.Last != "" {
		t.Fatalf("sigue: %+v", res)
	}
	if !a.has("hola") {
		t.Fatal("lo de este equipo no se toca")
	}
	_, err := b.graph().Hub.List(ctx, app.PullRequest{ProjectDir: b.proj})
	if !errors.Is(err, app.ErrHubMissing) || !strings.Contains(err.Error(), "trabajo") {
		t.Fatalf("B, borrado: %v", err)
	}
	a.spaceNew(t, "trabajo", wsPass2)
	a.push(t, app.PushRequest{})
	if _, err := b.graph().Hub.List(ctx, app.PullRequest{ProjectDir: b.proj}); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("B, con la llave de antes: %v", err)
	}
	if r, err := b.spaceOpen("trabajo", wsPass2); err != nil || !r.Opened {
		t.Fatalf("B lo abre con la nueva: %+v %v", r, err)
	}
	if _, err := b.graph().Hub.List(ctx, app.PullRequest{ProjectDir: b.proj}); err != nil {
		t.Fatalf("B ya puede: %v", err)
	}
}

// TestWorkspacesUpgrade: quien viene de la v0.4 sigue igual, y nombrar otro
// workspace lo deja como el último usado.
func TestWorkspacesUpgrade(t *testing.T) {
	f := newFlow(t)
	a := f.machine("A")
	a.add(t)
	a.chat(flowID, "hola")
	a.skill("revisar", skillBody)
	if r := a.push(t, app.PushRequest{}); r.Space != domain.PersonalSpace {
		t.Fatalf("personal sin nombrarlo: %+v", r)
	}
	a.extPush(t, app.ExtPushRequest{Select: skillRefs("revisar")})
	a.spaceNew(t, "notas", "")
	personal := app.HubTarget{Workspace: domain.PersonalSpace}
	if r := a.push(t, app.PushRequest{}); r.Space != "notas" || len(r.Pushed) != 1 {
		t.Fatalf("el último usado es el creado: %+v", r)
	}
	if r := a.push(t, app.PushRequest{Hub: personal}); r.Space != domain.PersonalSpace || r.Unchanged != 1 {
		t.Fatalf("nombrando personal: %+v", r)
	}
	ls, res := a.spaces(t)
	if len(ls) != 2 || res.Last != domain.PersonalSpace || *ls["personal"].Skills != 1 || *ls["personal"].Chats != 1 || *ls["notas"].Skills != 0 {
		t.Fatalf("lista: %+v %+v", ls, res)
	}
	show := a.show(t, app.ServerShowRequest{})
	if len(show.Spaces) != 2 || show.Skills.List == nil || len(show.Skills.List.Exts) != 1 || show.Skills.List.Exts[0].Space != domain.PersonalSpace {
		t.Fatalf("server show: %+v", show)
	}
	ctx := context.Background()
	// En los dos sitios: hay que decir cuál.
	if _, err := a.graph().Content.Versions(ctx, app.ServerShowRequest{}, flowID); !errors.Is(err, app.ErrUsage) || !strings.Contains(err.Error(), "--space") {
		t.Fatalf("en dos sitios: %v", err)
	}
	if v, err := a.graph().Content.Versions(ctx, app.ServerShowRequest{Space: "notas"}, flowID); err != nil || v.Space != "notas" {
		t.Fatalf("en uno: %+v %v", v, err)
	}
	r, err := a.graph().Workspaces.Remove(ctx, app.WorkspaceRemoveRequest{Name: domain.PersonalSpace}, gate(false, domain.ConfirmSpaceRm))
	if err != nil || len(r.Also) != 1 {
		t.Fatalf("borrar personal: %+v %v", r, err)
	}
	if _, err := os.Stat(f.extSpace()); err == nil {
		t.Fatal("sus skills se van con él")
	}
}

// TestServerSummary: junta lo que hay sin cambiar el último usado.
func TestServerSummary(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.add(t)
	a.chat(flowID, "hola")
	a.push(t, app.PushRequest{})
	installToken(t, a)
	if _, err := a.graph(flowDeliv).Hub.PushAccount(context.Background(), app.AccountPushRequest{Local: claudeMain}, gate(true, domain.ConfirmAccountShare)); err != nil {
		t.Fatal(err)
	}
	s, err := a.graph().ServerOverview.Summary(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Workspaces.Workspaces) != 1 || *s.Workspaces.Workspaces[0].Chats != 1 || s.Accounts.Pending != 1 ||
		s.Accounts.Expired == nil || *s.Accounts.Expired != 0 || s.Status == nil || s.Sessions == nil || len(s.Errors) != 0 {
		t.Fatalf("resumen: %+v errores %v", s, s.Errors)
	}
	b.connect(t)
	if s, err = b.graph().ServerOverview.Summary(context.Background(), "vps"); err != nil || s.Accounts.Pending != 1 || s.Accounts.Expired != nil {
		t.Fatalf("sin abrirlo: %+v %v", s, err)
	}
}
