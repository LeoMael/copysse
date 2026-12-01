package handoff

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/ids"
	"copysse/internal/infra/text"
)

// Topes de lo que se acepta del servidor al mirar sus sesiones.
const (
	maxSessionsReply = 8 << 20
	maxSessions      = 2000
	maxThere         = 200
	maxField         = 300
)

var _ app.RemoteSessions = Link{}

// There son los traspasos y los agentes que hay en el servidor. Lo que no tiene
// la forma esperada se descarta.
func (l Link) There(ctx context.Context, s domain.Server, bin string) (*domain.RemoteThere, error) {
	var got domain.RemoteThere
	if err := l.call(ctx, s, argv(s, bin, "list"), nil, &got); err != nil {
		return nil, oldRemote(err)
	}
	out := &domain.RemoteThere{Truncated: got.Truncated || len(got.Handoffs) > maxThere || len(got.Agents) > maxThere}
	for _, h := range got.Handoffs[:min(len(got.Handoffs), maxThere)] {
		if h.Validate() == nil {
			out.Handoffs = append(out.Handoffs, cleanThere(h))
		}
	}
	for _, p := range got.Agents[:min(len(got.Agents), maxThere)] {
		if p.Tool.Valid() && domain.ValidPID(p.PID) {
			p.Cwd, p.Started = clean(p.Cwd), p.Started.UTC()
			out.Agents = append(out.Agents, p)
		}
	}
	return out, nil
}

func cleanThere(h domain.HandoffThere) domain.HandoffThere {
	h = h.Known()
	h.Chat, h.Account, h.Cwd, h.From, h.LiveErr = clean(h.Chat), clean(h.Account), clean(h.Cwd), clean(h.From), clean(h.LiveErr)
	h.Live.ID = h.ID
	switch h.Live.State {
	case domain.HandoffRunning, domain.HandoffStopped:
	default:
		h.Live.State = domain.HandoffMissing
	}
	h.Live.Changes, h.Live.ChatSize = max(h.Live.Changes, 0), max(h.Live.ChatSize, 0)
	return h
}

// oldRemote: sin la marca, el copysse de allí no conoce la orden.
func oldRemote(err error) error {
	if errors.Is(err, errWire) {
		return app.ErrRemoteOld
	}
	return err
}

// clean sanea y recorta un texto del servidor.
func clean(s string) string { return text.Trunc(text.Sanitize(s), maxField) }

// StopProc pide al copysse del servidor que pare p.
func (l Link) StopProc(ctx context.Context, s domain.Server, bin string, p domain.RemoteProc) error {
	if !p.Tool.Valid() || !domain.ValidPID(p.PID) || p.Started.IsZero() {
		return fmt.Errorf("proceso no válido: %s", p.Ref())
	}
	args := []string{"--tool", string(p.Tool), "--pid", strconv.Itoa(p.PID), "--started", strconv.FormatInt(p.Started.Unix(), 10)}
	return oldRemote(l.call(ctx, s, argv(s, bin, "stop-proc", args...), nil, nil))
}

// sessionsReply es lo que se lee de `session list --json`.
type sessionsReply struct {
	Sessions  []sessionReply `json:"sessions"`
	Processes []procReply    `json:"processes"`
}

type sessionReply struct {
	Tool     string `json:"tool"`
	Account  string `json:"account"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	State    string `json:"state"`
	LastUsed string `json:"last_used"`
	Created  string `json:"created"`
	Size     int64  `json:"size"`
	Messages int    `json:"messages"`
	Project  struct {
		Name string `json:"name"`
		Cwd  string `json:"cwd"`
	} `json:"project"`
	Open *procReply `json:"open"`
}

type procReply struct {
	Tool    string `json:"tool"`
	PID     int    `json:"pid"`
	Cwd     string `json:"cwd"`
	Started string `json:"started"`
}

// Sessions ejecuta en el servidor `copysse session list --all --all-accounts
// [--open] --json`.
func (l Link) Sessions(ctx context.Context, s domain.Server, bin string, all bool) (*domain.RemoteOpen, error) {
	args := []string{"session", "list", "--all", "--all-accounts"}
	if !all {
		args = append(args, "--open")
	}
	var got sessionsReply
	err := l.plain(ctx, s, bin, append(args, "--json"), &got)
	if errors.Is(err, app.ErrUsage) {
		return nil, app.ErrRemoteOld // las opciones son fijas: no las conoce
	}
	if err != nil {
		return nil, err
	}
	out := &domain.RemoteOpen{Truncated: len(got.Sessions) > maxSessions || len(got.Processes) > maxSessions}
	for _, r := range got.Sessions[:min(len(got.Sessions), maxSessions)] {
		if c, ok := r.session(); ok {
			out.Sessions = append(out.Sessions, c)
		}
	}
	for _, r := range got.Processes[:min(len(got.Processes), maxSessions)] {
		if p, ok := r.proc(r.Tool); ok {
			out.Processes = append(out.Processes, p)
		}
	}
	return out, nil
}

// RemoveSession ejecuta en el servidor `copysse session rm`.
func (l Link) RemoveSession(ctx context.Context, s domain.Server, bin string, c domain.RemoteSession) error {
	if !c.Tool.Valid() || !ids.ValidUUID(c.ID) {
		return fmt.Errorf("conversación no válida: %q", c.ID)
	}
	if err := domain.ValidAccountName(c.Account); err != nil {
		return err
	}
	return l.plain(ctx, s, bin, []string{"session", "rm", c.ID, "-t", string(c.Tool), "--account", c.Account, "-y", "--json"}, nil)
}

// plain ejecuta una orden normal del copysse del servidor con --json, sin la
// marca: el sobre es la línea que empieza por {"v":1 (lo demás, un .bashrc
// ruidoso, se descarta).
func (l Link) plain(ctx context.Context, s domain.Server, bin string, args []string, out any) error {
	if bin == "" {
		bin = "copysse"
	}
	var buf bytes.Buffer
	code, err := l.SSH.ExecShared(ctx, s, append([]string{bin}, args...), nil, &limitedWriter{w: &buf, max: maxSessionsReply})
	if err != nil {
		return err
	}
	if code == 127 {
		return remoteMissing(code, nil)
	}
	sc := bufio.NewScanner(&buf)
	sc.Buffer(make([]byte, 0, 64<<10), maxSessionsReply)
	for sc.Scan() {
		if bytes.HasPrefix(sc.Bytes(), []byte(`{"v":1,`)) {
			return decodePlain(sc.Bytes(), out)
		}
	}
	if sc.Err() != nil {
		return fmt.Errorf("%w: respuesta demasiado grande", errWire)
	}
	return app.ErrRemoteOld
}

func decodePlain(line []byte, out any) error {
	var env envelope
	if err := json.Unmarshal(line, &env); err != nil {
		return fmt.Errorf("%w: respuesta del servidor", errWire)
	}
	switch {
	case !env.OK:
		return remoteError(env)
	case out == nil:
		return nil
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		return fmt.Errorf("%w: respuesta del servidor", errWire)
	}
	return nil
}

// session valida y recorta una conversación; false si no vale.
func (r sessionReply) session() (domain.RemoteSession, bool) {
	c := domain.RemoteSession{Tool: domain.ToolID(r.Tool), Account: r.Account, ID: r.ID, Title: clean(r.Title), State: clean(r.State),
		Project: clean(r.Project.Name), Cwd: clean(r.Project.Cwd), LastUsed: when(r.LastUsed), Created: when(r.Created),
		Size: max(r.Size, 0), Messages: max(r.Messages, 0)}
	if !c.Tool.Valid() || !ids.ValidUUID(c.ID) || domain.ValidAccountName(c.Account) != nil {
		return c, false
	}
	if r.Open != nil {
		c.Open = &domain.RemoteProc{Tool: c.Tool, Cwd: clean(r.Open.Cwd)} // sin pid si no se sabe cuál es
		if p, ok := r.Open.proc(r.Tool); ok {
			c.Open = &p
		}
	}
	return c, true
}

func (r procReply) proc(tool string) (domain.RemoteProc, bool) {
	p := domain.RemoteProc{Tool: domain.ToolID(tool), PID: r.PID, Cwd: clean(r.Cwd), Started: when(r.Started)}
	return p, p.Tool.Valid() && domain.ValidPID(p.PID)
}

// when es una fecha del servidor (cero si no vale).
func when(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t.UTC()
}
