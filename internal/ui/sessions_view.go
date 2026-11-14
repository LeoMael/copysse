package ui

import (
	"fmt"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
	"copysse/internal/present"
)

const detailLines = 6

func (m *Model) sessionsHelp() string {
	if m.sess.filtering {
		return "escribe para filtrar · enter aceptar · esc borrar filtro"
	}
	h := "↑↓ · espacio marcar · / filtrar · "
	if m.caps.Export {
		h += "e exportar · "
	}
	if m.caps.Import {
		h += "i importar · "
	}
	if m.caps.Accounts {
		h += "c cuenta · "
	}
	return h + "t todos · T herramienta · q salir"
}

func (m *Model) sessionsView() ([]string, string) {
	s := &m.sess
	help := m.sessionsHelp()
	scope := "Proyecto: " + san(s.project)
	if s.all {
		scope = "Todos los proyectos"
	}
	out := []string{stBold.Render(scope) + stDim.Render("   ("+san(string(m.tool))+", cuenta "+san(m.accountName())+")")}
	if empty := m.sessionsEmpty(); empty != nil {
		return append(out, empty...), help
	}
	out = append(out, s.filterLine(), stDim.Render(fmt.Sprintf("    %-16s  %8s  %-9s  %s", "FECHA", "TAMAÑO", "", "TÍTULO / PRIMER MENSAJE")))
	bh := m.bodyHeight()
	out = append(out, m.sessionRows(max(1, bh-len(out)-detailLines-1))...)
	for len(out) < bh-detailLines {
		out = append(out, "")
	}
	out = append(out, stDim.Render(strings.Repeat("·", max(m.w, 0))))
	return append(out, m.sessionDetail(s.current())...), help
}

// sessionsEmpty devuelve el mensaje si no hay lista que mostrar.
func (m *Model) sessionsEmpty() []string {
	s := &m.sess
	switch {
	case !m.caps.Sessions:
		return m.noCatalog()
	case s.loading && len(s.list) == 0:
		return []string{"", m.waiting("Leyendo sesiones…")}
	case s.err != nil:
		return append([]string{""}, errLines("✗ ", s.err, m.w)...)
	case len(s.list) == 0:
		return []string{"", "  No hay sesiones.", "  Pulsa t para ver las de todos los proyectos o i para importar un paquete."}
	}
	return nil
}

// noCatalog explica qué se puede hacer con una herramienta sin catálogo.
func (m *Model) noCatalog() []string {
	out := []string{"", "  " + san(string(m.tool)) + " no permite listar sesiones desde copysse."}
	if m.caps.Import {
		out = append(out, "  Pulsa i para importar un paquete.")
	}
	return append(out, "  Pulsa T para elegir otra herramienta.")
}

func (s *sessionsState) filterLine() string {
	switch {
	case s.filtering || s.filter.Value() != "":
		return "Filtro " + s.filter.View() + stDim.Render(fmt.Sprintf("  (%d de %d)", len(s.visible()), len(s.list)))
	case len(s.marked) > 0:
		return stAccent.Render(text.Pluralf(len(s.marked), "%d marcada para exportar", "%d marcadas para exportar"))
	}
	return ""
}

// sessionRows dibuja como mucho listH filas alrededor del cursor.
func (m *Model) sessionRows(listH int) []string {
	s := &m.sess
	vis := s.visible()
	if s.cursor < s.offset {
		s.offset = s.cursor
	}
	if s.cursor >= s.offset+listH {
		s.offset = s.cursor - listH + 1
	}
	if len(vis) == 0 {
		return []string{"  (ninguna sesión coincide con el filtro)"}
	}
	var out []string
	for i := s.offset; i < len(vis) && i < s.offset+listH; i++ {
		out = append(out, m.sessionRow(vis[i], i == s.cursor))
	}
	return out
}

func sessionMark(x domain.Session) string {
	switch {
	case x.Running:
		return "abierta"
	case x.Archived:
		return "archivada"
	}
	return ""
}

func (m *Model) sessionRow(x domain.Session, cur bool) string {
	prefix, mark := "  ", " "
	if cur {
		prefix = "> "
	}
	if m.sess.marked[x.ID] {
		mark = "*"
	}
	label := present.SessionLabel(x, present.LabelWidth)
	if m.sess.all && x.Cwd != "" {
		label = san(x.Cwd) + "  " + label
	}
	line := pad(fmt.Sprintf("%s%s %-16s  %8s  %-9s  %s", prefix, mark, x.ModTime.Local().Format("2006-01-02 15:04"),
		text.HumanSize(x.Size), sessionMark(x), label), m.w)
	if cur {
		return stSel.Render(line)
	}
	return line
}

func (m *Model) sessionDetail(x *domain.Session) []string {
	if x == nil {
		return nil
	}
	open := "no"
	if x.Running {
		open = "sí (se copia hasta el último mensaje completo)"
	}
	out := []string{
		stBold.Render("ID ") + san(x.ID) + stDim.Render("   abierta: ") + open,
		stBold.Render("cwd ") + present.Dash(x.Cwd),
		stBold.Render("versiones ") + present.Dash(strings.Join(x.Versions, ", ")) + stDim.Render("   tamaño: ") + text.HumanSize(x.Size),
		stBold.Render("primer mensaje ") + san(x.FirstPrompt),
	}
	if m.caps.Export {
		out = append(out, stDim.Render("CLI: copysse session export "+shellArg(x.ID)+m.cliFlags()))
	}
	return out
}
