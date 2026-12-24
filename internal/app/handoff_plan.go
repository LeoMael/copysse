package app

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"copysse/internal/domain"
)

// HandoffRequest es `copysse handoff SERVIDOR [ID]`.
type HandoffRequest struct {
	Server     string
	ID         string // conversación ("" = la más reciente del proyecto)
	ProjectDir string
	Local      Target // herramienta y cuenta de aquí
	// RemoteAccount es la cuenta del servidor ("" = la principal).
	RemoteAccount string
	Auth          string // auto | none | token (creds no vale en un traspaso)
	Snapshot      string // "" = git si hay repositorio; si no, rsync
	// History (git): la foto lleva la historia de la rama (--history); sin
	// ella viaja solo el estado de ahora, sin padre.
	History bool
	Files   []string
	Replace bool
	DryRun  bool
	// InstallCopysse sube este copysse al servidor si falta (§5.4).
	InstallCopysse bool
}

// handoffPlan es todo lo resuelto antes de preguntar nada.
type handoffPlan struct {
	srv     domain.Server
	lc      localChat
	project string // nombre (sin rutas)
	root    string
	subdir  string
	kind    string
	history bool // la foto git lleva la historia de la rama
	facts   *domain.ProjectFacts
	files   []withFile
	work    string
	tmux    string
	account string // cuenta del servidor
	// stored, si no es nil, es la conversación guardada de la que sale (server
	// run): no viaja la de este equipo.
	stored *storedRun
}

// withFile es un --with-file: dónde está aquí y dónde irá allí.
type withFile struct{ local, rel string }

// plan resuelve servidor, conversación, proyecto, foto y nombres.
func (h *Handoff) plan(ctx context.Context, req HandoffRequest) (*handoffPlan, error) {
	srv, err := h.server(ctx, req.Server)
	if err != nil {
		return nil, err
	}
	p, root, err := h.projectRoot(ctx, req.ProjectDir)
	if err != nil {
		return nil, err
	}
	lc, err := h.chat(ctx, req, p.Cwd)
	if err != nil {
		return nil, err
	}
	pl := &handoffPlan{srv: srv, lc: *lc, root: root, account: req.RemoteAccount}
	if pl.account == "" {
		pl.account = domain.DefaultAccount
	}
	if err := pl.place(p); err != nil {
		return nil, err
	}
	if pl.facts, err = h.d.Snapshots.Inspect(ctx, root); err != nil {
		return nil, fmt.Errorf("revisar el proyecto: %w", err)
	}
	if pl.kind, err = snapshotKind(req.Snapshot, pl.facts.Git); err != nil {
		return nil, err
	}
	if req.History && pl.kind != domain.SnapshotGit {
		return nil, usageHint("la historia de la rama solo viaja con la foto git", ": --history no va con --snapshot rsync")
	}
	pl.history = req.History
	pl.files, err = withFiles(root, req.Files)
	return pl, err
}

// place calcula la subcarpeta de la conversación y los nombres estables.
func (pl *handoffPlan) place(p domain.Project) error {
	rel, err := filepath.Rel(pl.root, pl.lc.session.Cwd)
	if err != nil || !filepath.IsLocal(rel) && rel != "." {
		return usageHint(fmt.Sprintf("la conversación %s es de %s, fuera del proyecto %s", shortID(pl.lc.session.ID),
			pl.lc.session.Cwd, pl.root), ": indica su carpeta con --project")
	}
	if rel != "." {
		pl.subdir = filepath.ToSlash(rel)
	}
	if err := domain.ValidRelPath(pl.subdir, true); err != nil {
		return usageError("la carpeta de la conversación no se puede llevar: %v", err)
	}
	hp := hubProject(domain.Project{Cwd: pl.root, Root: pl.root, Git: p.Git})
	pl.project = hp.Name
	pl.work = domain.WorkName(hp.Name, domain.ProjectHash(hp.Remote, pl.root))
	pl.tmux = domain.TmuxName(pl.lc.tool.ID(), pl.work)
	return nil
}

func snapshotKind(asked string, git bool) (string, error) {
	switch {
	case asked == "" && git, asked == domain.SnapshotGit && git:
		return domain.SnapshotGit, nil
	case asked == domain.SnapshotGit:
		return "", usageHint("el proyecto no es un repositorio git", ": usa --snapshot rsync")
	case asked == "" || asked == domain.SnapshotRsync:
		return domain.SnapshotRsync, nil
	}
	return "", usageError("--snapshot es git o rsync, no %q", asked)
}

// chat elige la conversación: la del id o la más reciente del proyecto. Una
// abierta ahora se rechaza: solo se pasa en un punto de corte (§5.1).
func (h *Handoff) chat(ctx context.Context, req HandoffRequest, cwd string) (*localChat, error) {
	sel := chatSelection{tg: req.Local, cwd: cwd}
	if req.ID != "" {
		sel = chatSelection{tg: req.Local, ids: []string{req.ID}}
	}
	chats, err := h.d.Hub.localChats(ctx, sel)
	if err != nil {
		return nil, err
	}
	if len(chats) == 0 {
		return nil, usageHint("no hay ninguna conversación"+inProject(req.ID)+" que pasar", " (elige una con su id)", StepPickChat)
	}
	sort.Slice(chats, func(i, j int) bool { return chats[i].session.ModTime.After(chats[j].session.ModTime) })
	lc := chats[0]
	if err := h.handoffTool(lc.tool); err != nil {
		return nil, err
	}
	if lc.session.Running {
		name, _ := Describe(lc.tool)
		return nil, fmt.Errorf("%w: cierra %s en este equipo cuando termine su respuesta y vuelve a intentarlo", ErrChatOpen, name)
	}
	return &lc, nil
}

func inProject(id string) string {
	if id != "" {
		return " con el id " + id
	}
	return " en este proyecto"
}

// withFileFlag es la opción de los archivos extra, para la terminal.
const withFileFlag = " (--with-file)"

// withFiles valida los --with-file: archivos normales dentro del proyecto,
// cada uno con su ruta relativa.
func withFiles(root string, paths []string) ([]withFile, error) {
	if len(paths) > MaxWithFiles {
		return nil, usageHint(fmt.Sprintf("como mucho %d archivos extra", MaxWithFiles), withFileFlag)
	}
	var out []withFile
	for _, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			return nil, err
		}
		rel, err := filepath.Rel(root, abs)
		if err != nil || !filepath.IsLocal(rel) {
			return nil, usageHint(fmt.Sprintf("%s tiene que estar dentro del proyecto %s", p, root), withFileFlag)
		}
		rel = filepath.ToSlash(rel)
		if err := domain.ValidRelPath(rel, false); err != nil || strings.HasPrefix(rel, ".git/") {
			return nil, usageHint(p+" no tiene una ruta válida", withFileFlag)
		}
		out = append(out, withFile{local: abs, rel: rel})
	}
	return out, nil
}
