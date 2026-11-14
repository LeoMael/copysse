package ui

import (
	"context"
	"fmt"
	"os"
	"sync"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

type tab int

const (
	tabSessions tab = iota
	tabAccounts
	tabStatus
)

var tabNames = []string{"Sesiones", "Cuentas", "Estado"}

type screen int

const (
	scrMain screen = iota
	scrExport
	scrImport
	scrPicker
	scrTools
	scrCreds
)

// Model es el modelo principal de Bubble Tea.
type Model struct {
	deps   Deps
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup // operaciones en curso (goroutines de startOp)
	noAnim bool           // sin spinner (las pruebas no ejecutan sus ticks)
	plain  bool           // NO_COLOR: la vista sale sin secuencias de escape

	w, h    int
	tab     tab
	screen  screen
	tool    domain.ToolID
	caps    domain.Capabilities
	account string // "" = la principal

	spin     spinner.Model
	spinning bool

	sess   sessionsState
	accs   accountsState
	stat   statusState
	exp    *exportState
	imp    *importState
	picker pickerState
	tools  toolsState
	creds  *credsState

	flash string
}

// newModel crea el modelo (sin arrancar el programa).
func newModel(ctx context.Context, d Deps, o Options) (*Model, error) {
	if o.Tool == "" {
		o.Tool = domain.DefaultTool
	}
	t, ok := d.Tools.Get(o.Tool)
	if !ok {
		return nil, fmt.Errorf("%w: %s", app.ErrUnknownTool, o.Tool)
	}
	ctx, cancel := context.WithCancel(ctx)
	sp := spinner.New()
	sp.Spinner = spinner.Line
	m := &Model{
		deps: d, ctx: ctx, cancel: cancel,
		w: MinWidth, h: MinHeight,
		tool: o.Tool, caps: app.Capabilities(t), account: o.Account,
		spin: sp, plain: os.Getenv("NO_COLOR") != "",
	}
	if m.account == domain.DefaultAccount {
		m.account = ""
	}
	m.sess = newSessionsState(o.Project, o.All)
	return m, nil
}

// shutdown cancela lo pendiente y espera a las operaciones en curso (que
// borran sus carpetas temporales al terminar).
func (m *Model) shutdown() {
	m.cancel()
	m.wg.Wait()
}

// Init carga las sesiones de la cuenta.
func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.reloadSessions(), m.startSpin())
}

func (m *Model) startSpin() tea.Cmd {
	if m.noAnim || m.spinning {
		return nil
	}
	m.spinning = true
	return m.spin.Tick
}

// accountName es el nombre de la cuenta elegida.
func (m *Model) accountName() string {
	if m.account == "" {
		return domain.DefaultAccount
	}
	return m.account
}

// target es la herramienta y la cuenta elegidas.
func (m *Model) target() app.Target { return app.Target{Tool: m.tool, Account: m.account} }

// loading indica si hay algo en curso que merezca spinner.
func (m *Model) loading() bool {
	return m.sess.loading || m.accs.loading || m.stat.loading || m.accs.pending() > 0 ||
		m.exp.working() || m.imp.working() || m.creds.working() || m.picker.loading
}

// busy indica una operación que escribe y no se debe interrumpir.
func (m *Model) busy() bool {
	return (m.exp != nil && m.exp.step == expWriting) || (m.imp != nil && m.imp.step == impApplying) ||
		(m.creds != nil && m.creds.step == credWorking)
}

// Update procesa un mensaje.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, nil
	case spinner.TickMsg:
		if !m.loading() {
			m.spinning = false
			return m, nil
		}
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	case tea.KeyPressMsg:
		return m, m.keyMsg(msg)
	case tea.PasteMsg:
		return m, m.paste(msg)
	case promptMsg:
		return m, m.onPrompt(msg)
	case doneMsg:
		return m, m.onDone(msg)
	}
	return m, m.result(msg)
}

// result recibe la respuesta de una carga en segundo plano.
func (m *Model) result(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case sessionsMsg:
		m.sess.apply(msg)
		if len(msg.warns) > 0 && msg.seq == m.sess.seq {
			m.flash = present.Warnings(msg.warns[:1])[0].Text
		}
	case accountsLoadedMsg, accountStatusMsg, accountCountMsg:
		return m.accs.apply(m, msg)
	case doctorMsg:
		m.stat.apply(msg)
	case pickerMsg:
		m.picker.apply(msg)
	case toolDetectMsg:
		m.tools.apply(msg)
	case credsMsg:
		if m.creds != nil {
			m.creds.apply(msg)
		}
	}
	return nil
}

// onPrompt entrega la pregunta a la pantalla dueña de la operación; si ya no
// hay ninguna (se cerró), contesta "no" para que la operación termine.
func (m *Model) onPrompt(msg promptMsg) tea.Cmd {
	switch {
	case m.exp != nil && m.exp.owns(msg.op):
		return m.exportPrompt(msg)
	case m.imp != nil && m.imp.owns(msg.op):
		return m.importPrompt(msg)
	case m.creds != nil && m.creds.owns(msg.op):
		return m.credsPrompt(msg)
	}
	return msg.op.answer(false)
}

// onDone entrega el resultado; el de una operación abandonada se ignora.
func (m *Model) onDone(msg doneMsg) tea.Cmd {
	switch {
	case m.exp != nil && m.exp.owns(msg.op):
		return m.exportDone(msg)
	case m.imp != nil && m.imp.owns(msg.op):
		return m.importDone(msg)
	case m.creds != nil && m.creds.owns(msg.op):
		return m.credsDone(msg)
	}
	return nil
}
