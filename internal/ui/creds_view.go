package ui

import (
	"copysse/internal/present"
)

// credsView dibuja la tabla de present.CredentialsTable con el cursor en la
// fila elegida (la tabla tiene título y cabecera antes de las filas).
func (m *Model) credsView() ([]string, string) {
	c := m.creds
	p := &pane{help: "↑↓ mover · enter activar · x cerrar sesión · r recargar · esc volver"}
	p.add(stBold.Render("Credenciales de "+san(string(m.tool))+", cuenta "+san(c.account)), "")
	switch {
	case c.loading && c.list == nil:
		p.add(m.waiting("Leyendo las credenciales…"))
	case c.list != nil:
		p.add(m.credsTable()...)
	}
	if c.err != nil {
		p.add("")
		p.add(errLines("✗ ", c.err, m.w)...)
	}
	if c.done != "" {
		p.add("", stOK.Render("✓ "+san(c.done)))
	}
	m.credsBottom(p)
	return m.framed(p, &c.scroll)
}

func (m *Model) credsTable() []string {
	c := m.creds
	lines := present.CredentialsTable(c.list).Strings()
	if len(c.items()) == 0 {
		return lines
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		switch {
		case i == 2+c.cursor:
			out[i] = stSel.Render(pad("> "+l, m.w))
		case i == 1:
			out[i] = stDim.Render("  " + l)
		case i == 0:
			out[i] = l
		default:
			out[i] = "  " + l
		}
	}
	return out
}

func (m *Model) credsBottom(p *pane) {
	c := m.creds
	switch c.step {
	case credConfirmSwitch:
		cur := c.current()
		if cur == nil {
			return
		}
		p.addBottom("", stAlert.Render(" ¿Activar "+san(cur.Provider)+"/"+san(cur.ID)+" en la cuenta "+san(c.account)+"? "))
		p.addBottom(stBold.Render("Pulsa s para sí, n para volver."))
		p.help = "s activar · n/esc volver"
	case credConfirmLogout:
		m.confirmBottom(p, c.question())
		p.help = "s cerrar sesión · n/esc volver"
	case credWorking:
		p.addBottom("", m.waiting("Aplicando…"))
		p.help = "espera…"
	}
}
