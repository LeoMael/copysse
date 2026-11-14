package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

func TestSessionsListFilterAndSanitize(t *testing.T) {
	f := newFixture(t)
	f.session(f.claude.bareTool, "default", id1, "Arreglar el login")
	f.session(f.claude.bareTool, "default", id2, "malo \x1b[2J\x1b]0;pwn\x07 ‮ fin")
	m := newModelT(t, f, Options{})
	run(t, m, m.Init())

	if len(m.sess.list) != 2 {
		t.Fatalf("esperaba 2 sesiones, hay %d (err %v)", len(m.sess.list), m.sess.err)
	}
	v := view(t, m)
	if !strings.Contains(v, "Arreglar el login") {
		t.Errorf("falta el título en la lista:\n%s", v)
	}
	if strings.Contains(v, "\x1b[2J") || strings.Contains(v, "\x1b]0") || strings.ContainsRune(v, 0x202e) || strings.ContainsRune(v, 7) {
		t.Errorf("el título no confiable llegó sin sanear a la pantalla:\n%q", v)
	}

	// Filtro: "/" y escribir.
	press(t, m, "/", "l", "o", "g", "i", "n")
	if got := m.sess.visible(); len(got) != 1 || got[0].ID != id1 {
		t.Fatalf("el filtro debería dejar solo %s: %v", id1, got)
	}
	// Con el filtro activo, "q" se escribe, no sale.
	if press(t, m, "q") {
		t.Fatal("q dentro del filtro no debe salir")
	}
	press(t, m, "esc")
	if m.sess.filtering || m.sess.filter.Value() != "" || len(m.sess.visible()) != 2 {
		t.Fatal("esc debería borrar el filtro")
	}

	// Marcar varias para exportar.
	press(t, m, " ", " ")
	if len(m.sess.marked) != 2 || len(m.selectedForExport()) != 2 {
		t.Fatalf("espacio debería marcar: %v", m.sess.marked)
	}
	if !strings.Contains(view(t, m), "2 marcadas para exportar") {
		t.Error("falta el contador de marcadas")
	}

	// Todos los proyectos.
	f.claude.add("default", domain.Session{ID: "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee", Title: "otro proyecto", Cwd: "/home/u/otro", ModTime: apptest.T0})
	press(t, m, "t")
	if !m.sess.all || len(m.sess.list) != 3 || len(m.sess.marked) != 0 {
		t.Fatalf("t debería mostrar las 3 sesiones de todos los proyectos: %d", len(m.sess.list))
	}
	if !strings.Contains(view(t, m), "/home/u/otro") {
		t.Error("con todos los proyectos falta la carpeta de cada sesión")
	}

	if !press(t, m, "q") {
		t.Fatal("q debería salir")
	}
}

func TestSessionDetailAndCLI(t *testing.T) {
	f := newFixture(t)
	f.session(f.claude.bareTool, "dos", id1, "en la cuenta dos")
	m := newModelT(t, f, Options{Account: "dos"})
	run(t, m, m.Init())
	v := view(t, m)
	for _, want := range []string{"ID " + id1, "versiones 2.1.0", "copysse session export " + id1 + " --account dos", "cuenta: dos"} {
		if !strings.Contains(v, want) {
			t.Errorf("falta %q en el detalle:\n%s", want, v)
		}
	}
}

func TestFastTypingSplitsRunes(t *testing.T) {
	f := newFixture(t)
	f.session(f.claude.bareTool, "default", id1, "x")
	m := newModelT(t, f, Options{})
	run(t, m, m.Init())
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyExtended, Text: "3e"})
	run(t, m, cmd)
	if m.tab != tabStatus {
		t.Fatal("\"3e\" debería cambiar a Estado")
	}
	_, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyExtended, Text: "1e"})
	run(t, m, cmd)
	if m.screen != scrExport {
		t.Fatal("\"1e\" debería abrir Exportar")
	}
}

func TestAccountPickerChangesSessions(t *testing.T) {
	f := newFixture(t)
	f.session(f.claude.bareTool, "default", id1, "principal")
	f.session(f.claude.bareTool, "dos", id2, "segunda")
	m := newModelT(t, f, Options{})
	run(t, m, m.Init())
	press(t, m, "c")
	if m.screen != scrPicker || len(m.picker.list) != 2 {
		t.Fatalf("c debería abrir el selector con 2 cuentas: %v", m.picker.err)
	}
	if !strings.Contains(view(t, m), "claude-dos") {
		t.Error("falta la cuenta dos en el selector")
	}
	press(t, m, "down", "enter")
	if m.accountName() != "dos" || len(m.sess.list) != 1 || m.sess.list[0].ID != id2 {
		t.Fatalf("no se cambió a la cuenta dos: %s %v", m.accountName(), m.sess.list)
	}
	press(t, m, "c", "up", "enter")
	if m.account != "" || m.sess.list[0].ID != id1 {
		t.Fatal("el selector no volvió a la principal")
	}
}

func TestPasteGoesOnlyToFocusedField(t *testing.T) {
	f := newFixture(t)
	f.session(f.claude.bareTool, "default", id1, "Arreglar el login")
	f.session(f.claude.bareTool, "default", id2, "otra cosa")
	m := newModelT(t, f, Options{})
	run(t, m, m.Init())

	// Fuera de un campo, lo pegado no son teclas: "q" no sale ni "3" cambia de pestaña.
	_, cmd := m.Update(tea.PasteMsg{Content: "q3"})
	if run(t, m, cmd) || m.tab != tabSessions {
		t.Fatal("pegar fuera de un campo no debe actuar como teclas")
	}
	press(t, m, "/")
	_, cmd = m.Update(tea.PasteMsg{Content: "login"})
	run(t, m, cmd)
	if m.sess.filter.Value() != "login" || len(m.sess.visible()) != 1 {
		t.Fatalf("lo pegado debería ir al filtro: %q, %d visibles", m.sess.filter.Value(), len(m.sess.visible()))
	}
}
