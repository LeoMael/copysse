package ui

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

// keyMsg: varias teclas leídas de golpe (tecleo rápido) pueden llegar como
// un solo mensaje con varias runas; fuera de un campo de texto se tratan una
// a una para que "1e" no se pierda.
func (m *Model) keyMsg(k tea.KeyPressMsg) tea.Cmd {
	runes := []rune(k.Text)
	if len(runes) < 2 || m.textFocused() {
		return m.key(k)
	}
	var cmds []tea.Cmd
	for _, r := range runes {
		cmds = append(cmds, m.key(tea.KeyPressMsg{Code: r, Text: string(r)}))
	}
	return tea.Batch(cmds...)
}

// paste entrega lo pegado al campo de texto con el foco; fuera de un campo
// se ignora (como antes: nunca se interpreta como teclas).
func (m *Model) paste(p tea.PasteMsg) tea.Cmd {
	ti := m.focusedInput()
	if ti == nil {
		return nil
	}
	var cmd tea.Cmd
	*ti, cmd = ti.Update(p)
	if ti == &m.sess.filter {
		m.sess.cursor, m.sess.offset = 0, 0
		m.sess.clamp()
	}
	return cmd
}

// focusedInput es el campo de texto que recibe las teclas, o nil.
func (m *Model) focusedInput() *textinput.Model {
	if !m.textFocused() {
		return nil
	}
	switch m.screen {
	case scrExport:
		return &m.exp.out
	case scrImport:
		if m.imp.step == impEditDest {
			return &m.imp.dest
		}
		return &m.imp.path
	}
	return &m.sess.filter
}

// textFocused indica si hay un campo de texto recibiendo teclas.
func (m *Model) textFocused() bool {
	switch m.screen {
	case scrExport:
		return m.exp.step == expReview
	case scrImport:
		return m.imp.step == impPath || m.imp.step == impEditDest
	case scrMain:
		return m.tab == tabSessions && m.sess.filtering
	}
	return false
}

func (m *Model) key(k tea.KeyPressMsg) tea.Cmd {
	m.flash = ""
	if k.String() == "ctrl+c" {
		if m.busy() {
			m.flash = "Espera: la operación en curso termina sola para no dejar nada a medias."
			return nil
		}
		return m.quit()
	}
	switch m.screen {
	case scrExport:
		return m.exportKey(k)
	case scrImport:
		return m.importKey(k)
	case scrPicker:
		return m.pickerKey(k.String())
	case scrTools:
		return m.toolsKey(k.String())
	case scrCreds:
		return m.credsKey(k.String())
	}
	return m.mainKey(k)
}

// mainKey: teclas de la pantalla principal (pestañas).
func (m *Model) mainKey(k tea.KeyPressMsg) tea.Cmd {
	// Si se está escribiendo un filtro, las teclas van ahí.
	if m.tab == tabSessions && m.sess.filtering {
		return m.sessionsKey(k)
	}
	if cmd, ok := m.globalKey(k.String()); ok {
		return cmd
	}
	switch m.tab {
	case tabAccounts:
		return m.accountsKey(k.String())
	case tabStatus:
		return m.statusKey(k.String())
	}
	return m.sessionsKey(k)
}

// globalKey: teclas de la pantalla principal comunes a todas las pestañas.
func (m *Model) globalKey(key string) (tea.Cmd, bool) {
	switch key {
	case "q":
		return m.quit(), true
	case "tab", "right", "l":
		return m.setTab((m.tab + 1) % 3), true
	case "shift+tab", "left", "h":
		return m.setTab((m.tab + 2) % 3), true
	case "1", "2", "3":
		return m.setTab(tab(key[0] - '1')), true
	case "i":
		return m.openImport(), true
	case "T":
		return m.openTools(), true
	}
	return nil, false
}

// quit sale. Antes deja las operaciones pendientes (contesta "no" a sus
// preguntas) para que borren sus temporales; Run espera a que terminen.
func (m *Model) quit() tea.Cmd {
	var cmds []tea.Cmd
	if m.exp != nil {
		cmds = append(cmds, m.exp.abandon())
	}
	if m.imp != nil {
		cmds = append(cmds, m.imp.abandon())
	}
	if m.creds != nil {
		cmds = append(cmds, m.creds.abandon())
	}
	m.exp, m.imp, m.creds = nil, nil, nil
	m.screen = scrMain
	return tea.Batch(append(cmds, tea.Quit)...)
}

func (m *Model) setTab(t tab) tea.Cmd {
	m.tab = t
	switch t {
	case tabAccounts:
		if !m.accs.loaded && !m.accs.loading {
			return tea.Batch(m.accs.load(m), m.startSpin())
		}
	case tabStatus:
		if !m.stat.loaded && !m.stat.loading {
			return tea.Batch(m.stat.load(m), m.startSpin())
		}
	}
	return nil
}

// goMain vuelve a la pantalla principal.
func (m *Model) goMain() { m.screen = scrMain }
