package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"copysse/internal/domain"
)

func TestAccountsAsyncStatus(t *testing.T) {
	f := newFixture(t)
	f.session(f.claude.bareTool, "default", id1, "x")
	f.session(f.claude.bareTool, "dos", id2, "y")
	f.claude.status["default"] = domain.AuthStatus{Verified: true, LoggedIn: false}
	f.claude.status["dos"] = domain.AuthStatus{Verified: true, LoggedIn: true, Method: "oauth_token", HasToken: true}
	m := newModelT(t, f, Options{})
	press(t, m, "2")
	if m.tab != tabAccounts || len(m.accs.rows) != 2 {
		t.Fatalf("esperaba 2 cuentas: %v", m.accs.err)
	}
	r := m.accs.rows[1]
	if !r.authDone || !r.auth.Status.LoggedIn || r.auth.Status.Method != "oauth_token" || !r.countDone || r.sessions != 1 {
		t.Fatalf("estado de la cuenta dos inesperado: %+v", r)
	}
	press(t, m, "down")
	v := view(t, m)
	for _, want := range []string{"claude-dos", "oauth_token", "sin sesión", "sí (no se muestra)", "copysse account add"} {
		if !strings.Contains(v, want) {
			t.Errorf("falta %q:\n%s", want, v)
		}
	}
	if strings.Contains(v, "c credenciales") {
		t.Error("claude no tiene credenciales nativas: no debería ofrecerlas")
	}

	// Enter: usar la cuenta en Sesiones.
	press(t, m, "enter")
	if m.accountName() != "dos" || m.tab != tabSessions || len(m.sess.list) != 1 || m.sess.list[0].ID != id2 {
		t.Fatalf("no se cambió a la cuenta dos: %s %d", m.accountName(), len(m.sess.list))
	}
}

func TestStatusRendersDoctor(t *testing.T) {
	f := newFixture(t)
	m := newModelT(t, f, Options{})
	press(t, m, "3")
	v := view(t, m)
	if !strings.Contains(v, "claude 2.1.0") || !strings.Contains(v, "aviso ?[31mrojo") || !strings.Contains(v, "falta algo") {
		t.Fatalf("doctor no se mostró saneado:\n%q", v)
	}
	press(t, m, "tab")
	if m.tab != tabSessions {
		t.Fatal("tab debería volver a Sesiones")
	}
}

func TestToolSelectorShowsCapabilities(t *testing.T) {
	f := newFixture(t)
	f.session(f.agy, "default", id1, "sesión de agy")
	m := newModelT(t, f, Options{})
	run(t, m, m.Init())
	press(t, m, "T")
	if m.screen != scrTools || len(m.tools.rows) != 3 {
		t.Fatalf("T debería abrir el selector con 3 herramientas: %d", len(m.tools.rows))
	}
	v := view(t, m)
	for _, want := range []string{"claude", "opencode", "agy", "no instalada", "credenciales"} {
		if !strings.Contains(v, want) {
			t.Errorf("falta %q en el selector:\n%s", want, v)
		}
	}
	// Debajo de cada herramienta, solo sus capacidades.
	lines := strings.Split(v, "\n")
	for i, line := range lines[:len(lines)-1] {
		if strings.Contains(line, " agy ") && strings.TrimSpace(lines[i+1]) != "sesiones" {
			t.Errorf("agy solo tiene catálogo y muestra: %q", lines[i+1])
		}
	}
	if got := capNames(m.tools.rows[1].caps); !strings.Contains(strings.Join(got, ","), "credenciales") ||
		strings.Contains(strings.Join(capNames(m.tools.rows[0].caps), ","), "credenciales") {
		t.Errorf("capacidades inesperadas: %v", got)
	}

	press(t, m, "down", "down", "enter")
	if m.tool != domain.ToolAgy || m.caps.Export || m.caps.Import || len(m.sess.list) != 1 {
		t.Fatalf("no se eligió agy: %s %+v", m.tool, m.caps)
	}
	if v := view(t, m); strings.Contains(v, "e exportar") || strings.Contains(v, "i importar") {
		t.Errorf("la ayuda ofrece lo que agy no tiene:\n%s", v)
	}
	press(t, m, "e")
	if m.screen != scrMain || !strings.Contains(m.flash, "no permite exportar") {
		t.Fatalf("e no debería abrir Exportar con agy: %q", m.flash)
	}
	press(t, m, "i")
	if m.screen != scrMain || !strings.Contains(m.flash, "no permite importar") {
		t.Fatal("i no debería abrir Importar con agy")
	}
	press(t, m, "c")
	if m.screen != scrMain {
		t.Fatal("agy no tiene cuentas: c no debería abrir el selector")
	}
	press(t, m, "2")
	if !strings.Contains(view(t, m), "Cuentas de agy") {
		t.Error("la pestaña Cuentas debería ser de agy")
	}
}

func TestCredentialsSwitchAndLogout(t *testing.T) {
	f := newFixture(t)
	m := newModelT(t, f, Options{Tool: domain.ToolOpenCode})
	press(t, m, "2", "c")
	c := m.creds
	if m.screen != scrCreds || c == nil || len(c.items()) != 2 {
		t.Fatalf("c debería abrir las credenciales: %v", c)
	}
	v := view(t, m)
	for _, want := range []string{"anthropic", "openai", "yo@example.com"} {
		if !strings.Contains(v, want) {
			t.Errorf("falta %q:\n%s", want, v)
		}
	}

	// Cambiar: pide confirmación y Enter no confirma.
	press(t, m, "down", "enter")
	if c.step != credConfirmSwitch {
		t.Fatal("enter debería pedir confirmación")
	}
	press(t, m, "enter")
	if f.opencode.active() != "anthropic/a1" {
		t.Fatal("Enter no debe cambiar la credencial")
	}
	press(t, m, "s")
	if f.opencode.active() != "openai/o1" || c.step != credList || !strings.Contains(c.done, "Activada") {
		t.Fatalf("no se activó openai/o1: %s %v", f.opencode.active(), c.err)
	}

	// Cerrar: la app pregunta (ConfirmLogoutCred); n cancela, s cierra.
	press(t, m, "x")
	if c.step != credConfirmLogout || c.question().ID != domain.ConfirmLogoutCred {
		t.Fatalf("x debería preguntar: paso %d", c.step)
	}
	if !strings.Contains(view(t, m), ">>>") {
		t.Error("la pregunta peligrosa debería ir marcada")
	}
	press(t, m, "n")
	if len(f.opencode.logouts()) != 0 || c.step != credList || c.err != nil {
		t.Fatal("n no debe cerrar la credencial")
	}
	press(t, m, "x", "s")
	if got := f.opencode.logouts(); len(got) != 1 || got[0] != "openai/o1" {
		t.Fatalf("no se cerró la credencial: %v", got)
	}
	press(t, m, "esc")
	if m.creds != nil || m.screen != scrMain {
		t.Fatal("esc debería volver a Cuentas")
	}
}

func TestSmallAndLargeTerminalNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	f := newFixture(t)
	f.session(f.claude.bareTool, "default", id1, strings.Repeat("largo ", 60))
	m := newModelT(t, f, Options{})
	run(t, m, m.Init())
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {60, 15}} {
		m.Update(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
		for _, k := range []string{"1", "2", "3"} {
			press(t, m, k)
			view(t, m)
		}
		press(t, m, "1", "T")
		view(t, m)
		press(t, m, "esc", "e", "enter")
		view(t, m)
		press(t, m, "esc", "esc", "i")
		view(t, m)
		press(t, m, "esc")
	}
	if !strings.Contains(m.View().Content, "el mínimo es 80x24") {
		t.Error("debería avisar de que la terminal es pequeña")
	}
}

func TestColorsWithoutNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	f := newFixture(t)
	m := newModelT(t, f, Options{})
	run(t, m, m.Init())
	if v := m.View().Content; !strings.Contains(v, "\x1b[") {
		t.Errorf("sin NO_COLOR la vista debería llevar estilos:\n%q", v)
	}
}
