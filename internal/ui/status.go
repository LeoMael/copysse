package ui

import (
	tea "charm.land/bubbletea/v2"

	"copysse/internal/present"
)

// statusState es la pestaña Estado: las líneas de `copysse doctor`.
type statusState struct {
	loaded, loading bool
	seq             int
	lines           present.Lines
	scroll          int
}

type doctorMsg struct {
	seq   int
	lines present.Lines
}

// load ejecuta Deps.Doctor en segundo plano (equivale a `copysse doctor`).
func (s *statusState) load(m *Model) tea.Cmd {
	s.seq++
	s.loading = true
	seq, ctx, run := s.seq, m.ctx, m.deps.Doctor
	return func() tea.Msg {
		if run == nil {
			return doctorMsg{seq: seq, lines: present.Lines{{Text: "No hay diagnóstico disponible en esta versión."}}}
		}
		return doctorMsg{seq: seq, lines: run(ctx)}
	}
}

func (s *statusState) apply(msg doctorMsg) {
	if msg.seq != s.seq {
		return
	}
	s.loading, s.loaded = false, true
	s.lines = msg.lines
}

func (m *Model) statusKey(key string) tea.Cmd {
	s := &m.stat
	switch key {
	case "up", "k", "pgup":
		s.scroll--
	case "down", "j", "pgdown":
		s.scroll++
	case "r":
		if !s.loading {
			return tea.Batch(s.load(m), m.startSpin())
		}
	}
	return nil
}

func (m *Model) statusView() ([]string, string) {
	s := &m.stat
	help := "↑↓ desplazar · r volver a revisar · tab pestaña · q salir"
	lines := []string{stBold.Render("Estado (copysse doctor)"), ""}
	if !s.loaded {
		lines = append(lines, m.waiting("Revisando herramientas, cuentas, permisos, tokens y el shell…"))
		return lines, help
	}
	lines = append(lines, presented(s.lines, m.w-1)...)
	if s.loading {
		lines = append(lines, "", m.waiting("revisando de nuevo…"))
	}
	out, off := frame(lines, s.scroll, nil, m.bodyHeight())
	s.scroll = off
	return out, help
}
