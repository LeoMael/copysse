package app_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/hub"
	"copysse/internal/infra/hubstate"
	"copysse/internal/infra/secret"
	"copysse/internal/present/jsonv1"
)

// Aceptación de la fase 2 (docs/SERVIDOR.md §11) con dobles: el ssh falso
// manda lo que va a copysse-acme@… por la puerta del grupo, como haría sshd
// con la orden forzada de authorized_keys (SSH_ORIGINAL_COMMAND).

const (
	teamName = "acme"
	teamPass = "frase-del-grupo-789"
	// teamSecret tiene la forma de una llave de Anthropic (no es real).
	teamSecret = "sk-ant-api03-PRUEBAxGRUPOxNOxESxREALx0123456789"
)

var teamServer = domain.Server{Name: "vps-acme", Target: "copysse-acme@vps", Team: teamName}

// newTeamFlow es newFlow con el usuario del grupo: su carpeta con la puerta
// instalada (como la deja setup_team.sh) y el ssh falso que entra por ella.
func newTeamFlow(t *testing.T) (*flow, string) {
	f := newFlow(t)
	home := filepath.Join(f.root, "copysse-acme")
	for rel, body := range hub.GateFiles() {
		p := filepath.Join(home, rel)
		mustDo(t, os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, []byte(body), 0o600))
	}
	script := "#!/bin/sh\ntarget=\nwhile [ $# -gt 0 ]; do case $1 in --) shift; target=$1; shift; break;; -o|-i) shift 2;; " +
		"*) shift;; esac; done\ncase $target in\ncopysse-acme@*) cd " + home + " && HOME=" + home +
		" SSH_ORIGINAL_COMMAND=\"$*\" exec /bin/sh -c '" + hub.ForcedCommand(teamName, ".copysse-hub") + "' ;;\n" +
		"*) cd " + f.server + " && HOME=" + f.server + " exec sh -c \"$*\" ;;\nesac\n"
	mustDo(t, os.WriteFile(filepath.Join(f.root, "bin", "ssh"), []byte(script), 0o700))
	return f, home
}

func (m *flowMachine) addTeam(t *testing.T) {
	t.Helper()
	if _, err := m.graph().Servers.Add(context.Background(), app.ServerAddRequest{Server: teamServer}, nil); err != nil {
		t.Fatal(err)
	}
}

func (m *flowMachine) team(t *testing.T, join bool, name string, accept ...string) (*app.TeamResult, error) {
	t.Helper()
	g := m.graph(teamPass)
	req := app.TeamRequest{Team: teamName, Name: name}
	if join {
		return g.Team.Join(context.Background(), req, gate(true, accept...))
	}
	return g.Team.Init(context.Background(), req, gate(true, accept...))
}

func (m *flowMachine) teamPush(req app.PushRequest, yes bool, accept ...string) (*app.PushResult, error) {
	req.Hub, req.ProjectDir = app.HubTarget{Space: teamName}, m.proj
	return m.graph().Hub.Push(context.Background(), req, gate(yes, accept...))
}

// TestTeamFlow: crear el grupo y unirse piden el consentimiento de peligro;
// sin él no se sube nada; la vista previa enseña los posibles secretos sin
// su valor; la memoria solo sale con --with-memory y team_memory; y quien
// baja la conversación de otra persona recibe la orden de rama.
func TestTeamFlow(t *testing.T) {
	f, home := newTeamFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.addTeam(t)
	if _, err := a.teamPush(app.PushRequest{}, true); !errors.Is(err, app.ErrNotConnected) {
		t.Fatalf("sin unirse: %v", err)
	}
	_, err := a.team(t, false, "mael")
	var nc *app.NeedsConfirmation
	if !errors.As(err, &nc) || nc.Missing[0].ID != domain.ConfirmTeamShare || !nc.Missing[0].Danger {
		t.Fatalf("team init sin --accept team_share (aunque haya -y): %v", err)
	}
	// Prueba real en el VPS: el texto terminaba en «…que el agente leyó del grupo prueba».
	if q := nc.Missing[0].Text; !strings.HasPrefix(q, "Grupo "+teamName+": ") || strings.Contains(q, "leyó del grupo") {
		t.Fatalf("texto de team_share: %q", q)
	}
	if r, err := a.team(t, false, "mael", domain.ConfirmTeamShare); err != nil || !r.Created || r.Members != 1 {
		t.Fatalf("team init: %+v %v", r, err)
	}
	testNoConsent(t, a)
	a.chat(flowID, "mira mi .env: ANTHROPIC_API_KEY="+teamSecret)
	mustDo(t, os.MkdirAll(filepath.Join(a.home, ".claude", "projects", projDir(a.proj), "memory"), 0o700),
		os.WriteFile(filepath.Join(a.home, ".claude", "projects", projDir(a.proj), "memory", "MEMORY.md"), []byte("- mía\n"), 0o600),
		os.WriteFile(filepath.Join(a.home, ".claude", "CLAUDE.md"), []byte("instrucciones personales\n"), 0o600))
	testSharePreview(t, a)
	_, err = a.teamPush(app.PushRequest{}, true)
	if !errors.As(err, &nc) || len(nc.Missing) != 1 || nc.Missing[0].ID != domain.ConfirmTeamNew || !nc.Missing[0].Danger {
		t.Fatalf("sin id, compartir por primera vez es de peligro (no basta -y): %v", err)
	}
	r, err := a.teamPush(app.PushRequest{}, true, domain.ConfirmTeamNew)
	if err != nil || len(r.Pushed) != 1 || r.Space != teamName {
		t.Fatalf("push --team: %+v %v", r, err)
	}
	if names := objectEntries(t, a, home, r.Pushed[0]); hasPrefix(names, "claude/memory") || hasPrefix(names, "CLAUDE.md") {
		t.Fatalf("sin --with-memory salió la memoria (o CLAUDE.md): %v", names)
	}
	testMemory(t, a, home)
	testForeignPull(t, b)
}

// testNoConsent (aceptación): con la llave del grupo pero sin el
// consentimiento guardado, push --team falla; team join lo vuelve a guardar
// sin pedir la frase (la llave ya está aquí).
func testNoConsent(t *testing.T, a *flowMachine) {
	ctx := context.Background()
	a.use()
	st, err := hubstate.Store{}.Load(ctx, teamServer.Name, teamName)
	mustDo(t, err)
	st.Team = nil
	mustDo(t, hubstate.Store{}.Save(ctx, teamServer.Name, teamName, st))
	_, err = a.teamPush(app.PushRequest{}, true)
	if !errors.Is(err, app.ErrNoConsent) || jsonv1.ErrorCode(err) != "no_consent" {
		t.Fatalf("sin consentimiento: %v", err)
	}
	if r, err := a.team(t, true, "mael", domain.ConfirmTeamShare); err != nil || r.Created {
		t.Fatalf("volver a unirse: %+v %v", r, err)
	}
}

// testSharePreview: la vista previa de la subida al grupo trae el primer
// mensaje, la fecha y los posibles secretos (tipo y recuento) y nunca su
// valor, tampoco en --json.
func testSharePreview(t *testing.T, a *flowMachine) {
	_, err := a.teamPush(app.PushRequest{}, false)
	var nc *app.NeedsConfirmation
	if !errors.As(err, &nc) {
		t.Fatalf("push --team sin -y: %v", err)
	}
	pv := nc.Preview.(*app.HubPushPreview)
	if !pv.Team || len(pv.Chats) != 1 || pv.Chats[0].Modified.IsZero() || !strings.Contains(pv.Chats[0].FirstPrompt, "mira mi") {
		t.Fatalf("vista previa: %+v", pv)
	}
	kinds := map[string]int{}
	for _, s := range pv.Chats[0].Secrets {
		kinds[s.Kind] = s.Count
	}
	// La llave, solo en el registro: el primer mensaje del manifiesto, que también
	// viaja, va tapado (aunque se sigue viendo que asigna algo).
	if kinds[domain.SecretAnthropic] != 1 || kinds[domain.SecretAssignment] != 2 {
		t.Fatalf("posibles secretos: %+v", pv.Chats[0].Secrets)
	}
	var out bytes.Buffer
	mustDo(t, jsonv1.Encode(&out, jsonv1.Failure("push", err)))
	if !strings.Contains(out.String(), `"secrets":[`) || !strings.Contains(out.String(), `"team":"acme"`) {
		t.Fatalf("--json sin el detalle: %s", out.String())
	}
	if strings.Contains(out.String(), "PRUEBAxGRUPO") {
		t.Fatalf("el valor del secreto sale en --json: %s", out.String())
	}
}

// testMemory (aceptación): --with-memory a un grupo es otra confirmación
// de peligro; aceptada, la memoria va en el paquete.
func testMemory(t *testing.T, a *flowMachine, home string) {
	a.appendTo(flowID, "con memoria")
	_, err := a.teamPush(app.PushRequest{WithMemory: true}, true)
	var nc *app.NeedsConfirmation
	if !errors.As(err, &nc) || len(nc.Missing) != 1 || nc.Missing[0].ID != domain.ConfirmTeamMemory {
		t.Fatalf("--with-memory sin --accept team_memory: %v", err)
	}
	r, err := a.teamPush(app.PushRequest{WithMemory: true}, true, domain.ConfirmTeamMemory)
	if err != nil || len(r.Pushed) != 1 {
		t.Fatalf("push --with-memory: %+v %v", r, err)
	}
	if names := objectEntries(t, a, home, r.Pushed[0]); !hasPrefix(names, "claude/memory") || hasPrefix(names, "CLAUDE.md") {
		t.Fatalf("con --with-memory: %v", names)
	}
}

// testForeignPull (aceptación): B se une con la frase y baja la
// conversación de mael: la orden para seguir es la de rama nativa.
func testForeignPull(t *testing.T, b *flowMachine) {
	b.addTeam(t)
	r, err := b.team(t, true, "ana", domain.ConfirmTeamShare)
	if err != nil || r.Members != 2 || r.Chats != 1 {
		t.Fatalf("team join: %+v %v", r, err)
	}
	pr, err := b.graph().Hub.Pull(context.Background(), app.PullRequest{Hub: app.HubTarget{Space: teamName}, ProjectDir: b.proj},
		gate(true))
	if err != nil || len(pr.Installed) != 1 {
		t.Fatalf("pull --team: %+v %v", pr, err)
	}
	// I1: bajar lo que escribió otra persona avisa de que trae sus instrucciones.
	if !hasWarning(pr.Preview.Warnings, domain.WarnForeignChat, "sus instrucciones para el agente") {
		t.Fatalf("falta el aviso del chat ajeno: %+v", pr.Preview.Warnings)
	}
	in := pr.Installed[0]
	argv := strings.Join(in.Resume[0].Argv, " ")
	if !in.Fork || in.By.Name != "mael" || argv != "claude --resume "+flowID+" --fork-session" {
		t.Fatalf("orden de rama: %+v %q", in, argv)
	}
	list, err := b.graph().Team.List(context.Background(), "")
	if err != nil || len(list) != 1 || !list[0].Consent || strings.Join(list[0].Members, ",") != "mael,ana" {
		t.Fatalf("team ls: %+v %v", list, err)
	}
}

// objectEntries descifra en la prueba el objeto subido (con la llave del
// grupo de ese equipo) y lista lo que lleva el paquete.
func objectEntries(t *testing.T, m *flowMachine, home string, p app.PushedChat) []string {
	t.Helper()
	m.use()
	id, err := hubstate.Store{}.LoadKey(context.Background(), teamServer.Name, teamName)
	mustDo(t, err)
	enc := newestObject(t, filepath.Join(home, ".copysse-hub", "spaces", teamName, "objects"), p.Size)
	var plain bytes.Buffer
	mustDo(t, secret.Space{}.Open(id, bytes.NewReader(enc), &plain))
	zr, err := gzip.NewReader(&plain)
	mustDo(t, err)
	tr := tar.NewReader(zr)
	var names []string
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return names
		}
		mustDo(t, err)
		names = append(names, h.Name)
	}
}

// newestObject es el objeto del almacén con ese tamaño.
func newestObject(t *testing.T, dir string, size int64) []byte {
	t.Helper()
	ents, err := os.ReadDir(dir)
	mustDo(t, err)
	for _, e := range ents {
		if fi, _ := e.Info(); fi != nil && fi.Size() == size {
			b, err := os.ReadFile(filepath.Join(dir, e.Name()))
			mustDo(t, err)
			return b
		}
	}
	t.Fatalf("no hay un objeto de %d bytes en %s", size, dir)
	return nil
}

func hasPrefix(names []string, p string) bool {
	for _, n := range names {
		if strings.HasPrefix(strings.TrimPrefix(n, "payload/"), p) || strings.Contains(n, "/"+p) {
			return true
		}
	}
	return false
}

func projDir(cwd string) string {
	return strings.NewReplacer("/", "-", ".", "-", "_", "-", ":", "-").Replace(cwd)
}

// TestTeamFlowGuards: un grupo nunca va al usuario personal, una cuenta
// nunca va a un grupo y un miembro no puede borrar el almacén del grupo.
func TestTeamFlowGuards(t *testing.T) {
	f, _ := newTeamFlow(t)
	a := f.machine("A")
	a.add(t)
	a.addTeam(t)
	ctx := context.Background()
	g := a.graph()
	if _, err := g.Hub.Push(ctx, app.PushRequest{Hub: app.HubTarget{Server: "vps", Space: teamName}, ProjectDir: a.proj}, gate(true)); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("grupo en el servidor personal: %v", err)
	}
	if _, err := g.Hub.Push(ctx, app.PushRequest{Hub: app.HubTarget{Server: "vps-acme"}, ProjectDir: a.proj}, gate(true)); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("espacio personal en el servidor del grupo: %v", err)
	}
	if _, err := g.Hub.PushAccount(ctx, app.AccountPushRequest{Team: teamName}, gate(true)); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("cuenta a un grupo: %v", err)
	}
	if _, err := g.Servers.Remove(ctx, "vps-acme", true, gate(true, domain.ConfirmPurge)); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("purge del grupo: %v", err)
	}
	if _, err := g.Team.Join(ctx, app.TeamRequest{Team: teamName}, gate(true, domain.ConfirmTeamShare)); !errors.Is(err, app.ErrHubMissing) {
		t.Fatalf("unirse a un grupo que no existe: %v", err)
	}
	b, _ := json.Marshal(teamServer)
	if !strings.Contains(string(b), `"team":"acme"`) {
		t.Fatal(string(b))
	}
}
