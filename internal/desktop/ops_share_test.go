package desktop

import (
	"context"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestExportShareBridge: «Es para otra persona» llega a la app, y ni el plan
// ni la pregunta nombran opciones de la CLI.
func TestExportShareBridge(t *testing.T) {
	h := newHarness(t)
	for _, share := range []bool{true, false} {
		h.sess.export = func(ctx context.Context, r app.ExportRequest, c app.Confirmer) (*app.ExportResult, error) {
			if r.Share != share {
				t.Errorf("Share = %v", r.Share)
			}
			pv := exportPreview(r.Output)
			pv.ForOther, pv.Share = r.Share, &app.ShareStats{Memory: 1}
			if err := c.(app.Reviewer).Review(ctx, pv); err != nil {
				return nil, err
			}
			_, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmExperimental, Text: "¿Crearlo?", Danger: true})
			return nil, err
		}
		id, err := h.api.StartExport(ExportReq{Tool: "claude", IDs: []string{"s1"}, Project: "/repo", Out: "/x.copysse", Share: share})
		if err != nil {
			t.Fatal(err)
		}
		plan := jsonOf(t, h.ev.next(t, EventReview).payload.(ReviewEvent).Lines)
		if strings.Contains(plan, "--") || strings.Contains(plan, "se taparon") != share || strings.Contains(plan, "«Es para otra persona»") == share {
			t.Errorf("plan con share %v: %s", share, plan)
		}
		if q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent); !q.Danger {
			t.Errorf("pregunta: %+v", q)
		}
		if err := h.api.Cancel(id); err != nil {
			t.Fatal(err)
		}
		h.ev.next(t, EventError)
	}
}
