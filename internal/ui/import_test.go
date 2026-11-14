package ui

import (
	"errors"
	"os"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// makeBundle exporta con la UI una sesión con memoria y checkpoints y
// devuelve la ruta del paquete (en memoria).
func makeBundle(t *testing.T, f *fixture) string {
	t.Helper()
	f.session(f.claude.bareTool, "default", id1, "para importar")
	m := newModelT(t, f, Options{})
	run(t, m, m.Init())
	press(t, m, "e", " ", "down", " ", "enter")
	out := "/home/u/b.copysse"
	m.exp.out.SetValue(out)
	press(t, m, "enter", "s")
	if m.exp.step != expDone {
		t.Fatalf("no se pudo crear el paquete: %v", m.exp.err)
	}
	return out
}

// openBundle abre Importar con el paquete y espera el resumen.
func openBundle(t *testing.T, m *Model, path string) *importState {
	t.Helper()
	press(t, m, "i")
	if m.screen != scrImport {
		t.Fatal("i debería abrir Importar")
	}
	m.imp.path.SetValue(path)
	press(t, m, "enter")
	return m.imp
}

func itemSkipped(pv *app.ImportPreview, kind string) bool {
	for _, it := range pv.Plan.Summary.Items {
		if it.Kind == kind {
			return it.Skipped
		}
	}
	return false
}

func TestImportDoubleConfirmAndOptIn(t *testing.T) {
	f := newFixture(t)
	bundlePath := makeBundle(t, f)
	m := newModelT(t, f, Options{Account: "dos"})
	im := openBundle(t, m, bundlePath)
	if im.step != impReview || im.preview == nil {
		t.Fatalf("esperaba el resumen: %v", im.err)
	}
	tmp1 := f.bundles.liveDirs()
	if len(tmp1) != 1 {
		t.Fatalf("durante el resumen el paquete debería estar extraído: %v", tmp1)
	}
	pv := im.preview
	if !pv.Plan.Summary.DestFromManifest || !itemSkipped(pv, domain.ItemMemory) || !itemSkipped(pv, domain.ItemCheckpoints) {
		t.Fatalf("memoria y checkpoints deben omitirse por defecto y el destino venir del paquete: %+v", pv.Plan.Summary)
	}
	if cli := m.importCLI(); !strings.HasPrefix(cli, "copysse session import ") || !strings.Contains(cli, "--account dos") {
		t.Errorf("comando CLI equivalente inesperado: %s", cli)
	}
	v := scrollAll(t, m, &im.scroll)
	for _, want := range []string{"OMITIDA", "la decide el paquete", "otro-pc"} {
		if !strings.Contains(v, want) {
			t.Errorf("falta %q en el resumen:\n%s", want, v)
		}
	}

	// Opt-in de memoria: se vuelve a planificar (el temporal anterior se borra).
	press(t, m, "m")
	if im.preview == nil || itemSkipped(im.preview, domain.ItemMemory) {
		t.Fatalf("con m la memoria debería aplicarse: %v", im.err)
	}
	if _, err := os.Stat(tmp1[0]); !errors.Is(err, os.ErrNotExist) {
		t.Error("la carpeta temporal anterior debería haberse borrado")
	}

	// Doble confirmación: Enter abre la primera; Enter otra vez no confirma.
	press(t, m, "enter", "enter", "enter")
	if im.step != impConfirm || im.question().ID != domain.ConfirmDestCwd {
		t.Fatalf("esperaba la confirmación del destino, paso %d", im.step)
	}
	if v := view(t, m); !strings.Contains(v, "s para sí") || !strings.Contains(v, project) {
		t.Errorf("falta la pregunta del destino:\n%s", v)
	}
	press(t, m, "s")
	if im.step != impConfirm || im.question().ID != domain.ConfirmApply {
		t.Fatal("tras confirmar el destino falta la confirmación final")
	}
	if !strings.Contains(view(t, m), "cuenta dos") {
		t.Error("la confirmación final debería decir la cuenta")
	}
	press(t, m, "enter")
	if im.step != impConfirm {
		t.Fatal("Enter no debe importar")
	}
	press(t, m, "s")
	if im.step != impDone || im.applyErr != nil {
		t.Fatalf("la importación falló: %v", im.applyErr)
	}
	if !f.claude.has("dos", id1) {
		t.Fatal("la sesión no se importó en la cuenta dos")
	}
	if dirs := f.bundles.liveDirs(); len(dirs) != 0 {
		t.Errorf("la carpeta temporal debería borrarse al terminar: %v", dirs)
	}
	v = scrollAll(t, m, &im.scroll)
	if !strings.Contains(v, "claude-dos") || !strings.Contains(v, "--resume "+id1) || !strings.Contains(v, "Importado.") {
		t.Errorf("falta el resultado con la pista para reanudar:\n%s", v)
	}

	reimport(t, f, m, bundlePath)
}

// reimport: sin f falla (ya existe); con f se reemplaza; con destino propio
// no hay doble confirmación; n vuelve al resumen.
func reimport(t *testing.T, f *fixture, m *Model, bundlePath string) {
	t.Helper()
	press(t, m, "enter")
	im := openBundle(t, m, bundlePath)
	if im.err == nil || im.preview != nil {
		t.Fatal("reimportar sin --force debería fallar")
	}
	if !strings.Contains(view(t, m), "ya existe") {
		t.Error("falta el error en el resumen")
	}
	press(t, m, "f")
	if im.preview == nil || len(im.preview.Plan.Summary.Replace) != 1 {
		t.Fatalf("con f debería reemplazar: %v", im.err)
	}
	press(t, m, "d")
	if im.step != impEditDest || im.dest.Value() != project {
		t.Fatalf("d debería proponer la carpeta actual: %q", im.dest.Value())
	}
	im.dest.SetValue("/home/u/mio")
	press(t, m, "enter")
	if im.preview == nil || im.preview.Plan.Summary.DestFromManifest || im.preview.Plan.Summary.DestCwd != "/home/u/mio" {
		t.Fatalf("con destino propio no debe depender del paquete: %v", im.err)
	}
	if !strings.Contains(m.importCLI(), "--cwd /home/u/mio") || !strings.Contains(m.importCLI(), "--force") {
		t.Errorf("CLI sin --cwd o --force: %s", m.importCLI())
	}
	press(t, m, "enter")
	if im.step != impConfirm || im.question().ID != domain.ConfirmApply {
		t.Fatal("con destino propio va directo a la confirmación final")
	}
	press(t, m, "n")
	if im.step != impReview || !im.waitingReview() {
		t.Fatal("n debería volver al resumen")
	}
	if dirs := f.bundles.liveDirs(); len(dirs) != 1 {
		t.Fatalf("debería quedar solo el temporal del plan vigente: %v", dirs)
	}
	press(t, m, "o")
	if im.step != impPath || len(f.bundles.liveDirs()) != 0 {
		t.Fatal("o debería dejar el paquete y pedir otro")
	}
}

func TestImportPartialFailureReport(t *testing.T) {
	f := newFixture(t)
	bundlePath := makeBundle(t, f)
	f.failInstall = true
	m := newModelT(t, f, Options{Account: "dos"})
	openBundle(t, m, bundlePath)
	press(t, m, "enter", "s", "s")
	im := m.imp
	if im.step != impDone || im.applyErr == nil {
		t.Fatalf("esperaba el informe de fallo: paso %d", im.step)
	}
	v := scrollAll(t, m, &im.scroll)
	for _, want := range []string{"falló", "ya instalado", "respaldo", "disco lleno"} {
		if !strings.Contains(v, want) {
			t.Errorf("falta %q en el informe:\n%s", want, v)
		}
	}
}

func TestImportMissingBundle(t *testing.T) {
	f := newFixture(t)
	m := newModelT(t, f, Options{})
	press(t, m, "i", "enter")
	if m.imp.inputErr == nil || m.imp.step != impPath {
		t.Fatal("una ruta vacía debería pedir otra")
	}
	m.imp.path.SetValue("/no/existe.copysse")
	press(t, m, "enter")
	if m.imp.step != impReview || m.imp.err == nil {
		t.Fatal("un paquete que no existe debería mostrar el error")
	}
	if !strings.Contains(view(t, m), "no existe") {
		t.Error("falta el error")
	}
	press(t, m, "q")
	if m.imp != nil || m.screen != scrMain {
		t.Fatal("q debería cerrar Importar")
	}
}

func TestQuitCleansTempAndBusyIgnoresCtrlC(t *testing.T) {
	f := newFixture(t)
	bundlePath := makeBundle(t, f)
	m := newModelT(t, f, Options{Account: "dos"})
	openBundle(t, m, bundlePath)
	tmp := f.bundles.liveDirs()
	if len(tmp) != 1 || m.imp.preview == nil {
		t.Fatalf("no hay plan: %v", m.imp.err)
	}

	// Durante la instalación, Ctrl-C no sale.
	m.imp.step = impApplying
	if press(t, m, "ctrl+c") {
		t.Fatal("Ctrl-C no debe salir durante la importación")
	}
	if !strings.Contains(view(t, m), "Espera") {
		t.Error("falta el aviso de que hay que esperar")
	}
	m.imp.step = impReview

	if !press(t, m, "ctrl+c") {
		t.Fatal("Ctrl-C debería salir")
	}
	m.shutdown()
	if _, err := os.Stat(tmp[0]); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("la carpeta temporal %s debería haberse borrado al salir", tmp[0])
	}
}

func TestShutdownCancelsPendingOperation(t *testing.T) {
	f := newFixture(t)
	bundlePath := makeBundle(t, f)
	m := newModelT(t, f, Options{Account: "dos"})
	openBundle(t, m, bundlePath)
	tmp := f.bundles.liveDirs()
	if len(tmp) != 1 {
		t.Fatal("el paquete debería estar extraído")
	}
	// Sin pasar por q (p. ej. una señal): cancelar el contexto basta.
	m.shutdown()
	if dirs := f.bundles.liveDirs(); len(dirs) != 0 {
		t.Fatalf("la operación cancelada debería borrar su temporal: %v", dirs)
	}
	if _, err := os.Stat(tmp[0]); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("la carpeta temporal sigue en disco")
	}
}
