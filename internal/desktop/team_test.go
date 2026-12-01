package desktop

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

var acmeServer = domain.Server{Name: "vps-acme", Target: "copysse-acme@vps.example", Team: "acme"}

// TestTeamListAndServers: el servidor de un grupo dice de qué grupo es (la
// app no lo enseña como personal) y cada grupo sale con su destino, sus
// miembros y si este equipo dio su consentimiento.
func TestTeamListAndServers(t *testing.T) {
	h := newHarness(t)
	h.srv.list = []app.ServerEntry{{Server: domain.Server{Name: "vps", Target: "copysse@vps.example", Default: true}},
		{Server: acmeServer, Spaces: []string{"acme"}}}
	h.team.list = []app.TeamEntry{{Team: "acme", Server: "vps-acme", Joined: true, Members: []string{"mael", "ana"}, Chats: 3,
		Consent: true}, {Team: "diseno", Server: "vps-diseno"}}
	srvs, err := h.api.Servers()
	if err != nil || srvs[0].Team != "" || srvs[1].Team != "acme" {
		t.Fatalf("Servers = %+v, %v", srvs, err)
	}
	teams, err := h.api.TeamList()
	if err != nil || len(teams) != 2 {
		t.Fatalf("TeamList = %+v, %v", teams, err)
	}
	if a := teams[0]; a.Target != "copysse-acme@vps.example" || !a.Joined || !a.Consent || a.Chats != 3 || len(a.Members) != 2 {
		t.Errorf("grupo mal traducido: %+v", a)
	}
	if d := teams[1]; d.Joined || d.Members == nil || d.Target != "" {
		t.Errorf("un grupo sin unirse lleva miembros vacíos (no null) y sin destino conocido: %+v", d)
	}
}

// TestTeamInitWithSetup: crear un grupo con el administrador prepara antes
// el usuario del grupo (sin frase) y después crea el grupo en el servidor
// que quedó registrado, con la frase nueva y el consentimiento de peligro.
func TestTeamInitWithSetup(t *testing.T) {
	const phrase = "frase del grupo SECRETA 1"
	h := newHarness(t)
	var setup app.ServerSetupRequest
	h.srv.setup = func(_ context.Context, r app.ServerSetupRequest, _ app.Confirmer) (*app.ServerSetupResult, error) {
		setup = r
		return &app.ServerSetupResult{Server: acmeServer, Preview: &app.ServerSetupPreview{User: "copysse-acme", Team: "acme"}}, nil
	}
	var got app.TeamRequest
	var gotPhrase string
	h.team.init = func(ctx context.Context, r app.TeamRequest, c app.Confirmer) (*app.TeamResult, error) {
		got = r
		if ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmTeamShare, Danger: true, Text: "¿Compartir?"}); !ok || err != nil {
			return nil, app.ErrCanceled
		}
		gotPhrase, _ = h.phrases.Passphrase(ctx, app.PassSpace, true)
		return &app.TeamResult{Team: r.Team, Server: acmeServer, Member: domain.Member{Name: "mael", Device: "fedora"}, Created: true,
			Members: 1}, nil
	}
	id, err := h.api.StartTeamInit(TeamInitReq{Team: " acme ", Name: "Mael", Admin: "root@vps.example"}, phrase)
	if err != nil {
		t.Fatal(err)
	}
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if !q.Danger {
		t.Fatalf("el consentimiento del grupo tiene que ser de peligro: %+v", q)
	}
	h.assertNoSecrets(t, phrase)
	_ = h.api.Answer(id, q.ConfirmID, true)
	done := h.ev.next(t, EventDone)
	if setup.Team != "acme" || setup.Admin != "root@vps.example" || got.Server != "vps-acme" || got.Name != "Mael" || gotPhrase != phrase {
		t.Fatalf("setup %+v, init %+v, frase %q", setup, got, gotPhrase)
	}
	if js := jsonOf(t, done.payload); strings.Contains(js, phrase) || !strings.Contains(js, "Estás en el grupo acme") {
		t.Errorf("resultado: %s", js)
	}
}

// TestTeamJoinRegistersServer: unirse desde otro equipo registra antes el
// usuario del grupo (copysse-<grupo>@equipo) y se une con la frase; con la
// llave ya aquí, sin frase, solo da el consentimiento.
func TestTeamJoinRegistersServer(t *testing.T) {
	h := newHarness(t)
	var added domain.Server
	h.srv.add = func(_ context.Context, r app.ServerAddRequest) (*app.ServerAddResult, error) {
		added = r.Server
		return &app.ServerAddResult{Server: r.Server, Space: "acme"}, nil
	}
	var phrase string
	h.team.join = func(ctx context.Context, r app.TeamRequest, _ app.Confirmer) (*app.TeamResult, error) {
		phrase, _ = h.phrases.Passphrase(ctx, app.PassSpace, false)
		return &app.TeamResult{Team: r.Team, Server: acmeServer, Member: domain.Member{Name: "ana", Device: "portatil"}, Members: 2}, nil
	}
	if _, err := h.api.StartTeamJoin(TeamJoinReq{Team: "acme", Host: " vps.example ", Server: "vps-acme"}, "la frase del grupo"); err != nil {
		t.Fatal(err)
	}
	h.ev.next(t, EventDone)
	if added.Target != "copysse-acme@vps.example" || added.Team != "acme" || added.Name != "vps-acme" || phrase != "la frase del grupo" {
		t.Fatalf("server add --team: %+v, frase %q", added, phrase)
	}
	added = domain.Server{}
	if _, err := h.api.StartTeamJoin(TeamJoinReq{Team: "acme"}, ""); err != nil {
		t.Fatal(err)
	}
	h.ev.next(t, EventDone)
	if added.Name != "" {
		t.Errorf("sin equipo no se registra nada: %+v", added)
	}
}

// TestTeamStartValidation: lo que falla sin preguntar rechaza la promesa.
func TestTeamStartValidation(t *testing.T) {
	h := newHarness(t)
	long := "una frase bien larga 1"
	cases := map[string]func() (string, error){
		"sin grupo":          func() (string, error) { return h.api.StartTeamInit(TeamInitReq{}, long) },
		"grupo personal":     func() (string, error) { return h.api.StartTeamJoin(TeamJoinReq{Team: "personal"}, long) },
		"grupo con espacios": func() (string, error) { return h.api.StartTeamJoin(TeamJoinReq{Team: "mi grupo"}, long) },
		"nombre no válido": func() (string, error) {
			return h.api.StartTeamJoin(TeamJoinReq{Team: "acme", Name: "ana/portátil"}, long)
		},
		"frase corta":   func() (string, error) { return h.api.StartTeamInit(TeamInitReq{Team: "acme"}, "corta") },
		"frase partida": func() (string, error) { return h.api.StartTeamJoin(TeamJoinReq{Team: "acme"}, long+"\nx") },
		"equipo con usuario": func() (string, error) {
			return h.api.StartTeamJoin(TeamJoinReq{Team: "acme", Host: "root@vps", Server: "vps-acme"}, long)
		},
		"sin nombre del servidor": func() (string, error) { return h.api.StartTeamJoin(TeamJoinReq{Team: "acme", Host: "vps"}, long) },
		"grupo del setup": func() (string, error) {
			return h.api.StartServerSetup(ServerSetupReq{Admin: "root@vps", Team: "A"}, "")
		},
	}
	for name, start := range cases {
		if id, err := start(); err == nil {
			t.Errorf("%s: se esperaba un rechazo, salió la operación %s", name, id)
		}
	}
	h.ev.none(t)
}

// TestTeamMemberSetup: añadir o quitar un miembro es server setup --team,
// sin frase del espacio (el usuario del grupo no tiene espacio personal).
func TestTeamMemberSetup(t *testing.T) {
	h := newHarness(t)
	var got app.ServerSetupRequest
	h.srv.setup = func(_ context.Context, r app.ServerSetupRequest, _ app.Confirmer) (*app.ServerSetupResult, error) {
		got = r
		return &app.ServerSetupResult{Server: acmeServer, Preview: &app.ServerSetupPreview{User: "copysse-acme", Team: "acme",
			Member: "ana"}, Facts: &app.ProvisionFacts{KeyAdded: true, Members: 2}}, nil
	}
	req := ServerSetupReq{Admin: "root@vps", Team: "acme", Member: "ana", MemberKey: "/home/u/ana.pub"}
	if _, err := h.api.StartServerSetup(req, ""); err != nil {
		t.Fatal(err)
	}
	done := h.ev.next(t, EventDone)
	if got.Team != "acme" || got.Member != "ana" || got.MemberKey != "/home/u/ana.pub" || got.RemoveMember != "" {
		t.Fatalf("petición: %+v", got)
	}
	if !strings.Contains(jsonOf(t, done.payload), "Llave de ana añadida") {
		t.Errorf("resultado: %+v", done.payload)
	}
}

// TestHubPushPreviewTeam: la vista previa es un push simulado al grupo que
// no pregunta nada; de cada conversación salen la fecha, el primer mensaje y
// el tipo y el recuento de los posibles secretos, y los avisos de peligro.
func TestHubPushPreviewTeam(t *testing.T) {
	h := newHarness(t)
	var got app.PushRequest
	mod := time.Date(2026, 11, 25, 9, 30, 0, 0, time.UTC)
	h.hub.push = func(_ context.Context, r app.PushRequest, c app.Confirmer) (*app.PushResult, error) {
		got = r
		if c == nil {
			t.Error("Push necesita un Confirmer también al simular")
		}
		pv := &app.HubPushPreview{Server: acmeServer, Space: "acme", Team: true, WithMemory: r.WithMemory, Unchanged: 2,
			Chats: []app.HubChatLine{{Tool: "claude", ID: "7f3c", Title: "Desplegar con [posible secreto]", Status: app.SyncLocalOnly,
				Size: 900, Modified: mod, FirstPrompt: "usa [posible secreto]",
				Secrets: []domain.SecretCount{{Kind: domain.SecretAWS, Count: 3}, {Kind: domain.SecretDotEnv, Count: 1}}}},
			Warnings: []domain.Warning{{Code: domain.WarnTeamShare, Text: "Las personas del grupo podrán leer…"},
				{Code: domain.WarnExperimental, Text: "agy es EXPERIMENTAL"}}}
		return &app.PushResult{DryRun: true, Preview: pv}, nil
	}
	pv, err := h.api.HubPushPreview(PushReq{Server: "vps-acme", Team: "acme", Tool: "claude", WithMemory: true})
	if err != nil {
		t.Fatal(err)
	}
	if !got.DryRun || got.Hub.Space != "acme" || !got.All || !got.WithMemory {
		t.Fatalf("petición: %+v", got)
	}
	c := pv.Chats[0]
	if pv.Team != "acme" || c.Secrets != "3 llave de AWS (AKIA), 1 lectura de un .env" || c.SecretLines != 4 ||
		c.Modified != "2026-11-25T09:30:00Z" || c.FirstPrompt != "usa [posible secreto]" || c.StatusLabel != "Solo aquí" {
		t.Errorf("vista previa: %+v", pv)
	}
	if len(pv.Warnings) != 2 || pv.Warnings[0].Kind != "danger" || pv.Warnings[1].Kind != "warn" {
		t.Errorf("avisos: %+v", pv.Warnings)
	}
	h.ev.none(t)
}

// TestTeamErrorsSayWhereToGo: sin el consentimiento (o sin unirse) el error
// dice la pantalla de la app, nunca la orden de la terminal.
func TestTeamErrorsSayWhereToGo(t *testing.T) {
	h := newHarness(t)
	noConsent := fmt.Errorf("%w acme: únete con «copysse team join acme --accept team_share»", app.ErrNoConsent)
	h.hub.push = func(context.Context, app.PushRequest, app.Confirmer) (*app.PushResult, error) { return nil, noConsent }
	if _, err := h.api.HubPushPreview(PushReq{Team: "acme"}); err == nil || strings.Contains(err.Error(), "copysse") ||
		!strings.Contains(err.Error(), "Servidor → Grupos → Dar mi consentimiento") {
		t.Errorf("vista previa sin consentimiento: %v", err)
	}
	if _, err := h.api.StartPush(PushReq{Team: "acme"}); err != nil {
		t.Fatal(err)
	}
	if js := jsonOf(t, h.ev.next(t, EventError).payload); strings.Contains(js, "copysse team") || !strings.Contains(js, "consentimiento") {
		t.Errorf("subir sin consentimiento: %s", js)
	}
	h.hub.list = func(app.PullRequest) (*app.HubListResult, error) {
		return nil, fmt.Errorf("%w (acme en vps-acme): conéctalo con «copysse server add»", app.ErrNotConnected)
	}
	if _, err := h.api.HubList(PullReq{Team: "acme"}); err == nil || !strings.Contains(err.Error(), "Servidor → Grupos → Unirme") {
		t.Errorf("mirar un grupo sin unirse: %v", err)
	}
	h.team.init = func(context.Context, app.TeamRequest, app.Confirmer) (*app.TeamResult, error) {
		return nil, fmt.Errorf("%w: el grupo acme ya está en vps; únete con «copysse team join acme»", app.ErrHubExists)
	}
	if _, err := h.api.StartTeamInit(TeamInitReq{Team: "acme"}, "una frase bien larga 1"); err != nil {
		t.Fatal(err)
	}
	if js := jsonOf(t, h.ev.next(t, EventError).payload); strings.Contains(js, "copysse team") || !strings.Contains(js, "Unirme a un grupo") {
		t.Errorf("crear un grupo que ya existe: %s", js)
	}
}

// TestPullForkFromTeam: bajar la conversación de otra persona del grupo da
// la orden de rama y op:done.resumeFork dice de quién es; la tuya, "".
func TestPullForkFromTeam(t *testing.T) {
	h := newHarness(t)
	var got app.PullRequest
	h.hub.pull = func(_ context.Context, r app.PullRequest, _ app.Confirmer) (*app.PullResult, error) {
		got = r
		return &app.PullResult{Installed: []app.PulledChat{
			{ID: "1a2b", Title: "Mía", By: domain.Member{Name: "mael", Device: "fedora"},
				Resume: []app.ResumeHint{{Cwd: "/p/api", Argv: []string{"claude", "--resume", "1a2b"}}}},
			{ID: "7f3c", Title: "De Ana", By: domain.Member{Name: "ana", Device: "portatil"}, Fork: true,
				Resume: []app.ResumeHint{{Cwd: "/p/api", Argv: []string{"claude", "--resume", "7f3c", "--fork-session"}}}},
		}}, nil
	}
	if _, err := h.api.StartPull(PullReq{Server: "vps-acme", Team: "acme"}); err != nil {
		t.Fatal(err)
	}
	done := h.ev.next(t, EventDone).payload.(DoneEvent)
	if got.Hub.Space != "acme" || got.Hub.Server != "vps-acme" {
		t.Fatalf("pull: %+v", got)
	}
	if len(done.Resume) != 2 || len(done.ResumeFork) != 2 || done.ResumeFork[0] != "" || done.ResumeFork[1] != "ana@portatil" ||
		!strings.Contains(done.Resume[1], "--fork-session") {
		t.Fatalf("resume %+v, resumeFork %+v", done.Resume, done.ResumeFork)
	}
	h.hub.pull = func(context.Context, app.PullRequest, app.Confirmer) (*app.PullResult, error) {
		return &app.PullResult{}, nil
	}
	if _, err := h.api.StartPull(PullReq{}); err != nil {
		t.Fatal(err)
	}
	if done := h.ev.next(t, EventDone).payload.(DoneEvent); done.ResumeFork == nil {
		t.Error("resumeFork tiene que ser un array, no null")
	}
}

// A1 e I7 en la app: la vista previa de una subida al grupo dice qué se tapó
// en cada conversación, quiénes la leerán y qué pasa con la memoria, sin
// nombrar opciones de la CLI.
func TestPushPreviewScrub(t *testing.T) {
	pv := &app.HubPushPreview{Server: domain.Server{Name: "vps-acme"}, Space: "acme", Team: true, Members: []string{"ana"},
		Chats: []app.HubChatLine{{Tool: "claude", ID: "x", Share: &app.ShareStats{Memory: 2, Identity: 1, Unchecked: true}}}}
	got := pushPreviewOf(pv)
	c := got.Chats[0]
	if !strings.Contains(c.Scrubbed, "2 registros con tus instrucciones") || !strings.Contains(c.Scrubbed, "1 dato de tu cuenta") ||
		!c.Unchecked {
		t.Fatalf("chat: %+v", c)
	}
	var notes []string
	for _, l := range got.Notes {
		notes = append(notes, l.Text)
	}
	all := strings.Join(notes, "\n")
	if !strings.Contains(all, "Lo leerán: ana") || !strings.Contains(all, "se tapan") || strings.Contains(all, "--") {
		t.Fatalf("notas: %s", all)
	}
}
