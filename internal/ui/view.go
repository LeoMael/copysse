package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"copysse/internal/domain"
	"copysse/internal/present"
)

var (
	stBold   = lipgloss.NewStyle().Bold(true)
	stDim    = lipgloss.NewStyle().Faint(true)
	stTabOn  = lipgloss.NewStyle().Bold(true).Reverse(true)
	stSel    = lipgloss.NewStyle().Reverse(true)
	stWarn   = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	stErr    = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true)
	stOK     = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	stAccent = lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true)
	stAlert  = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true).Reverse(true)
)

var screenNames = map[screen]string{
	scrExport: "[Exportar]",
	scrImport: "[Importar]",
	scrPicker: "[Elegir cuenta]",
	scrTools:  "[Herramienta]",
	scrCreds:  "[Credenciales]",
}

func (m *Model) bodyHeight() int {
	h := m.h - 4 // cabecera (2) + pie (2)
	if h < 3 {
		h = 3
	}
	return h
}

// View dibuja la pantalla (siempre en la pantalla alternativa). Con
// NO_COLOR no lleva ninguna secuencia de escape, ni siquiera negrita o vídeo
// inverso.
func (m *Model) View() tea.View {
	s := m.render()
	if m.plain {
		s = ansi.Strip(s)
	}
	v := tea.NewView(s)
	v.AltScreen = true
	return v
}

// render compone la cabecera, el cuerpo y el pie.
func (m *Model) render() string {
	w := m.w
	var b strings.Builder
	b.WriteString(clip(m.header(), w) + "\n")
	b.WriteString(stDim.Render(strings.Repeat("─", max(w, 0))) + "\n")
	body, help := m.body()
	bh := m.bodyHeight()
	for i := 0; i < bh; i++ {
		line := ""
		if i < len(body) {
			line = body[i]
		}
		b.WriteString(clip(line, w) + "\n")
	}
	foot := m.flash
	if foot != "" {
		foot = stWarn.Render(san(foot))
	} else if m.w < MinWidth || m.h < MinHeight {
		foot = stWarn.Render(fmt.Sprintf("La terminal mide %dx%d; el mínimo es %dx%d.", m.w, m.h, MinWidth, MinHeight))
	}
	b.WriteString(clip(foot, w) + "\n")
	b.WriteString(clip(stDim.Render(help), w))
	return b.String()
}

// body es el cuerpo y la ayuda de la pantalla actual.
func (m *Model) body() ([]string, string) {
	switch m.screen {
	case scrExport:
		return m.exportView()
	case scrImport:
		return m.importView()
	case scrPicker:
		return m.pickerView()
	case scrTools:
		return m.toolsView()
	case scrCreds:
		return m.credsView()
	}
	switch m.tab {
	case tabAccounts:
		return m.accountsView()
	case tabStatus:
		return m.statusView()
	}
	return m.sessionsView()
}

func (m *Model) header() string {
	parts := []string{stBold.Render("copysse")}
	for i, n := range tabNames {
		if m.screen == scrMain && tab(i) == m.tab {
			parts = append(parts, stTabOn.Render("["+n+"]"))
		} else {
			parts = append(parts, " "+n+" ")
		}
	}
	if n, ok := screenNames[m.screen]; ok {
		parts = append(parts, stTabOn.Render(n))
	}
	left := strings.Join(parts, " ")
	right := san(string(m.tool)) + " · cuenta: " + san(m.accountName())
	if m.loading() && !m.noAnim {
		right = m.spin.View() + " " + right
	}
	gap := m.w - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		return left + " " + right
	}
	return left + strings.Repeat(" ", gap) + right
}

// frame encaja contenido desplazable y unas líneas fijas abajo en el alto
// del cuerpo. Devuelve el desplazamiento corregido.
func frame(lines []string, offset int, bottom []string, height int) ([]string, int) {
	room := max(height-len(bottom), 1)
	offset = min(offset, max(len(lines)-room, 0))
	offset = max(offset, 0)
	end := min(offset+room, len(lines))
	out := append([]string(nil), lines[offset:end]...)
	if offset > 0 && len(out) > 0 {
		out[0] = stDim.Render("  ↑ (más arriba)")
	}
	if end < len(lines) && len(out) > 0 {
		out[len(out)-1] = stDim.Render("  ↓ (más abajo: ↑/↓ para desplazar)")
	}
	for len(out) < room {
		out = append(out, "")
	}
	return append(out, bottom...), offset
}

// pane es lo que dibuja una pantalla de asistente: contenido desplazable,
// líneas fijas abajo (campo o confirmación) y la línea de ayuda.
type pane struct {
	lines, bottom []string
	help          string
}

func (p *pane) add(l ...string)       { p.lines = append(p.lines, l...) }
func (p *pane) addBottom(l ...string) { p.bottom = append(p.bottom, l...) }

// framed encaja el pane en el cuerpo y guarda el desplazamiento corregido.
func (m *Model) framed(p *pane, scroll *int) ([]string, string) {
	out, off := frame(p.lines, *scroll, p.bottom, m.bodyHeight())
	*scroll = off
	return out, p.help
}

// styled aplica un estilo a cada línea.
func styled(st lipgloss.Style, lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = st.Render(l)
	}
	return out
}

// presented ajusta al ancho w las líneas de internal/present (ya saneadas) y
// les da color según su tipo (present.Kind).
func presented(lines present.Lines, w int) []string {
	var out []string
	for _, l := range lines {
		st := kindStyle(l.Kind)
		for _, part := range wrapKeep(l.Text, w) {
			out = append(out, st.Render(part))
		}
	}
	return out
}

func kindStyle(k present.Kind) lipgloss.Style {
	switch k {
	case present.KindError:
		return stErr
	case present.KindDanger:
		return stAlert
	case present.KindWarn:
		return stWarn
	case present.KindOK:
		return stOK
	}
	return lipgloss.NewStyle()
}

// waiting es la línea de "espera" con spinner.
func (m *Model) waiting(msg string) string {
	return "  " + m.spin.View() + " " + msg
}

// confirmBottom dibuja la pregunta pendiente de la app (con present) y cómo
// contestarla: s sigue, n vuelve. Enter no contesta.
func (m *Model) confirmBottom(p *pane, c *domain.Confirmation) {
	p.addBottom("")
	if c == nil {
		p.addBottom(m.waiting("Un momento…"))
		return
	}
	for _, l := range wrap(present.Confirmation(*c), m.w-2) {
		p.addBottom(stAlert.Render(" " + l + " "))
	}
	p.addBottom(stBold.Render("Pulsa s para sí, n para volver."))
}
