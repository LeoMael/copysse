package ui

import (
	"strings"
	"testing"

	"copysse/internal/domain"
)

func TestExportNeedsExplicitConfirmation(t *testing.T) {
	f := newFixture(t)
	f.session(f.claude.bareTool, "default", id1, "exportame")
	m := newModelT(t, f, Options{})
	run(t, m, m.Init())

	press(t, m, "e")
	if m.screen != scrExport || m.exp.step != expOptions {
		t.Fatal("e debería abrir el asistente de exportar")
	}
	press(t, m, "down", " ", "enter") // checkpoints sí
	e := m.exp
	if e.step != expReview || e.preview == nil || !e.waitingReview() {
		t.Fatalf("esperaba la revisión del plan: paso %d err %v", e.step, e.err)
	}
	if !e.preview.Plan.WithCheckpoints || e.preview.Plan.WithMemory {
		t.Fatal("el plan no respeta las opciones elegidas")
	}
	if e.out.Value() != "conversaciones-proj-20261113-1030.copysse" {
		t.Errorf("el nombre por defecto debería venir de la app: %q", e.out.Value())
	}
	v := scrollAll(t, m, &e.scroll)
	for _, want := range []string{"datos sensibles", "checkpoints", "--with-checkpoints"} {
		if !strings.Contains(v, want) {
			t.Errorf("falta %q en la revisión:\n%s", want, v)
		}
	}

	// Otra ruta: se vuelve a planificar con ella y se pasa a la pregunta.
	out := "/home/u/out.copysse"
	e.out.SetValue(out)
	press(t, m, "enter")
	if e.step != expConfirm || e.question() == nil || e.question().ID != domain.ConfirmCreate {
		t.Fatalf("esperaba la confirmación, paso %d (err %v)", e.step, e.err)
	}
	if e.preview.Output != out || !strings.Contains(view(t, m), out) {
		t.Errorf("la confirmación debería mostrar la ruta elegida: %q", e.preview.Output)
	}
	// Enter no confirma.
	press(t, m, "enter", "enter")
	if f.bundles.exists(out) || e.step != expConfirm {
		t.Fatal("Enter no debe crear el paquete")
	}
	// n vuelve al plan sin crear nada; enter y s lo crean.
	press(t, m, "n")
	if e.step != expReview || !e.waitingReview() || f.bundles.exists(out) {
		t.Fatalf("n debería volver a la revisión: paso %d", e.step)
	}
	press(t, m, "enter", "s")
	if e.step != expDone || e.result == nil {
		t.Fatalf("esperaba el resultado, paso %d err %v", e.step, e.err)
	}
	if !f.bundles.exists(out) {
		t.Fatal("el paquete no se creó")
	}
	if v := view(t, m); !strings.Contains(v, "copysse session import") || !strings.Contains(v, "Listo:") {
		t.Errorf("falta el resultado de present:\n%s", v)
	}

	// Un segundo export al mismo archivo no lo pisa.
	press(t, m, "enter", "e", "enter")
	m.exp.out.SetValue(out)
	press(t, m, "enter", "s")
	if m.exp.step != expReview || m.exp.err == nil || !strings.Contains(m.exp.err.Error(), "ya existe") {
		t.Fatalf("debería negarse a pisar un paquete existente: paso %d err %v", m.exp.step, m.exp.err)
	}
	view(t, m)
	press(t, m, "esc", "esc")
	if m.screen != scrMain || m.exp != nil {
		t.Fatal("esc debería volver a Sesiones")
	}
}

func TestExportPlanErrorAndEscAbandons(t *testing.T) {
	f := newFixture(t)
	f.session(f.claude.bareTool, "default", id1, "x")
	m := newModelT(t, f, Options{})
	run(t, m, m.Init())
	press(t, m, "e")
	m.exp.ids = []string{"no-existe"}
	press(t, m, "enter")
	if m.exp.step != expReview || m.exp.preview != nil || m.exp.err == nil {
		t.Fatalf("el error de planificar debería mostrarse: %+v", m.exp.err)
	}
	if !strings.Contains(view(t, m), "no encontré la sesión") {
		t.Error("falta el error en pantalla")
	}
	// Desde la revisión, esc deja la operación (contesta "no" a la app).
	m.exp.ids = []string{id1}
	press(t, m, "esc", "enter")
	if !m.exp.waitingReview() {
		t.Fatal("esperaba la revisión")
	}
	press(t, m, "esc", "esc")
	if m.exp != nil {
		t.Fatal("esc debería cerrar Exportar")
	}
}
