package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// accRow es el estado de una cuenta en la pestaña Cuentas. Del token solo se
// sabe si existe (AuthStatus.HasToken): el secreto nunca llega al modelo.
type accRow struct {
	a domain.Account

	authDone bool
	auth     app.AccountAuth

	countDone bool
	sessions  int
	countErr  error
}

type accountsState struct {
	loaded, loading bool
	seq             int
	rows            []accRow
	err             error
	cursor          int
}

type accountsLoadedMsg struct {
	seq  int
	list []domain.Account
	err  error
}

type accountStatusMsg struct {
	seq, idx int
	auth     app.AccountAuth
}

type accountCountMsg struct {
	seq, idx int
	n        int
	err      error
}

func (s *accountsState) pending() int {
	n := 0
	for _, r := range s.rows {
		if !r.authDone || !r.countDone {
			n++
		}
	}
	return n
}

// load lee las cuentas de la herramienta (como `account list`).
func (s *accountsState) load(m *Model) tea.Cmd {
	s.seq++
	s.loading = true
	seq, ctx, svc, tool := s.seq, m.ctx, m.deps.Accounts, m.tool
	return func() tea.Msg {
		l, err := svc.ListAccounts(ctx, tool)
		return accountsLoadedMsg{seq: seq, list: l, err: err}
	}
}

// reset olvida las cuentas (al cambiar de herramienta).
func (s *accountsState) reset() {
	s.seq++
	*s = accountsState{seq: s.seq}
}

func (s *accountsState) apply(m *Model, msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case accountsLoadedMsg:
		if msg.seq != s.seq {
			return nil
		}
		return s.onLoaded(m, msg)
	case accountStatusMsg:
		if msg.seq == s.seq && msg.idx < len(s.rows) {
			r := &s.rows[msg.idx]
			r.authDone, r.auth = true, msg.auth
		}
	case accountCountMsg:
		if msg.seq == s.seq && msg.idx < len(s.rows) {
			r := &s.rows[msg.idx]
			r.countDone, r.sessions, r.countErr = true, msg.n, msg.err
		}
	}
	return nil
}

// onLoaded guarda la lista y lanza, por cuenta, el estado de autenticación y
// el recuento de sesiones (cada uno en su goroutine).
func (s *accountsState) onLoaded(m *Model, msg accountsLoadedMsg) tea.Cmd {
	s.loading, s.loaded = false, true
	s.err = msg.err
	s.rows = nil
	cmds := []tea.Cmd{m.startSpin()}
	for i, a := range msg.list {
		r := accRow{a: a, authDone: !m.authOK(), countDone: !m.caps.Sessions}
		s.rows = append(s.rows, r)
		if !r.authDone {
			cmds = append(cmds, m.statusCmd(msg.seq, i, a.Name))
		}
		if !r.countDone {
			cmds = append(cmds, m.countCmd(msg.seq, i, a.Name))
		}
	}
	s.cursor = min(s.cursor, max(0, len(s.rows)-1))
	return tea.Batch(cmds...)
}

// authOK indica si se puede preguntar el estado de autenticación.
func (m *Model) authOK() bool { return m.caps.Auth && m.deps.Auth != nil }

// statusCmd pide el estado de una cuenta (app.Auth.Status, como `auth status`).
func (m *Model) statusCmd(seq, idx int, name string) tea.Cmd {
	ctx, svc, tg := m.ctx, m.deps.Auth, app.Target{Tool: m.tool, Account: name}
	return func() tea.Msg {
		rows, err := svc.Status(ctx, tg, false)
		out := app.AccountAuth{Err: err}
		if err == nil && len(rows) > 0 {
			out = rows[0]
		}
		return accountStatusMsg{seq: seq, idx: idx, auth: out}
	}
}

// countCmd cuenta las sesiones de la cuenta en todos los proyectos.
func (m *Model) countCmd(seq, idx int, name string) tea.Cmd {
	ctx, svc, tg := m.ctx, m.deps.Sessions, app.Target{Tool: m.tool, Account: name}
	return func() tea.Msg {
		l, err := svc.ListSessions(ctx, tg, app.SessionQuery{All: true})
		if err != nil {
			return accountCountMsg{seq: seq, idx: idx, err: err}
		}
		return accountCountMsg{seq: seq, idx: idx, n: len(l.Sessions)}
	}
}

func (m *Model) accountsKey(key string) tea.Cmd {
	s := &m.accs
	switch key {
	case "up", "k", "down", "j":
		s.cursor = moveCursor(s.cursor, len(s.rows), key)
	case "r":
		return tea.Batch(s.load(m), m.startSpin())
	case "enter", "u":
		if s.cursor < len(s.rows) {
			return m.useAccount(s.rows[s.cursor].a.Name)
		}
	case "c":
		if s.cursor < len(s.rows) {
			return m.openCreds(s.rows[s.cursor].a.Name)
		}
	}
	return nil
}

func (r accRow) authText(m *Model) string {
	switch {
	case !m.authOK():
		return "-"
	case !r.authDone:
		return "…"
	}
	return present.AuthLabel(&r.auth.Status, r.auth.Err)
}

func (r accRow) countText(m *Model) string {
	switch {
	case !m.caps.Sessions:
		return "-"
	case !r.countDone:
		return "…"
	case r.countErr != nil:
		return "?"
	}
	return fmt.Sprint(r.sessions)
}
