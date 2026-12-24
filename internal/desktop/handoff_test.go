package desktop

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/handoff"
	"copysse/internal/infra/secretwrite"
	"copysse/internal/tools/agy"
	"copysse/internal/tools/claude"
	"copysse/internal/tools/codex"
)

var handoffSrv = domain.Server{Name: "vps", Target: "copysse@vps.example"}

func handoffPreview() *app.HandoffPreview {
	return &app.HandoffPreview{Server: handoffSrv, Project: "web", Root: "/p/web", Tool: domain.ToolClaude, Chat: "7f3c",
		Title: "Arreglar\x1b[31m el login", Snapshot: domain.SnapshotGit, Changes: 3, Files: []string{".env"}, Ignored: []string{".env.local"},
		Auth: domain.HandoffAuthToken, Account: "default", Work: "web-abcdef", Tmux: "copysse-claude-web-abcdef",
		Checks: []app.DoctorCheck{{Level: app.CheckOK, Kind: "tmux", Msg: "tmux 3.4"},
			{Level: app.CheckWarn, Kind: "ignored", Msg: "no se llevan: .env.local",
				CLIHint: "si el agente los necesita, añádelos con --with-file RUTA (--accept with_file)"},
			{Level: app.CheckWarn, Kind: "sudo", Danger: true, Msg: "PELIGRO: el usuario copysse puede hacerse root",
				Detail: "usa un usuario dedicado sin sudo", CLIHint: ": copysse server setup ADMIN@HOST"}}}
}

// TestHandoffPreview: la vista previa es un --dry-run sin preguntas; una
// comprobación con fallo no rechaza la promesa (Ready false, con el botón
// de subir copysse) y las pistas de la CLI se cambian por las de la app.
func TestHandoffPreview(t *testing.T) {
	h := newHarness(t)
	var got app.HandoffRequest
	h.hand.start = func(ctx context.Context, r app.HandoffRequest, c app.Confirmer) (*app.HandoffResult, error) {
		got = r
		if ok, _ := c.Confirm(ctx, domain.Confirmation{ID: "x"}); ok {
			t.Error("la vista previa no puede aceptar nada")
		}
		return &app.HandoffResult{DryRun: true, Preview: handoffPreview()}, nil
	}
	req := HandoffReq{Server: " vps ", Tool: "claude", Account: "trabajo", Project: " /p/web/sub ", Chat: "7f3c", Auth: "token",
		Snapshot: "git", Files: []string{"/p/web/.env"}, Replace: true, RemoteAccount: " otra "}
	plan, err := h.api.HandoffPreview(req)
	if err != nil {
		t.Fatal(err)
	}
	if !got.DryRun || got.Server != "vps" || got.ProjectDir != "/p/web/sub" || got.ID != "7f3c" || got.Local.Account != "trabajo" ||
		got.Auth != "token" || got.Snapshot != "git" || got.Files[0] != "/p/web/.env" || !got.Replace || got.RemoteAccount != "otra" {
		t.Errorf("petición: %+v", got)
	}
	if !plan.Ready || plan.Busy || plan.Changes != 3 || plan.WorkDir != "~/copysse-work/web-abcdef" || plan.Auth != "token" ||
		strings.Contains(plan.Title, "\x1b") || len(plan.Lines) == 0 || plan.Files[0] != ".env" {
		t.Errorf("plan: %+v", plan)
	}
	if len(plan.Ignored) != 1 || plan.Ignored[0] != ".env.local" {
		t.Errorf("ignorados: %v", plan.Ignored)
	}
	if d := plan.Checks[1].Detail; strings.Contains(d, "--") || !strings.Contains(d, "Archivos extra") {
		t.Errorf("la pista sigue nombrando la CLI: %q", d)
	}
	if d := plan.Checks[2].Detail; d != "usa un usuario dedicado sin sudo" {
		t.Errorf("la pista de la CLI llega a la app: %q", d)
	}
	if js := jsonOf(t, plan); strings.Contains(js, "--with-file") || strings.Contains(js, "--accept") || strings.Contains(js, "copysse server") {
		t.Errorf("el plan nombra opciones de la CLI: %s", js)
	}

	checks := []app.DoctorCheck{{Level: app.CheckFail, Kind: "copysse", Msg: "copysse no está en el servidor",
		CLIHint: "instálalo con --install-copysse"}, {Level: app.CheckFail, Kind: "busy", Msg: "ya hay un traspaso", CLIHint: "usa --replace"}}
	h.hand.start = func(context.Context, app.HandoffRequest, app.Confirmer) (*app.HandoffResult, error) {
		return nil, &app.CheckFailed{Checks: checks, First: checks[0].Msg, Busy: true, Ignored: []string{".env"}}
	}
	plan, err = h.api.HandoffPreview(HandoffReq{Project: "/p"})
	if err != nil || plan.Ready || !plan.Busy || !plan.NeedsCopysse || plan.Checks[0].FixID != fixInstallCopysse ||
		plan.Checks[0].FixLabel != "Subir copysse" || !strings.Contains(plan.Checks[1].Detail, "Reemplazar") ||
		len(plan.Ignored) != 1 || plan.Ignored[0] != ".env" {
		t.Errorf("con fallos: %+v, %v", plan, err)
	}
	h.hand.start = func(context.Context, app.HandoffRequest, app.Confirmer) (*app.HandoffResult, error) {
		return nil, app.ErrConnect
	}
	if _, err := h.api.HandoffPreview(HandoffReq{Project: "/p"}); err == nil {
		t.Error("no poder conectar rechaza la promesa")
	}
	for _, bad := range []HandoffReq{{}, {Project: "/p", Auth: "creds"}, {Project: "/p", Snapshot: "zip"}} {
		if _, err := h.api.HandoffPreview(bad); err == nil {
			t.Errorf("%+v debería fallar antes de conectarse", bad)
		}
	}
}

// TestStartHandoff: el plan y las preguntas (las de peligro con danger, sin
// --accept), y op:done.handoff con la orden para ver el agente.
func TestStartHandoff(t *testing.T) {
	h := newHarness(t)
	h.hand.start = func(ctx context.Context, r app.HandoffRequest, c app.Confirmer) (*app.HandoffResult, error) {
		if r.DryRun {
			t.Error("StartHandoff no es una simulación")
		}
		_ = c.(app.Reviewer).Review(ctx, handoffPreview())
		for _, q := range []domain.Confirmation{{ID: domain.ConfirmHandoff, Text: "¿Pasar?"},
			{ID: domain.ConfirmWithFile, Danger: true, Text: "¿Con .env?"}} {
			if ok, err := c.Confirm(ctx, q); err != nil || !ok {
				return nil, app.ErrCanceled
			}
		}
		return &app.HandoffResult{Record: domain.HandoffRecord{ID: "h-20261126-1000-ab12", Server: "vps", Project: "web",
			WorkDir: "/home/copysse/copysse-work/web-abcdef", Auth: "token"},
			Attach: handoff.Link{}.Attach(handoffSrv, "copysse-claude-web-abcdef"), Preview: handoffPreview()}, nil
	}
	id, err := h.api.StartHandoff(HandoffReq{Project: "/p/web", Chat: "7f3c"})
	if err != nil {
		t.Fatal(err)
	}
	review := h.ev.next(t, EventReview).payload.(ReviewEvent)
	if js := jsonOf(t, review); strings.Contains(js, "--") || !strings.Contains(js, "Pasar el trabajo a vps") {
		t.Errorf("plan: %s", js)
	}
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if q.Danger {
		t.Error("pasar el trabajo es una confirmación normal")
	}
	_ = h.api.Answer(id, q.ConfirmID, true)
	q = h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if !q.Danger {
		t.Error("los archivos ignorados piden una confirmación de peligro")
	}
	_ = h.api.Answer(id, q.ConfirmID, true)
	done := h.ev.next(t, EventDone).payload.(DoneEvent)
	// La orden para engancharse lleva el endurecimiento de ssh (auditoría M4).
	if hd := done.Handoff; hd == nil || hd.ID != "h-20261126-1000-ab12" || hd.Server != "vps" ||
		!strings.HasPrefix(hd.Attach, "ssh -a -x -o ClearAllForwardings=yes -o ForwardAgent=no") ||
		!strings.HasSuffix(hd.Attach, " -t -o ControlMaster=no -o ControlPath=none -- copysse@vps.example tmux -L copysse attach -t copysse-claude-web-abcdef") ||
		strings.Join(hd.AttachArgv, " ") != hd.Attach {
		t.Errorf("op:done: %+v", hd)
	}
	if js := jsonOf(t, done); strings.Contains(js, "copysse handoff") || !strings.Contains(js, "Traer de vuelta") {
		t.Errorf("el resultado nombra la CLI: %s", js)
	}

	h.hand.start = func(context.Context, app.HandoffRequest, app.Confirmer) (*app.HandoffResult, error) {
		return nil, &app.CheckFailed{Checks: []app.DoctorCheck{{Level: app.CheckFail, Kind: "busy", Msg: "ya hay uno"}}, Busy: true}
	}
	if _, err := h.api.StartHandoff(HandoffReq{Project: "/p"}); err != nil {
		t.Fatal(err)
	}
	fail := h.ev.next(t, EventError).payload.(ErrorEvent)
	if last := fail.Lines[len(fail.Lines)-1].Text; !strings.Contains(last, "Reemplazar el trabajo que hay allí") {
		t.Errorf("ocupado: %+v", fail.Lines)
	}

	both := []app.DoctorCheck{{Level: app.CheckFail, Kind: "tmux", Msg: "hace falta tmux 2.0"},
		{Level: app.CheckFail, Kind: app.CheckBusy, Msg: "ya hay uno"}}
	h.hand.start = func(context.Context, app.HandoffRequest, app.Confirmer) (*app.HandoffResult, error) {
		return nil, &app.CheckFailed{Checks: both, First: both[0].Msg, Busy: true}
	}
	if _, err := h.api.StartHandoff(HandoffReq{Project: "/p"}); err != nil {
		t.Fatal(err)
	}
	fail = h.ev.next(t, EventError).payload.(ErrorEvent)
	if last := fail.Lines[len(fail.Lines)-1].Text; !strings.Contains(last, "le falta algo") || !strings.Contains(last, "tmux 2.0") ||
		!strings.Contains(last, "Reemplazar el trabajo que hay allí") {
		t.Errorf("ocupado y con otro fallo: %+v", fail.Lines)
	}
}

// TestHandoffErrorHints: un error del motor con la pista de la CLI aparte
// (app.HintError) llega a la app sin ella y con lo que hay que pulsar.
func TestHandoffErrorHints(t *testing.T) {
	h := newHarness(t)
	h.hand.start = func(context.Context, app.HandoffRequest, app.Confirmer) (*app.HandoffResult, error) {
		return nil, app.WithSteps(errors.New("uso incorrecto: la cuenta personal no tiene llave de acceso guardada: créala con "+
			"«copysse auth token setup» o inicia sesión en el servidor (--auth none)"),
			"la cuenta personal no tiene llave de acceso guardada", app.StepNewToken, app.StepHandoffLogin)
	}
	_, err := h.api.HandoffPreview(HandoffReq{Project: "/p"})
	if err == nil || strings.Contains(err.Error(), "copysse auth") || strings.Contains(err.Error(), "--") ||
		!strings.Contains(err.Error(), "Llave de acceso") || !strings.Contains(err.Error(), "Iniciaré sesión yo allí") {
		t.Errorf("sin llave: %v", err)
	}
}

// TestHandoffStatus: cada traspaso con su estado en palabras, la orden
// para verlo y, si su servidor no responde, el error (los demás igual).
func TestHandoffStatus(t *testing.T) {
	h := newHarness(t)
	now := h.api.d.Clock()
	code := 2
	rec := domain.HandoffRecord{ID: "h-1", Server: "vps", Project: "web", Root: "/p/web", Tool: domain.ToolClaude, Title: "t",
		Auth: "token", Snapshot: domain.Snapshot{Kind: domain.SnapshotGit}, StartedAt: now.Add(-2 * time.Hour)}
	var got app.HandoffStatusRequest
	h.hand.status = func(r app.HandoffStatusRequest) ([]app.HandoffLine, error) {
		got = r
		return []app.HandoffLine{
			{Record: rec, Live: domain.HandoffLive{State: domain.HandoffRunning, Changes: 5, LastActivity: now.Add(-time.Minute)},
				Attach: []string{"ssh", "-t", "--", "vps", "tmux"}},
			{Record: rec, Live: domain.HandoffLive{State: domain.HandoffStopped, ExitCode: &code}},
			{Record: rec, Live: domain.HandoffLive{State: domain.HandoffMissing}, Err: "sin conexión\x1b[0m"},
		}, nil
	}
	ls, err := h.api.HandoffStatus()
	if err != nil || !got.All || len(ls) != 3 {
		t.Fatalf("HandoffStatus = %+v, %v (%+v)", ls, err, got)
	}
	if ls[0].StateLabel != "en marcha desde hace 2 h · 5 archivos cambiados" || ls[0].Attach != "ssh -t -- vps tmux" ||
		ls[0].ExitCode != -1 || ls[0].LastActivity == "" || ls[0].Snapshot != "git" || ls[0].Root != "/p/web" {
		t.Errorf("en marcha: %+v", ls[0])
	}
	if ls[1].ExitCode != 2 || !strings.HasPrefix(ls[2].Error, "sin conexión") || strings.Contains(ls[2].Error, "\x1b") || ls[2].AttachArgv == nil {
		t.Errorf("terminado o sin conexión: %+v %+v", ls[1], ls[2])
	}
	h.hand.status = func(app.HandoffStatusRequest) ([]app.HandoffLine, error) { return nil, nil }
	if ls, err := h.api.HandoffStatus(); err != nil || ls == nil || len(ls) != 0 {
		t.Errorf("sin traspasos tiene que ser un array vacío: %#v, %v", ls, err)
	}
}

// TestHandoffBack: las opciones llegan al caso de uso, la vuelta con
// conflictos termina en op:done con back (y sus marcas) y un agente en
// marcha sin «Cerrar el agente» da la pista de la app.
func TestHandoffBack(t *testing.T) {
	h := newHarness(t)
	var got app.HandoffBackRequest
	rec := domain.HandoffRecord{ID: "h-20261126-1000-ab12", Server: "vps", Project: "web", Root: "/p/web",
		Snapshot: domain.Snapshot{Kind: domain.SnapshotGit}}
	h.hand.back = func(ctx context.Context, r app.HandoffBackRequest, c app.Confirmer) (*app.HandoffBackResult, error) {
		got = r
		_ = c.(app.Reviewer).Review(ctx, &app.HandoffBackPreview{Record: rec, Server: handoffSrv, Clean: true})
		if ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmHandoffBack, Text: "¿Traer?"}); err != nil || !ok {
			return nil, app.ErrCanceled
		}
		res := &app.HandoffBackResult{Record: rec, Merge: domain.MergeResult{Applied: 7, Conflicts: []string{"go.sum"},
			Branch: "copysse/vuelta-" + rec.ID, Backup: "refs/copysse/antes-de-volver/" + rec.ID}, Chat: app.ChatReplaced, Cleaned: true}
		return res, &app.HandoffConflicts{Result: res}
	}
	id, err := h.api.StartHandoffBack(HandoffBackReq{ID: " " + rec.ID + " ", Stop: true, KeepRemote: true, KeepAuth: true})
	if err != nil {
		t.Fatal(err)
	}
	h.ev.next(t, EventReview)
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	_ = h.api.Answer(id, q.ConfirmID, true)
	done := h.ev.next(t, EventDone).payload.(DoneEvent)
	if got.ID != rec.ID || !got.Stop || !got.KeepRemote || !got.KeepAuth {
		t.Errorf("petición: %+v", got)
	}
	b := done.Back
	if b == nil || b.Applied != 7 || len(b.Conflicts) != 1 || b.Conflicts[0] != "go.sum" || b.Branch != "copysse/vuelta-"+rec.ID ||
		b.Root != "/p/web" || b.Snapshot != "git" || !b.Cleaned || b.Chat != "replaced" {
		t.Errorf("op:done.back: %+v", b)
	}
	h.hand.back = func(context.Context, app.HandoffBackRequest, app.Confirmer) (*app.HandoffBackResult, error) {
		return nil, errors.Join(app.ErrHubLocked, errors.New("usa --stop"))
	}
	if _, err := h.api.StartHandoffBack(HandoffBackReq{ID: rec.ID}); err != nil {
		t.Fatal(err)
	}
	fail := h.ev.next(t, EventError).payload.(ErrorEvent)
	if js := jsonOf(t, fail); strings.Contains(js, "--stop") || !strings.Contains(js, "Cerrar el agente si sigue trabajando") {
		t.Errorf("agente en marcha: %s", js)
	}
	for _, bad := range []string{"", "no-es-un-id"} {
		if _, err := h.api.StartHandoffBack(HandoffBackReq{ID: bad}); err == nil {
			t.Errorf("%q debería fallar antes de lanzar nada", bad)
		}
	}
}

// TestInstallCopysse: sube el copysse de la app con la confirmación normal
// del motor y dice dónde quedó (o que ya estaba al día).
func TestInstallCopysse(t *testing.T) {
	h := newHarness(t)
	var name string
	h.srv.install = func(ctx context.Context, n string, c app.Confirmer) (string, error) {
		name = n
		if ok, err := c.Confirm(ctx, domain.Confirmation{ID: app.ConfirmInstallCopysse, Text: "¿Subir?"}); err != nil || !ok {
			return "", app.ErrCanceled
		}
		return "/home/copysse/.local/bin/copysse", nil
	}
	id, _ := h.api.StartInstallCopysse(" vps ")
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if q.Danger {
		t.Error("subir copysse es una confirmación normal")
	}
	_ = h.api.Answer(id, q.ConfirmID, true)
	if js := jsonOf(t, h.ev.next(t, EventDone).payload); name != "vps" || !strings.Contains(js, ".local/bin/copysse") {
		t.Errorf("subir copysse: %q %s", name, js)
	}
	h.srv.install = func(context.Context, string, app.Confirmer) (string, error) { return "", nil }
	_, _ = h.api.StartInstallCopysse("vps")
	if js := jsonOf(t, h.ev.next(t, EventDone).payload); !strings.Contains(js, "al día") {
		t.Errorf("ya al día: %s", js)
	}
}

// TestHandoffCaps: se ofrece pasar el trabajo de Claude Code y Codex, no de
// Antigravity (experimental), aunque sus conversaciones vayan al servidor.
func TestHandoffCaps(t *testing.T) {
	cl, cx, ag := capsOf(claude.New(claude.Options{})), capsOf(codex.New(secretwrite.Writer{})), capsOf(agy.New())
	if !cl.Handoff || !cx.Handoff || ag.Handoff || !ag.Hub {
		t.Errorf("claude %+v, codex %+v, agy %+v", cl, cx, ag)
	}
}

// TestStartServerRun: usar en el servidor una guardada: la petición, la frase
// de algo suelto solo en esta operación, y op:done.handoff.
func TestStartServerRun(t *testing.T) {
	h := newHarness(t)
	var got app.ServerRunRequest
	h.runs.run = func(ctx context.Context, r app.ServerRunRequest, c app.Confirmer) (*app.HandoffResult, error) {
		got = r
		pv := handoffPreview()
		pv.Run, pv.Origin = true, &domain.HandoffOrigin{Server: "vps", Space: "personal", Rev: 3}
		_ = c.(app.Reviewer).Review(ctx, pv)
		if ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmServerRun, Text: "¿Usar?"}); err != nil || !ok {
			return nil, app.ErrCanceled
		}
		return &app.HandoffResult{Record: domain.HandoffRecord{ID: "h-1", Server: "vps", Project: "web"}, Preview: pv}, nil
	}
	id, err := h.api.StartServerRun(ServerRunReq{Server: "vps", Space: "personal", Chat: "claude:7f3c@3", Project: " /p/web ", Auth: "login"}, "frase suelta")
	if err != nil {
		t.Fatal(err)
	}
	if js := jsonOf(t, h.ev.next(t, EventReview).payload); !strings.Contains(js, "Usar en vps") || !strings.Contains(js, "personal, versión 3") {
		t.Errorf("plan: %s", js)
	}
	_ = h.api.Answer(id, h.ev.next(t, EventConfirm).payload.(ConfirmEvent).ConfirmID, true)
	if done := h.ev.next(t, EventDone).payload.(DoneEvent); done.Handoff == nil || strings.Contains(jsonOf(t, done), "frase suelta") {
		t.Errorf("op:done: %+v", done)
	}
	if got.Ref != "claude:7f3c@3" || got.ProjectDir != "/p/web" || got.Auth != "login" || got.Local.Tool != "" || h.phrases.(*opPhrases).loose == "" {
		t.Errorf("petición: %+v", got)
	}
	for _, bad := range []ServerRunReq{{}, {Chat: "x"}, {Chat: "x", NoProject: true, Auth: "creds"}} {
		if _, err := h.api.StartServerRun(bad, ""); err == nil {
			t.Errorf("%+v debería fallar", bad)
		}
	}
}
