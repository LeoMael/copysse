package app_test

import (
	"context"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/gitsnap"
	"copysse/internal/infra/handoff"
	"copysse/internal/present/jsonv1"
)

// handoffWith es un traspaso de hf hacia un servidor con esos datos.
func (hf *handoffFlow) handoffWith(f app.ServerFacts) *app.Handoff {
	hf.t.Helper()
	h, err := app.NewHandoff(app.HandoffDeps{Hub: hf.a.graph().Hub, Prober: factsOf(f), Link: hf.link,
		Snapshots: gitsnap.Snapshots{}, Records: handoff.Records{Dir: hf.t.TempDir()}, Runtimes: fakeRuntimes{},
		Version: "test", Rand: func() string { return "0000" }})
	mustDo(hf.t, err)
	return h
}

func warnsShared(ws []domain.Warning) bool {
	for _, w := range ws {
		if w.Code == domain.HandoffSharedUser {
			return strings.Contains(w.Text, "El agente podrá leer todo lo de este usuario (llaves, otros proyectos)")
		}
	}
	return false
}

// sudoDanger dice si las comprobaciones llevan el aviso de peligro del sudo.
func sudoDanger(checks []app.DoctorCheck) bool {
	for _, c := range checks {
		if c.Kind == "sudo" {
			return c.Danger && c.Level == app.CheckWarn && strings.Contains(c.Msg, "PELIGRO")
		}
	}
	return false
}

// TestHandoffSharedUser: lo decide la marca del servidor, nunca el nombre;
// sin saberlo, cuenta como no dedicado. Es un aviso y una confirmación
// normal, y el peligro del sudo no cambia en ningún caso.
func TestHandoffSharedUser(t *testing.T) {
	for name, tc := range map[string]struct {
		edit         func(*app.ServerFacts)
		shared, sudo bool
	}{
		"dedicado":                     {func(*app.ServerFacts) {}, false, false},
		"dedicado con otro nombre":     {func(f *app.ServerFacts) { f.User = "mael" }, false, false},
		"no dedicado":                  {func(f *app.ServerFacts) { f.User, f.Dedicated = "mael", false }, true, false},
		"no dedicado llamado copysse":  {func(f *app.ServerFacts) { f.Dedicated = false }, true, false},
		"desconocido":                  {func(f *app.ServerFacts) { f.User, f.UID, f.Dedicated = "", "", false }, true, false},
		"no dedicado con sudo":         {func(f *app.ServerFacts) { f.User, f.Dedicated, f.Sudo = "mael", false, true }, true, true},
		"dedicado que ahora usa sudo":  {func(f *app.ServerFacts) { f.Sudo = true }, false, true},
		"no dedicado del grupo docker": {func(f *app.ServerFacts) { f.Dedicated, f.Groups = false, []string{"docker"} }, true, true},
	} {
		t.Run(name, func(t *testing.T) {
			hf := newHandoffFlow(t)
			hf.project()
			hf.a.use()
			ctx := context.Background()
			f, _ := fakeFacts{}.Probe(ctx, domain.Server{})
			tc.edit(f)
			h := hf.handoffWith(*f)
			req := app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj, Auth: "none", DryRun: true}
			res, err := h.Start(ctx, req, gate(false))
			if err != nil || res.Preview.SharedUser != tc.shared || warnsShared(res.Preview.Warnings) != tc.shared ||
				sudoDanger(res.Preview.Checks) != tc.sudo {
				t.Fatalf("vista previa: %+v %v", res, err)
			}
			checkSharedJSON(t, res, tc.shared)
			req.DryRun = false
			checkSharedAsk(t, h, req, tc.shared)
		})
	}
}

// checkSharedJSON: --json lo dice en el aviso y en preview.handoff.
func checkSharedJSON(t *testing.T, res *app.HandoffResult, shared bool) {
	t.Helper()
	d, ws := jsonv1.Handoff(res)
	found := false
	for _, w := range ws {
		found = found || w.Code == domain.HandoffSharedUser
	}
	if d.Preview.Handoff.SharedUser != shared || found != shared {
		t.Errorf("--json: %+v %+v", d.Preview.Handoff, ws)
	}
}

// checkSharedAsk: sin -y falta la confirmación, normal; -y la acepta.
func checkSharedAsk(t *testing.T, h *app.Handoff, req app.HandoffRequest, shared bool) {
	t.Helper()
	ctx := context.Background()
	_, err := h.Start(ctx, req, gate(false, domain.ConfirmHandoff))
	var nc *app.NeedsConfirmation
	if asked := errorsAs(err, &nc); asked != shared {
		t.Fatalf("confirmación: %v", err)
	}
	if !shared {
		return
	}
	if q := nc.Missing[0]; len(nc.Missing) != 1 || q.ID != domain.HandoffSharedUser || q.Danger {
		t.Fatalf("la confirmación es una y normal: %+v", nc.Missing)
	}
	res, err := h.Start(ctx, req, gate(true))
	if err != nil || !warnsShared(res.Preview.Warnings) {
		t.Fatalf("-y la acepta y el resultado lleva el aviso: %+v %v", res, err)
	}
	_, ws := jsonv1.Handoff(res)
	if len(ws) == 0 {
		t.Error("el resultado en --json lleva el aviso")
	}
}
