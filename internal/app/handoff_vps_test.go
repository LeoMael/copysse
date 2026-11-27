package app_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Regresiones de la prueba real en el VPS (fase 3), con los dobles de
// handoff_flow_test.go.

// TestBackStopPreviewDoesNothing: la vista previa de `handoff back --stop`
// (código 3, sin -y) dice que el agente se cerrará, pero no le manda las
// teclas: antes de confirmar, nada cambia en el servidor (también con
// --keep-remote). Confirmada, sí lo cierra.
func TestBackStopPreviewDoesNothing(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	hf.a.use()
	res, err := hf.local.Start(context.Background(), app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj, Auth: "none"},
		gate(true))
	if err != nil {
		t.Fatal(err)
	}
	rec := res.Record
	for _, keep := range []bool{false, true} {
		var nc *app.NeedsConfirmation
		_, err := hf.local.Back(context.Background(), app.HandoffBackRequest{ID: rec.ID, Stop: true, KeepRemote: keep}, gate(false))
		if !errorsAs(err, &nc) || nc.Missing[0].ID != domain.ConfirmHandoffBack {
			t.Fatalf("vista previa (keep-remote %v): %v", keep, err)
		}
		pv, ok := nc.Preview.(*app.HandoffBackPreview)
		if !ok || !pv.Stop || !strings.Contains(nc.Missing[0].Text, "se cerrará") {
			t.Fatalf("la vista previa no dice que se cerrará el agente: %+v %q", nc.Preview, nc.Missing[0].Text)
		}
		if p := hf.tmux.panes[rec.Tmux]; len(hf.tmux.keys) != 0 || p == nil || p.Dead {
			t.Fatalf("la vista previa cerró el agente (teclas %v)", hf.tmux.keys)
		}
	}
	back, err := hf.back(app.HandoffBackRequest{ID: rec.ID, Stop: true, KeepRemote: true})
	if err != nil || len(hf.tmux.keys) != 2 || !back.Kept {
		t.Fatalf("confirmado: %+v %v (teclas %v)", back, err, hf.tmux.keys)
	}
}

// TestBackBusyText: con el agente en marcha y sin --stop, el texto es solo
// el que corresponde, sin el genérico de ErrHubLocked (otra subida) delante.
func TestBackBusyText(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	hf.a.use()
	res, err := hf.local.Start(context.Background(), app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj, Auth: "none"},
		gate(true))
	if err != nil {
		t.Fatal(err)
	}
	_, err = hf.back(app.HandoffBackRequest{ID: res.Record.ID})
	if !errorsIs(err, app.ErrHubLocked) || !strings.HasPrefix(err.Error(), "el agente sigue trabajando en vps: ") ||
		strings.Contains(err.Error(), "subida") {
		t.Fatalf("busy: %v", err)
	}
}

// TestHandoffAskEnumerates: la confirmación de ida enumera bien lo que
// queda en claro allí, con cualquier número de cosas (faltaba la «y» sin
// la llave).
func TestHandoffAskEnumerates(t *testing.T) {
	for name, c := range map[string]struct {
		req    app.HandoffRequest
		accept []string
		want   string
	}{
		"sin llave": {app.HandoffRequest{Auth: "none"}, nil, "el código y la conversación estarán"},
		"con llave": {app.HandoffRequest{Auth: domain.HandoffAuthToken}, []string{domain.ConfirmHandoffToken},
			"el código, la conversación y tu llave de acceso estarán"},
		"with-file": {app.HandoffRequest{Auth: "none", Files: []string{".env"}}, []string{domain.ConfirmWithFile},
			"el código, la conversación y 1 archivo ignorado estarán"},
		"todo": {app.HandoffRequest{Auth: domain.HandoffAuthToken, Files: []string{".env"}},
			[]string{domain.ConfirmHandoffToken, domain.ConfirmWithFile},
			"el código, la conversación, 1 archivo ignorado y tu llave de acceso estarán"},
	} {
		hf := newHandoffFlow(t)
		hf.project()
		hf.localToken()
		req := c.req
		req.Server, req.ProjectDir = "vps", hf.a.proj
		for i, f := range req.Files {
			req.Files[i] = filepath.Join(hf.a.proj, f)
		}
		hf.a.use()
		var nc *app.NeedsConfirmation
		_, err := hf.local.Start(context.Background(), req, gate(false, c.accept...))
		if !errorsAs(err, &nc) || nc.Missing[0].ID != domain.ConfirmHandoff || !strings.Contains(nc.Missing[0].Text, c.want) {
			t.Errorf("%s: %v %+v", name, err, nc)
		}
	}
}
