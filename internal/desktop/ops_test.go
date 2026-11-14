package desktop

import (
	"context"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func exportPreview(out string) *app.ExportPreview {
	return &app.ExportPreview{Tool: "claude", Account: domain.Account{Name: domain.DefaultAccount, IsDefault: true},
		Plan: &app.ExportPlan{Project: domain.Project{Cwd: "/repo"}}, Output: out}
}

// TestExportFlow: plan (op:review), pregunta (op:confirm), Answer y un
// único op:done; sin -o, la salida es la ruta por defecto en la carpeta
// personal.
func TestExportFlow(t *testing.T) {
	h := newHarness(t)
	var gotOut string
	h.sess.export = func(ctx context.Context, r app.ExportRequest, c app.Confirmer) (*app.ExportResult, error) {
		gotOut = r.Output
		if err := c.(app.Reviewer).Review(ctx, exportPreview(r.Output)); err != nil {
			return nil, err
		}
		ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmCreate, Text: "¿Crear?"})
		if err != nil || !ok {
			return nil, app.ErrCanceled
		}
		return &app.ExportResult{Bundle: &app.BundleInfo{Path: r.Output, Size: 10}}, nil
	}
	id, err := h.api.StartExport(ExportReq{Tool: "claude", IDs: []string{"s1"}, Project: "/repo"})
	if err != nil {
		t.Fatal(err)
	}
	rev := h.ev.next(t, EventReview).payload.(ReviewEvent)
	if rev.OpID != id || !strings.Contains(jsonOf(t, rev.Lines), "Proyecto: /repo") {
		t.Fatalf("review: %+v", rev)
	}
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if q.OpID != id || q.Danger || q.Question.Kind != "info" || q.Question.Text != "¿Crear?" {
		t.Fatalf("confirm: %+v", q)
	}
	if err := h.api.Answer(id, q.ConfirmID, true); err != nil {
		t.Fatal(err)
	}
	done := h.ev.next(t, EventDone).payload.(DoneEvent)
	if done.OpID != id || !strings.Contains(jsonOf(t, done.Lines), "Listo") || done.Resume == nil {
		t.Fatalf("done: %+v", done)
	}
	if gotOut != "/home/u/conversaciones-repo-20261114-1030.copysse" {
		t.Errorf("salida por defecto %q", gotOut)
	}
	h.ev.none(t)
	if err := h.api.Answer(id, q.ConfirmID, true); err == nil {
		t.Error("Answer tras terminar debería fallar")
	}
}

// TestDangerConfirmNo: una pregunta de peligro llega marcada (antes del
// plan, como el destino tomado del paquete) y el "No" acaba en un único
// op:error con canceled.
func TestDangerConfirmNo(t *testing.T) {
	h := newHarness(t)
	h.sess.imp = func(ctx context.Context, c app.Confirmer) (*app.ImportResult, error) {
		ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmDestCwd, Text: "¿Usar /otro?", Danger: true})
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, app.ErrCanceled
		}
		t.Error("siguió tras el No")
		return nil, nil
	}
	id, err := h.api.StartImport(ImportReq{Path: "/p.copysse"})
	if err != nil {
		t.Fatal(err)
	}
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if !q.Danger || q.Question.Kind != "danger" || !strings.HasPrefix(q.Question.Text, ">>> ") {
		t.Fatalf("confirm: %+v", q)
	}
	if err := h.api.Answer(id, q.ConfirmID, false); err != nil {
		t.Fatal(err)
	}
	e := h.ev.next(t, EventError).payload.(ErrorEvent)
	if !e.Canceled || e.OpID != id || !strings.Contains(jsonOf(t, e.Lines), "Cancelado.") {
		t.Fatalf("error: %+v", e)
	}
	h.ev.none(t)
}

// TestCancelWhileAsking: Cancel corta la espera de una respuesta y la
// operación termina con op:error canceled.
func TestCancelWhileAsking(t *testing.T) {
	h := newHarness(t)
	h.sess.imp = func(ctx context.Context, c app.Confirmer) (*app.ImportResult, error) {
		_, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmApply, Text: "¿Importar?"})
		return nil, err
	}
	id, _ := h.api.StartImport(ImportReq{Path: "/p.copysse"})
	h.ev.next(t, EventConfirm)
	if err := h.api.Cancel(id); err != nil {
		t.Fatal(err)
	}
	if e := h.ev.next(t, EventError).payload.(ErrorEvent); !e.Canceled {
		t.Fatalf("error: %+v", e)
	}
	h.ev.none(t)
	if err := h.api.Cancel(id); err != nil {
		t.Errorf("cancelar una operación terminada: %v", err)
	}
}

// TestCancelDuringProtectedPhase: si la app termina lo que protege, el
// final es op:done aunque se pidiera cancelar.
func TestCancelDuringProtectedPhase(t *testing.T) {
	h := newHarness(t)
	installing := make(chan struct{})
	h.sess.imp = func(ctx context.Context, c app.Confirmer) (*app.ImportResult, error) {
		if ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmApply, Text: "¿Importar?"}); err != nil || !ok {
			return nil, app.ErrCanceled
		}
		close(installing)
		<-ctx.Done() // la app instala con context.WithoutCancel y acaba
		return &app.ImportResult{Resume: []app.ResumeHint{{Cwd: "/repo", Argv: []string{"claude", "--resume", "s1"}}},
			Preview: &app.ImportPreview{Account: domain.Account{Name: domain.DefaultAccount, IsDefault: true}}}, nil
	}
	id, _ := h.api.StartImport(ImportReq{Path: "/p.copysse"})
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	_ = h.api.Answer(id, q.ConfirmID, true)
	<-installing
	_ = h.api.Cancel(id)
	done := h.ev.next(t, EventDone).payload.(DoneEvent)
	if len(done.Resume) != 1 || !strings.Contains(done.Resume[0], "claude --resume s1") {
		t.Fatalf("resume: %q", done.Resume)
	}
	if strings.Contains(jsonOf(t, done.Lines), "Para reanudar") {
		t.Errorf("las líneas para reanudar van solo en resume: %+v", done.Lines)
	}
}

// TestPartialFailureLines: un fallo a medias lleva lo que quedó hecho y
// el error, en español y saneado, sin canceled.
func TestPartialFailureLines(t *testing.T) {
	h := newHarness(t)
	h.sess.imp = func(context.Context, app.Confirmer) (*app.ImportResult, error) {
		return nil, context.DeadlineExceeded
	}
	_, _ = h.api.StartImport(ImportReq{Path: "/p.copysse"})
	e := h.ev.next(t, EventError).payload.(ErrorEvent)
	if e.Canceled || !strings.Contains(jsonOf(t, e.Lines), "Error: Se agotó el tiempo de espera.") {
		t.Fatalf("error: %+v", e)
	}
}

// TestStartValidation: lo que falla sin preguntar rechaza la promesa y no
// arranca nada.
func TestStartValidation(t *testing.T) {
	h := newHarness(t)
	cases := map[string]func() (string, error){
		"sin sesiones":    func() (string, error) { return h.api.StartExport(ExportReq{Tool: "claude"}) },
		"sin paquete":     func() (string, error) { return h.api.StartImport(ImportReq{}) },
		"token vacío":     func() (string, error) { return h.api.StartTokenInstall("claude", "", "  ") },
		"modo raro":       func() (string, error) { return h.api.StartAuthExport("claude", "", "x", "", "frase-muy-larga") },
		"frase corta":     func() (string, error) { return h.api.StartAuthExport("claude", "", "token", "", "corta") },
		"sin frase":       func() (string, error) { return h.api.StartAuthImport("/a.copysse-auth", "", "", "") },
		"import sin ruta": func() (string, error) { return h.api.StartAuthImport("", "", "", "frase") },
	}
	for name, start := range cases {
		if id, err := start(); err == nil || id != "" {
			t.Errorf("%s: id %q, err %v", name, id, err)
		}
	}
	h.ev.none(t)
}
