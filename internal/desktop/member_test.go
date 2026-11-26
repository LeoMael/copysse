package desktop

import (
	"context"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestSSHKey (fallo 5): SSHKey enseña la llave pública sin crear nada (sin
// ninguna, found:false y sin error); StartSSHKeyCreate la crea tras
// op:confirm, y la privada nunca cruza el puente.
func TestSSHKey(t *testing.T) {
	h := newHarness(t)
	var key *app.SSHKey
	var reqs []app.ServerKeyRequest
	h.srv.key = func(ctx context.Context, r app.ServerKeyRequest, c app.Confirmer) (*app.ServerKeyResult, error) {
		reqs = append(reqs, r)
		if key != nil {
			return &app.ServerKeyResult{Key: *key, Type: "ssh-ed25519"}, nil
		}
		if !r.Create {
			return nil, app.ErrNoSSHKey
		}
		if ok, err := c.Confirm(ctx, domain.Confirmation{ID: app.ConfirmCreateKey, Text: "¿Crear la llave?"}); !ok || err != nil {
			return nil, app.ErrCanceled
		}
		key = &app.SSHKey{Public: "ssh-ed25519 AAAAyo copysse", Private: "/home/u/.ssh/copysse_ed25519", Path: "/home/u/.ssh/copysse_ed25519.pub"}
		return &app.ServerKeyResult{Key: *key, Type: "ssh-ed25519", Created: true}, nil
	}
	if k, err := h.api.SSHKey(); err != nil || k.Found || k.Public != "" {
		t.Fatalf("sin llave: %+v %v", k, err)
	}
	id, err := h.api.StartSSHKeyCreate()
	if err != nil {
		t.Fatal(err)
	}
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if q.Danger || !strings.Contains(q.Question.Text, "Crear la llave") {
		t.Fatalf("pregunta: %+v", q)
	}
	_ = h.api.Answer(id, q.ConfirmID, true)
	if js := jsonOf(t, h.ev.next(t, EventDone).payload); !strings.Contains(js, "Llave creada") || !strings.Contains(js, "ssh-ed25519 AAAAyo copysse") {
		t.Fatalf("resultado: %s", js)
	}
	k, err := h.api.SSHKey()
	if err != nil || !k.Found || k.Public != "ssh-ed25519 AAAAyo copysse" || k.Path != "/home/u/.ssh/copysse_ed25519.pub" || k.Type != "ssh-ed25519" {
		t.Fatalf("con llave: %+v %v", k, err)
	}
	if js := jsonOf(t, k); strings.Contains(js, `copysse_ed25519"`) {
		t.Errorf("la ruta de la privada no cruza el puente: %s", js)
	}
	// Prueba real en el VPS: «Mostrar mi llave pública» pide siempre la
	// dedicada, aunque haya otra (id_ed25519).
	for _, r := range reqs {
		if !r.Dedicated {
			t.Errorf("sin Dedicated: %+v", r)
		}
	}
	if len(reqs) != 3 || reqs[0].Create || !reqs[1].Create || reqs[2].Create || reqs[1].KeyPath != "" {
		t.Errorf("peticiones: %+v", reqs)
	}
}

// TestTeamLeave (fallo 7): salir de un grupo es server rm de su servidor,
// nunca --purge, con la confirmación del motor; un servidor personal o
// desconocido se rechaza sin lanzar nada.
func TestTeamLeave(t *testing.T) {
	h := newHarness(t)
	h.srv.list = []app.ServerEntry{{Server: domain.Server{Name: "vps", Target: "copysse@vps.example"}}, {Server: acmeServer}}
	var gotName string
	gotPurge := true
	h.srv.remove = func(ctx context.Context, n string, purge bool, c app.Confirmer) (*app.ServerRemoveResult, error) {
		gotName, gotPurge = n, purge
		_ = c.(app.Reviewer).Review(ctx, &app.ServerPreview{Server: acmeServer})
		if ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmApply, Text: "¿Salir del grupo acme?"}); !ok || err != nil {
			return nil, app.ErrCanceled
		}
		return &app.ServerRemoveResult{Name: n, Team: "acme", KeysFound: 1}, nil
	}
	for _, bad := range []string{"", "vps", "nadie"} {
		if id, err := h.api.StartTeamLeave(bad); err == nil {
			t.Errorf("%q: se esperaba un rechazo, salió %s", bad, id)
		}
	}
	h.ev.none(t)
	id, err := h.api.StartTeamLeave(" vps-acme ")
	if err != nil {
		t.Fatal(err)
	}
	rev := jsonOf(t, h.ev.next(t, EventReview).payload)
	if !strings.Contains(rev, "Saldrás del grupo acme") || !strings.Contains(rev, "se quedan en este equipo") {
		t.Fatalf("vista previa: %s", rev)
	}
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	_ = h.api.Answer(id, q.ConfirmID, true)
	done := jsonOf(t, h.ev.next(t, EventDone).payload)
	if gotName != "vps-acme" || gotPurge || !strings.Contains(done, "Saliste del grupo acme") || strings.Contains(done, "copysse ") {
		t.Fatalf("salir: %q purge=%v %s", gotName, gotPurge, done)
	}
}
