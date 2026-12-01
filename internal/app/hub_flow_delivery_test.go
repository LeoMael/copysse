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
	pull := app.AccountPullRequest{Delivery: pr.Delivery.ID, NoPassphrase: true}
	_, err = b.graph().Hub.PullAccount(ctx, pull, gate(true, domain.ConfirmAccountShare))
	if !errors.As(err, &nc) || len(nc.Missing) != 1 || nc.Missing[0].ID != domain.ConfirmUnverifiedDelivery || !nc.Missing[0].Danger ||
		!strings.Contains(nc.Missing[0].Text, pr.Delivery.From.Label()) || !strings.Contains(nc.Missing[0].Text, "no se puede comprobar") ||
		!strings.Contains(nc.Missing[0].Text, pr.Delivery.CreatedAt.Local().Format("2006-01-02 15:04")) {
		t.Fatalf("sin aceptar que no se puede comprobar: %v", err)
	}
	ok = gate(true, domain.ConfirmAccountShare, domain.ConfirmUnverifiedDelivery)
	got, err := b.graph().Hub.PullAccount(ctx, pull, ok)
	if err != nil || !got.Delivery.Consumed || !dirHas(t, b.home, flowToken) {
		t.Fatalf("pull: %+v %v", got, err)
	}
	if _, err := b.graph().Hub.PullAccount(ctx, pull, ok); !errors.Is(err, app.ErrDeliveryGone) {
		t.Fatalf("dos veces: %v", err)
	}
	// Con Keep, otra confirmación más.
	req.Keep, req.TTL = true, 2*time.Hour
	_, err = a.graph().Hub.PushAccount(ctx, req, gate(true, domain.ConfirmAccountShare, domain.ConfirmNoDeliveryPass, domain.ConfirmKeepDelivery))
	if !errors.As(err, &nc) || len(nc.Missing) != 1 || nc.Missing[0].ID != domain.ConfirmKeepNoPass {
		t.Fatalf("keep sin frase: %v", err)
	}
}

// TestHubFlowNoDowngrade (M1): quien tiene la llave del espacio cambia la
// entrega con frase por una suya sin ella. No se instala si no se pide así y
// por su id, y sin id nunca se elige sola.
func TestHubFlowNoDowngrade(t *testing.T) {
	f := newFlow(t)
	a, e, b := f.machine("A"), f.machine("E"), f.machine("B")
	for _, m := range []*flowMachine{a, e, b} {
		m.add(t)
	}
	installToken(t, a)
	installToken(t, e)
	ctx := context.Background()
	all := func() *app.ConfirmGate {
		return gate(true, domain.ConfirmAccountShare, domain.ConfirmUnverifiedDelivery)
	}
	tool := app.Target{Tool: domain.ToolClaude}
	first, err := a.graph(flowDeliv).Hub.PushAccount(ctx, app.AccountPushRequest{Local: tool}, gate(true, domain.ConfirmAccountShare))
	mustDo(t, err)
	_, err = e.graph().Hub.RemoveDelivery(ctx, app.AccountRemoveRequest{ID: first.Delivery.ID}, gate(true))
	mustDo(t, err)
	evil, err := e.graph().Hub.PushAccount(ctx, app.AccountPushRequest{Local: tool, NoPassphrase: true},
		gate(true, domain.ConfirmAccountShare, domain.ConfirmNoDeliveryPass))
	mustDo(t, err)
	mine, err := a.graph(flowDeliv).Hub.PushAccount(ctx, app.AccountPushRequest{Local: tool}, gate(true, domain.ConfirmAccountShare))
	mustDo(t, err)
	// También con otra pendiente con frase y más reciente: sin id, se pregunta.
	for name, req := range map[string]app.AccountPullRequest{
		"sin id":                 {},
		"sin id, sin frase":      {NoPassphrase: true},
		"por su id, sin pedirlo": {Delivery: evil.Delivery.ID},
		"con frase como si no":   {Delivery: mine.Delivery.ID, NoPassphrase: true},
	} {
		if _, err := b.graph(flowDeliv).Hub.PullAccount(ctx, req, all()); !errors.Is(err, app.ErrUsage) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if dirHas(t, b.home, flowToken) {
		t.Fatal("se instaló la cuenta del atacante")
	}
	if got, err := b.graph(flowDeliv).Hub.PullAccount(ctx, app.AccountPullRequest{Delivery: mine.Delivery.ID}, all()); err != nil ||
		got.Delivery.ID != mine.Delivery.ID {
		t.Fatalf("la buena, por su id: %v", err)
	}
	if _, err := b.graph(flowDeliv).Hub.PullAccount(ctx, app.AccountPullRequest{}, all()); !errors.Is(err, app.ErrUsage) {
		t.Errorf("sola y sin id: %v", err)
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

// TestHubFlowRemoveLostReply (B8): si se pierde la respuesta y la orden murió
// antes de borrar el objeto (o otro equipo lo devolvió a la vez), al volver a
// mirar se borra otra vez: no queda nada huérfano.
func TestHubFlowRemoveLostReply(t *testing.T) {
	f := newFlow(t)
	a := f.machine("A")
	a.add(t)
	installToken(t, a)
	ctx := context.Background()
	creds := filepath.Join(f.server, ".copysse-hub", "spaces", "personal", "credenciales")
	pr, err := a.graph(flowDeliv).Hub.PushAccount(ctx, app.AccountPushRequest{Local: app.Target{Tool: domain.ToolClaude}},
		gate(true, domain.ConfirmAccountShare))
	mustDo(t, err)
	// Un ssh que, una vez, confirma, deja el objeto como si no se hubiera
	// borrado y pierde la respuesta.
	saved, once := filepath.Join(f.root, "saved"), filepath.Join(f.root, "once")
	script := "#!/bin/sh\nwhile [ $# -gt 0 ]; do case $1 in --) shift; break;; -o|-i) shift 2;; *) shift;; esac; done\n" +
		"shift\ncd " + f.server + " || exit 1\ncase \"$*\" in *' hub commit '*) if [ -f " + once + " ]; then rm " + once + "; cp -R " + creds + " " +
		saved + "; HOME=" + f.server + " sh -c \"$*\" >/dev/null; cp " + saved + "/* " + creds + "/; exit 255; fi;; esac\n" +
		"HOME=" + f.server + " exec sh -c \"$*\"\n"
	mustDo(t, os.WriteFile(filepath.Join(f.root, "bin", "ssh"), []byte(script), 0o700), os.WriteFile(once, nil, 0o600))
	if _, err := a.graph().Hub.RemoveDelivery(ctx, app.AccountRemoveRequest{ID: pr.Delivery.ID}, gate(true)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(once); err == nil {
		t.Fatal("la prueba no perdió la respuesta")
	}
	if n := countFiles(t, creds); n != 0 {
		t.Fatalf("quedan %d objetos huérfanos", n)
	}
	if l, err := a.graph().Hub.Deliveries(ctx, app.HubTarget{}); err != nil || len(l) != 0 {
		t.Fatalf("%+v %v", l, err)
	}
}

// TestHubFlowDeviceWarning (B14): con device.json dañado se avisa al subir.
func TestHubFlowDeviceWarning(t *testing.T) {
	f := newFlow(t)
	a := f.machine("A")
	a.add(t)
	a.chat(flowID, "hola")
	dry := func() []domain.Warning {
		r, err := a.graph().Hub.Push(context.Background(), app.PushRequest{ProjectDir: a.proj, DryRun: true}, gate(false))
		mustDo(t, err)
		return r.Preview.Warnings
	}
	if ws := dry(); len(ws) != 0 {
		t.Fatalf("sin nada que avisar: %+v", ws)
	}
	var found string
	_ = filepath.WalkDir(a.home, func(p string, _ os.DirEntry, _ error) error {
		if filepath.Base(p) == "device.json" {
			found = p
		}
		return nil
	})
	mustDo(t, os.WriteFile(found, []byte("{"), 0o600))
	if ws := dry(); len(ws) != 1 || ws[0].Code != domain.WarnDevice || !strings.Contains(ws[0].Text, "device.json") {
		t.Fatalf("%+v", ws)
	}
}

// TestDeliveryDropOrder (B8): quien devuelve a su sitio la que apartó, en
// cualquier momento del borrado, no la deja huérfana.
func TestDeliveryDropOrder(t *testing.T) {
	for at := 0; at <= 3; at++ {
		there := map[string]bool{"credenciales/X.taken": true}
		for i, n := range app.DeliveryObjects(domain.HubDelivery{Object: "X"}) {
			if i == at && there["credenciales/X.taken"] { // untake
				there["credenciales/X.taken"], there["credenciales/X"] = false, true
			}
			there[n] = false
		}
		if there["credenciales/X"] || there["credenciales/X.taken"] {
			t.Errorf("untake antes del paso %d: queda %v", at, there)
		}
	}
}
