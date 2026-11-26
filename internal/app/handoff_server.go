package app

import (
	"context"
	"fmt"
	"io"
	"time"

	"copysse/internal/domain"
)

// HandoffServerDeps son las dependencias del lado del servidor de un
// traspaso; todas obligatorias salvo Clock, Sleep y QuitIdle.
type HandoffServerDeps struct {
	Space     HandoffSpace
	Wire      HandoffWire
	Snapshots WorkSnapshots
	Tmux      Tmux
	Exec      AgentExec
	Runtimes  RuntimeProber
	Sessions  *Sessions
	Auth      *Auth
	Tools     ToolSource
	Accounts  AccountLookup
	Logs      LogStatter
	Version   string
	Clock     func() time.Time
	// Sleep espera entre dos miradas al agente (nil = time.Sleep).
	Sleep func(time.Duration)
	// QuitIdle es cuánto tiene que llevar el agente sin actividad para
	// cerrarlo con --stop (0 = 20 s).
	QuitIdle time.Duration
}

// HandoffServer es el lado del servidor de un traspaso: las órdenes ocultas
// `copysse handoff accept|pack|inspect|state|quit|clean|run`, que llama el
// copysse del otro equipo por ssh. Todo lo que llega se valida otra vez.
type HandoffServer struct{ d HandoffServerDeps }

// NewHandoffServer valida las dependencias.
func NewHandoffServer(d HandoffServerDeps) (*HandoffServer, error) {
	err := requireDeps("HandoffServer", has("Space", d.Space != nil), has("Wire", d.Wire != nil),
		has("Snapshots", d.Snapshots != nil), has("Tmux", d.Tmux != nil), has("Exec", d.Exec != nil),
		has("Runtimes", d.Runtimes != nil), has("Sessions", d.Sessions != nil), has("Auth", d.Auth != nil),
		has("Tools", d.Tools != nil), has("Accounts", d.Accounts != nil), has("Logs", d.Logs != nil))
	if err != nil {
		return nil, err
	}
	return &HandoffServer{d: d}, nil
}

// HandoffInspectRequest es `handoff inspect` (el otro equipo pregunta).
type HandoffInspectRequest struct {
	HubDir   string
	Tool     domain.ToolID
	Account  string
	Work     string
	Tmux     string
	Runtimes []string
}

// Inspect dice lo que el otro equipo necesita saber antes de pasar (§5.4).
func (s *HandoffServer) Inspect(ctx context.Context, req HandoffInspectRequest) (*HandoffFacts, error) {
	if err := validNames(req.Work, req.Tmux, req.Account); err != nil {
		return nil, err
	}
	self, err := s.d.Space.Self()
	if err != nil {
		return nil, err
	}
	pane, err := s.d.Tmux.Pane(ctx, req.Tmux)
	if err != nil {
		return nil, err
	}
	f := &HandoffFacts{Version: s.d.Version, Bin: self, Tmux: pane.Exists, WorkDir: s.d.Space.WorkExists(req.Work),
		Runtimes: s.d.Runtimes.Versions(ctx, req.Runtimes)}
	if list, err := s.d.Auth.Status(ctx, Target{Tool: req.Tool, Account: req.Account}, false); err == nil && len(list) == 1 {
		f.Account = true
		f.LoggedIn = list[0].Err == nil && list[0].Status.Verified && list[0].Status.LoggedIn
	}
	return f, nil
}

func validNames(work, tmux, account string) error {
	for _, err := range []error{domain.ValidWorkName(work), domain.ValidTmuxName(tmux), domain.ValidAccountName(account)} {
		if err != nil {
			return usageError("%v", err)
		}
	}
	return nil
}

// Accept recibe el trabajo por r: lo valida todo, crea la carpeta de
// trabajo con la foto, deja los --with-file (0600) y la llave aparte,
// importa la conversación en la cuenta de aquí y arranca el agente en tmux.
// Si algo falla, no deja nada.
func (s *HandoffServer) Accept(ctx context.Context, hubDir string, r io.Reader) (_ *HandoffAccepted, err error) {
	dir, done, err := s.d.Space.Scratch(hubDir, "accept")
	if err != nil {
		return nil, err
	}
	defer done()
	var spec domain.HandoffSpec
	parts, err := s.d.Wire.Read(r, dir, &spec, AcceptParts)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrIntegrity, err)
	}
	if err := checkAccept(spec, parts); err != nil {
		return nil, err
	}
	t, acc, err := s.toolAccount(ctx, spec.Tool, spec.Account)
	if err != nil {
		return nil, err
	}
	if err := s.makeRoom(ctx, hubDir, spec); err != nil {
		return nil, err
	}
	h := domain.HandoffHere{Spec: spec, StartedAt: clockNow(s.d.Clock).UTC().Truncate(time.Second)}
	defer func() {
		if err != nil {
			s.undo(context.WithoutCancel(ctx), hubDir, h)
		}
	}()
	if err := s.unpack(ctx, hubDir, &h, parts); err != nil {
		return nil, err
	}
	if err := s.importChat(ctx, t, acc, h, parts[PartChat]); err != nil {
		return nil, err
	}
	if err := s.start(ctx, hubDir, h); err != nil {
		return nil, err
	}
	return &HandoffAccepted{WorkDir: h.WorkDir, Cwd: h.Cwd}, nil
}

// checkAccept: la cabecera es válida y llegaron justo las piezas que dice.
func checkAccept(spec domain.HandoffSpec, parts map[string]string) error {
	if err := spec.Validate(); err != nil {
		return fmt.Errorf("%w: %v", ErrIntegrity, err)
	}
	want := 2 + len(spec.Files)
	if spec.Token {
		want++
	}
	if parts[PartSnapshot] == "" || parts[PartChat] == "" || len(parts) != want || spec.Token != (parts[PartToken] != "") {
		return fmt.Errorf("%w: faltan o sobran piezas del traspaso", ErrIntegrity)
	}
	for i := range spec.Files {
		if parts[FilePart(i)] == "" {
			return fmt.Errorf("%w: falta el archivo %s", ErrIntegrity, spec.Files[i])
		}
	}
	return nil
}

// toolAccount es la herramienta y la cuenta de aquí.
func (s *HandoffServer) toolAccount(ctx context.Context, tool domain.ToolID, account string) (Tool, domain.Account, error) {
	t, err := lookupTool(s.d.Tools, tool)
	if err != nil {
		return nil, domain.Account{}, err
	}
	if !hubTool(t) {
		return nil, domain.Account{}, usageError("%s no puede seguir aquí una conversación", tool)
	}
	acc, err := s.d.Accounts.Resolve(ctx, tool, account)
	if err != nil {
		return nil, domain.Account{}, fmt.Errorf("la cuenta %s de este servidor: %w", account, err)
	}
	return t, acc, nil
}

// makeRoom: si ya hay un traspaso de ese proyecto (sesión tmux o carpeta),
// sin Replace es el código 7; con Replace se cierra y se borra entero.
func (s *HandoffServer) makeRoom(ctx context.Context, hubDir string, spec domain.HandoffSpec) error {
	pane, err := s.d.Tmux.Pane(ctx, spec.Tmux)
	if err != nil {
		return err
	}
	if !pane.Exists && !s.d.Space.WorkExists(spec.Work) {
		return nil
	}
	if !spec.Replace {
		return fmt.Errorf("%w: ya hay un traspaso de este proyecto aquí (tráelo de vuelta o usa --replace)", ErrHubLocked)
	}
	list, err := s.d.Space.List(hubDir)
	if err != nil {
		return err
	}
	for _, old := range list {
		if old.Spec.Work == spec.Work {
			if err := s.clean(ctx, hubDir, old, false); err != nil {
				return err
			}
		}
	}
	if err := s.d.Tmux.Kill(ctx, spec.Tmux); err != nil {
		return err
	}
	return s.d.Space.RemoveWork(spec.Work)
}

// unpack crea la carpeta de trabajo, la llena con la foto, deja los
// --with-file y la llave, y guarda el estado.
func (s *HandoffServer) unpack(ctx context.Context, hubDir string, h *domain.HandoffHere, parts map[string]string) error {
	wd, err := s.d.Space.MakeWork(h.Spec.Work, false)
	if err != nil {
		return err
	}
	h.WorkDir = wd
	if h.Base, err = s.d.Snapshots.Unpack(ctx, parts[PartSnapshot], wd, h.Spec); err != nil {
		return err
	}
	for i, rel := range h.Spec.Files {
		if err := s.d.Space.PutFile(wd, rel, parts[FilePart(i)]); err != nil {
			return err
		}
	}
	if h.Cwd, err = s.d.Space.EnsureDir(wd, h.Spec.Subdir); err != nil {
		return err
	}
	if h.Spec.Token {
		if err := s.putToken(hubDir, h, parts[PartToken]); err != nil {
			return err
		}
	}
	return s.d.Space.Save(hubDir, *h)
}

// putToken guarda la llave del traspaso aparte del estado (0600).
func (s *HandoffServer) putToken(hubDir string, h *domain.HandoffHere, part string) error {
	h.Token = true
	return s.d.Space.PutToken(hubDir, h.Spec.ID, part)
}

// importChat instala la conversación en la carpeta de trabajo, con la
// memoria del proyecto (es la misma persona) y reemplazando, con respaldo,
// la de un traspaso anterior.
func (s *HandoffServer) importChat(ctx context.Context, t Tool, acc domain.Account, h domain.HandoffHere, pkg string) error {
	req := ImportRequest{DestCwd: h.Cwd, Force: true, WithMemory: true}
	if _, err := s.d.Sessions.ImportSessions(ctx, pkg, Target{Tool: t.ID(), Account: acc.Name}, req, approved{}); err != nil {
		return fmt.Errorf("instalar la conversación: %w", err)
	}
	return nil
}

// start arranca `copysse handoff run ID` en la sesión tmux, en la carpeta
// de la conversación: nada secreto en la orden ni en el entorno de tmux.
func (s *HandoffServer) start(ctx context.Context, hubDir string, h domain.HandoffHere) error {
	self, err := s.d.Space.Self()
	if err != nil {
		return err
	}
	hub, err := s.d.Space.HubPath(hubDir)
	if err != nil {
		return err
	}
	return s.d.Tmux.Start(ctx, h.Spec.Tmux, h.Cwd, []string{self, "handoff", "run", "--hub-dir", hub, h.Spec.ID})
}

// undo deshace un Accept a medias.
func (s *HandoffServer) undo(ctx context.Context, hubDir string, h domain.HandoffHere) {
	if h.WorkDir == "" {
		_ = s.d.Space.Remove(hubDir, h.Spec.ID)
		return // la carpeta no es de este traspaso: no se toca
	}
	_ = s.clean(ctx, hubDir, h, false)
}
