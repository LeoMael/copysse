package handoff

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/remote"
	"copysse/internal/infra/text"
)

// Topes de lo que se acepta del servidor.
const (
	maxReply = 1 << 20
	maxBack  = int64(16) << 30
	maxChat  = int64(4) << 30
)

// Shell ejecuta órdenes en el servidor (lo implementa infra/remote, el
// único sitio que lanza ssh): multiplexado, como las del almacén.
type Shell interface {
	ExecShared(ctx context.Context, s domain.Server, argv []string, in io.Reader, out io.Writer) (int, error)
}

// Link es app.HandoffLink: llama al copysse del servidor (`copysse handoff
// …`) con los argumentos validados, los datos solo por stdin y stdout, y
// lo que responde tras la marca.
type Link struct {
	SSH  Shell
	Wire Wire
}

var _ app.HandoffLink = Link{}

// envelope es el sobre --json del copysse del servidor.
type envelope struct {
	V     int             `json:"v"`
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data"`
	Error *struct {
		Code string `json:"code"`
		Text string `json:"text"`
	} `json:"error"`
}

// remoteErrors traduce los códigos del otro copysse (busy, aparte:
// remoteError).
var remoteErrors = map[string]error{
	"usage": app.ErrUsage, "integrity": app.ErrIntegrity,
	"hub_missing": app.ErrHubMissing, "env_incomplete": app.ErrEnvIncomplete,
	"process_changed": app.ErrProcessChanged, "chat_open": app.ErrChatOpen, "chat_handed_off": app.ErrChatHandedOff,
}

// argv es la orden remota: bin handoff OP --hub-dir H ARGS…
func argv(s domain.Server, bin, op string, args ...string) []string {
	if bin == "" {
		bin = "copysse"
	}
	return append([]string{bin, "handoff", op, "--hub-dir", s.Hub()}, args...)
}

// call ejecuta op y decodifica data en out.
func (l Link) call(ctx context.Context, s domain.Server, cmd []string, in io.Reader, out any) error {
	var buf bytes.Buffer
	code, err := l.SSH.ExecShared(ctx, s, cmd, in, &limitedWriter{w: &buf, max: maxReply})
	if err != nil {
		return err
	}
	return decodeReply(bufio.NewReader(&buf), code, out)
}

func decodeReply(br *bufio.Reader, code int, out any) error {
	if err := SkipToMark(br); err != nil {
		return remoteMissing(code, err)
	}
	var env envelope
	if err := json.NewDecoder(br).Decode(&env); err != nil || env.V != 1 {
		return fmt.Errorf("%w: respuesta del servidor", errWire)
	}
	if !env.OK {
		return remoteError(env)
	}
	if out == nil || len(env.Data) == 0 {
		return nil
	}
	return json.Unmarshal(env.Data, out)
}

func remoteError(env envelope) error {
	if env.Error == nil {
		return errors.New("el copysse del servidor falló sin decir por qué")
	}
	msg := text.Trunc(text.Sanitize(env.Error.Text), 400)
	if env.Error.Code == "busy" {
		// El texto del servidor ya dice por qué está ocupado; el de
		// ErrHubLocked (otra subida) se quita también si lo trae un
		// copysse anterior.
		return &app.BusyError{Msg: "en el servidor: " + strings.TrimPrefix(msg, app.ErrHubLocked.Error()+": ")}
	}
	if base, ok := remoteErrors[env.Error.Code]; ok {
		return fmt.Errorf("%w (en el servidor: %s)", base, msg)
	}
	return fmt.Errorf("en el servidor: %s", msg)
}

// remoteMissing: sin marca, el copysse del servidor no está o no es uno
// que sepa pasar el trabajo.
func remoteMissing(code int, err error) error {
	if code == 127 {
		return fmt.Errorf("%w: copysse no está en el servidor (instálalo con «copysse server check --install-copysse»)",
			app.ErrEnvIncomplete)
	}
	return err
}

// Inspect pregunta al servidor lo que §5.4 no ve la sonda del almacén.
func (l Link) Inspect(ctx context.Context, s domain.Server, req app.HandoffInspect) (*app.HandoffFacts, error) {
	for _, n := range req.Runtimes {
		if _, ok := runtimeCmds[n]; !ok {
			return nil, fmt.Errorf("entorno desconocido: %q", n)
		}
	}
	if err := checkNames(req.Work, req.Tmux, req.Account); err != nil {
		return nil, err
	}
	args := []string{"--tool", string(req.Tool), "--account", req.Account, "--work", req.Work, "--tmux", req.Tmux}
	if len(req.Runtimes) > 0 {
		args = append(args, "--runtime", strings.Join(req.Runtimes, ","))
	}
	var f app.HandoffFacts
	if err := l.call(ctx, s, argv(s, req.Bin, "inspect", args...), nil, &f); err != nil {
		return nil, err
	}
	return &f, nil
}

func checkNames(work, tmux, account string) error {
	for _, err := range []error{domain.ValidWorkName(work), domain.ValidTmuxName(tmux), domain.ValidAccountName(account)} {
		if err != nil {
			return err
		}
	}
	return nil
}

// Accept manda la cabecera y las piezas por stdin a `handoff accept`. La
// llave se pone a cero al terminar, cuando ya nadie la lee.
func (l Link) Accept(ctx context.Context, s domain.Server, bin string, spec domain.HandoffSpec, p app.HandoffParts) (*app.HandoffAccepted, error) {
	defer clear(p.Token)
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	parts := []app.WirePart{{Name: partSnapshot, Path: p.Snapshot}, {Name: partChat, Path: p.Chat}}
	for i, f := range p.Files {
		if err := checkWithFile(f); err != nil {
			return nil, err
		}
		parts = append(parts, app.WirePart{Name: filePart(i), Path: f})
	}
	if len(p.Token) > 0 {
		parts = append(parts, app.WirePart{Name: partToken, Data: p.Token})
	}
	var out app.HandoffAccepted
	if err := l.callWriting(ctx, s, argv(s, bin, "accept"), spec, parts, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// callWriting es call con lo que escribe Wire por stdin. No vuelve hasta que
// la gorutina que escribe ha terminado (también si ssh falla antes de
// leerlo todo): solo entonces se puede poner a cero lo que lleva.
func (l Link) callWriting(ctx context.Context, s domain.Server, cmd []string, header any, parts []app.WirePart, out any) error {
	pr, pw := io.Pipe()
	wrote := make(chan struct{})
	go func() {
		defer close(wrote)
		pw.CloseWithError(l.Wire.Write(pw, header, parts))
	}()
	err := l.call(ctx, s, cmd, pr, out)
	_ = pr.CloseWithError(io.ErrClosedPipe)
	<-wrote
	return err
}

// States pregunta por el agente de cada traspaso.
func (l Link) States(ctx context.Context, s domain.Server, bin string, ids []string) ([]domain.HandoffLive, error) {
	for _, id := range ids {
		if err := domain.ValidHandoffID(id); err != nil {
			return nil, err
		}
	}
	var out struct {
		Handoffs []domain.HandoffLive `json:"handoffs"`
	}
	if err := l.call(ctx, s, argv(s, bin, "state", ids...), nil, &out); err != nil {
		return nil, err
	}
	return out.Handoffs, nil
}

// Quit cierra el agente del traspaso id.
func (l Link) Quit(ctx context.Context, s domain.Server, bin, id string) error {
	if err := domain.ValidHandoffID(id); err != nil {
		return err
	}
	return l.call(ctx, s, argv(s, bin, "quit", id), nil, nil)
}

// Clean deja el servidor sin el traspaso id. Con token (--keep-auth), la
// llave va por stdin, nunca en argv, y se pone a cero al terminar.
func (l Link) Clean(ctx context.Context, s domain.Server, bin, id string, token []byte) (*app.HandoffCleaned, error) {
	defer clear(token)
	if err := domain.ValidHandoffID(id); err != nil {
		return nil, err
	}
	args := []string{id}
	var in io.Reader
	if len(token) > 0 {
		args, in = append(args, "--keep-auth"), bytes.NewReader(token)
	}
	var out app.HandoffCleaned
	if err := l.call(ctx, s, argv(s, bin, "clean", args...), in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// noHandoff es un id con buena forma que nunca existe.
const noHandoff = "h-20000101-0000-0000"

// RefusesEmptyToken manda `handoff clean --keep-auth` con la entrada vacía y
// un id que no existe: el código corregido la rechaza como uso incorrecto y el
// anterior la daba por buena.
func (l Link) RefusesEmptyToken(ctx context.Context, s domain.Server, bin string) (bool, error) {
	err := l.call(ctx, s, argv(s, bin, "clean", noHandoff, "--keep-auth"), nil, nil)
	if err == nil || errors.Is(err, app.ErrUsage) {
		return err != nil, nil
	}
	return false, err
}

// Attach es la orden para engancharse a la sesión tmux del agente: ssh con
// el endurecimiento de infra/remote (sin reenvíos), con terminal y sin
// multiplexar (nil si el nombre no es válido).
func (Link) Attach(s domain.Server, tmux string) []string {
	if domain.ValidTmuxName(tmux) != nil {
		return nil
	}
	return remote.AttachArgv(s, []string{"tmux", "-L", domain.TmuxSocket, "attach", "-t", tmux})
}
