package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"copysse/internal/domain"
	"copysse/internal/present"
)

// pickerState es el selector de cuenta de Sesiones (equivale a --account).
type pickerState struct {
	seq     int
	loading bool
	list    []domain.Account
	err     error
	cursor  int
}

type pickerMsg struct {
	seq     int
	list    []domain.Account
	err     error
	current string // cuenta en uso, para poner ahí el cursor
}

func (m *Model) openPicker() tea.Cmd {
	if !m.caps.Accounts {
		m.flash = san(string(m.tool)) + " no admite varias cuentas."
		return nil
	}
	p := &m.picker
	p.seq++
	p.loading, p.list, p.err, p.cursor = true, nil, nil, 0
	m.screen = scrPicker
	seq, ctx, svc, tool, cur := p.seq, m.ctx, m.deps.Accounts, m.tool, m.accountName()
	return tea.Batch(func() tea.Msg {
		l, err := svc.ListAccounts(ctx, tool)
		return pickerMsg{seq: seq, list: l, err: err, current: cur}
	}, m.startSpin())
}

func (p *pickerState) apply(msg pickerMsg) {
	if msg.seq != p.seq {
		return
	}
	p.loading = false
	p.list, p.err = msg.list, msg.err
	p.selectName(msg.current)
}

// selectName pone el cursor en la cuenta en uso.
func (p *pickerState) selectName(name string) {
	for i, a := range p.list {
		if a.Name == name {
			p.cursor = i
		}
	}
}

func (m *Model) pickerKey(key string) tea.Cmd {
	p := &m.picker
	switch key {
	case "esc", "q":
		m.goMain()
	case "up", "k", "down", "j":
		p.cursor = moveCursor(p.cursor, len(p.list), key)
	case "enter":
		if p.cursor < len(p.list) {
			return m.useAccount(p.list[p.cursor].Name)
		}
	}
	return nil
}

func (m *Model) pickerView() ([]string, string) {
	p := &m.picker
	out := []string{stBold.Render("¿Con qué cuenta de " + san(string(m.tool)) + " trabajar? (equivale a --account)"), ""}
	switch {
	case p.loading:
		out = append(out, m.waiting("Leyendo el registro de cuentas…"))
	case p.err != nil:
		out = append(out, errLines("✗ ", p.err, m.w)...)
	}
	for i, a := range p.list {
		line := fmt.Sprintf("%-16s %-18s %s", san(a.Name), san(a.Launcher()), san(a.Home))
		if i == p.cursor {
			out = append(out, stSel.Render(pad("> "+line, m.w)))
		} else {
			out = append(out, "  "+line)
		}
	}
	out = append(out, "", stDim.Render("Las cuentas nuevas se crean con: copysse account add NOMBRE"+m.toolFlag()))
	return out, "↑↓ mover · enter elegir · esc volver"
}

// toolFlag es " -t X" si la herramienta no es la de por defecto.
func (m *Model) toolFlag() string { return present.CLIFlags(m.tool, "") }

// useAccount cambia la cuenta de Sesiones e Importar (como --account).
func (m *Model) useAccount(name string) tea.Cmd {
	if name == domain.DefaultAccount {
		name = ""
	}
	m.account = name
	m.goMain()
	m.tab = tabSessions
	m.sess.reset()
	m.flash = "Cuenta " + san(m.accountName()) + " seleccionada."
	return tea.Batch(m.reloadSessions(), m.startSpin())
}
