package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"copysse/internal/domain"
)

// maxCommitTries es cuántas veces se reintenta si HEAD cambió (§2.5).
const maxCommitTries = 3

// PushRequest es `copysse push`.
type PushRequest struct {
	Hub        HubTarget
	Local      Target // herramienta ("" = todas las que admiten el servidor) y cuenta
	IDs        []string
	All        bool
	ProjectDir string
	WithMemory bool
	DryRun     bool
}

// PushedChat es una versión subida.
type PushedChat struct {
	Tool  domain.ToolID
	ID    string
	Title string
	Rev   int
	Size  int64
}

// PushResult es el resultado de Push.
type PushResult struct {
	Server    string
	Space     string
	Plain     bool // el workspace va sin cifrar
	Rev       int
	Pushed    []PushedChat
	Forked    []ForkedChat
	Behind    []HubChatLine // más nuevas en el servidor: se bajan con pull
	Unchanged int
	DryRun    bool
	Preview   *HubPushPreview
}

// pushItem es un chat local clasificado.
type pushItem struct {
	lc     localChat
	stat   *LogStat
	chat   *domain.HubChat
	status SyncStatus
	// previewKey es la clave del chat en la vista previa: la suya o, en una
	// rama recién hecha, la del chat del que sale.
	previewKey string
}

// Push sube los chats de la selección que cambiaron desde la última
// sincronización. Si el servidor avanzó a la vez, lo local se guarda como
// rama (nunca se pisa nada) y el id original recibe la versión del servidor.
func (h *Hub) Push(ctx context.Context, req PushRequest, c Confirmer) (res *PushResult, err error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	v, err := h.openUsed(ctx, req.Hub)
	if err != nil {
		return nil, err
	}
	if err := requireConsent(v); err != nil {
		return nil, err
	}
	sel, err := h.selection(ctx, req.Local, req.IDs, req.All, req.ProjectDir)
	if err != nil {
		return nil, err
	}
	chats, err := h.localChats(ctx, sel)
	if err != nil {
		return nil, err
	}
	items, err := h.classifyAll(v, chats)
	if err != nil {
		return nil, err
	}
	pv := h.pushPreview(ctx, v, items, req)
	if err := h.completePush(ctx, v, pv, items); err != nil {
		return nil, err
	}
	pv.Warnings = append(pv.Warnings, h.deviceWarning()...)
	res = &PushResult{Server: v.srv.Name, Space: v.space, Plain: v.plain, Rev: v.head.Rev, DryRun: req.DryRun, Preview: pv,
		Unchanged: pv.Unchanged, Behind: pv.Behind}
	if req.DryRun || len(pv.Chats) == 0 {
		return res, review(ctx, c, pv)
	}
	if err := h.askPlain(ctx, c, v, pv, h.pushAsks(v, pv, len(req.IDs) > 0)); err != nil {
		return nil, err
	}
	dir, done, err := h.scratch()
	if err != nil {
		return nil, err
	}
	defer done(&err)
	return res, gated(c, pv, h.pushLoop(ctx, v, req, chats, dir, c, res))
}

// pushLoop reintenta si HEAD cambió entre leer y confirmar (otro equipo
// subió a la vez): se vuelve a leer y a clasificar.
func (h *Hub) pushLoop(ctx context.Context, v *view, req PushRequest, chats []localChat, dir string, c Confirmer, res *PushResult) error {
	cache := map[string]*preparedRev{}
	for try := 1; ; try++ {
		err := h.pushOnce(ctx, v, req, &chats, dir, c, res, cache)
		if !errors.Is(err, ErrHubStale) {
			return err
		}
		if try == maxCommitTries {
			return fmt.Errorf("%w: el servidor cambió %d veces mientras subías", ErrHubLocked, try)
		}
		before := v.index
		if err := h.reload(ctx, v); err != nil {
			return err
		}
		if err := goneSince(before, v.index, chats); err != nil {
			return err
		}
	}
}

func (h *Hub) pushOnce(ctx context.Context, v *view, req PushRequest, chats *[]localChat, dir string, c Confirmer,
	res *PushResult, cache map[string]*preparedRev) error {
	items, err := h.classifyAll(v, *chats)
	if err != nil {
		return err
	}
	var ups []pushItem
	for _, it := range items {
		switch it.status {
		case SyncDiverged:
			branch, err := h.fork(ctx, v, it, dir, c, res)
			if err != nil {
				return err
			}
			*chats = append(*chats, *branch)
			ups = append(ups, pushItem{lc: *branch, status: SyncLocalOnly, previewKey: it.lc.key()})
		case SyncLocalOnly, SyncLocalNewer:
			ups = append(ups, it)
		}
	}
	res.Unchanged = countStatus(items, SyncUpToDate)
	if len(ups) == 0 {
		return nil
	}
	return h.commitPush(ctx, v, req, ups, dir, res, cache)
}

func (h *Hub) fork(ctx context.Context, v *view, it pushItem, dir string, c Confirmer, res *PushResult) (*localChat, error) {
	if err := h.fetchHeads(ctx, v, []*domain.HubChat{it.chat}, dir); err != nil {
		return nil, err
	}
	branch, fk, err := h.resolveDiverged(ctx, v, it.lc, it.chat, dir, c)
	if err != nil {
		return nil, err
	}
	res.Forked = append(res.Forked, fk)
	return branch, nil
}

// commitPush prepara los objetos, arma el índice siguiente y confirma.
func (h *Hub) commitPush(ctx context.Context, v *view, req PushRequest, ups []pushItem, dir string,
	res *PushResult, cache map[string]*preparedRev) error {
	var preps []*preparedRev
	for _, it := range ups {
		sp := exportSpec{lc: it.lc, withMemory: req.WithMemory, expect: previewSecrets(res.Preview, it)}
		p, err := h.prepare(ctx, v, sp, dir, cache)
		if err != nil {
			return err
		}
		preps = append(preps, p)
	}
	next, objs, err := h.nextIndex(v, preps)
	if err != nil {
		return err
	}
	drop := unreferenced(v.index, next)
	rev, err := h.commit(ctx, v, next, HubCommit{Objects: objs, Drop: append(drop, h.orphans(ctx, v, next, drop)...)})
	if err != nil {
		return err
	}
	res.Rev = rev
	for _, p := range preps {
		n := next.Chats[p.lc.key()].Head().N
		v.state.Chats[p.lc.key()] = &domain.SyncBase{Rev: n, Object: p.object, LogSize: p.stat.Size, LogSHA: p.stat.SHA, Mine: true}
		res.Pushed = append(res.Pushed, PushedChat{Tool: p.lc.tool.ID(), ID: p.lc.session.ID, Title: h.shown(v, p.title), Rev: n,
			Size: p.size})
	}
	return h.saveState(ctx, v)
}

// commit cifra el índice next y lo confirma sobre la revisión leída; si
// sale bien, la vista pasa a ser la nueva.
func (h *Hub) commit(ctx context.Context, v *view, next *domain.HubIndex, cm HubCommit) (int, error) {
	next.Rev = v.head.Rev + 1
	enc, err := h.encode(v, next)
	if err != nil {
		return 0, err
	}
	sum := sha256.Sum256(enc)
	cm.BaseRev, cm.Index, cm.IndexSHA = v.head.Rev, enc, hex.EncodeToString(sum[:])
	if v.plain {
		cm = plainCommit(cm)
	}
	rev, err := h.d.Writer.Commit(ctx, v.srv, v.space, cm)
	if err != nil {
		return 0, h.whyUnreadable(ctx, v, workspaceOfSpace(v.space), err)
	}
	v.head, v.index = domain.HubHead{Rev: rev, SHA: cm.IndexSHA}, next
	return rev, nil
}

// prepare exporta y cifra lc, o reutiliza lo preparado en un intento
// anterior si el registro no cambió.
func (h *Hub) prepare(ctx context.Context, v *view, sp exportSpec, dir string, cache map[string]*preparedRev) (*preparedRev, error) {
	st, err := h.stat(sp.lc)
	if err != nil {
		return nil, err
	}
	if p := cache[sp.lc.key()+st.SHA]; p != nil {
		return p, nil
	}
	p, err := h.exportChat(ctx, v, sp, dir)
	if err != nil {
		return nil, err
	}
	cache[sp.lc.key()+p.stat.SHA] = p
	return p, nil
}

// previewSecrets son los posibles secretos que la vista previa enseñó del
// chat de it (de su chat de origen, si es una rama recién hecha).
func previewSecrets(pv *HubPushPreview, it pushItem) []domain.SecretCount {
	key := it.previewKey
	if key == "" {
		key = it.lc.key()
	}
	if pv == nil {
		return nil
	}
	for _, l := range pv.Chats {
		if domain.ChatKey(l.Tool, l.ID) == key {
			return l.Secrets
		}
	}
	return nil
}

func (h *Hub) classifyAll(v *view, chats []localChat) ([]pushItem, error) {
	out := make([]pushItem, 0, len(chats))
	for _, lc := range chats {
		st, err := h.stat(lc)
		if err != nil {
			return nil, err
		}
		chat := v.index.Chats[lc.key()]
		out = append(out, pushItem{lc: lc, stat: st, chat: chat, status: classify(st, v.state.Chats[lc.key()], chat.Head())})
	}
	return out, nil
}

func countStatus(items []pushItem, st SyncStatus) int {
	n := 0
	for _, it := range items {
		if it.status == st {
			n++
		}
	}
	return n
}
