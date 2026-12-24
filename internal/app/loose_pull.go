package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"copysse/internal/domain"
)

// LoosePullRequest es `pull l-ID`.
type LoosePullRequest struct {
	Server string
	ID     string
	Local  Target // herramienta ("" = la suya) y cuenta de destino
	Cwd    string // carpeta de destino de una conversación ("" = la del paquete)
	// Replace reemplaza, con respaldo, lo que ya esté aquí; AllowPlugin instala
	// también una extensión que es un plugin.
	Replace     bool
	AllowPlugin bool
	DryRun      bool
}

// LoosePullPreview es lo que se va a bajar, antes de abrirlo.
type LoosePullPreview struct {
	Server   domain.Server
	Item     domain.LooseItem
	Warnings []domain.Warning
	DryRun   bool
}

func (*LoosePullPreview) isPreview() {}

// LoosePullResult es el resultado de Pull: según lo que era, Chat, Ext o Auth.
type LoosePullResult struct {
	Server   string
	Item     domain.LooseItem
	Chat     *ImportResult
	Ext      *ExtTransferResult
	Auth     *AuthInstallResult
	Warnings []domain.Warning
	DryRun   bool
}

// Pull baja una cosa suelta, la abre con su frase si la lleva y la instala con
// el flujo de siempre (el mismo que un archivo que te pasan: enseña el plan y
// pide sus confirmaciones). Una cuenta se toma como en un workspace: un solo
// uso, y si algo falla vuelve a su sitio.
func (l *Loose) Pull(ctx context.Context, req LoosePullRequest, c Confirmer) (*LoosePullResult, error) {
	lv, err := l.open(ctx, req.Server)
	if err != nil {
		return nil, err
	}
	x, err := lv.find(req.ID)
	if err != nil {
		return nil, err
	}
	res := &LoosePullResult{Server: lv.srv.Name, Item: *x, DryRun: req.DryRun}
	if x.Mode == domain.LoosePlain {
		res.Warnings = append(res.Warnings, unverifiedWarning("Lo que se baja"))
	}
	pv := &LoosePullPreview{Server: lv.srv, Item: *x, Warnings: res.Warnings, DryRun: req.DryRun}
	if x.Kind == domain.LooseAccount {
		if req.DryRun {
			return res, review(ctx, c, pv)
		}
		res.Auth, err = l.pullAccount(ctx, lv, x, req.Local, c)
		return res, err
	}
	if err := review(ctx, c, pv); err != nil {
		return nil, err
	}
	return res, l.pullBundle(ctx, lv, x, req, res, c)
}

// pullBundle baja, abre e instala una conversación o una extensión. Lo
// descifrado vive en una carpeta temporal 0700 que se borra al terminar.
func (l *Loose) pullBundle(ctx context.Context, lv *looseView, x *domain.LooseItem, req LoosePullRequest, res *LoosePullResult, c Confirmer) (err error) {
	h := l.d.Hub
	dir, done, err := h.scratch()
	if err != nil {
		return err
	}
	defer done(&err)
	plain, err := l.fetch(ctx, lv, x, dir)
	if err != nil {
		return err
	}
	if x.Kind == domain.LooseChat {
		res.Chat, err = h.d.Sessions.ImportSessions(ctx, plain, req.Local, ImportRequest{DestCwd: req.Cwd, Force: req.Replace,
			DryRun: req.DryRun}, c)
		return err
	}
	if l.d.Skills == nil {
		return fmt.Errorf("%w: falta Skills", ErrMisconfig)
	}
	res.Ext, err = l.d.Skills.d.Ext.Import(ctx, ExtImportRequest{Path: plain, To: req.Local, DryRun: req.DryRun,
		Install: ExtInstallRequest{Replace: req.Replace, AllowPlugin: req.AllowPlugin}}, c)
	return err
}

// fetch deja en dir el paquete de x, en claro, y dice dónde. El sha256 se
// comprueba antes de descifrar.
func (l *Loose) fetch(ctx context.Context, lv *looseView, x *domain.LooseItem, dir string) (string, error) {
	h := l.d.Hub
	plain := x.Mode == domain.LoosePlain
	sha := x.Object[:64]
	err := h.d.Reader.FetchObjects(ctx, lv.srv, domain.LooseSpace, []HubObject{{Name: sha, Size: x.Size, Plain: plain}}, dir)
	if errors.Is(err, ErrObjectGone) {
		if l.reload(ctx, lv) == nil && lv.index.Items[x.ID] == nil {
			_, err = lv.find(x.ID) // otro equipo la borró mientras tanto
		}
	}
	if err != nil || plain {
		return filepath.Join(dir, x.Object), err
	}
	pass, err := h.d.Phrases.Passphrase(ctx, PassLoose, false)
	if err != nil {
		return "", err
	}
	out := filepath.Join(dir, "suelto"+BundleExt)
	return out, h.d.Objects.OpenFilePass(pass, filepath.Join(dir, x.Object), out)
}

// pullAccount toma una cuenta suelta y la instala. Lo que no se sabe hasta
// abrirla (si es una sesión que rota) se pregunta entonces.
func (l *Loose) pullAccount(ctx context.Context, lv *looseView, x *domain.LooseItem, tg Target, c Confirmer) (*AuthInstallResult, error) {
	h := l.d.Hub
	d := &domain.HubDelivery{ID: looseDelivery(x.ID), Object: x.Object, CreatedAt: x.CreatedAt, ExpiresAt: *x.ExpiresAt, Keep: x.Keep}
	pv := &HubAccountPreview{Action: AuthHubPull, Server: lv.srv, Space: domain.LooseSpace, Delivery: d}
	if err := gateAsk(ctx, c, pv, accountConfirmations(pv, "", false)...); err != nil {
		return nil, err
	}
	pass, err := h.d.Phrases.Passphrase(ctx, PassDelivery, false)
	if err != nil {
		return nil, err
	}
	ir, err := l.takeAccount(ctx, lv, d, pass, tg, pv, c)
	if err != nil || x.Keep {
		return ir, err
	}
	if err := l.drop(context.WithoutCancel(ctx), lv, []string{x.ID}); err != nil {
		return ir, fmt.Errorf("la cuenta se instaló, pero no se pudo quitar del servidor: %w", err)
	}
	return ir, nil
}

func (l *Loose) takeAccount(ctx context.Context, lv *looseView, d *domain.HubDelivery, pass string, tg Target, pv *HubAccountPreview,
	c Confirmer) (*AuthInstallResult, error) {
	h := l.d.Hub
	var sealed bytes.Buffer
	if err := h.d.Creds.TakeCred(ctx, lv.srv, domain.LooseSpace, d.Object, d.Keep, &sealed); err != nil {
		return nil, err
	}
	ir, err := l.installAccount(ctx, d, sealed.Bytes(), pass, tg, pv, c)
	if err != nil && !d.Keep {
		if rerr := h.d.Creds.ReturnCred(context.WithoutCancel(ctx), lv.srv, domain.LooseSpace, d.Object); rerr != nil {
			err = errors.Join(err, fmt.Errorf("devolver la cuenta a su sitio: %w", rerr))
		}
	}
	return ir, err
}

func (l *Loose) installAccount(ctx context.Context, d *domain.HubDelivery, sealed []byte, pass string, tg Target, pv *HubAccountPreview,
	c Confirmer) (*AuthInstallResult, error) {
	h := l.d.Hub
	if err := checkCredSum(d, sealed); err != nil {
		return nil, err
	}
	p, seal, err := h.d.Pass.UnlockDelivery(sealed, pass)
	if err != nil {
		return nil, fmt.Errorf("abrir la cuenta: %w", err)
	}
	if seal.ID != d.ID || !seal.ExpiresAt.Equal(d.ExpiresAt) {
		return nil, integrityError("la cuenta no es la que dice la lista del servidor (otro id u otra caducidad): no la instalo")
	}
	if tg.Tool != "" && tg.Tool != p.Tool {
		return nil, usageError("la cuenta es de %s, no de %s", p.Tool, tg.Tool)
	}
	d.Tool, d.Mode = p.Tool, p.Mode
	if p.Mode == domain.AuthCreds {
		if err := gateAsk(ctx, c, pv, accountConfirmations(pv, p.Mode, false)...); err != nil {
			return nil, err
		}
	}
	return h.d.Auth.install(ctx, p, Target{Tool: p.Tool, Account: tg.Account}, installOpts{act: AuthHubPull, explicit: tg.Account != ""},
		scope(c, domain.ConfirmInstallAuth))
}
