package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// exportKey reparte las teclas de Exportar según el paso.
func (m *Model) exportKey(k tea.KeyPressMsg) tea.Cmd {
	switch m.exp.step {
	case expOptions:
		return m.exportOptionsKey(k.String())
	case expReview:
		return m.exportReviewKey(k)
	case expConfirm:
		return m.exportConfirmKey(k.String())
	case expDone:
		switch k.String() {
		case "enter", "esc", "q":
			m.sess.marked = map[string]bool{}
			return m.closeExport()
		}
	}
	return nil // expPlanning, expWriting: esperar
}

func (m *Model) exportOptionsKey(key string) tea.Cmd {
	e := m.exp
	switch key {
	case "esc", "q":
		return m.closeExport()
	case "up", "k":
		e.optCur = (e.optCur + 2) % 3
	case "down", "j", "tab":
		e.optCur = (e.optCur + 1) % 3
	case " ", "space", "x":
		e.toggleOption(e.optCur)
	case "m":
		e.toggleOption(0)
	case "p":
		e.toggleOption(1)
	case "enter":
		return m.planExport(e.wantOut, false)
	}
	return nil
}

func (e *exportState) toggleOption(i int) {
	switch i {
	case 0:
		e.withMem = !e.withMem
	case 1:
		e.withCk = !e.withCk
	}
}

// exportReviewKey: el plan está a la vista y el campo de la ruta tiene el
// foco. Enter sigue con esa ruta; si es otra, se vuelve a planificar con ella.
func (m *Model) exportReviewKey(k tea.KeyPressMsg) tea.Cmd {
	e := m.exp
	switch k.String() {
	case "esc":
		e.out.Blur()
		e.step = expOptions
		return e.abandon()
	case "up", "pgup":
		e.scroll--
	case "down", "pgdown":
		e.scroll++
	case "enter":
		return m.exportContinue()
	default:
		e.out, _ = e.out.Update(k)
	}
	return nil
}

func (m *Model) exportContinue() tea.Cmd {
	e := m.exp
	val := strings.TrimSpace(e.out.Value())
	if e.waitingReview() && e.preview != nil && val == e.preview.Output {
		e.out.Blur()
		return e.reply(true)
	}
	out := absPath(val)
	if e.waitingReview() {
		cmd := e.abandon()
		return tea.Batch(cmd, m.planExport(out, true))
	}
	return m.planExport(out, true)
}

// exportConfirmKey: solo "s" sigue (Enter no confirma); "n" vuelve al plan.
func (m *Model) exportConfirmKey(key string) tea.Cmd {
	e := m.exp
	switch {
	case isYes(key):
		if exportFinal(e.question()) {
			e.step = expWriting
		} else {
			e.step = expPlanning
		}
		return tea.Batch(e.reply(true), m.startSpin())
	case isNo(key):
		e.step = expPlanning
		return e.restart()
	}
	return nil
}
