package app

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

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
	History  bool     // la foto git lleva la historia de la rama (--history)
	Files    []string // --with-file (rutas relativas)
	// Ignored es lo que no viaja: los ignorados y los sin seguimiento que
	// suelen llevar secretos (.env, llaves…), salvo los --with-file; rutas
	// relativas, como mucho 20 (nunca nil).
	Ignored []string
	// SharedUser: el usuario del servidor no es dedicado o no se sabe (aviso
	// y confirmación handoff_shared_user).
	SharedUser bool
	Auth       string // none | token
	Account    string // cuenta del servidor
	Work       string
	Tmux       string
	Checks     []DoctorCheck
	Warnings   []domain.Warning
	// Run: es una conversación guardada en el servidor (server run). Origin es
	// de dónde sale (nil si es algo suelto) y NoProject, que no lleva proyecto:
	// trabaja en una carpeta propia, que aquí es Root.
	Run       bool
	Origin    *domain.HandoffOrigin
	NoProject bool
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
	return h.launch(ctx, pl, req, c)
}

// launch revisa el servidor, enseña el plan, pregunta y lo pasa.
func (h *Handoff) launch(ctx context.Context, pl *handoffPlan, req HandoffRequest, c Confirmer) (*HandoffResult, error) {
	env, err := h.probe(ctx, pl, req, c)
	if err != nil {
		return nil, err
	}
	if err := failed(pl, env); err != nil {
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
	return &HandoffResult{Record: *rec, Attach: h.d.Link.Attach(pl.srv, rec.Tmux), Preview: pv}, nil
}

// failed: alguna comprobación falla para el traspaso (código 6; si solo
// falla que ya está en marcha, el 7). Busy mira todos los fallos.
func failed(pl *handoffPlan, env *handoffEnv) error {
	var cf *CheckFailed
	for _, ch := range env.checks {
		if ch.Level != CheckFail {
			continue
		}
		if cf == nil {
			cf = &CheckFailed{Checks: env.checks, First: ch.Msg, Ignored: pl.ignored()}
		}
		cf.Busy = cf.Busy || ch.Kind == CheckBusy
	}
	if cf == nil {
		return nil
	}
	return cf
}

func (h *Handoff) preview(ctx context.Context, req HandoffRequest, pl *handoffPlan, env *handoffEnv) (*HandoffPreview, error) {
	auth, ws, err := h.authFor(ctx, req.Auth, pl, env.remote)
	if err != nil {
		return nil, err
	}
	pv := &HandoffPreview{Server: pl.srv, Project: pl.project, Root: pl.root, Tool: pl.lc.tool.ID(), Chat: pl.lc.session.ID,
		Title: pl.lc.session.Label(), Snapshot: pl.kind, Changes: pl.facts.Dirty, History: pl.history, Auth: auth,
		Ignored: pl.ignored(), Account: pl.account, Work: pl.work, Tmux: pl.tmux, Checks: env.checks,
		SharedUser: !env.facts.Dedicated, Warnings: append(append(ws, env.copysseWarning()...), sharedWarning(env.facts)...)}
	for _, f := range pl.files {
		pv.Files = append(pv.Files, f.rel)
	}
	if st := pl.stored; st != nil {
		pv.Run, pv.Origin, pv.NoProject = true, st.origin, st.noProject
		pv.Warnings = append(pv.Warnings, st.warnings...)
	}
	return pv, nil
}

// startAsks: pasar el trabajo y, si el usuario del servidor no es dedicado,
// que el agente podrá leer lo suyo (normales); mandar la llave de acceso, los
// --with-file y reemplazar un traspaso que ya está allí son de peligro (-y
// no los acepta: hace falta --accept).
func startAsks(pv *HandoffPreview, files, replace bool) []domain.Confirmation {
	what := []string{"el código", "la conversación"}
	if files {
		what = append(what, text.Pluralf(len(pv.Files), "%d archivo ignorado", "%d archivos ignorados"))
	}
	if pv.Auth == domain.HandoffAuthToken {
		what = append(what, "tu llave de acceso")
	}
	asks := []domain.Confirmation{{ID: domain.ConfirmHandoff, Text: fmt.Sprintf("¿Pasar el trabajo a %s? Mientras dure, "+
		"%s estarán en claro en el servidor; al traerlo de vuelta se borran de allí.", pv.Server.Name, enumerate(what))}}
	if pv.Run {
		asks[0] = runAsk(pv)
	}
	if pv.SharedUser {
		asks = append(asks, sharedAsk(pv))
	}
	if pv.Auth == domain.HandoffAuthToken {
		asks = append(asks, domain.Confirmation{ID: domain.ConfirmHandoffToken, Danger: true, Text: fmt.Sprintf("Va tu "+
			"llave de acceso, que dura un año, para que el agente siga con tu cuenta en %s. Mientras dure, cualquier "+
			"programa que el agente ejecute allí (pruebas, dependencias) puede leerla; al volver se borra. ¿Mandarla?",
			pv.Server.Name)})
	}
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

// enumerate junta items como una enumeración: «a», «a y b», «a, b y c».
func enumerate(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " y " + items[len(items)-1]
}

// send hace la foto y la manda con la conversación; si algo falla, quita la
// referencia de la foto (el servidor limpia lo suyo).
func (h *Handoff) send(ctx context.Context, pl *handoffPlan, env *handoffEnv, auth string, replace bool) (_ *domain.HandoffRecord, err error) {
	id := domain.NewHandoffID(h.now(), h.d.Rand())
	st, err := h.chatBase(pl)
	if err != nil {
		return nil, err
	}
	snap, err := h.d.Snapshots.TakeWith(ctx, pl.root, id, pl.want())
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
	spec.From = h.origin(env)
	got, err := h.d.Link.Accept(ctx, pl.srv, env.bin, spec, parts)
	if err != nil {
		return nil, fmt.Errorf("pasar el trabajo a %s: %w", pl.srv.Name, err)
	}
	rec := h.record(pl, id, *snap, *st, env.bin, auth, got)
	rec.MemorySHA = h.memorySHA(ctx, pl, parts.Chat)
	return &rec, h.d.Records.Save(ctx, rec)
}

// memorySHA es la memoria que se va con la conversación (la base para ver,
// al volver, si cambió). Si no se puede medir, vacía: al volver se
// preguntará por cualquier memoria nueva.
func (h *Handoff) memorySHA(ctx context.Context, pl *handoffPlan, pkg string) string {
	got, err := h.peekChat(ctx, Target{Tool: pl.lc.tool.ID(), Account: pl.lc.acc.Name}, pl.lc.session.Cwd, pkg)
	if err != nil {
		return ""
	}
	return got.memory.sha
}

// want es la foto que se pide: la forma, la historia (--history) y los
// --with-file, que no entran en ella (viajan aparte) y no vuelven.
func (pl *handoffPlan) want() domain.Snapshot {
	w := domain.Snapshot{Kind: pl.kind, History: pl.history}
	for _, f := range pl.files {
		w.WithFiles = append(w.WithFiles, f.rel)
	}
	return w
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
	if pl.stored != nil {
		p.Chat = pl.stored.pkg
	} else if err := h.exportChat(ctx, lc, p.Chat); err != nil {
		return p, err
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

// exportChat deja en dst el paquete de la conversación de aquí.
func (h *Handoff) exportChat(ctx context.Context, lc localChat, dst string) error {
	req := ExportRequest{IDs: []string{lc.session.ID}, ProjectCwd: lc.session.Cwd, WithMemory: true, Output: dst}
	if _, err := h.d.Hub.d.Sessions.ExportSessions(ctx, Target{Tool: lc.tool.ID(), Account: lc.acc.Name}, req, approved{}); err != nil {
		return fmt.Errorf("empaquetar la conversación: %w", err)
	}
	return nil
}

func (h *Handoff) record(pl *handoffPlan, id string, snap domain.Snapshot, st LogStat, bin, auth string, got *HandoffAccepted) domain.HandoffRecord {
	r := domain.HandoffRecord{ID: id, Server: pl.srv.Name, Project: pl.project, Root: pl.root, Cwd: pl.lc.session.Cwd,
		Tool: pl.lc.tool.ID(), Chat: pl.lc.session.ID, Title: pl.lc.session.Label(), Account: pl.lc.acc.Name,
		RemoteAccount: pl.account, Snapshot: snap, ChatSize: st.Size, ChatSHA: st.SHA, Work: pl.work, WorkDir: got.WorkDir,
		Tmux: pl.tmux, Bin: bin, Auth: auth, StartedAt: h.now()}
	for _, f := range pl.files {
		r.Files = append(r.Files, f.rel)
	}
	if pl.stored != nil {
		r.Origin = pl.stored.origin
	}
	return r
}
