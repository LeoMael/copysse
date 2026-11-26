package app

import (
	"context"
	"fmt"
	"path/filepath"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// HandoffPreview es lo que va a hacer Start (también en el código 3).
type HandoffPreview struct {
	Server   domain.Server
	Project  string
	Root     string
	Tool     domain.ToolID
	Chat     string
	Title    string
	Snapshot string
	Changes  int      // archivos sin commit que viajan
	Files    []string // --with-file (rutas relativas)
	Auth     string   // none | token
	Account  string   // cuenta del servidor
	Work     string
	Tmux     string
	Checks   []DoctorCheck
	Warnings []domain.Warning
}

func (*HandoffPreview) isPreview() {}

// HandoffResult es el resultado de Start.
type HandoffResult struct {
	Record  domain.HandoffRecord
	Attach  []string
	DryRun  bool
	Preview *HandoffPreview
}

// Start pasa el trabajo al servidor (§5.1): con la conversación cerrada
// aquí, revisa el servidor, hace la foto del proyecto (sin tocar el índice
// ni la rama), manda la foto, la conversación, los --with-file y, si va,
// la llave de acceso por la entrada estándar de un solo ssh, y el agente
// sigue allí en tmux. Lo guarda en este equipo para status y back.
func (h *Handoff) Start(ctx context.Context, req HandoffRequest, c Confirmer) (*HandoffResult, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	pl, err := h.plan(ctx, req)
	if err != nil {
		return nil, err
	}
	env, err := h.probe(ctx, pl, req, c)
	if err != nil {
		return nil, err
	}
	if err := failed(env); err != nil {
		return nil, err
	}
	pv, err := h.preview(ctx, req, pl, env)
	if err != nil {
		return nil, err
	}
	if req.DryRun {
		return &HandoffResult{DryRun: true, Preview: pv}, review(ctx, c, pv)
	}
	if err := gateAsk(ctx, c, pv, startAsks(pv, len(pl.files) > 0, env.busy)...); err != nil {
		return nil, err
	}
	rec, err := h.send(ctx, pl, env, pv.Auth, env.busy)
	if err != nil {
		return nil, err
	}
	return &HandoffResult{Record: *rec, Attach: AttachArgv(pl.srv, rec.Tmux), Preview: pv}, nil
}

// failed: una comprobación con fallo para el traspaso (código 6; ya en
// marcha, el 7).
func failed(env *handoffEnv) error {
	for _, ch := range env.checks {
		if ch.Level == CheckFail {
			return &CheckFailed{Checks: env.checks, First: ch.Msg, Busy: ch.Kind == "busy"}
		}
	}
	return nil
}

func (h *Handoff) preview(ctx context.Context, req HandoffRequest, pl *handoffPlan, env *handoffEnv) (*HandoffPreview, error) {
	auth, ws, err := h.authFor(ctx, req.Auth, pl, env.remote)
	if err != nil {
		return nil, err
	}
	pv := &HandoffPreview{Server: pl.srv, Project: pl.project, Root: pl.root, Tool: pl.lc.tool.ID(), Chat: pl.lc.session.ID,
		Title: pl.lc.session.Label(), Snapshot: pl.kind, Changes: pl.facts.Dirty, Auth: auth, Account: pl.account,
		Work: pl.work, Tmux: pl.tmux, Checks: env.checks, Warnings: ws}
	for _, f := range pl.files {
		pv.Files = append(pv.Files, f.rel)
	}
	return pv, nil
}

// startAsks: pasar el trabajo (normal); los --with-file y reemplazar un
// traspaso que ya está allí son de peligro.
func startAsks(pv *HandoffPreview, files, replace bool) []domain.Confirmation {
	token := ""
	if pv.Auth == domain.HandoffAuthToken {
		token = ", y tu llave de acceso"
	}
	asks := []domain.Confirmation{{ID: domain.ConfirmHandoff, Text: fmt.Sprintf("¿Pasar el trabajo a %s? Mientras dure, "+
		"el código, la conversación%s estarán en claro en el servidor; al traerlo de vuelta se borran de allí.",
		pv.Server.Name, token)}}
	if files {
		asks = append(asks, domain.Confirmation{ID: domain.ConfirmWithFile, Danger: true, Text: fmt.Sprintf("Se llevan también "+
			"%s, que suelen tener secretos (claves, contraseñas): quedarán en el servidor (0600) hasta que vuelvas. ¿Seguir?",
			text.Pluralf(len(pv.Files), "%d archivo ignorado", "%d archivos ignorados"))})
	}
	if replace {
		asks = append(asks, domain.Confirmation{ID: domain.ConfirmReplace, Danger: true, Text: "Ya hay un traspaso de este " +
			"proyecto en el servidor: se cierra su agente y se borra su carpeta de trabajo, con lo que no hayas traído " +
			"de vuelta. ¿Reemplazarlo?"})
	}
	return asks
}

// send hace la foto y la manda con la conversación; si algo falla, quita la
// referencia de la foto (el servidor limpia lo suyo).
func (h *Handoff) send(ctx context.Context, pl *handoffPlan, env *handoffEnv, auth string, replace bool) (_ *domain.HandoffRecord, err error) {
	id := domain.NewHandoffID(h.now(), h.d.Rand())
	st, err := h.d.Hub.stat(pl.lc)
	if err != nil {
		return nil, err
	}
	snap, err := h.d.Snapshots.Take(ctx, pl.root, id, pl.kind)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = h.d.Snapshots.Drop(context.WithoutCancel(ctx), pl.root, id)
		}
	}()
	dir, done, err := h.d.Hub.scratch()
	if err != nil {
		return nil, err
	}
	defer done(&err)
	parts, err := h.parts(ctx, pl, id, *snap, auth, dir)
	if err != nil {
		return nil, err
	}
	spec := h.spec(pl, id, *snap, auth == domain.HandoffAuthToken, replace)
	got, err := h.d.Link.Accept(ctx, pl.srv, env.bin, spec, parts)
	if err != nil {
		return nil, fmt.Errorf("pasar el trabajo a %s: %w", pl.srv.Name, err)
	}
	rec := h.record(pl, id, *snap, *st, env.bin, auth, got)
	return &rec, h.d.Records.Save(ctx, rec)
}

func (h *Handoff) spec(pl *handoffPlan, id string, snap domain.Snapshot, token, replace bool) domain.HandoffSpec {
	s := domain.HandoffSpec{Format: domain.HandoffSpecFormat, ID: id, Tool: pl.lc.tool.ID(), Chat: pl.lc.session.ID,
		Account: pl.account, Work: pl.work, Subdir: pl.subdir, Tmux: pl.tmux, Snapshot: snap.Kind, Commit: snap.Commit,
		Token: token, Replace: replace}
	for _, f := range pl.files {
		s.Files = append(s.Files, f.rel)
	}
	return s
}

// parts prepara lo que viaja: la foto, la conversación (con la memoria del
// proyecto: es la misma persona), los --with-file y la llave.
func (h *Handoff) parts(ctx context.Context, pl *handoffPlan, id string, snap domain.Snapshot, auth, dir string) (HandoffParts, error) {
	p := HandoffParts{Snapshot: filepath.Join(dir, PartSnapshot), Chat: filepath.Join(dir, PartChat)}
	if err := h.d.Snapshots.Write(ctx, pl.root, id, snap, p.Snapshot); err != nil {
		return p, err
	}
	lc := pl.lc
	req := ExportRequest{IDs: []string{lc.session.ID}, ProjectCwd: lc.session.Cwd, WithMemory: true, Output: p.Chat}
	if _, err := h.d.Hub.d.Sessions.ExportSessions(ctx, Target{Tool: lc.tool.ID(), Account: lc.acc.Name}, req, approved{}); err != nil {
		return p, fmt.Errorf("empaquetar la conversación: %w", err)
	}
	for _, f := range pl.files {
		p.Files = append(p.Files, f.local)
	}
	if auth == domain.HandoffAuthToken {
		_, pay, _, err := h.d.Hub.d.Auth.payload(ctx, Target{Tool: lc.tool.ID(), Account: lc.acc.Name}, domain.AuthToken)
		if err != nil {
			return p, err
		}
		p.Token = []byte(pay.Data)
	}
	return p, nil
}

func (h *Handoff) record(pl *handoffPlan, id string, snap domain.Snapshot, st LogStat, bin, auth string, got *HandoffAccepted) domain.HandoffRecord {
	r := domain.HandoffRecord{ID: id, Server: pl.srv.Name, Project: pl.project, Root: pl.root, Cwd: pl.lc.session.Cwd,
		Tool: pl.lc.tool.ID(), Chat: pl.lc.session.ID, Title: pl.lc.session.Label(), Account: pl.lc.acc.Name,
		RemoteAccount: pl.account, Snapshot: snap, ChatSize: st.Size, ChatSHA: st.SHA, Work: pl.work, WorkDir: got.WorkDir,
		Tmux: pl.tmux, Bin: bin, Auth: auth, StartedAt: h.now()}
	for _, f := range pl.files {
		r.Files = append(r.Files, f.rel)
	}
	return r
}
