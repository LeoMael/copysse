package app

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// LoosePushRequest es `push --loose`: conversaciones, cada una por su lado.
type LoosePushRequest struct {
	Server     string
	Local      Target
	IDs        []string
	All        bool
	ProjectDir string
	WithMemory bool
	// Plain las deja sin cifrar (peligro: loose_plain); si no, una frase para
	// todo lo de esta subida.
	Plain bool
	// Label es el nombre que se ve sin la frase (solo con una cosa).
	Label  string
	DryRun bool
}

// LooseExtRequest es `ext push --loose`.
type LooseExtRequest struct {
	ExtPushRequest
	Plain bool
	Label string
}

// LoosePushPreview es lo que se va a subir suelto.
type LoosePushPreview struct {
	Server domain.Server
	Plain  bool
	// Items llevan el título de aquí aunque suban con frase (allí no se verá).
	Items    []domain.LooseItem
	Skipped  []HubExtLine // extensiones que no se pueden subir (Note dice por qué)
	DryRun   bool
	Warnings []domain.Warning
}

func (*LoosePushPreview) isPreview() {}

// LoosePushResult es el resultado de Push, PushExts y PushAccount.
type LoosePushResult struct {
	Server  string
	Items   []domain.LooseItem // tal como quedaron en el servidor
	DryRun  bool
	Preview *LoosePushPreview  // nil en PushAccount
	Account *HubAccountPreview // solo en PushAccount
}

// looseUp es algo que se va a subir: cómo se verá y cómo se escribe su paquete
// en una carpeta.
type looseUp struct {
	item   domain.LooseItem
	bundle func(ctx context.Context, dir string) (string, error)
}

// Push sube conversaciones sueltas.
func (l *Loose) Push(ctx context.Context, req LoosePushRequest, c Confirmer) (*LoosePushResult, error) {
	h := l.d.Hub
	srv, err := resolveFor(ctx, h.d.Servers, req.Server, "")
	if err != nil {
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
	if len(chats) == 0 {
		return nil, usageError("no hay ninguna conversación que subir")
	}
	projects := map[string]domain.HubProject{}
	ups := make([]looseUp, 0, len(chats))
	for _, lc := range chats {
		st, err := h.stat(lc)
		if err != nil {
			return nil, err
		}
		p := h.localProject(ctx, lc.session.Cwd, projects)
		ups = append(ups, looseUp{item: domain.LooseItem{Kind: domain.LooseChat, Tool: lc.tool.ID(), Title: lc.session.Label(),
			Project: &p, ChatID: lc.session.ID, Size: st.Size}, bundle: l.chatBundle(lc, req.WithMemory)})
	}
	pv := &LoosePushPreview{Server: srv, Plain: req.Plain, DryRun: req.DryRun}
	return l.push(ctx, pv, ups, req.Label, c)
}

// chatBundle exporta una conversación con el flujo de siempre (el plan ya se
// aceptó).
func (l *Loose) chatBundle(lc localChat, memory bool) func(context.Context, string) (string, error) {
	return func(ctx context.Context, dir string) (string, error) {
		out := filepath.Join(dir, "chat"+BundleExt)
		req := ExportRequest{IDs: []string{lc.session.ID}, ProjectCwd: lc.session.Cwd, WithMemory: memory, Output: out}
		_, err := l.d.Hub.d.Sessions.ExportSessions(ctx, Target{Tool: lc.tool.ID(), Account: lc.acc.Name}, req, approved{})
		if err != nil {
			return "", fmt.Errorf("empaquetar %s: %w", lc.session.ID, err)
		}
		return out, nil
	}
}

// PushExts sube extensiones sueltas. Las que llevan posibles secretos, solo con
// WithSecrets, como en un workspace.
func (l *Loose) PushExts(ctx context.Context, req LooseExtRequest, c Confirmer) (*LoosePushResult, error) {
	s := l.d.Skills
	if s == nil {
		return nil, fmt.Errorf("%w: falta Skills", ErrMisconfig)
	}
	srv, err := resolveFor(ctx, l.d.Hub.d.Servers, req.Hub.Server, "")
	if err != nil {
		return nil, err
	}
	src, missing, err := s.pushSource(ctx, req.ExtPushRequest)
	if err != nil {
		return nil, err
	}
	pv := &LoosePushPreview{Server: srv, Plain: req.Plain, DryRun: req.DryRun, Skipped: missing}
	// Contra un índice vacío, pushItems solo aparta lo que no puede viajar.
	epv := &ExtPushPreview{}
	items, err := s.pushItems(ctx, &view{srv: srv, index: newIndex("")}, src, req.ExtPushRequest, epv)
	if err != nil {
		return nil, err
	}
	pv.Skipped = append(pv.Skipped, epv.Skipped...)
	pv.Warnings = append(pushExtWarnings(&ExtPushPreview{Items: epv.Items, Skipped: pv.Skipped}), src.warnings...)
	ups := make([]looseUp, 0, len(items))
	for _, it := range items {
		ups = append(ups, looseUp{item: domain.LooseItem{Kind: domain.LooseSkill, Tool: it.line.Tool, Title: it.line.Name,
			ExtKey: domain.ExtKey(it.line.Kind, it.line.Name), Size: it.line.Bytes},
			bundle: func(ctx context.Context, dir string) (string, error) { return s.bundleExt(ctx, src, it.payload, dir) }})
	}
	if len(ups) == 0 {
		return &LoosePushResult{Server: srv.Name, DryRun: req.DryRun, Preview: pv}, review(ctx, c, pv)
	}
	return l.push(ctx, pv, ups, req.Label, c)
}

// push enseña lo que va a subir, pregunta, pide la frase y sube todo en una
// sola confirmación.
func (l *Loose) push(ctx context.Context, pv *LoosePushPreview, ups []looseUp, label string, c Confirmer) (res *LoosePushResult, err error) {
	if err := checkLabel(label, len(ups)); err != nil {
		return nil, err
	}
	h := l.d.Hub
	for i := range ups {
		l.stamp(&ups[i].item, pv.Plain, label)
		pv.Items = append(pv.Items, ups[i].item)
	}
	res = &LoosePushResult{Server: pv.Server.Name, DryRun: pv.DryRun, Preview: pv}
	if pv.DryRun {
		return res, review(ctx, c, pv)
	}
	if err := gateAsk(ctx, c, pv, loosePushAsks(pv)...); err != nil {
		return nil, err
	}
	pass := ""
	if !pv.Plain {
		if pass, err = h.d.Phrases.Passphrase(ctx, PassLoose, true); err != nil {
			return nil, err
		}
	}
	dir, done, err := h.scratch()
	if err != nil {
		return nil, err
	}
	defer done(&err)
	var cm HubCommit
	for _, up := range ups {
		x, file, err := l.prepare(ctx, up, pass, dir)
		if err != nil {
			return nil, err
		}
		cm.Objects = append(cm.Objects, *file)
		res.Items = append(res.Items, *x)
	}
	return res, l.add(ctx, pv.Server, res.Items, cm)
}

// checkLabel: el nombre vale para una sola cosa.
func checkLabel(label string, n int) error {
	switch {
	case label != "" && n != 1:
		return usageHint("el nombre es para una sola cosa y son "+strconv.Itoa(n), ": --label solo va con una")
	case !domain.ValidLooseLabel(label):
		return usageError("el nombre es demasiado largo (máx. %d) o lleva caracteres que no se pueden enseñar", domain.MaxLooseLabel)
	}
	return nil
}

// stamp pone el id, el modo, el nombre y la fecha.
func (l *Loose) stamp(x *domain.LooseItem, plain bool, label string) {
	h := l.d.Hub
	x.ID, x.Mode, x.Label, x.CreatedAt = domain.NewLooseID(h.d.NewID()), domain.LoosePass, label, h.now()
	if plain {
		x.Mode, x.By = domain.LoosePlain, h.d.Me().Label()
	}
}

func loosePushAsks(pv *LoosePushPreview) []domain.Confirmation {
	var asks []domain.Confirmation
	if pv.Plain {
		asks = append(asks, domain.Confirmation{ID: domain.ConfirmLoosePlain, Danger: true, Text: "Va SIN CIFRAR: " + plainRisk +
			". ¿Subirlo así?"})
	}
	n := len(pv.Items)
	return append(asks, domain.Confirmation{ID: domain.ConfirmHubPush, Text: fmt.Sprintf("¿Subir %s a %s?",
		text.Pluralf(n, "%d cosa suelta", "%d cosas sueltas"), pv.Server.Name)})
}

// prepare escribe el paquete de up, lo cifra si lleva frase y devuelve cómo
// queda en el índice: con frase, sin nada de lo que va dentro.
func (l *Loose) prepare(ctx context.Context, up looseUp, pass, dir string) (_ *domain.LooseItem, _ *HubUpload, err error) {
	h := l.d.Hub
	plainDir, done, err := h.scratch()
	if err != nil {
		return nil, nil, err
	}
	defer done(&err)
	out, err := up.bundle(ctx, plainDir)
	if err != nil {
		return nil, nil, err
	}
	x := up.item
	if x.Mode == domain.LoosePlain {
		sha, size, err := h.d.Objects.StoreFile(out, dir)
		if err != nil {
			return nil, nil, err
		}
		x.Object, x.Size = sha+BundleExt, size
		x.Title = text.Trunc(text.Sanitize(x.Title), 200)
		return &x, &HubUpload{Name: x.Object, Path: filepath.Join(dir, x.Object)}, nil
	}
	sha, size, err := h.d.Objects.SealFilePass(pass, out, dir)
	if err != nil {
		return nil, nil, fmt.Errorf("cifrar con la frase: %w", err)
	}
	x = domain.LooseItem{ID: x.ID, Kind: x.Kind, Mode: x.Mode, Label: x.Label, CreatedAt: x.CreatedAt, Object: sha + ".age", Size: size}
	return &x, &HubUpload{Name: x.Object, Path: filepath.Join(dir, x.Object)}, nil
}

// add confirma cosas nuevas.
func (l *Loose) add(ctx context.Context, srv domain.Server, items []domain.LooseItem, cm HubCommit) error {
	lv := &looseView{srv: srv}
	if err := l.reload(ctx, lv); err != nil {
		return err
	}
	return l.commit(ctx, lv, func(next *domain.LooseIndex) (HubCommit, error) {
		for i := range items {
			next.Items[items[i].ID] = &items[i]
		}
		return cm, nil
	}, func(idx *domain.LooseIndex) bool {
		for _, x := range items {
			if got := idx.Items[x.ID]; got == nil || got.Object != x.Object {
				return false
			}
		}
		return true
	})
}

// PushAccount deja suelta la sesión de una cuenta, cifrada con su frase de
// entrega (la única capa). Caduca y, sin Keep, solo se instala una vez.
func (l *Loose) PushAccount(ctx context.Context, req AccountPushRequest, label string, c Confirmer) (*LoosePushResult, error) {
	h := l.d.Hub
	ttl, err := checkAccountRequest(req.Team, "", req.TTL)
	if err != nil {
		return nil, err
	}
	if req.NoPassphrase {
		return nil, usageError("una cuenta suelta lleva siempre su frase: nunca se guarda sin cifrar")
	}
	if err := checkLabel(label, 1); err != nil {
		return nil, err
	}
	srv, err := resolveFor(ctx, h.d.Servers, req.Hub.Server, "")
	if err != nil {
		return nil, err
	}
	acc, p, ws, err := h.d.Auth.payload(ctx, req.Local, h.accountMode(ctx, req))
	if err != nil {
		return nil, err
	}
	x := domain.LooseItem{Kind: domain.LooseAccount, Keep: req.Keep}
	l.stamp(&x, false, label)
	exp := x.CreatedAt.Add(ttl)
	x.ExpiresAt = &exp
	d := &domain.HubDelivery{ID: looseDelivery(x.ID), Tool: p.Tool, Account: acc.Name, Mode: p.Mode, From: h.d.Me(), CreatedAt: x.CreatedAt,
		ExpiresAt: exp, Keep: req.Keep}
	pv := &HubAccountPreview{Action: AuthHubPush, Server: srv, Space: domain.LooseSpace, Account: acc, Payload: payloadInfo(p), Delivery: d,
		Warnings: ws}
	if err := gateAsk(ctx, c, pv, accountConfirmations(pv, p.Mode, req.Keep)...); err != nil {
		return nil, err
	}
	pass, err := h.d.Phrases.Passphrase(ctx, PassDelivery, true)
	if err != nil {
		return nil, err
	}
	inner, err := h.d.Pass.LockDelivery(p, d.Seal(), pass)
	if err != nil {
		return nil, err
	}
	if err := l.addAccount(ctx, srv, &x, inner); err != nil {
		return nil, err
	}
	return &LoosePushResult{Server: srv.Name, Items: []domain.LooseItem{x}, Account: pv}, nil
}

// addAccount sube la entrega ya cifrada y la anota.
func (l *Loose) addAccount(ctx context.Context, srv domain.Server, x *domain.LooseItem, inner []byte) (err error) {
	dir, done, err := l.d.Hub.scratch()
	if err != nil {
		return err
	}
	defer done(&err)
	name, path, err := l.d.Hub.d.Objects.StoreBytes(inner, dir, strconv.FormatInt(x.ExpiresAt.Unix(), 10)+"-")
	if err != nil {
		return err
	}
	x.Object, x.Size = name, int64(len(inner))
	return l.add(ctx, srv, []domain.LooseItem{*x}, HubCommit{Creds: []HubUpload{{Name: name, Path: path}}})
}

// looseDelivery es el id que va en el sello de una cuenta suelta: sale del suyo,
// así que el cifrado de una no vale como otra.
func looseDelivery(id string) string {
	return domain.NewPassOnlyDeliveryID(strings.TrimPrefix(id, "l-"))
}
