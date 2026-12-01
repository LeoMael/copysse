package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestHubFlowNoPassphrase: sin frase de entrega no se pide ninguna, ni al
// subir ni al bajar; hay que aceptar lo que se pierde, sigue siendo de un solo
// uso y el token no está en claro en el servidor.
func TestHubFlowNoPassphrase(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.add(t)
	b.add(t)
	installToken(t, a)
	ctx := context.Background()
	req := app.AccountPushRequest{Local: app.Target{Tool: domain.ToolClaude}, NoPassphrase: true}
	team := req
	team.Team = "acme"
	if _, err := a.graph().Hub.PushAccount(ctx, team, gate(true, domain.ConfirmAccountShare, domain.ConfirmNoDeliveryPass)); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("en un grupo: %v", err)
	}
	_, err := a.graph().Hub.PushAccount(ctx, req, gate(true, domain.ConfirmAccountShare))
	var nc *app.NeedsConfirmation
	if !errors.As(err, &nc) || len(nc.Missing) != 1 || nc.Missing[0].ID != domain.ConfirmNoDeliveryPass || !nc.Missing[0].Danger {
		t.Fatalf("sin aceptar lo que se pierde: %v", err)
	}
	ok := gate(true, domain.ConfirmAccountShare, domain.ConfirmNoDeliveryPass)
	pr, err := a.graph().Hub.PushAccount(ctx, req, ok)
	if err != nil || !pr.Delivery.NoPassphrase() || !strings.HasPrefix(pr.Delivery.ID, "dn-") {
		t.Fatalf("push: %+v %v", pr, err)
	}
	if dirHas(t, f.server, "FLOWxTOKEN") {
		t.Fatal("el token aparece en el servidor")
	}
	got, err := b.graph().Hub.PullAccount(ctx, app.AccountPullRequest{}, gate(true, domain.ConfirmAccountShare))
	if err != nil || !got.Delivery.Consumed || !dirHas(t, b.home, flowToken) {
		t.Fatalf("pull: %+v %v", got, err)
	}
	if _, err := b.graph().Hub.PullAccount(ctx, app.AccountPullRequest{}, ok); !errors.Is(err, app.ErrDeliveryGone) {
		t.Fatalf("dos veces: %v", err)
	}
	// Con Keep, otra confirmación más.
	req.Keep, req.TTL = true, 2*time.Hour
	_, err = a.graph().Hub.PushAccount(ctx, req, gate(true, domain.ConfirmAccountShare, domain.ConfirmNoDeliveryPass, domain.ConfirmKeepDelivery))
	if !errors.As(err, &nc) || len(nc.Missing) != 1 || nc.Missing[0].ID != domain.ConfirmKeepNoPass {
		t.Fatalf("keep sin frase: %v", err)
	}
}

// TestHubFlowRemoveDelivery: borra el objeto y la línea del registro, con su
// confirmación normal; un id que no existe es un error de uso.
func TestHubFlowRemoveDelivery(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.add(t)
	b.add(t)
	installToken(t, a)
	ctx := context.Background()
	creds := filepath.Join(f.server, ".copysse-hub", "spaces", "personal", "credenciales")
	var ids []string
	for i := 0; i < 2; i++ {
		pr, err := a.graph(flowDeliv).Hub.PushAccount(ctx, app.AccountPushRequest{Local: app.Target{Tool: domain.ToolClaude}},
			gate(true, domain.ConfirmAccountShare))
		mustDo(t, err)
		ids = append(ids, pr.Delivery.ID)
	}
	for _, id := range []string{"", "d-00000000", ids[0][:4]} {
		if _, err := a.graph().Hub.RemoveDelivery(ctx, app.AccountRemoveRequest{ID: id}, gate(true)); !errors.Is(err, app.ErrUsage) {
			t.Errorf("%q: %v", id, err)
		}
	}
	var nc *app.NeedsConfirmation
	if _, err := a.graph().Hub.RemoveDelivery(ctx, app.AccountRemoveRequest{ID: ids[0]}, gate(false)); !errors.As(err, &nc) ||
		nc.Missing[0].ID != domain.ConfirmServerAccountRm || nc.Missing[0].Danger {
		t.Fatalf("sin confirmar: %v", err)
	}
	if r, err := a.graph().Hub.RemoveDelivery(ctx, app.AccountRemoveRequest{ID: ids[0], DryRun: true}, gate(true)); err != nil || !r.DryRun ||
		countFiles(t, creds) != 2 {
		t.Fatalf("--dry-run: %v", err)
	}
	// Otro equipo escribe a la vez: se reintenta sobre lo nuevo.
	if _, err := b.graph().Hub.RemoveDelivery(ctx, app.AccountRemoveRequest{ID: ids[0]}, gate(true)); err != nil {
		t.Fatal(err)
	}
	list, err := a.graph().Hub.Deliveries(ctx, app.HubTarget{})
	if err != nil || len(list) != 1 || list[0].Delivery.ID != ids[1] || countFiles(t, creds) != 1 {
		t.Fatalf("queda: %+v %v", list, err)
	}
	// La que otro equipo está tomando se borra también.
	ents, _ := os.ReadDir(creds)
	mustDo(t, os.Rename(filepath.Join(creds, ents[0].Name()), filepath.Join(creds, ents[0].Name()+".taken")))
	if _, err := a.graph().Hub.RemoveDelivery(ctx, app.AccountRemoveRequest{ID: ids[1]}, gate(true)); err != nil || countFiles(t, creds) != 0 {
		t.Fatalf("tomada: %v", err)
	}
}
