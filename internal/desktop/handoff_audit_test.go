package desktop

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Lo que trajo la corrección de la auditoría de la fase 3 al puente: la
// historia de la rama, mandar la llave y dejarla allí (de peligro), la
// memoria que vuelve (de peligro, con sus detalles), lo que se quedó en la
// rama de vuelta (Held), el servidor que se queda como estaba (Kept) y la
// vuelta que no pudo limpiar, todo sin órdenes de la CLI.

// TestHandoffHistory: «llevar la historia» llega al caso de uso y vuelve en
// el plan.
func TestHandoffHistory(t *testing.T) {
	h := newHarness(t)
	var got app.HandoffRequest
	h.hand.start = func(_ context.Context, r app.HandoffRequest, _ app.Confirmer) (*app.HandoffResult, error) {
		got = r
		pv := handoffPreview()
		pv.History = r.History
		return &app.HandoffResult{DryRun: true, Preview: pv}, nil
	}
	plan, err := h.api.HandoffPreview(HandoffReq{Project: "/p/web", History: true})
	if err != nil || !got.History || !plan.History {
		t.Fatalf("historia: %+v %+v %v", got, plan, err)
	}
}

// TestHandoffBackDangers: keep_auth y memory llegan como op:confirm de
// peligro con su kind, memory con lo que trae, sin la orden de la CLI; «No»
// a la memoria no cancela. El resultado trae held, kept, memory y los
// avisos, y sus líneas no nombran la CLI.
func TestHandoffBackDangers(t *testing.T) {
	h := newHarness(t)
	rec := domain.HandoffRecord{ID: "h-20261126-1000-ab12", Server: "vps", Project: "web", Root: "/p/web", RemoteAccount: "default",
		Auth: domain.HandoffAuthToken, Snapshot: domain.Snapshot{Kind: domain.SnapshotGit}}
	h.hand.back = func(ctx context.Context, r app.HandoffBackRequest, c app.Confirmer) (*app.HandoffBackResult, error) {
		pv := &app.HandoffBackPreview{Record: rec, Server: handoffSrv, Clean: true, KeepAuth: true}
		_ = c.(app.Reviewer).Review(ctx, pv)
		ok, _ := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmKeepAuth, Danger: true,
			Text: "Tu llave se quedará hasta que la quites de esa cuenta en el servidor (copysse auth forget, allí). ¿Dejarla?"})
		if !ok {
			return nil, app.ErrCanceled
		}
		pv.Memory = &app.HandoffMemory{Dir: "/m", Lines: 3, Files: []string{"plantada.md"}}
		mem := domain.MemoryInstalled
		if ok, _ := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmMemory, Danger: true, Text: "¿Traerla?"}); !ok {
			mem = domain.MemorySkipped
		}
		return &app.HandoffBackResult{Record: rec, Chat: app.ChatReplaced, Cleaned: true, Preview: pv, Memory: mem,
			Merge: domain.MergeResult{Applied: 1, Branch: "copysse/vuelta-" + rec.ID, Backup: "refs/copysse/antes-de-volver/" + rec.ID,
				Held: []string{".npmrc"}},
			Warnings: []domain.Warning{{Code: domain.WarnHandoffOthers, Text: "había 1 conversación más"}}}, nil
	}
	id, err := h.api.StartHandoffBack(HandoffBackReq{ID: rec.ID, KeepAuth: true})
	if err != nil {
		t.Fatal(err)
	}
	h.ev.next(t, EventReview)
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if q.Kind != domain.ConfirmKeepAuth || !q.Danger || strings.Contains(q.Question.Text, "copysse auth") ||
		!strings.Contains(q.Question.Text, "en el servidor") {
		t.Errorf("keep_auth: %+v", q)
	}
	_ = h.api.Answer(id, q.ConfirmID, true)
	q = h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if q.Kind != domain.ConfirmMemory || !q.Danger || q.Memory == nil || q.Memory.Lines != 3 || q.Memory.Files[0] != "plantada.md" {
		t.Errorf("memory: %+v", q)
	}
	_ = h.api.Answer(id, q.ConfirmID, false)
	done := h.ev.next(t, EventDone).payload.(DoneEvent)
	b := done.Back
	if b == nil || len(b.Held) != 1 || b.Held[0] != ".npmrc" || b.Memory != domain.MemorySkipped || !b.KeepAuth || b.Kept ||
		len(b.Warnings) != 1 {
		t.Errorf("op:done.back: %+v", b)
	}
	if js := jsonOf(t, done); strings.Contains(js, "copysse auth") || strings.Contains(js, "copysse handoff") {
		t.Errorf("el resultado nombra la CLI: %s", js)
	}
}

// TestHandoffKeptAndNotCleaned: un traspaso Kept se ve en la lista, y una
// vuelta que trajo el trabajo sin limpiar el servidor da la pista de la
// app, no la orden de la CLI (el error del motor sigue envuelto).
func TestHandoffKeptAndNotCleaned(t *testing.T) {
	h := newHarness(t)
	rec := domain.HandoffRecord{ID: "h-20261126-1000-ab12", Server: "vps", Kept: true}
	h.hand.status = func(app.HandoffStatusRequest) ([]app.HandoffLine, error) {
		return []app.HandoffLine{{Record: rec}}, nil
	}
	if ls, err := h.api.HandoffStatus(); err != nil || len(ls) != 1 || !ls[0].Kept {
		t.Fatalf("Kept: %+v %v", ls, err)
	}
	for _, busy := range []bool{true, false} {
		h.hand.back = func(context.Context, app.HandoffBackRequest, app.Confirmer) (*app.HandoffBackResult, error) {
			cause := errors.New("rm: permiso denegado")
			if busy {
				cause = app.ErrHubLocked
			}
			return nil, &app.HandoffNotCleaned{ID: rec.ID, Server: "vps", Busy: busy, Err: cause}
		}
		if _, err := h.api.StartHandoffBack(HandoffBackReq{ID: rec.ID}); err != nil {
			t.Fatal(err)
		}
		js := jsonOf(t, h.ev.next(t, EventError).payload)
		if strings.Contains(js, "copysse handoff") || !strings.Contains(js, "El trabajo ya está aquí") ||
			!strings.Contains(js, "Servidor → Sesiones") || strings.Contains(js, "Cerrar el agente") {
			t.Errorf("sin limpiar (busy %v): %s", busy, js)
		}
	}
}
