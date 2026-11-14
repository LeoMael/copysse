package ui

import (
	tea "charm.land/bubbletea/v2"

	"copysse/internal/domain"
)

// importKey reparte las teclas de Importar según el paso.
func (m *Model) importKey(k tea.KeyPressMsg) tea.Cmd {
	switch m.imp.step {
	case impPath:
		return m.importPathKey(k)
	case impReview:
		return m.importReviewKey(k.String())
	case impEditDest:
		return m.importDestKey(k)
	case impConfirm:
		return m.importConfirmKey(k.String())
	case impDone:
		return m.importDoneKey(k.String())
	}
	return nil // impPlanning, impApplying: esperar
}

func (m *Model) importPathKey(k tea.KeyPressMsg) tea.Cmd {
	im := m.imp
	switch k.String() {
	case "esc":
		return m.closeImport()
	case "enter":
		p, err := bundlePath(im.path.Value())
		im.inputErr = err
		if err != nil {
			return nil
		}
		im.bundle = p
		im.path.Blur()
		return m.planImport()
	default:
		im.path, _ = im.path.Update(k)
	}
	return nil
}

// importReviewKey: opciones del resumen. Cada opción vuelve a planificar.
func (m *Model) importReviewKey(key string) tea.Cmd {
	im := m.imp
	toggles := map[string]*bool{"m": &im.withMem, "p": &im.withCk, "w": &im.noRewrite, "f": &im.force}
	if t, ok := toggles[key]; ok {
		*t = !*t
		return m.replanImport()
	}
	switch key {
	case "esc", "q":
		return m.closeImport()
	case "up", "pgup":
		im.scroll--
	case "down", "pgdown":
		im.scroll++
	case "o":
		return m.importOtherBundle()
	case "d":
		m.importEditDest()
	case "enter":
		if im.waitingReview() {
			im.step = impPlanning
			return im.reply(true)
		}
	}
	return nil
}

func (m *Model) importOtherBundle() tea.Cmd {
	im := m.imp
	cmd := im.abandon()
	im.preview, im.err = nil, nil
	im.step = impPath
	im.path.Focus()
	return cmd
}

func (m *Model) importEditDest() {
	im := m.imp
	v := im.destOverride
	if v == "" && im.preview != nil && im.preview.Plan != nil {
		v = im.preview.Plan.Summary.DestCwd
	}
	im.dest.SetValue(v)
	im.dest.CursorEnd()
	im.dest.Focus()
	im.step = impEditDest
}

func (m *Model) importDestKey(k tea.KeyPressMsg) tea.Cmd {
	im := m.imp
	switch k.String() {
	case "esc":
		im.dest.Blur()
		im.step = impReview
	case "enter":
		im.destOverride = absPath(im.dest.Value())
		im.dest.Blur()
		im.step = impReview
		return m.replanImport()
	default:
		im.dest, _ = im.dest.Update(k)
	}
	return nil
}

// importConfirmKey: solo "s" sigue (Enter no confirma). Tras la última
// pregunta (ConfirmApply) se instala y Ctrl-C deja de salir. "n" vuelve al
// resumen con las mismas opciones.
func (m *Model) importConfirmKey(key string) tea.Cmd {
	im := m.imp
	switch {
	case isYes(key):
		im.step = impPlanning
		if c := im.question(); c != nil && c.ID == domain.ConfirmApply {
			im.step = impApplying
		}
		return tea.Batch(im.reply(true), m.startSpin())
	case isNo(key):
		im.step = impPlanning
		return im.restart()
	}
	return nil
}

func (m *Model) importDoneKey(key string) tea.Cmd {
	switch key {
	case "enter", "esc", "q":
		return m.closeImport()
	case "up", "pgup":
		m.imp.scroll--
	case "down", "pgdown":
		m.imp.scroll++
	}
	return nil
}
