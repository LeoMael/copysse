package ui

import (
	"context"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

type expStep int

const (
	expOptions  expStep = iota // memoria / checkpoints
	expPlanning                // ExportSessions planificando
	expReview                  // plan + ruta de salida (Review pendiente)
	expConfirm                 // pregunta de la app (Confirm pendiente)
	expWriting                 // escribiendo el paquete
	expDone
)

// exportState es el asistente de Exportar. La operación es
// app.Sessions.ExportSessions; la TUI contesta su Review y su Confirm.
type exportState struct {
	task
	step    expStep
	ids     []string
	project string
	withMem bool
	withCk  bool
	optCur  int

	preview *app.ExportPreview // último plan recibido
	out     textinput.Model
	wantOut string // salida pedida al replanificar ("" = la de la app)
	autoGo  bool   // al llegar el plan con wantOut, seguir sin otra revisión
	err     error  // error de planificar o de escribir
	result  *app.ExportResult
	scroll  int
}

func (e *exportState) working() bool {
	return e != nil && (e.step == expPlanning || e.step == expWriting)
}

func (m *Model) openExport() tea.Cmd {
	if !m.caps.Export {
		m.flash = san(string(m.tool)) + " no permite exportar sesiones."
		return nil
	}
	sel := m.selectedForExport()
	if len(sel) == 0 {
		m.flash = "No hay ninguna sesión seleccionada."
		return nil
	}
	e := &exportState{project: m.exportProject(sel[0]), out: newTextInput("Archivo: ")}
	for _, x := range sel {
		e.ids = append(e.ids, x.ID)
	}
	m.exp = e
	m.screen = scrExport
	return nil
}

func (m *Model) closeExport() tea.Cmd {
	var cmd tea.Cmd
	if m.exp != nil {
		cmd = m.exp.abandon()
	}
	m.exp = nil
	m.goMain()
	return cmd
}

// planExport lanza ExportSessions con las opciones actuales. Con output, el
// paquete se escribe ahí; con auto, al llegar el plan se pasa directamente a
// la confirmación (el usuario ya lo revisó con otra ruta).
func (m *Model) planExport(output string, auto bool) tea.Cmd {
	e := m.exp
	e.step = expPlanning
	e.preview, e.err, e.result = nil, nil, nil
	e.wantOut, e.autoGo = output, auto && output != ""
	req := app.ExportRequest{
		IDs: append([]string(nil), e.ids...), ProjectCwd: e.project,
		WithMemory: e.withMem, WithCheckpoints: e.withCk, Output: output,
	}
	svc, tg := m.deps.Sessions, m.target()
	o, cmd := m.startOp(func(ctx context.Context, o *op) (any, error) {
		return svc.ExportSessions(ctx, tg, req, o)
	})
	e.start(o)
	return tea.Batch(cmd, m.startSpin())
}

// exportPrompt recibe el plan (Review) o la pregunta final (Confirm).
func (m *Model) exportPrompt(msg promptMsg) tea.Cmd {
	e := m.exp
	e.prompt = &msg
	if msg.confirm != nil {
		e.step = expConfirm
		e.out.Blur()
		return nil
	}
	pv, _ := msg.preview.(*app.ExportPreview)
	e.preview = pv
	e.step = expReview
	e.scroll = 0
	if e.autoGo && pv != nil && pv.Output == e.wantOut {
		e.autoGo = false
		return e.reply(true)
	}
	if pv != nil && (e.wantOut == "" || e.out.Value() == "") {
		e.out.SetValue(pv.Output)
	}
	e.out.Focus()
	return nil
}

// exportDone recibe el resultado. Si el usuario contestó "no", se vuelve a
// planificar para mostrar otra vez el plan.
func (m *Model) exportDone(msg doneMsg) tea.Cmd {
	e := m.exp
	e.prompt = nil
	if e.replan && canceled(msg.err) {
		return m.planExport(e.wantOut, false)
	}
	e.op = nil
	if msg.err != nil {
		e.err = msg.err
		e.step = expReview
		e.out.Focus()
		return nil
	}
	e.result, _ = msg.res.(*app.ExportResult)
	e.step = expDone
	return nil
}

// exportCLI es el comando equivalente.
func (m *Model) exportCLI(out string) string {
	e := m.exp
	return present.SessionExportCLI(m.target(), app.ExportRequest{IDs: e.ids, ProjectCwd: e.project,
		WithMemory: e.withMem, WithCheckpoints: e.withCk, Output: out})
}

// exportFinal indica si la pregunta es la última antes de escribir.
func exportFinal(c *domain.Confirmation) bool { return c != nil && c.ID == domain.ConfirmCreate }
