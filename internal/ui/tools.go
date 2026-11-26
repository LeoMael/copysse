package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// toolRow es una herramienta registrada, con sus capacidades (los puertos que
// implementa su adaptador) y la versión instalada (Detect, en segundo plano).
type toolRow struct {
	id       domain.ToolID
	caps     domain.Capabilities
	detected bool
	version  string
	found    bool
}

type toolsState struct {
	seq    int
	rows   []toolRow
	cursor int
}

type toolDetectMsg struct {
	seq, idx int
	version  string
	found    bool
}

// openTools abre el selector de herramienta (equivale a --tool).
func (m *Model) openTools() tea.Cmd {
	s := &m.tools
	s.seq++
	s.rows, s.cursor = nil, 0
	cmds := []tea.Cmd{}
	for i, t := range m.deps.Tools.All() {
		s.rows = append(s.rows, toolRow{id: t.ID(), caps: app.Capabilities(t)})
		if t.ID() == m.tool {
			s.cursor = i
		}
		cmds = append(cmds, m.detectCmd(s.seq, i, t))
	}
	m.screen = scrTools
	return tea.Batch(cmds...)
}

func (m *Model) detectCmd(seq, idx int, t app.Tool) tea.Cmd {
	ctx := m.ctx
	return func() tea.Msg {
		v, ok := t.Detect(ctx)
		return toolDetectMsg{seq: seq, idx: idx, version: v, found: ok}
	}
}

func (s *toolsState) apply(msg toolDetectMsg) {
	if msg.seq != s.seq || msg.idx >= len(s.rows) {
		return
	}
	r := &s.rows[msg.idx]
	r.detected, r.version, r.found = true, msg.version, msg.found
}

func (m *Model) toolsKey(key string) tea.Cmd {
	s := &m.tools
	switch key {
	case "esc", "q":
		m.goMain()
	case "up", "k", "down", "j":
		s.cursor = moveCursor(s.cursor, len(s.rows), key)
	case "enter":
		if s.cursor < len(s.rows) {
			return m.useTool(s.rows[s.cursor])
		}
	}
	return nil
}

// useTool cambia de herramienta: vuelve a la cuenta principal y recarga.
func (m *Model) useTool(r toolRow) tea.Cmd {
	m.tool, m.caps, m.account = r.id, r.caps, ""
	m.accs.reset()
	m.goMain()
	m.tab = tabSessions
	m.sess.reset()
	m.flash = "Herramienta " + san(string(r.id)) + " seleccionada."
	return tea.Batch(m.reloadSessions(), m.startSpin())
}

// capNames nombra solo las capacidades que la herramienta tiene.
func capNames(c domain.Capabilities) []string {
	all := []struct {
		on   bool
		name string
	}{
		{c.Sessions, "sesiones"}, {c.Export, "exportar"},
		{c.Import && !c.NativeImport, "importar"}, {c.NativeImport, "importar (con su CLI)"},
		{c.Auth, "autenticación"}, {c.Accounts, "varias cuentas"},
		{c.Credentials, "credenciales"}, {c.LoginGuide, "guía de inicio de sesión"},
		{c.Hub, "servidor propio"},
	}
	var out []string
	for _, x := range all {
		if x.on {
			out = append(out, x.name)
		}
	}
	return out
}

func (r toolRow) versionText() string {
	switch {
	case !r.detected:
		return "…"
	case !r.found:
		return "no instalada"
	}
	return present.Dash(r.version)
}

func (m *Model) toolsView() ([]string, string) {
	s := &m.tools
	out := []string{stBold.Render("¿Con qué herramienta trabajar? (equivale a --tool)"), ""}
	for i, r := range s.rows {
		used := " "
		if r.id == m.tool {
			used = "●"
		}
		line := fmt.Sprintf("%s %-10s %s", used, san(string(r.id)), san(r.versionText()))
		if i == s.cursor {
			out = append(out, stSel.Render(pad("> "+line, m.w)))
		} else {
			out = append(out, "  "+line)
		}
		caps := strings.Join(capNames(r.caps), " · ")
		out = append(out, styled(stDim, wrapIndent(present.Dash(caps), "      ", m.w))...)
	}
	out = append(out, "", stDim.Render("Solo se muestra lo que cada herramienta permite."))
	return out, "↑↓ mover · enter elegir · esc volver"
}
