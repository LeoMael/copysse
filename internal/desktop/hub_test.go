package desktop

import (
	"context"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestServersAndChecks: los servidores salen sin conectarse; una revisión
// con fallos no es un error (las comprobaciones dicen qué falta), el aviso
// de peligro sale como error y el arreglo de permisos lleva su botón.
func TestServersAndChecks(t *testing.T) {
	h := newHarness(t)
	h.srv.list = []app.ServerEntry{{Server: domain.Server{Name: "vps", Target: "copysse@vps.example", Default: true},
		Spaces: []string{"personal"}}}
	srvs, err := h.api.Servers()
	if err != nil || len(srvs) != 1 || srvs[0].HubDir != domain.DefaultHubDir || !srvs[0].Default || srvs[0].Spaces[0] != "personal" {
		t.Fatalf("Servers = %+v, %v", srvs, err)
	}
	checks := []app.DoctorCheck{
		{Level: app.CheckOK, Kind: "ssh", Msg: "ssh conecta", Detail: "no se enseña"},
		{Level: app.CheckWarn, Kind: "sudo", Danger: true, Msg: "PELIGRO: puede usar sudo"},
		{Level: app.CheckWarn, Kind: "perms", Msg: "permisos abiertos", Fix: &app.DoctorFix{ID: "fix-perms", Kind: app.FixChmod}},
		{Level: app.CheckFail, Kind: "tools", Msg: "faltan órdenes"},
	}
	h.srv.check = func(context.Context, app.Confirmer) (*app.ServerCheckResult, error) {
		return &app.ServerCheckResult{Checks: checks}, &app.CheckFailed{Checks: checks, First: "faltan órdenes"}
	}
	got, err := h.api.ServerChecks("vps")
	if err != nil || len(got) != 4 {
		t.Fatalf("ServerChecks = %+v, %v", got, err)
	}
	if got[0].Level != "ok" || got[0].Detail != "" || got[1].Level != "error" || got[2].FixID != "fix-perms" ||
		got[2].FixLabel != "Corregir permisos" || got[3].Level != "error" {
		t.Errorf("comprobaciones mal traducidas: %+v", got)
	}
	h.srv.check = func(context.Context, app.Confirmer) (*app.ServerCheckResult, error) { return nil, app.ErrConnect }
	if _, err := h.api.ServerChecks("vps"); err == nil || !strings.Contains(err.Error(), "conectar") {
		t.Errorf("un fallo de conexión debe rechazar la promesa: %v", err)
	}
}

// TestServerSetupFlow: preparar el servidor pregunta con op:confirm de
// peligro (nunca con --accept), la frase del espacio llega al caso de uso y
// la contraseña de sudo se pide con op:input secreto; ninguna queda en el
// puente ni sale en los eventos.
func TestServerSetupFlow(t *testing.T) {
	const space, sudo = "frase del espacio SECRETA", "contraseña-de-sudo-SECRETA"
	h := newHarness(t)
	var gotSpace, gotSudo string
	h.srv.setup = func(ctx context.Context, r app.ServerSetupRequest, c app.Confirmer) (*app.ServerSetupResult, error) {
		if r.Admin != "root@vps.example" || r.Name != "vps" {
			t.Errorf("petición: %+v", r)
		}
		_ = c.(app.Reviewer).Review(ctx, &app.ServerSetupPreview{Admin: r.Admin, Target: "copysse@vps.example", User: "copysse"})
		if ok, err := c.Confirm(ctx, domain.Confirmation{ID: app.ConfirmServerSetup, Danger: true, Text: "¿Como root?"}); err != nil || !ok {
			return nil, app.ErrCanceled
		}
		gotSpace, _ = h.phrases.Passphrase(ctx, app.PassSpace, true)
		gotSudo, _ = h.phrases.Passphrase(ctx, app.PassSudo, false)
		return &app.ServerSetupResult{Server: domain.Server{Name: "vps", Target: "copysse@vps.example"},
			Preview: &app.ServerSetupPreview{User: "copysse"}, Existing: true}, nil
	}
	id, err := h.api.StartServerSetup(ServerSetupReq{Admin: " root@vps.example ", Name: "vps"}, space)
	if err != nil {
		t.Fatal(err)
	}
	seen := []event{h.ev.next(t, EventReview)}
	q := h.ev.next(t, EventConfirm)
	if !q.payload.(ConfirmEvent).Danger {
		t.Fatalf("preparar como root tiene que ser una confirmación de peligro: %+v", q.payload)
	}
	h.assertNoSecrets(t, space)
	_ = h.api.Answer(id, q.payload.(ConfirmEvent).ConfirmID, true)
	in := h.ev.next(t, EventInput)
	if !in.payload.(InputEvent).Secret {
		t.Fatalf("la contraseña de sudo tiene que pedirse como secreto: %+v", in.payload)
	}
	_ = h.api.Input(id, in.payload.(InputEvent).InputID, sudo)
	seen = append(seen, q, in, h.ev.next(t, EventDone))
	if gotSpace != space || gotSudo != sudo {
		t.Fatalf("el caso de uso no recibió las frases: %q %q", gotSpace, gotSudo)
	}
	h.assertNoSecrets(t, space, sudo)
	for _, e := range seen {
		if js := jsonOf(t, e.payload); strings.Contains(js, space) || strings.Contains(js, sudo) {
			t.Errorf("un secreto sale en %s: %s", e.name, js)
		}
	}
}

// TestServerStartValidation: lo que falla sin preguntar rechaza la promesa.
func TestServerStartValidation(t *testing.T) {
	h := newHarness(t)
	long := "una frase bien larga"
	cases := map[string]func() (string, error){
		"sin administrador": func() (string, error) { return h.api.StartServerSetup(ServerSetupReq{}, long) },
		"frase corta":       func() (string, error) { return h.api.StartServerSetup(ServerSetupReq{Admin: "root@vps"}, "corta") },
		"frase con salto de línea": func() (string, error) {
			return h.api.StartServerUse(ServerUseReq{Name: "vps", Target: "copysse@vps"}, long+"\nx")
		},
		"destino no válido": func() (string, error) { return h.api.StartServerUse(ServerUseReq{Name: "vps", Target: "a b"}, long) },
		"quitar sin nombre": func() (string, error) { return h.api.StartServerRemove("", false) },
		"modo de entrega":   func() (string, error) { return h.api.StartAccountPush(AccountPushReq{Mode: "x"}, long) },
		"caducidad": func() (string, error) {
			return h.api.StartAccountPush(AccountPushReq{Mode: "token", TTLHours: 200}, long)
		},
		"frase de entrega corta": func() (string, error) { return h.api.StartAccountPush(AccountPushReq{Mode: "token"}, "corta") },
		"bajar sin frase":        func() (string, error) { return h.api.StartAccountPull(AccountPullReq{}, "") },
	}
	for name, start := range cases {
		if id, err := start(); err == nil {
			t.Errorf("%s: se esperaba un rechazo, salió la operación %s", name, id)
		}
	}
	h.ev.none(t)
}

// TestHubListAndDeliveries: el estado en palabras del usuario y quién la
// subió; las entregas sin secretos, con quién las usó.
func TestHubListAndDeliveries(t *testing.T) {
	h := newHarness(t)
	var got app.PullRequest
	h.hub.list = func(r app.PullRequest) (*app.HubListResult, error) {
		got = r
		return &app.HubListResult{Server: "vps", Space: "personal", Chats: []app.HubChatLine{
			{Tool: "claude", ID: "7f3c", Title: "Arreglar el login", Project: domain.HubProject{Name: "api"},
				Status: app.SyncServerNewer, Size: 812, By: "ana@portatil"},
			{Tool: "claude", ID: "1a2b", Title: "Solo aquí", Status: app.SyncLocalOnly},
		}}, nil
	}
	list, err := h.api.HubList(PullReq{Server: "vps", Tool: "claude"})
	if err != nil || len(list.Chats) != 2 || !got.All || got.Local.Tool != "claude" || got.Hub.Server != "vps" {
		t.Fatalf("HubList = %+v, %v (petición %+v)", list, err, got)
	}
	if c := list.Chats[0]; c.StatusLabel != "Más nueva en el servidor" || c.Project != "api" || c.By != "ana@portatil" {
		t.Errorf("chat mal traducido: %+v", c)
	}
	at := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	h.hub.deliveries = []app.DeliveryLine{{State: domain.DeliveryConsumed, Delivery: domain.HubDelivery{ID: "d-1", Tool: "claude",
		Account: "default", Mode: domain.AuthToken, Object: "123-abc.age", From: domain.Member{Name: "mael", Device: "fedora"},
		CreatedAt: at, ExpiresAt: at.Add(24 * time.Hour), Uses: []domain.DeliveryUse{{By: domain.Member{Name: "mael", Device: "mac"}}}}}}
	ds, err := h.api.Deliveries("vps")
	if err != nil || len(ds) != 1 || ds[0].From != "mael@fedora" || ds[0].UsedBy != "mael@mac" || ds[0].State != "consumed" ||
		ds[0].ExpiresAt != "2026-11-26T10:00:00Z" || strings.Contains(jsonOf(t, ds), "123-abc") {
		t.Errorf("Deliveries = %+v, %v", ds, err)
	}
}

// TestPushAndPull: sin ids se suben (o traen) todas las que cambiaron; los
// comandos para continuar llegan aparte en op:done.resume.
func TestPushAndPull(t *testing.T) {
	h := newHarness(t)
	h.hub.push = func(_ context.Context, r app.PushRequest, _ app.Confirmer) (*app.PushResult, error) {
		if !r.All || r.Local.Account != "trabajo" || !r.WithMemory {
			t.Errorf("push: %+v", r)
		}
		return &app.PushResult{Pushed: []app.PushedChat{{ID: "7f3c", Title: "Login", Rev: 2}}}, nil
	}
	if _, err := h.api.StartPush(PushReq{Tool: "claude", Account: "trabajo", WithMemory: true}); err != nil {
		t.Fatal(err)
	}
	h.ev.next(t, EventDone)
	h.hub.pull = func(_ context.Context, r app.PullRequest, _ app.Confirmer) (*app.PullResult, error) {
		if r.All || len(r.IDs) != 1 || r.Cwd != "/proyectos/api" {
			t.Errorf("pull: %+v", r)
		}
		return &app.PullResult{Installed: []app.PulledChat{{ID: "7f3c", Title: "Login", Account: "default",
			Resume: []app.ResumeHint{{Cwd: "/proyectos/api", Argv: []string{"claude", "--resume", "7f3c"}}}}},
			Skipped: []app.HubSkippedChat{{Chat: app.HubChatLine{ID: "9a8b7c6d5e", Title: "Otra"}, Reason: "trae una subcarpeta que no es válida"}}}, nil
	}
	if _, err := h.api.StartPull(PullReq{IDs: []string{"7f3c"}, Cwd: "/proyectos/api"}); err != nil {
		t.Fatal(err)
	}
	done := h.ev.next(t, EventDone).payload.(DoneEvent)
	if len(done.Resume) != 1 || !strings.Contains(done.Resume[0], "--resume 7f3c") {
		t.Fatalf("resume = %+v", done.Resume)
	}
	skipped := false
	for _, l := range done.Lines {
		if strings.Contains(l.Text, "Para seguir") {
			t.Errorf("el comando para continuar sale también en las líneas: %+v", done.Lines)
		}
		skipped = skipped || (strings.Contains(l.Text, "Se salta 9a8b7c6d") && l.Kind == "warn")
	}
	// R7: el chat que se salta se ve en la app como aviso.
	if !skipped {
		t.Errorf("falta el aviso del chat saltado: %+v", done.Lines)
	}
}

// TestAccountDelivery: la frase de entrega llega al caso de uso como
// PassDelivery y nunca sale en los eventos; la caducidad va en horas.
func TestAccountDelivery(t *testing.T) {
	const pass = "frase de entrega SECRETA"
	h := newHarness(t)
	var got app.AccountPushRequest
	var phrase string
	h.hub.pushAccount = func(ctx context.Context, r app.AccountPushRequest, _ app.Confirmer) (*app.AccountPushResult, error) {
		got = r
		phrase, _ = h.phrases.Passphrase(ctx, app.PassDelivery, true)
		return &app.AccountPushResult{Server: "vps", Delivery: domain.HubDelivery{ID: "d-1", Tool: "claude",
			ExpiresAt: time.Now().Add(time.Hour)}}, nil
	}
	if _, err := h.api.StartAccountPush(AccountPushReq{Server: "vps", Tool: "claude", Mode: "token", TTLHours: 2}, pass); err != nil {
		t.Fatal(err)
	}
	done := h.ev.next(t, EventDone)
	if got.TTL != 2*time.Hour || got.Mode != domain.AuthToken || phrase != pass || strings.Contains(jsonOf(t, done.payload), pass) {
		t.Fatalf("entrega: %+v frase %q evento %+v", got, phrase, done.payload)
	}
	h.hub.pullAccount = func(ctx context.Context, r app.AccountPullRequest, _ app.Confirmer) (*app.AccountPullResult, error) {
		phrase, _ = h.phrases.Passphrase(ctx, app.PassDelivery, false)
		if r.Delivery != "d-1" {
			t.Errorf("pull --account: %+v", r)
		}
		return &app.AccountPullResult{Delivery: domain.HubDelivery{ID: "d-1"}}, nil
	}
	phrase = ""
	if _, err := h.api.StartAccountPull(AccountPullReq{Server: "vps", Delivery: "d-1"}, pass); err != nil {
		t.Fatal(err)
	}
	done = h.ev.next(t, EventDone)
	if phrase != pass || !strings.Contains(jsonOf(t, done.payload), "se borró del servidor") {
		t.Fatalf("bajar la entrega: frase %q, %+v", phrase, done.payload)
	}
}
