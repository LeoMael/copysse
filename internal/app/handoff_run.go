package app

import (
	"context"
	"fmt"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// LocalWork son las carpetas de trabajo de este equipo (infra/handoff): donde
// vuelve lo que se usó en el servidor sin proyecto.
type LocalWork interface {
	// WorkDir es dónde está (o estaría), sin crear nada.
	WorkDir(work string) (string, error)
	WorkExists(work string) bool
	EnsureWork(work string) error
}

// ServerRunDeps son las dependencias de ServerRuns; todas obligatorias.
type ServerRunDeps struct {
	Handoff *Handoff
	Content *ServerContent
	Loose   *Loose
	Work    LocalWork
}

// ServerRuns arranca en el servidor una conversación ya guardada (`copysse
// server run`, docs/DISENO_v0.5.0.md). Este equipo la baja y la abre: el
// servidor sigue sin la llave del workspace. Desde ahí es un traspaso como los
// demás. Se construye con NewServerRuns.
type ServerRuns struct{ d ServerRunDeps }

// NewServerRuns valida las dependencias.
func NewServerRuns(d ServerRunDeps) (*ServerRuns, error) {
	err := requireDeps("ServerRuns", has("Handoff", d.Handoff != nil), has("Content", d.Content != nil),
		has("Loose", d.Loose != nil), has("Work", d.Work != nil))
	if err != nil {
		return nil, err
	}
	return &ServerRuns{d: d}, nil
}

// ServerRunRequest es `copysse server run ID[@N]`.
type ServerRunRequest struct {
	Server string
	Space  string // workspace ("" = en el que esté)
	// Ref es la conversación, como en ServerChatShowRequest, o algo suelto (l-…).
	Ref string
	// Local es la cuenta de aquí a la que volverá (y su herramienta, si se dice).
	Local Target
	// ProjectDir es la carpeta del proyecto que se lleva; con NoProject no se
	// lleva ninguno.
	ProjectDir     string
	NoProject      bool
	RemoteAccount  string
	Auth           string // auto | none | login | token
	Replace        bool
	DryRun         bool
	InstallCopysse bool
}

// storedRun es la conversación guardada, ya bajada y abierta.
type storedRun struct {
	pkg       string // su paquete, en claro, en una carpeta temporal
	session   domain.Session
	tool      domain.ToolID
	project   domain.HubProject
	origin    *domain.HandoffOrigin // nil: algo suelto
	warnings  []domain.Warning
	noProject bool
	// makeRoot crea aquí la carpeta de trabajo (sin proyecto), ya confirmado.
	makeRoot func() error
	// head y base dicen si lo que hay aquí es lo mismo o algo anterior
	// (chatBase); head es nil si no se llevó la última versión.
	head *domain.HubChatRev
	base *domain.SyncBase
	// local es la de este equipo (nil si no está).
	local *localChat
}

// Run arranca la conversación en el servidor.
func (r *ServerRuns) Run(ctx context.Context, req ServerRunRequest, c Confirmer) (_ *HandoffResult, err error) {
	h := r.d.Handoff
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	if req.NoProject && req.ProjectDir != "" {
		return nil, usageHint("elige una carpeta de proyecto o ninguna, no las dos cosas", " (--project y --no-project no van juntos)")
	}
	srv, err := h.server(ctx, req.Server)
	if err != nil {
		return nil, err
	}
	dir, done, err := h.d.Hub.scratch()
	if err != nil {
		return nil, err
	}
	defer done(&err)
	st, err := r.fetch(ctx, srv, req, dir)
	if err != nil {
		return nil, err
	}
	pl, err := r.plan(ctx, srv, req, st)
	if err != nil {
		return nil, err
	}
	return h.launch(ctx, pl, HandoffRequest{Server: srv.Name, RemoteAccount: req.RemoteAccount, Auth: req.Auth,
		Replace: req.Replace, DryRun: req.DryRun, InstallCopysse: req.InstallCopysse}, c)
}

// fetch baja la conversación a dir, la abre y comprueba lo que trae.
func (r *ServerRuns) fetch(ctx context.Context, srv domain.Server, req ServerRunRequest, dir string) (*storedRun, error) {
	get := r.fetchStored
	if domain.ValidLooseID(req.Ref) {
		get = r.fetchLoose
	}
	st, err := get(ctx, srv, req, dir)
	if err != nil {
		return nil, err
	}
	b, err := r.d.Content.bundles(dir).Extract(ctx, st.pkg)
	if err != nil {
		return nil, fmt.Errorf("abrir la conversación guardada: %w", err)
	}
	m := b.Manifest()
	if err := b.Close(); err != nil {
		return nil, err
	}
	if !st.onlyIt(m) {
		return nil, integrityError("lo que hay guardado no es solo esa conversación: no lo uso")
	}
	if req.Local.Tool != "" && req.Local.Tool != m.Tool {
		return nil, usageError("la conversación es de %s, no de %s", m.Tool, req.Local.Tool)
	}
	old := st.session
	st.tool, st.session = m.Tool, m.Sessions[0]
	if old.Title != "" {
		st.session.Title = old.Title
	}
	st.session.Size = max(st.session.Size, old.Size)
	if st.origin == nil {
		st.project = hubProject(m.Project)
	}
	st.session.Tool, st.session.Running = m.Tool, false
	return st, nil
}

// onlyIt dice si el paquete trae una conversación y solo una, la que se pidió (de
// algo suelto no se sabe antes de abrirlo).
func (st *storedRun) onlyIt(m Manifest) bool {
	if m.IsExtensions() || len(m.Sessions) != 1 {
		return false
	}
	return st.session.ID == "" || strings.EqualFold(m.Sessions[0].ID, st.session.ID) && m.Tool == st.tool
}

// fetchStored es la de un workspace, con su versión.
func (r *ServerRuns) fetchStored(ctx context.Context, srv domain.Server, req ServerRunRequest, dir string) (*storedRun, error) {
	ct := r.d.Content
	hit, rev, err := ct.locateRev(ctx, ServerShowRequest{Server: srv.Name, Space: req.Space}, req.Ref)
	if err != nil {
		return nil, err
	}
	key := domain.ChatKey(hit.ch.Tool, hit.ch.ID)
	st := &storedRun{tool: hit.ch.Tool, session: domain.Session{ID: hit.ch.ID, Title: hit.ch.Title, Size: rev.Size}, project: hit.ch.Project,
		origin:   &domain.HandoffOrigin{Server: srv.Name, Space: hit.v.space, Chat: key, Rev: rev.N, Object: rev.Object},
		warnings: plainWarnings(hit.v, 1), base: hit.v.state.Chats[key]}
	if head := hit.ch.Head(); head.N == rev.N {
		st.head = head
	}
	if st.pkg, err = ct.fetchStored(ctx, hit, rev, dir); err != nil {
		return nil, err
	}
	return st, r.d.Handoff.d.Hub.saveState(ctx, hit.v)
}

// fetchLoose es algo suelto, que se abre con su frase si la lleva. No vuelve a
// lo suelto: al traerlo se queda en este equipo.
func (r *ServerRuns) fetchLoose(ctx context.Context, srv domain.Server, req ServerRunRequest, dir string) (*storedRun, error) {
	if req.Space != "" {
		return nil, usageHint("lo suelto no está en ningún workspace", ": quita --space")
	}
	lv, err := r.d.Loose.open(ctx, srv.Name)
	if err != nil {
		return nil, err
	}
	x, err := lv.find(req.Ref)
	if err != nil {
		return nil, err
	}
	if x.Kind != domain.LooseChat {
		return nil, usageError("%s no es una conversación: solo una conversación se puede usar en el servidor", x.ID)
	}
	st := &storedRun{session: domain.Session{Size: x.Size}}
	if x.Mode == domain.LoosePlain {
		st.warnings = []domain.Warning{unverifiedWarning("Lo que se usa")}
	}
	st.pkg, err = r.d.Loose.fetch(ctx, lv, x, dir)
	return st, err
}

// plan es el de un traspaso cuya conversación viene del servidor.
func (r *ServerRuns) plan(ctx context.Context, srv domain.Server, req ServerRunRequest, st *storedRun) (*handoffPlan, error) {
	h := r.d.Handoff
	t, err := lookupTool(h.d.Hub.d.Tools, st.tool)
	if err != nil {
		return nil, err
	}
	if err := h.handoffTool(t); err != nil {
		return nil, err
	}
	acc, err := h.d.Hub.d.Accounts.Resolve(ctx, st.tool, req.Local.Account)
	if err != nil {
		return nil, fmt.Errorf("cuenta de %s: %w", st.tool, err)
	}
	if st.local, err = h.d.Hub.findLocal(ctx, t, acc, st.session.ID); err != nil {
		return nil, err
	}
	if st.local != nil && st.local.session.Running {
		name, _ := Describe(t)
		return nil, fmt.Errorf("%w: cierra %s en este equipo cuando termine su respuesta y vuelve a intentarlo", ErrChatOpen, name)
	}
	pl := &handoffPlan{srv: srv, account: req.RemoteAccount, stored: st, lc: localChat{tool: t, acc: acc, session: st.session}}
	if pl.account == "" {
		pl.account = domain.DefaultAccount
	}
	if req.NoProject {
		err = r.withoutProject(ctx, pl)
	} else {
		err = r.withProject(ctx, pl, req.ProjectDir)
	}
	if st.local != nil {
		pl.lc.session.Cwd = st.local.session.Cwd // vuelve a donde está
	}
	pl.tmux = domain.TmuxName(st.tool, pl.work)
	return pl, err
}

// withProject lleva la foto de dir, que tiene que ser el proyecto de la
// conversación.
func (r *ServerRuns) withProject(ctx context.Context, pl *handoffPlan, dir string) error {
	h, st := r.d.Handoff, pl.stored
	p, root, err := h.projectRoot(ctx, dir)
	if err != nil {
		return err
	}
	here := hubProject(domain.Project{Cwd: root, Root: root, Git: p.Git})
	if !sameProject(st.project, here) {
		return usageHint(fmt.Sprintf("la conversación es del proyecto %s y %s es %s", projectText(st.project), root, projectText(here)),
			": indica su carpeta con --project, o --no-project para usarla sin él", StepPickProject)
	}
	cwd, err := projectDest(root, st.project)
	if err != nil {
		return err
	}
	pl.root, pl.subdir, pl.lc.session.Cwd = root, st.project.Subdir, cwd
	pl.project = here.Name
	pl.work = domain.WorkName(here.Name, domain.ProjectHash(here.Remote, root))
	if pl.facts, err = h.d.Snapshots.Inspect(ctx, root); err != nil {
		return fmt.Errorf("revisar el proyecto: %w", err)
	}
	pl.kind, err = snapshotKind("", pl.facts.Git)
	return err
}

func projectText(p domain.HubProject) string {
	out := text.Sanitize(p.Name)
	if p.Remote != "" {
		out += " (" + text.Sanitize(p.Remote) + ")"
	}
	return out
}

// withoutProject no lleva ningún proyecto: el agente trabaja en una carpeta
// propia, vacía la primera vez, que aquí es ~/copysse-work/<nombre>. Lo que deje
// allí vuelve a ella, y si se usa otra vez, va con ella.
func (r *ServerRuns) withoutProject(ctx context.Context, pl *handoffPlan) (err error) {
	st := pl.stored
	st.noProject = true
	pl.project = st.project.Name
	pl.work = domain.WorkName(pl.project, domain.ProjectHash("", "chat:"+domain.ChatKey(st.tool, st.session.ID)))
	if pl.root, err = r.d.Work.WorkDir(pl.work); err != nil {
		return err
	}
	pl.kind, pl.lc.session.Cwd, pl.facts = domain.SnapshotRsync, pl.root, &domain.ProjectFacts{}
	st.makeRoot = func() error { return r.d.Work.EnsureWork(pl.work) }
	if r.d.Work.WorkExists(pl.work) {
		pl.facts, err = r.d.Handoff.d.Snapshots.Inspect(ctx, pl.root)
	}
	return err
}

// chatBase mide la conversación de este equipo al irse el trabajo: si al volver
// sigue igual, se reemplaza; si no, queda aparte. De una guardada, solo si lo de
// aquí es lo mismo que se lleva o algo anterior; si no, vuelve siempre aparte.
func (h *Handoff) chatBase(pl *handoffPlan) (*LogStat, error) {
	st := pl.stored
	if st == nil {
		return h.d.Hub.stat(pl.lc)
	}
	if st.makeRoot != nil {
		if err := st.makeRoot(); err != nil {
			return nil, fmt.Errorf("crear la carpeta de trabajo de este equipo: %w", err)
		}
	}
	if st.local == nil || st.head == nil {
		return &LogStat{}, nil
	}
	got, err := h.d.Hub.stat(*st.local)
	if err != nil {
		return nil, err
	}
	if s := classify(got, st.base, st.head); s != SyncUpToDate && s != SyncServerNewer {
		return &LogStat{}, nil
	}
	return got, nil
}

// runAsk es la confirmación de usarla en el servidor (normal).
func runAsk(pv *HandoffPreview) domain.Confirmation {
	what, back := "la conversación y el código", "al traerla de vuelta se borra de allí"
	if pv.NoProject {
		what = "la conversación y lo que haga el agente"
	}
	if pv.Origin != nil {
		back = "al traerla de vuelta se guarda en el workspace " + pv.Origin.Space + " y se borra de allí"
	}
	if pv.Auth == domain.HandoffAuthToken {
		what += " y tu llave de acceso"
	}
	return domain.Confirmation{ID: domain.ConfirmServerRun, Text: fmt.Sprintf("¿Usar esta conversación en %s? Mientras "+
		"trabaja, %s estarán en claro en el servidor; %s.", pv.Server.Name, what, back)}
}
