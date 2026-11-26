package jsonv1

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestExitCodes(t *testing.T) {
	cases := map[error]int{
		nil: 0, errors.New("x"): 1, app.ErrUsage: 2, &app.NeedsConfirmation{}: 3, app.ErrConnect: 5,
		&app.CheckFailed{}: 6, app.ErrHubLocked: 7, app.ErrIntegrity: 8, app.ErrWrongPassphrase: 8,
		context.Canceled: 130, fmt.Errorf("envuelto: %w", app.ErrHubLocked): 7,
	}
	for err, want := range cases {
		if got := ExitCode(err); got != want {
			t.Errorf("%v: %d, se esperaba %d", err, got, want)
		}
	}
	if ErrorCode(app.ErrDeliveryGone) != "delivery_gone" || ErrorCode(errors.New("x")) != "error" {
		t.Fatal("ErrorCode")
	}
	// La cuenta del servidor no vale (server setup): código 1 y su id.
	foreign, unsafe := fmt.Errorf("la cuenta x %w", app.ErrForeignUser), fmt.Errorf("la cuenta x %w", app.ErrUnsafeUser)
	if ExitCode(foreign) != 1 || ErrorCode(foreign) != "foreign_user" || ExitCode(unsafe) != 1 || ErrorCode(unsafe) != "unsafe_user" {
		t.Fatal("foreign_user / unsafe_user")
	}
}

func encode(t *testing.T, e Envelope) map[string]any {
	var b bytes.Buffer
	if err := Encode(&b, e); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b.Bytes(), &m); err != nil || m["v"] != float64(1) {
		t.Fatalf("%s %v", b.String(), err)
	}
	return m
}

func TestFailure(t *testing.T) {
	pv := &app.HubPushPreview{Server: domain.Server{Name: "vps"}, Chats: []app.HubChatLine{{Tool: "claude", ID: "x", Title: "t\x1b[31m"}}}
	nc := &app.NeedsConfirmation{Preview: pv, Missing: []domain.Confirmation{{ID: "hub_push", Text: "¿Subir?"}}}
	m := encode(t, Failure("push", nc))
	if m["ok"] != false || len(m["confirm"].([]any)) != 1 || m["preview"].(map[string]any)["kind"] != "push" {
		t.Fatalf("%v", m)
	}
	if strings.Contains(fmt.Sprint(m), "\x1b") {
		t.Fatal("sin sanear")
	}
	cf := &app.CheckFailed{Checks: []app.DoctorCheck{{Level: app.CheckFail, Kind: "os", Msg: "no"}}, First: "no"}
	if m := encode(t, Failure("server check", cf)); m["data"] == nil {
		t.Fatal("checks en el fallo")
	}
	if m := encode(t, Failure("x", &app.NeedsConfirmation{Preview: &app.ExportPreview{}})); m["preview"] != nil {
		t.Fatal("una vista previa ajena no sale")
	}
}

func TestMappings(t *testing.T) {
	now := time.Now()
	d := domain.HubDelivery{ID: "d-1", Tool: "claude", Account: "default", Mode: domain.AuthToken, ExpiresAt: now,
		Uses: []domain.DeliveryUse{{By: domain.Member{Name: "a", Device: "b"}, At: now}}}
	push, ws := Push(&app.PushResult{Pushed: []app.PushedChat{{ID: "x"}}, Forked: []app.ForkedChat{{ID: "x", NewID: "y"}},
		DryRun: true, Preview: &app.HubPushPreview{}})
	pull, pws := Pull(&app.PullResult{Installed: []app.PulledChat{{ID: "x", Resume: []app.ResumeHint{{Argv: []string{"claude", "--resume", "x"}}}}},
		Skipped: []app.HubSkippedChat{{Chat: app.HubChatLine{ID: "s", Tool: "claude"}, Reason: "subcarpeta"}}})
	if len(push.Pushed) != 1 || len(ws) != 1 || ws[0].Code != domain.WarnForked || pull.Installed[0].Resume[2] != "x" {
		t.Fatalf("%+v %+v", push, pull)
	}
	// R7: el chat que se salta va en "skipped" y como aviso chat_skipped.
	if len(pull.Skipped) != 1 || pull.Skipped[0].ID != "s" || pull.Skipped[0].Reason != "subcarpeta" ||
		len(pws) != 1 || pws[0].Code != domain.WarnChatSkipped {
		t.Fatalf("saltadas: %+v %+v", pull.Skipped, pws)
	}
	if pv := PreviewOf(&app.HubPullPreview{Skipped: []app.HubSkippedChat{{Reason: "r"}}}); len(pv.Warnings) != 1 {
		t.Fatalf("vista previa: %+v", pv)
	}
	if empty, _ := Pull(&app.PullResult{}); empty.Skipped == nil {
		t.Fatal(`"skipped" es [] si no hay`)
	}
	acc := Accounts("vps", []app.DeliveryLine{{Delivery: d, State: domain.DeliveryPending}})
	if acc.Accounts[0].Uses[0].By != "a@b" {
		t.Fatalf("%+v", acc)
	}
	ap := AccountPull(&app.AccountPullResult{Delivery: d, Install: &app.AuthInstallResult{Preview: &app.AuthPreview{Account: domain.Account{Name: "w"}}}})
	if ap.Installed != "w" || ap.Delivery.State != domain.DeliveryConsumed {
		t.Fatalf("%+v", ap)
	}
	if AccountPush(&app.AccountPushResult{Delivery: d}).Delivery.State != domain.DeliveryPending {
		t.Fatal("AccountPush")
	}
	setup := ServerSetup(&app.ServerSetupResult{Server: domain.Server{Name: "vps"}, Preview: &app.ServerSetupPreview{},
		Facts: &app.ProvisionFacts{Created: true}, Registered: &app.ServerAddResult{Created: true}})
	if !setup.UserCreated || !setup.Registered || !setup.SpaceCreated || setup.Server != "vps" {
		t.Fatalf("%+v", setup)
	}
	list := ServerList([]app.ServerEntry{{Server: domain.Server{Name: "a"}}})
	if list.Servers[0].Spaces == nil || list.Servers[0].HubDir != domain.DefaultHubDir {
		t.Fatalf("%+v", list)
	}
	chk := ServerCheck(&app.ServerCheckResult{Checks: []app.DoctorCheck{{Level: app.CheckWarn, Kind: "sudo", Danger: true}}})
	if chk.Checks[0].Level != "warn" || !chk.Checks[0].Danger {
		t.Fatalf("%+v", chk)
	}
	if ServerAdd(&app.ServerAddResult{Space: "personal"}).Space != "personal" || ServerRemove(&app.ServerRemoveResult{KeysFound: 2}).LocalKeysRemoved != 2 {
		t.Fatal("add/rm")
	}
	if List(&app.HubListResult{}).Chats == nil || len(Warnings([]domain.Warning{{Code: "c"}})) != 1 || ChosenOf(nil) != nil {
		t.Fatal("List/Warnings")
	}
}

func TestPreviews(t *testing.T) {
	d := &domain.HubDelivery{ID: "d"}
	for _, p := range []app.Preview{&app.HubPullPreview{}, &app.HubAccountPreview{Action: app.AuthHubPush, Delivery: d},
		&app.ServerPreview{Purge: true}, &app.ServerSetupPreview{Key: &app.SSHKey{Path: "/k.pub"}}} {
		if PreviewOf(p) == nil {
			t.Errorf("%T sin vista previa", p)
		}
	}
	if stamp(time.Time{}) != "" {
		t.Fatal("stamp")
	}
}
