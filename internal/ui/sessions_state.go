package ui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

type sessionsState struct {
	project string // carpeta del proyecto (ruta física)
	all     bool

	loading bool
	seq     int
	list    []domain.Session
	err     error

	filter    textinput.Model
	filtering bool
	cursor    int
	offset    int
	marked    map[string]bool
}

func newTextInput(prompt string) textinput.Model {
	ti := textinput.New()
	ti.Prompt = prompt
	ti.CharLimit = 4096
	// Sin colores propios (los de la terminal) y cursor fijo, sin parpadeo.
	ti.SetStyles(textinput.Styles{Cursor: textinput.CursorStyle{Shape: tea.CursorBlock}})
	return ti
}

func newSessionsState(project string, all bool) sessionsState {
	return sessionsState{
		project: project, all: all,
		filter: newTextInput("/"),
		marked: map[string]bool{},
	}
}

type sessionsMsg struct {
	seq   int
	list  []domain.Session
	warns []domain.Warning // lo que el catálogo omitió (se avisa en la barra)
	err   error
}

// reloadSessions vuelve a listar las sesiones (equivale a `session list`).
func (m *Model) reloadSessions() tea.Cmd {
	s := &m.sess
	s.seq++
	if !m.caps.Sessions {
		s.loading, s.list, s.err = false, nil, nil
		return nil
	}
	s.loading = true
	seq, tg, q := s.seq, m.target(), app.SessionQuery{Cwd: s.project, All: s.all}
	ctx, svc := m.ctx, m.deps.Sessions
	return func() tea.Msg {
		l, err := svc.ListSessions(ctx, tg, q)
		if err != nil {
			return sessionsMsg{seq: seq, err: err}
		}
		return sessionsMsg{seq: seq, list: l.Sessions, warns: l.Warnings}
	}
}

func (s *sessionsState) apply(msg sessionsMsg) {
	if msg.seq != s.seq {
		return // respuesta de una carga anterior
	}
	s.loading = false
	s.list, s.err = msg.list, msg.err
	keep := map[string]bool{}
	for _, x := range s.list {
		if s.marked[x.ID] {
			keep[x.ID] = true
		}
	}
	s.marked = keep
	s.clamp()
}

// reset olvida la lista (al cambiar de herramienta o de cuenta).
func (s *sessionsState) reset() {
	s.marked = map[string]bool{}
	s.cursor, s.offset = 0, 0
	s.list, s.err = nil, nil
}

// visible devuelve las sesiones que pasan el filtro.
func (s *sessionsState) visible() []domain.Session {
	q := strings.ToLower(strings.TrimSpace(s.filter.Value()))
	if q == "" {
		return s.list
	}
	var out []domain.Session
	for _, x := range s.list {
		hay := strings.ToLower(x.ID + " " + x.Title + " " + x.FirstPrompt + " " + x.Cwd)
		if strings.Contains(hay, q) {
			out = append(out, x)
		}
	}
	return out
}

func (s *sessionsState) current() *domain.Session {
	v := s.visible()
	if s.cursor >= 0 && s.cursor < len(v) {
		return &v[s.cursor]
	}
	return nil
}

func (s *sessionsState) clamp() {
	s.cursor = moveCursor(s.cursor, len(s.visible()), "")
}

// cliFlags son las opciones -t y --account de la CLI si no son las de
// por defecto.
func (m *Model) cliFlags() string { return present.CLIFlags(m.tool, m.account) }

// exportProject es la carpeta del proyecto que se exporta: la actual o,
// viendo todos los proyectos, la de la propia sesión.
func (m *Model) exportProject(x domain.Session) string {
	if m.sess.all && x.Cwd != "" {
		return x.Cwd
	}
	return m.sess.project
}

// selectedForExport son las sesiones marcadas o, si no hay, la actual.
func (m *Model) selectedForExport() []domain.Session {
	s := &m.sess
	var out []domain.Session
	for _, x := range s.list {
		if s.marked[x.ID] {
			out = append(out, x)
		}
	}
	if len(out) == 0 {
		if c := s.current(); c != nil {
			out = append(out, *c)
		}
	}
	return out
}

func (m *Model) sessionsKey(k tea.KeyPressMsg) tea.Cmd {
	s := &m.sess
	if s.filtering {
		s.filterKey(k)
		return nil
	}
	switch k.String() {
	case "up", "k", "down", "j", "pgup", "pgdown", "home", "g", "end", "G":
		s.cursor = moveCursor(s.cursor, len(s.visible()), k.String())
	case "/":
		s.filtering = true
		s.filter.Focus()
	case "esc":
		s.filter.SetValue("")
		s.clamp()
	case "t", "a":
		s.all = !s.all
		s.reset()
		return tea.Batch(m.reloadSessions(), m.startSpin())
	case "r":
		return tea.Batch(m.reloadSessions(), m.startSpin())
	case " ", "space":
		s.toggleMark()
	case "c":
		return m.openPicker()
	case "e", "enter":
		return m.openExport()
	}
	return nil
}

// filterKey: mientras se escribe el filtro, las letras van al campo.
func (s *sessionsState) filterKey(k tea.KeyPressMsg) {
	switch k.String() {
	case "esc":
		s.filter.SetValue("")
		s.filter.Blur()
		s.filtering = false
	case "enter":
		s.filter.Blur()
		s.filtering = false
	case "up", "down":
		s.cursor = moveCursor(s.cursor, len(s.visible()), k.String())
	default:
		s.filter, _ = s.filter.Update(k)
		s.cursor, s.offset = 0, 0
	}
	s.clamp()
}

func (s *sessionsState) toggleMark() {
	c := s.current()
	if c == nil {
		return
	}
	if s.marked[c.ID] {
		delete(s.marked, c.ID)
	} else {
		s.marked[c.ID] = true
	}
	s.cursor = moveCursor(s.cursor, len(s.visible()), "down")
}
