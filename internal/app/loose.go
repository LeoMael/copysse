package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// LooseDeps son las dependencias de Loose. Skills, opcional, permite subir y
// bajar extensiones.
type LooseDeps struct {
	Hub    *Hub
	Skills *Skills
}

// Loose sube, baja, lista y borra cosas sueltas: fuera de un workspace, cada una
// con su frase o sin cifrar (docs/DISENO_v0.5.0.md §6.1). Las cuentas llevan
// siempre frase. El índice va sin cifrar y nada lo autentica. Se construye con
// NewLoose.
type Loose struct{ d LooseDeps }

// NewLoose valida las dependencias.
func NewLoose(d LooseDeps) (*Loose, error) {
	if err := requireDeps("Loose", has("Hub", d.Hub != nil)); err != nil {
		return nil, err
	}
	return &Loose{d: d}, nil
}

// looseView es lo suelto de un servidor, leído.
type looseView struct {
	srv   domain.Server
	rev   int
	index *domain.LooseIndex
}

func (l *Loose) open(ctx context.Context, server string) (*looseView, error) {
	srv, err := resolveFor(ctx, l.d.Hub.d.Servers, server, "")
	if err != nil {
		return nil, err
	}
	lv := &looseView{srv: srv}
	return lv, l.reload(ctx, lv)
}

// reload lee el índice. Que no haya nada suelto es lo normal.
func (l *Loose) reload(ctx context.Context, lv *looseView) error {
	head, data, err := l.d.Hub.d.Reader.Head(ctx, lv.srv, domain.LooseSpace)
	if err != nil && !errors.Is(err, ErrHubMissing) {
		return err
	}
	lv.rev, lv.index = head.Rev, &domain.LooseIndex{Format: domain.LooseIndexFormat, Space: domain.LooseSpace}
	if head.Rev > 0 {
		if err := json.Unmarshal(data, lv.index); err != nil {
			return integrityError("la lista de lo suelto del servidor no es válida")
		}
		if lv.index.Format != domain.LooseIndexFormat {
			return integrityError("la lista de lo suelto es de otra versión de copysse (%d)", lv.index.Format)
		}
	}
	items := map[string]*domain.LooseItem{}
	for id, x := range lv.index.Items { // lo que no tiene la forma que debe no existe
		if x.Valid(id) && !x.Expired(l.d.Hub.now()) {
			items[id] = x
		}
	}
	lv.index.Items = items
	return nil
}

// commit aplica change sobre una copia del índice y confirma; si otro equipo
// escribió a la vez, relee y repite. done dice, mirando el índice, si ya está
// hecho cuando se pierde la respuesta.
func (l *Loose) commit(ctx context.Context, lv *looseView, change func(*domain.LooseIndex) (HubCommit, error),
	done func(*domain.LooseIndex) bool) error {
	for try := 1; ; try++ {
		next := *lv.index
		next.Items = map[string]*domain.LooseItem{}
		for id, x := range lv.index.Items {
			next.Items[id] = x
		}
		cm, err := change(&next)
		if err != nil {
			return err
		}
		err = l.write(ctx, lv, &next, cm)
		if err == nil || ctx.Err() != nil {
			return err
		}
		stale := errors.Is(err, ErrHubStale)
		if !stale && surelyNotCommitted(err) {
			return err
		}
		if rerr := l.reload(ctx, lv); rerr != nil {
			return errors.Join(err, rerr)
		}
		if !stale { // se perdió la respuesta
			if done(lv.index) {
				return nil
			}
			return err
		}
		if try == maxCommitTries {
			return fmt.Errorf("%w: el servidor cambió %d veces mientras tanto", ErrHubLocked, try)
		}
	}
}

func (l *Loose) write(ctx context.Context, lv *looseView, next *domain.LooseIndex, cm HubCommit) error {
	h := l.d.Hub
	next.Rev = lv.rev + 1
	data, err := json.Marshal(next)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	cm.BaseRev, cm.Index, cm.IndexSHA, cm.PlainIndex = lv.rev, data, hex.EncodeToString(sum[:]), true
	cm.Drop = append(cm.Drop, l.orphans(ctx, lv, next, cm.Drop)...)
	rev, err := h.d.Writer.Commit(ctx, lv.srv, domain.LooseSpace, cm)
	if err != nil {
		return err
	}
	lv.rev, lv.index = rev, next
	return nil
}

// orphans son los objetos que ningún índice nombra, subidos hace más de
// orphanAge (como Hub.orphans).
func (l *Loose) orphans(ctx context.Context, lv *looseView, next *domain.LooseIndex, drop []string) []string {
	if lv.rev == 0 {
		return nil
	}
	list, err := l.d.Hub.d.Reader.ListObjects(ctx, lv.srv, domain.LooseSpace)
	if err != nil {
		return nil
	}
	keep := map[string]bool{}
	for _, x := range next.Items {
		keep["objects/"+x.Object] = true
	}
	var out []string
	for _, o := range list {
		name := "objects/" + o.Name + ".age"
		if o.Plain {
			name = "objects/" + o.Name + BundleExt
		}
		if !keep[name] && !o.Uploaded.IsZero() && l.d.Hub.now().Sub(o.Uploaded) > orphanAge && !slices.Contains(drop, name) &&
			len(out) < maxOrphans {
			out = append(out, name)
		}
	}
	return out
}

// find es lo suelto que se llama id.
func (lv *looseView) find(id string) (*domain.LooseItem, error) {
	if x := lv.index.Items[id]; x != nil {
		return x, nil
	}
	return nil, usageHint(fmt.Sprintf("no hay nada suelto con el id %s en %s", text.Trunc(text.Sanitize(id), 40), lv.srv.Name),
		" (míralo con «copysse loose ls»)", StepServers)
}

// LooseListResult es `loose ls`.
type LooseListResult struct {
	Server string
	Rev    int
	Items  []domain.LooseItem // la más nueva primero; los textos no son confiables
}

// List dice qué hay suelto en un servidor. De lo que lleva frase solo se sabe
// su nombre, su tipo, su fecha y su tamaño.
func (l *Loose) List(ctx context.Context, server string) (*LooseListResult, error) {
	lv, err := l.open(ctx, server)
	if err != nil {
		return nil, err
	}
	out := &LooseListResult{Server: lv.srv.Name, Rev: lv.rev}
	for _, x := range lv.index.Sorted() {
		out.Items = append(out.Items, *x)
	}
	return out, nil
}

// LooseRemoveRequest es `loose rm`.
type LooseRemoveRequest struct {
	Server string
	IDs    []string
	DryRun bool
}

// LooseRemovePreview es lo que se va a borrar.
type LooseRemovePreview struct {
	Server domain.Server
	Items  []domain.LooseItem
	Freed  int64
	DryRun bool
}

func (*LooseRemovePreview) isPreview() {}

// LooseRemoveResult es el resultado de Remove.
type LooseRemoveResult struct {
	Server  string
	Removed []string
	Freed   int64
	DryRun  bool
	Preview *LooseRemovePreview
}

// Remove borra cosas sueltas del servidor (peligro: loose_rm). Lo que ya se
// bajó en cualquier equipo se queda como está.
func (l *Loose) Remove(ctx context.Context, req LooseRemoveRequest, c Confirmer) (*LooseRemoveResult, error) {
	if len(req.IDs) == 0 {
		return nil, usageError("elige al menos una")
	}
	lv, err := l.open(ctx, req.Server)
	if err != nil {
		return nil, err
	}
	pv := &LooseRemovePreview{Server: lv.srv, DryRun: req.DryRun}
	res := &LooseRemoveResult{Server: lv.srv.Name, DryRun: req.DryRun, Preview: pv}
	for _, id := range req.IDs {
		x, err := lv.find(id)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(res.Removed, id) {
			res.Removed = append(res.Removed, id)
			pv.Items = append(pv.Items, *x)
			pv.Freed += x.Size
		}
	}
	res.Freed = pv.Freed
	if req.DryRun {
		return res, review(ctx, c, pv)
	}
	n := len(pv.Items)
	ask := domain.Confirmation{ID: domain.ConfirmLooseRm, Danger: true, Text: fmt.Sprintf("Se %s de %s, para todos tus equipos, %s. "+
		"No se puede deshacer. Lo de este equipo no se toca. ¿Borrar?", text.Plural(n, "borra", "borran"), lv.srv.Name,
		text.Pluralf(n, "%d cosa suelta", "%d cosas sueltas"))}
	if err := gateAsk(ctx, c, pv, ask); err != nil {
		return nil, err
	}
	return res, l.drop(ctx, lv, res.Removed)
}

// drop publica el índice sin ids y borra lo que nombraban.
func (l *Loose) drop(ctx context.Context, lv *looseView, ids []string) error {
	return l.commit(ctx, lv, func(next *domain.LooseIndex) (HubCommit, error) {
		var cm HubCommit
		for _, id := range ids {
			x := next.Items[id]
			if x == nil {
				continue // otro equipo ya la borró
			}
			delete(next.Items, id)
			cm.Drop = append(cm.Drop, looseFiles(x)...)
		}
		return cm, nil
	}, func(idx *domain.LooseIndex) bool {
		return !slices.ContainsFunc(ids, func(id string) bool { return idx.Items[id] != nil })
	})
}

// looseFiles son los archivos de x en el servidor.
func looseFiles(x *domain.LooseItem) []string {
	if x.Kind == domain.LooseAccount {
		return deliveryObjects(domain.HubDelivery{Object: x.Object})
	}
	return []string{"objects/" + x.Object}
}
