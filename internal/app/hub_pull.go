package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// PullRequest es `copysse pull`.
type PullRequest struct {
	Hub        HubTarget
	Local      Target // herramienta ("" = todas) y cuenta local de destino
	IDs        []string
	From       string // autor (nombre o nombre@equipo)
	All        bool   // todos los proyectos (el destino sale de cada paquete)
	ProjectDir string
	Cwd        string // carpeta de destino explícita
	DryRun     bool
	Only       ListOnly // solo para List
}

// PulledChat es un chat instalado aquí.
type PulledChat struct {
	Tool    domain.ToolID
	ID      string
	Title   string
	Account string
	By      domain.Member
	Rev     int
	Resume  []ResumeHint
	// Fork: Resume es la orden de rama nativa, porque la última versión es
	// de otra persona u otro equipo del grupo (§4.2).
	Fork bool
}

// PullResult es el resultado de Pull.
type PullResult struct {
	Server     string
	Space      string
	Plain      bool // el workspace va sin cifrar
	Rev        int
	Installed  []PulledChat
	Forked     []ForkedChat
	LocalNewer []HubChatLine // más nuevas aquí: se suben con push
	Skipped    []HubSkippedChat
	UpToDate   int
	DryRun     bool
	Preview    *HubPullPreview
}

// pullItem es un chat del servidor frente a este equipo.
type pullItem struct {
	chat   *domain.HubChat
	local  *localChat
	status SyncStatus
	dest   string
	skip   string // por qué no se instala ("" = se puede)
}

// work: el chat se instala (o se separa).
func (it pullItem) work() bool { return it.skip == "" && pullWork(it.status) }

// Pull instala los chats de la selección que son nuevos o más nuevos en el
// servidor. Si los dos lados cambiaron, lo local pasa a ser una rama.
func (h *Hub) Pull(ctx context.Context, req PullRequest, c Confirmer) (res *PullResult, err error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	v, err := h.openUsed(ctx, req.Hub)
	if err != nil {
		return nil, err
	}
	items, err := h.pullItems(ctx, v, req)
	if err != nil {
		return nil, err
	}
	pv := pullPreview(v, items, req)
	h.redactLines(v, pv.Chats, pv.LocalNewer)
	for i := range pv.Skipped {
		pv.Skipped[i].Chat.Title = h.shown(v, pv.Skipped[i].Chat.Title)
	}
	pv.Warnings = append(h.experimentalWarnings(chatTools(pv.Chats), "pull"), h.foreignWarning(v, items)...)
	pv.Warnings = append(pv.Warnings, plainWarnings(v, len(pv.Chats))...)
	res = &PullResult{Server: v.srv.Name, Space: v.space, Plain: v.plain, Rev: v.head.Rev, DryRun: req.DryRun, Preview: pv,
		UpToDate: pv.UpToDate, LocalNewer: pv.LocalNewer, Skipped: pv.Skipped}
	if req.DryRun || len(pv.Chats) == 0 {
		return res, review(ctx, c, pv)
	}
	if err := gateAsk(ctx, c, pv, h.pullAsks(v, pv)...); err != nil {
		return nil, err
	}
	dir, done, err := h.scratch()
	if err != nil {
		return nil, err
	}
	defer done(&err)
	return res, gated(c, pv, h.applyPull(ctx, v, req, items, dir, c, res))
}

func (h *Hub) applyPull(ctx context.Context, v *view, req PullRequest, items []pullItem, dir string, c Confirmer, res *PullResult) error {
	var heads []*domain.HubChat
	for _, it := range items {
		if it.work() {
			heads = append(heads, it.chat)
		}
	}
	if err := h.fetchHeads(ctx, v, heads, dir); err != nil {
		return err
	}
	for _, it := range items {
		if err := h.pullOne(ctx, v, req, it, dir, c, res); err != nil {
			_ = h.saveState(ctx, v)
			return err
		}
	}
	return h.saveState(ctx, v)
}

func (h *Hub) pullOne(ctx context.Context, v *view, req PullRequest, it pullItem, dir string, c Confirmer, res *PullResult) error {
	if !it.work() {
		return nil
	}
	if it.status == SyncDiverged {
		_, fk, err := h.resolveDiverged(ctx, v, *it.local, it.chat, dir, c)
		if err != nil {
			return err
		}
		res.Forked = append(res.Forked, fk)
		res.Installed = append(res.Installed, pulled(it.chat, it.local.acc.Name, nil))
		return nil
	}
	spec := installSpec{chat: it.chat, tg: Target{Tool: it.chat.Tool, Account: req.Local.Account}, destCwd: it.dest,
		force: it.status == SyncServerNewer}
	foreign := h.foreign(v, it.chat) // antes de instalar: instalar cambia la base
	ir, err := h.installChat(ctx, v, spec, dir, c)
	if err != nil {
		return err
	}
	p := pulled(it.chat, ir.Preview.Account.Name, ir.Resume)
	p.Title = h.shown(v, p.Title)
	p.Resume, p.Fork = h.continueHints(it.chat, foreign, ir.Preview.Account, ir.Resume)
	res.Installed = append(res.Installed, p)
	return nil
}

func pullWork(st SyncStatus) bool {
	return st == SyncServerOnly || st == SyncServerNewer || st == SyncDiverged
}

func pulled(ch *domain.HubChat, acc string, resume []ResumeHint) PulledChat {
	head := ch.Head()
	return PulledChat{Tool: ch.Tool, ID: ch.ID, Title: ch.Title, Account: acc, By: head.By, Rev: head.N, Resume: resume}
}

// pullItems elige los chats del índice y los compara con este equipo.
func (h *Hub) pullItems(ctx context.Context, v *view, req PullRequest) ([]pullItem, error) {
	pick, root, err := h.pullFilter(ctx, req)
	if err != nil {
		return nil, err
	}
	var out []pullItem
	for _, key := range v.index.SortedKeys() {
		ch := v.index.Chats[key]
		if ch.Head() == nil || !pick(ch) {
			continue
		}
		it, err := h.pullItem(ctx, v, req, ch, root)
		if err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, nil
}

func (h *Hub) pullItem(ctx context.Context, v *view, req PullRequest, ch *domain.HubChat, root string) (pullItem, error) {
	it := pullItem{chat: ch}
	t, err := lookupTool(h.d.Tools, ch.Tool)
	if err != nil || !hubTool(t) {
		// Otro equipo pudo subirla con una herramienta que esta versión no
		// admite: se salta esa y sigue con las demás (B4).
		it.status, it.skip = SyncServerOnly, fmt.Sprintf("es de %s, que este equipo no admite", text.Sanitize(string(ch.Tool)))
		return it, nil
	}
	acc, err := h.d.Accounts.Resolve(ctx, ch.Tool, req.Local.Account)
	if err != nil {
		return it, fmt.Errorf("cuenta de %s: %w", ch.Tool, err)
	}
	if it.local, err = h.findLocal(ctx, t, acc, ch.ID); err != nil {
		return it, err
	}
	var st *LogStat
	if it.local != nil {
		if st, err = h.stat(*it.local); err != nil {
			return it, err
		}
		it.dest = it.local.session.Cwd
	} else {
		it.dest, it.skip = pullDest(req, root, ch)
	}
	it.status = classify(st, v.state.Chats[domain.ChatKey(ch.Tool, ch.ID)], ch.Head())
	return it, nil
}

// pullDest: --cwd; si no, la raíz del proyecto local más la subcarpeta del
// chat; con --all o ids de otro proyecto, "" (la del paquete, confirmada).
// Si la subcarpeta no vale (la escribió otro equipo), solo se salta ese
// chat: devuelve por qué, y cómo bajarlo.
func pullDest(req PullRequest, root string, ch *domain.HubChat) (dest, skip string) {
	if req.Cwd != "" {
		return req.Cwd, ""
	}
	if root == "" {
		return "", ""
	}
	dest, err := projectDest(root, ch.Project)
	if err != nil {
		return "", fmt.Sprintf("trae una subcarpeta que no es válida (%q): bájala con «copysse pull %s --cwd CARPETA»",
			text.Sanitize(ch.Project.Subdir), ch.ID)
	}
	return dest, ""
}

// pullFilter decide qué chats mirar: ids, autor, herramienta y, sin ids ni
// --all, los del proyecto actual (por remoto git o por nombre). Devuelve la
// raíz del proyecto local cuando el destino sale de ella.
func (h *Hub) pullFilter(ctx context.Context, req PullRequest) (func(*domain.HubChat) bool, string, error) {
	ids := map[string]bool{}
	for _, id := range req.IDs {
		ids[id] = true
	}
	var local domain.HubProject
	root := ""
	if len(ids) == 0 && !req.All {
		p, err := h.d.Projects.Project(ctx, projectDir(req.ProjectDir))
		if err != nil {
			return nil, "", err
		}
		local, root = hubProject(domain.Project{Cwd: p.Root, Root: p.Root, Git: p.Git}), p.Root
	}
	pick := func(ch *domain.HubChat) bool {
		switch {
		case req.Local.Tool != "" && ch.Tool != req.Local.Tool:
			return false
		case req.From != "" && !byAuthor(ch, req.From):
			return false
		case len(ids) > 0:
			return ids[ch.ID]
		}
		return req.All || sameProject(ch.Project, local)
	}
	return pick, root, nil
}

func byAuthor(ch *domain.HubChat, from string) bool {
	by := ch.Head().By
	return by.Name == from || by.Label() == from || ch.Author.Name == from
}

func projectDir(dir string) string {
	if dir == "" {
		return "."
	}
	return dir
}

// selection traduce las opciones de push a qué chats locales mirar.
func (h *Hub) selection(ctx context.Context, tg Target, ids []string, all bool, dir string) (chatSelection, error) {
	sel := chatSelection{tg: tg, ids: ids, all: all}
	if len(ids) > 0 || all {
		return sel, nil
	}
	p, err := h.d.Projects.Project(ctx, projectDir(dir))
	if err != nil {
		return sel, err
	}
	sel.cwd = p.Cwd
	return sel, nil
}
