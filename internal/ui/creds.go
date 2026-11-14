package ui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"copysse/internal/app"
	"copysse/internal/domain"
)

type credStep int

const (
	credList          credStep = iota // lista
	credConfirmSwitch                 // confirmar el cambio (la TUI pregunta)
	credConfirmLogout                 // pregunta de la app (Confirm pendiente)
	credWorking                       // cambiando o cerrando
)

// credsState son las credenciales nativas de una cuenta (CredentialSwitcher):
// se listan, se activa otra (con confirmación) o se cierra una (la app pide
// ConfirmLogoutCred). Nunca llevan el secreto.
type credsState struct {
	task
	account string
	step    credStep
	seq     int
	loading bool
	list    *app.CredentialList
	err     error
	done    string // resultado de la última acción
	cursor  int
	scroll  int
}

type credsMsg struct {
	seq  int
	list *app.CredentialList
	err  error
}

func (c *credsState) working() bool {
	return c != nil && (c.loading || c.step == credWorking)
}

// openCreds abre las credenciales de la cuenta name.
func (m *Model) openCreds(name string) tea.Cmd {
	if !m.caps.Credentials || m.deps.Credentials == nil {
		m.flash = san(string(m.tool)) + " no tiene credenciales nativas que cambiar."
		return nil
	}
	m.creds = &credsState{account: name}
	m.screen = scrCreds
	return m.loadCreds()
}

func (m *Model) loadCreds() tea.Cmd {
	c := m.creds
	c.seq++
	c.loading = true
	seq, ctx, svc, tg := c.seq, m.ctx, m.deps.Credentials, m.credTarget()
	return tea.Batch(func() tea.Msg {
		l, err := svc.List(ctx, tg)
		return credsMsg{seq: seq, list: l, err: err}
	}, m.startSpin())
}

func (m *Model) credTarget() app.Target {
	return app.Target{Tool: m.tool, Account: m.creds.account}
}

func (c *credsState) apply(msg credsMsg) {
	if msg.seq != c.seq {
		return
	}
	c.loading = false
	c.list, c.err = msg.list, msg.err
	c.cursor = moveCursor(c.cursor, len(c.items()), "")
}

func (c *credsState) items() []domain.Credential {
	if c.list == nil {
		return nil
	}
	return c.list.Credentials
}

func (c *credsState) current() *domain.Credential {
	items := c.items()
	if c.cursor < len(items) {
		return &items[c.cursor]
	}
	return nil
}

func (m *Model) closeCreds() tea.Cmd {
	cmd := m.creds.abandon()
	m.creds = nil
	m.goMain()
	return cmd
}

// credsAction lanza el cambio o el cierre de la credencial actual.
func (m *Model) credsAction(logout bool) tea.Cmd {
	c := m.creds
	cur := c.current()
	if cur == nil {
		return nil
	}
	svc, tg, prov, id := m.deps.Credentials, m.credTarget(), cur.Provider, cur.ID
	c.step = credWorking
	c.done, c.err = "", nil
	o, cmd := m.startOp(func(ctx context.Context, o *op) (any, error) {
		if logout {
			return "Sesión cerrada: " + prov + "/" + id, svc.Logout(ctx, tg, prov, id, o)
		}
		return "Activada: " + prov + "/" + id, svc.Switch(ctx, tg, prov, id)
	})
	c.start(o)
	return tea.Batch(cmd, m.startSpin())
}

// credsPrompt recibe la pregunta de la app (cerrar una credencial).
func (m *Model) credsPrompt(msg promptMsg) tea.Cmd {
	c := m.creds
	if msg.confirm == nil { // sin plan que revisar: seguir
		return msg.op.answer(true)
	}
	c.prompt = &msg
	c.step = credConfirmLogout
	return nil
}

// credsDone muestra el resultado y recarga la lista.
func (m *Model) credsDone(msg doneMsg) tea.Cmd {
	c := m.creds
	c.op, c.prompt = nil, nil
	c.step = credList
	switch {
	case canceled(msg.err):
	case msg.err != nil:
		c.err = msg.err
	default:
		c.done, _ = msg.res.(string)
	}
	return m.loadCreds()
}

func (m *Model) credsKey(key string) tea.Cmd {
	c := m.creds
	switch c.step {
	case credConfirmSwitch:
		return m.credsConfirmSwitchKey(key)
	case credConfirmLogout:
		return m.credsConfirmLogoutKey(key)
	case credWorking:
		return nil
	}
	switch key {
	case "esc", "q":
		return m.closeCreds()
	case "up", "k", "down", "j":
		c.cursor = moveCursor(c.cursor, len(c.items()), key)
	case "r":
		return m.loadCreds()
	case "enter", "u":
		if cur := c.current(); cur != nil && !cur.Active {
			c.step = credConfirmSwitch
		}
	case "x":
		return m.credsAction(true)
	}
	return nil
}

// credsConfirmSwitchKey: solo "s" cambia la credencial (Enter no confirma).
func (m *Model) credsConfirmSwitchKey(key string) tea.Cmd {
	switch {
	case isYes(key):
		return m.credsAction(false)
	case isNo(key):
		m.creds.step = credList
	}
	return nil
}

// credsConfirmLogoutKey contesta la ConfirmLogoutCred de la app.
func (m *Model) credsConfirmLogoutKey(key string) tea.Cmd {
	c := m.creds
	switch {
	case isYes(key):
		c.step = credWorking
		return c.reply(true)
	case isNo(key):
		c.step = credWorking
		return c.reply(false)
	}
	return nil
}
