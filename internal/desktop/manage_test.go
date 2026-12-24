package desktop

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// evil es un texto con escapes de terminal, bidi y HTML.
const evil = "hola\x1b[31m‮mundo <script>alert(1)</script>"

var cliNames = regexp.MustCompile(`copysse (ext|session|server|push|pull|handoff|team|account|device)\b|--[a-z]`)

// clean comprueba que lo que cruza el puente no lleva controles ni bidi ni
// nombra la CLI.
func clean(t *testing.T, v any) string {
	t.Helper()
	js := jsonOf(t, v)
	for _, bad := range []string{`\u001b`, "‮", `‮`} {
		if strings.Contains(js, bad) {
			t.Errorf("sin sanear (%q): %s", bad, js)
		}
	}
	if m := cliNames.FindString(js); m != "" {
		t.Errorf("nombra la CLI (%s): %s", m, js)
	}
	return js
}

// ask enseña pv y hace las preguntas, como el motor.
func ask(ctx context.Context, c app.Confirmer, pv app.Preview, qs ...domain.Confirmation) error {
	if err := c.(app.Reviewer).Review(ctx, pv); err != nil {
		return err
	}
	for _, q := range qs {
		if ok, err := c.Confirm(ctx, q); err != nil || !ok {
			return errors.Join(app.ErrCanceled, err)
		}
	}
	return nil
}

func manageRow() app.ChatRow {
	return app.ChatRow{Chat: domain.Chat{Session: domain.Session{Tool: "claude", ID: "c1", Title: evil, Cwd: "/w/api", Size: 10}, Messages: 3,
		Approx: []string{domain.ApproxMessages}}, Account: domain.Account{Tool: "claude", Name: "default", IsDefault: true}, State: domain.ChatIdle,
		Hub: &app.ChatHub{Server: "vps", Space: "acme", Status: app.SyncLocalNewer}}
}

func manageHarness(t *testing.T) *harness {
	h := newHarness(t)
	h.tools.tools = []app.Tool{manageTool{fakeTool{id: "claude"}}, fakeTool{id: "agy", exp: true}}
	return h
}

// TestChatsQueries: la lista, los datos y una página, con lo que se puede
// hacer con cada una y todo el texto plano y saneado.
func TestChatsQueries(t *testing.T) {
	h := manageHarness(t)
	var got app.ChatListRequest
	open := manageRow()
	open.Open, open.State = &domain.OpenChat{ID: "c2", PID: 7}, domain.ChatOpen
	agy := manageRow()
	agy.Chat.Tool, agy.Hub = "agy", nil
	h.chats.list = func(r app.ChatListRequest) (*app.ChatList, error) {
		got = r
		return &app.ChatList{Rows: []app.ChatRow{manageRow(), open, agy}, Size: 30,
			Processes: []app.AgentProcess{{Tool: "codex", Process: domain.Process{PID: 9, Cwd: evil}}}}, nil
	}
	l, err := h.api.ChatsList(ChatListReq{Project: "/w/api", Sort: "size", OlderThanDays: 2})
	if err != nil || !got.AllAccounts || got.All || got.Cwd != "/w/api" || got.Sort != app.SortSize || got.OlderThan.Hours() != 48 {
		t.Fatalf("petición: %+v %v", got, err)
	}
	c, o, ag := l.Chats[0], l.Chats[1], l.Chats[2]
	if !c.CanRead || !c.CanRemove || !strings.Contains(c.Resume, "claude --resume c1") || c.Hub.Team != "acme" || c.Project != "api" || c.Account != "default" {
		t.Errorf("fila: %+v", c)
	}
	if o.Resume != "" || o.Open.PID != 7 || ag.CanRead || ag.CanRemove || ag.Resume != "" || ag.Hub != nil || l.Size != 30 || len(l.Processes) != 1 {
		t.Errorf("filas: %+v %+v", o, ag)
	}
	if js := jsonOf(t, l); strings.Contains(js, `\u001b`) || strings.Contains(js, "‮") || !strings.Contains(js, `"account":"default"`) ||
		!strings.Contains(js, `"open":null`) || !strings.Contains(js, `"handoff":null`) {
		t.Errorf("json: %s", js)
	}
	for _, bad := range []ChatListReq{{Account: "x"}, {OlderThanDays: -1}, {OlderThanDays: maxDays + 1}} {
		if _, err := h.api.ChatsList(bad); err == nil {
			t.Errorf("%+v", bad)
		}
	}
	h.chats.info = func(r app.ChatRef) (*app.ChatDetail, error) {
		if r != (app.ChatRef{Tool: "claude", Account: "default", ID: "c1"}) {
			t.Errorf("ref: %+v", r)
		}
		return &app.ChatDetail{Row: manageRow(), Files: []app.OwnedFile{{Path: "/x", Size: 4}}}, nil
	}
	if in, err := h.api.ChatInfo(c.ChatRef); err != nil || len(in.Files) != 1 || in.Models == nil || in.Skipped == nil {
		t.Errorf("info: %+v %v", in, err)
	}
	h.chats.show = func(_ app.ChatRef, p app.TranscriptPage) (*app.ChatTranscript, error) {
		if p.From != -20 || p.Limit != 5 {
			t.Errorf("página: %+v", p)
		}
		return &app.ChatTranscript{Row: manageRow(), Page: domain.Transcript{Total: -1, More: true, Messages: []domain.ChatMessage{
			{N: 4, Role: domain.RoleTool, Kind: domain.MsgToolResult, ToolName: evil, Text: "uno\r\n\tdos " + evil + "⁦"}}}}, nil
	}
	tr, err := h.api.ChatShow(c.ChatRef, -20, 5)
	if err != nil || tr.Page.Next != 5 || len(tr.Page.Messages) != 1 {
		t.Fatalf("chat: %+v %v", tr, err)
	}
	if m := tr.Page.Messages[0]; !strings.HasPrefix(m.Text, "uno\n    dos hola?[31m?mundo <script>") || strings.Contains(m.Text, "⁦") || strings.Contains(m.ToolName, "\x1b") {
		t.Errorf("texto: %q %q", m.Text, m.ToolName)
	}
}

// TestChatsRemoveAndTrash: las operaciones de la papelera, con su plan y su
// pregunta, sin nombrar la CLI.
func TestChatsRemoveAndTrash(t *testing.T) {
	h := manageHarness(t)
	entry := domain.TrashEntry{ID: "t-20261130-100000-0000aaaa", Tool: "claude", Account: "default", Chat: "c1", Title: evil, Size: 9, At: contentAt}
	kept := app.WithSteps(errors.New("está traspasada (tráela con «copysse handoff back --id h-1»)"), "está traspasada", app.StepHandoffs)
	pv := &app.TrashPreview{Chats: []app.ChatRow{manageRow()}, Kept: []app.KeptChat{{Row: manageRow(), Err: kept}}, Size: 10}
	var req app.TrashRequest
	h.chats.remove = func(ctx context.Context, r app.TrashRequest, c app.Confirmer) (*app.TrashResult, error) {
		req = r
		if err := ask(ctx, c, pv, domain.Confirmation{ID: domain.ConfirmSessionRm, Text: "¿Seguir?"}); err != nil {
			return nil, err
		}
		return &app.TrashResult{Moved: []domain.TrashEntry{entry}, Preview: pv}, nil
	}
	id, err := h.api.StartChatsRemove([]ChatRef{{Tool: "claude", Account: "default", ID: "c1"}})
	if err != nil {
		t.Fatal(err)
	}
	if js := clean(t, h.ev.next(t, EventReview).payload); !strings.Contains(js, "está traspasada. Ve a ") {
		t.Errorf("plan: %s", js)
	}
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if q.Kind != "session_rm" || q.Danger || q.Trash != nil {
		t.Errorf("pregunta: %+v", q)
	}
	_ = h.api.Answer(id, q.ConfirmID, true)
	if js := clean(t, h.ev.next(t, EventDone).payload); !strings.Contains(js, "En la papelera") || req.Refs[0].Account != "default" {
		t.Errorf("resultado: %s %+v", js, req)
	}
	h.chats.prune = func(_ context.Context, r app.PruneRequest, _ app.Confirmer) (*app.TrashResult, error) {
		if r.List.OlderThan.Hours() != 24*90 || !r.List.All {
			t.Errorf("prune: %+v", r)
		}
		return &app.TrashResult{Preview: &app.TrashPreview{}}, nil
	}
	if _, err := h.api.StartChatsPrune(ChatListReq{OlderThanDays: 90}); err != nil {
		t.Fatal(err)
	}
	if js := clean(t, h.ev.next(t, EventDone).payload); !strings.Contains(js, "No se movió nada") {
		t.Errorf("prune: %s", js)
	}
	h.chats.trash = func() (*app.TrashList, error) {
		return &app.TrashList{Entries: []domain.TrashEntry{entry}, Size: 9}, nil
	}
	if tr, err := h.api.ChatsTrash(); err != nil || tr.Entries[0].ID != entry.ID || tr.Entries[0].ExpiresAt == "" || strings.Contains(tr.Entries[0].Title, "\x1b") {
		t.Errorf("papelera: %+v %v", tr, err)
	}
	h.chats.restore = func(r app.RestoreRequest) (*app.TrashRestored, error) {
		if r.Ref == "mal" {
			return nil, app.WithSteps(errors.New("no está en la papelera (mírala con «copysse session trash list»)"), "no está en la papelera")
		}
		return &app.TrashRestored{Entry: entry}, nil
	}
	_, _ = h.api.StartTrashRestore([]string{entry.ID, "mal"})
	if e := h.ev.next(t, EventError).payload.(ErrorEvent); len(e.Lines) != 2 || e.Lines[0].Kind != "ok" || !strings.Contains(clean(t, e), "no está en la papelera") {
		t.Errorf("restaurar a medias: %+v", e)
	}
	h.chats.empty = func(ctx context.Context, r app.EmptyTrashRequest, c app.Confirmer) (*app.EmptyTrashResult, error) {
		pv := &app.EmptyTrashPreview{Entries: []domain.TrashEntry{entry}, Size: 9}
		if err := ask(ctx, c, pv, domain.Confirmation{ID: domain.ConfirmTrashEmpty, Danger: true, Text: "¿Borrar?"}); err != nil {
			return nil, err
		}
		return &app.EmptyTrashResult{Deleted: pv.Entries, Freed: 9, Preview: pv}, nil
	}
	id, _ = h.api.StartTrashEmpty(0)
	h.ev.next(t, EventReview)
	q = h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if !q.Danger || q.Trash == nil || q.Trash.Size != 9 || len(q.Trash.Titles) != 1 || strings.Contains(q.Trash.Titles[0], "\x1b") {
		t.Errorf("vaciar: %+v", q)
	}
	_ = h.api.Answer(id, q.ConfirmID, false)
	if e := h.ev.next(t, EventError).payload.(ErrorEvent); !e.Canceled {
		t.Errorf("«No»: %+v", e)
	}
	for _, f := range []func() (string, error){func() (string, error) { return h.api.StartChatsRemove(nil) },
		func() (string, error) { return h.api.StartChatsPrune(ChatListReq{}) }, func() (string, error) { return h.api.StartTrashRestore(nil) },
		func() (string, error) { return h.api.StartTrashEmpty(-1) }} {
		if _, err := f(); err == nil {
			t.Error("una petición imposible se rechaza sin arrancar nada")
		}
	}
}

// TestServerSessionsBridge: lo abierto allí, lo que no se pudo mirar, la
// orden para entrar y parar algo que no es de copysse.
func TestServerSessionsBridge(t *testing.T) {
	h := newHarness(t)
	proc := domain.RemoteProc{Tool: "claude", PID: 42, Started: contentAt, Cwd: evil}
	chat := app.RemoteChat{RemoteSession: domain.RemoteSession{Tool: "claude", Account: "work", ID: "c1", Title: evil, Open: &proc, State: domain.ChatOpen}}
	mine := app.RemoteHandoff{HandoffThere: domain.HandoffThere{ID: "h-1", Tool: "codex", Live: domain.HandoffLive{State: domain.HandoffRunning}},
		Record: &domain.HandoffRecord{Project: "web", Title: evil, Kept: true, Returned: true}, Attach: []string{"ssh", "vps", "tmux attach"}}
	h.remote.list = func(r app.ServerSessionsRequest) (*app.ServerSessionsResult, error) {
		if r.Server != "vps" || !r.All {
			t.Errorf("petición: %+v", r)
		}
		return &app.ServerSessionsResult{Server: domain.Server{Name: "vps", Target: "u@vps"}, Missing: app.OldCopysse,
			Copysse: app.CopysseThere{Path: "/b", Version: "0.3.1", Here: "0.4.0", State: app.CopysseOutdated}, Handoffs: []app.RemoteHandoff{mine},
			Sessions: []app.RemoteChat{chat}, Processes: []domain.RemoteProc{{Tool: "codex", PID: 9}}, SessionsErr: app.ErrRemoteOld}, nil
	}
	s, err := h.api.ServerSessions(" vps ", true)
	if err != nil || !s.Copysse.NeedsUpdate || s.Copysse.Warning == "" || s.Missing != "old_copysse" || s.SessionsError == "" || s.HandoffsError != "" {
		t.Fatalf("sesiones: %+v %v", s, err)
	}
	if hd := s.Handoffs[0]; !hd.Here || !hd.Kept || !hd.Returned || hd.Project != "web" || hd.Attach != "ssh vps 'tmux attach'" || len(hd.AttachArgv) != 3 {
		t.Errorf("traspaso: %+v", hd)
	}
	if c := s.Sessions[0]; c.Ref != "claude:work:c1" || c.Open.Ref != proc.Ref() || s.Processes[0].Ref != "" {
		t.Errorf("conversación: %+v %+v", c, s.Processes)
	}
	clean(t, s)
	h.remote.attach = func(_, id string) (*app.RemoteHandoff, error) { return &mine, nil }
	if at, err := h.api.ServerSessionAttach("vps", "h-1"); err != nil || at.Command != "ssh vps 'tmux attach'" || len(at.Argv) != 3 {
		t.Errorf("entrar: %+v %v", at, err)
	}
	var stop app.ServerStopRequest
	h.remote.stop = func(ctx context.Context, r app.ServerStopRequest, c app.Confirmer) (*app.ServerStopResult, error) {
		stop = r
		pv := &app.ServerStopPreview{Server: domain.Server{Name: "vps"}, Proc: &proc, Chat: &chat}
		if err := ask(ctx, c, pv, domain.Confirmation{ID: domain.ConfirmServerStop, Danger: true, Text: "¿Pararlo?"}); err != nil {
			return nil, err
		}
		return &app.ServerStopResult{Server: "vps", Ref: pv.Ref(), Preview: pv}, nil
	}
	id, _ := h.api.StartServerSessionStop("vps", proc.Ref())
	clean(t, h.ev.next(t, EventReview).payload)
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if !q.Danger || q.Stop == nil || q.Stop.PID != 42 || q.Stop.Here || q.Stop.Handoff != "" || strings.Contains(q.Stop.Title, "\x1b") || stop.ID != proc.Ref() {
		t.Errorf("parar: %+v %+v", q, stop)
	}
	_ = h.api.Answer(id, q.ConfirmID, true)
	clean(t, h.ev.next(t, EventDone).payload)
	h.remote.remove = func(context.Context, app.ServerSessionRmRequest, app.Confirmer) (*app.ServerSessionRmResult, error) {
		return nil, app.WithSteps(errors.New("no hay ninguna (míralas con «copysse server sessions»)"), "no hay ninguna")
	}
	_, _ = h.api.StartServerSessionRemove("vps", "claude:c1")
	if js := clean(t, h.ev.next(t, EventError).payload); !strings.Contains(js, "no hay ninguna") {
		t.Errorf("borrar: %s", js)
	}
	if _, err := h.api.StartServerSessionStop("vps", ""); err == nil {
		t.Error("sin id")
	}
}

// TestServerStatusBridge: una comprobación que falla no es un error, y un
// copysse antiguo se dice aunque nada falle.
func TestServerStatusBridge(t *testing.T) {
	h := newHarness(t)
	st := &app.ServerStatus{User: "copysse", Dedicated: true, Copysse: app.CopysseThere{Path: "/b", Version: "0.3.1", Here: "0.4.0", State: app.CopysseOutdated},
		Agents: map[string]string{"claude": "2.1"}, Tmux: "tmux 3.4", FreeKB: 2}
	warn := []app.DoctorCheck{{Level: app.CheckOK, Kind: "ssh", Msg: "ok"}, {Level: app.CheckWarn, Kind: "copysse", Msg: "antiguo", CLIHint: ": copysse server check --install-copysse"}}
	h.srv.check = func(context.Context, app.Confirmer) (*app.ServerCheckResult, error) {
		return &app.ServerCheckResult{Server: domain.Server{Name: "vps", Target: "u@vps"}, Checks: warn, Status: st}, nil
	}
	s, err := h.api.ServerStatus("")
	if err != nil || !s.OK || s.Server != "vps" || !s.Copysse.NeedsUpdate || s.Copysse.State != "outdated" || s.Claude != "2.1" || s.Codex != "" || s.Free != 2048 || len(s.Checks) != 2 {
		t.Fatalf("estado: %+v %v", s, err)
	}
	clean(t, s)
	h.srv.check = func(context.Context, app.Confirmer) (*app.ServerCheckResult, error) {
		return nil, &app.CheckFailed{Checks: []app.DoctorCheck{{Level: app.CheckFail, Kind: "space", Msg: "sin sitio"}}, First: "sin sitio", Status: st}
	}
	if s, err = h.api.ServerStatus("vps"); err != nil || s.OK || s.User != "copysse" || s.Server != "vps" {
		t.Fatalf("con fallo: %+v %v", s, err)
	}
	h.srv.install = func(_ context.Context, name string, _ app.Confirmer) (string, error) {
		return "/home/copysse/.local/bin/copysse", nil
	}
	if _, err := h.api.StartCopysseUpdate("vps"); err != nil {
		t.Fatal(err)
	}
	if js := clean(t, h.ev.next(t, EventDone).payload); !strings.Contains(js, "copysse subido al servidor") {
		t.Errorf("actualizar: %s", js)
	}
}

// TestServerChatShowBridge: la versión va en la referencia y el texto, saneado.
func TestServerChatShowBridge(t *testing.T) {
	h := newHarness(t)
	var got app.ServerChatShowRequest
	h.cont.chat = func(r app.ServerChatShowRequest) (*app.ServerChatTranscript, error) {
		got = r
		if r.Team == "acme" {
			return nil, app.ErrNotConnected
		}
		return &app.ServerChatTranscript{Chat: storedChat("c1", app.SyncServerOnly, ""), Version: app.HubChatVersion{N: 3},
			Page: domain.Transcript{Total: 1, Messages: []domain.ChatMessage{{N: 1, Text: evil}}}}, nil
	}
	r, err := h.api.ServerChatShow(ServerChatReq{Server: "vps", Tool: "claude", ID: "c1", Rev: 3, From: 2, Limit: 9})
	if err != nil || got.Ref != "claude:c1@3" || got.Page.From != 2 || got.Page.Limit != 9 || r.Version.N != 3 || r.Page.Next != 0 {
		t.Fatalf("%+v %v %+v", r, err, got)
	}
	clean(t, r)
	if _, err := h.api.ServerChatShow(ServerChatReq{Server: "vps-acme", Team: "acme", Tool: "claude", ID: "c1"}); err == nil || got.Ref != "claude:c1" {
		t.Errorf("grupo: %v %+v", err, got)
	}
	if _, err := h.api.ServerChatShow(ServerChatReq{ID: "c1"}); err == nil {
		t.Error("sin servidor")
	}
}

// TestAccountPushNoPassphrase: por defecto con frase; sin ella hay que
// decirlo y las dos confirmaciones llevan la entrega.
func TestAccountPushNoPassphrase(t *testing.T) {
	h := newHarness(t)
	var got app.AccountPushRequest
	d := domain.HubDelivery{ID: domain.NewDeliveryID("0000aaaa", true), Tool: "claude", Account: "default", Mode: domain.AuthToken,
		CreatedAt: contentAt, ExpiresAt: contentAt, Keep: true}
	h.hub.pushAccount = func(ctx context.Context, r app.AccountPushRequest, c app.Confirmer) (*app.AccountPushResult, error) {
		got = r
		pv := &app.HubAccountPreview{Action: app.AuthHubPush, Server: domain.Server{Name: "vps"}, Delivery: &d}
		err := ask(ctx, c, pv, domain.Confirmation{ID: domain.ConfirmNoDeliveryPass, Danger: true, Text: "¿Sin frase?"},
			domain.Confirmation{ID: domain.ConfirmKeepNoPass, Danger: true, Text: "¿Varias veces?"})
		return &app.AccountPushResult{Server: "vps", Delivery: d, Preview: pv}, err
	}
	req := AccountPushReq{Server: "vps", Tool: "claude", Mode: "token", Keep: true}
	if _, err := h.api.StartAccountPush(req, ""); err == nil {
		t.Fatal("sin decirlo, la frase es obligatoria")
	}
	req.NoPassphrase = true
	if _, err := h.api.StartAccountPush(req, "una frase bien larga"); err == nil {
		t.Fatal("con frase y sin frase a la vez")
	}
	id, err := h.api.StartAccountPush(req, "")
	if err != nil {
		t.Fatal(err)
	}
	clean(t, h.ev.next(t, EventReview).payload)
	for _, kind := range []string{"no_delivery_passphrase", "keep_no_passphrase"} {
		q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
		if q.Kind != kind || !q.Danger || q.Delivery == nil || q.Delivery.Server != "vps" || !q.Delivery.Keep || q.Delivery.ExpiresAt == "" {
			t.Fatalf("%s: %+v", kind, q)
		}
		_ = h.api.Answer(id, q.ConfirmID, true)
	}
	if js := clean(t, h.ev.next(t, EventDone).payload); !got.NoPassphrase || !strings.Contains(js, "v0.4.0 o posterior") {
		t.Errorf("resultado: %s %+v", js, got)
	}
	h.hub.deliveries = []app.DeliveryLine{{Delivery: d, State: domain.DeliveryPending}}
	if ds, err := h.api.Deliveries("vps", ""); err != nil || !ds[0].NoPassphrase {
		t.Errorf("entregas: %+v %v", ds, err)
	}
	var pull app.AccountPullRequest
	h.hub.pullAccount = func(ctx context.Context, r app.AccountPullRequest, c app.Confirmer) (*app.AccountPullResult, error) {
		pull = r
		pv := &app.HubAccountPreview{Action: app.AuthHubPull, Server: domain.Server{Name: "vps"}, Delivery: &d}
		return &app.AccountPullResult{Delivery: d}, ask(ctx, c, pv,
			domain.Confirmation{ID: domain.ConfirmUnverifiedDelivery, Danger: true, Text: "¿Sin comprobar?"})
	}
	for name, start := range map[string]func() (string, error){
		"sin frase y sin decirlo": func() (string, error) { return h.api.StartAccountPull(AccountPullReq{Server: "vps"}, "") },
		"frase y sin frase": func() (string, error) {
			return h.api.StartAccountPull(AccountPullReq{Server: "vps", Delivery: d.ID, NoPassphrase: true}, "una frase bien larga")
		},
	} {
		if _, err := start(); err == nil {
			t.Error(name)
		}
	}
	if id, err = h.api.StartAccountPull(AccountPullReq{Server: "vps", Delivery: d.ID, NoPassphrase: true}, ""); err != nil {
		t.Fatal(err)
	}
	h.ev.next(t, EventReview)
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if !pull.NoPassphrase || pull.Delivery != d.ID || q.Kind != "unverified_delivery" || q.Delivery == nil || q.Delivery.ID != d.ID ||
		q.Delivery.CreatedAt == "" {
		t.Fatalf("pull sin frase: %+v %+v", pull, q)
	}
	_ = h.api.Answer(id, q.ConfirmID, false)
	h.ev.next(t, EventError)
}

// TestDeliveryRemoveAndDevice: borrar una entrega y el nombre del equipo.
func TestDeliveryRemoveAndDevice(t *testing.T) {
	h := newHarness(t)
	var got app.AccountRemoveRequest
	h.hub.rmDelivery = func(_ context.Context, r app.AccountRemoveRequest, _ app.Confirmer) (*app.AccountRemoveResult, error) {
		got = r
		return &app.AccountRemoveResult{Server: "vps", Delivery: app.DeliveryLine{Delivery: domain.HubDelivery{ID: "d-1"}}}, nil
	}
	if _, err := h.api.StartDeliveryRemove("vps", "d-1"); err != nil {
		t.Fatal(err)
	}
	if js := clean(t, h.ev.next(t, EventDone).payload); got.ID != "d-1" || got.DryRun || !strings.Contains(js, "d-1") {
		t.Errorf("entrega: %s %+v", js, got)
	}
	h.dev.dev = domain.Device{Name: "torre", CreatedAt: contentAt}
	if _, err := h.api.StartDeviceRename("mal@nombre"); err == nil {
		t.Error("nombre no válido")
	}
	if _, err := h.api.StartDeviceRename(" portátil "); err != nil {
		t.Fatal(err)
	}
	if js := clean(t, h.ev.next(t, EventDone).payload); !strings.Contains(js, "portátil") {
		t.Errorf("renombrar: %s", js)
	}
	if d, err := h.api.DeviceShow(); err != nil || d.Name != "portátil" || len(d.Aliases) != 1 || d.Aliases[0] != "torre" {
		t.Errorf("equipo: %+v %v", d, err)
	}
	if _, err := h.api.StartDeliveryRemove("vps", ""); err == nil {
		t.Error("sin id")
	}
}

// TestServerShowAccountsAndSkills: los dos bloques nuevos, cada uno con su
// error.
func TestServerShowAccountsAndSkills(t *testing.T) {
	h := newHarness(t)
	h.skill.fav = []domain.ExtRef{{Kind: domain.ExtSkill, Name: "a"}}
	h.cont.show = func(app.ServerShowRequest) (*app.ServerShowResult, error) {
		return &app.ServerShowResult{Accounts: app.ServerAccounts{Deliveries: []app.DeliveryLine{{Delivery: domain.HubDelivery{ID: "d-1", Account: evil}}}},
			Skills: app.ServerSkills{List: &app.HubExtList{Size: 5, Exts: []app.HubExtLine{{Tool: "claude", Kind: domain.ExtSkill, Name: "a", Rev: 2}}}}}, nil
	}
	c, err := h.api.ServerShow("")
	if err != nil || len(c.Accounts.Deliveries) != 1 || c.Skills.Size != 5 || !c.Skills.Exts[0].Favorite || c.Skills.Error != "" {
		t.Fatalf("%+v %v", c, err)
	}
	clean(t, c)
	h.cont.show = func(app.ServerShowRequest) (*app.ServerShowResult, error) {
		return &app.ServerShowResult{Accounts: app.ServerAccounts{Err: app.ErrNotConnected}, Skills: app.ServerSkills{Err: app.ErrNotConnected}}, nil
	}
	if c, err = h.api.ServerShow(""); err != nil || c.Accounts.Error == "" || c.Skills.Error == "" || c.Accounts.Deliveries == nil || c.Skills.Exts == nil {
		t.Fatalf("con error: %+v %v", c, err)
	}
}
