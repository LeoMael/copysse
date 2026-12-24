package app

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// Acciones de autenticación del servidor (docs/SERVIDOR.md §13).
const (
	AuthHubPush AuthAction = "hub_push"
	AuthHubPull AuthAction = "hub_pull"
)

// AccountPushRequest es `copysse push --account`.
type AccountPushRequest struct {
	Hub   HubTarget
	Local Target          // herramienta y cuenta cuya sesión se entrega
	Mode  domain.AuthMode // "" = la llave si hay una guardada; si no, Copiar mi sesión
	TTL   time.Duration   // 0 = 24 h
	Keep  bool            // no se borra al instalarla (varios equipos)
	Team  string          // siempre es un error: las cuentas nunca van a un grupo
	// NoPassphrase: sin frase de entrega, cifrada solo con la llave del
	// espacio (confirmación de peligro no_delivery_passphrase).
	NoPassphrase bool
}

// HubAccountPreview es una entrega de cuenta antes de confirmarla.
type HubAccountPreview struct {
	Action   AuthAction
	Server   domain.Server
	Space    string
	Account  domain.Account // cuenta local (origen al subir; destino al bajar, si se sabe)
	Payload  PayloadInfo    // al subir
	Delivery *domain.HubDelivery
	Warnings []domain.Warning
}

func (*HubAccountPreview) isPreview() {}

// AccountPushResult es el resultado de PushAccount.
type AccountPushResult struct {
	Server   string
	Rev      int
	Delivery domain.HubDelivery
	Preview  *HubAccountPreview
}

// accountConfirmations son las confirmaciones de peligro de una entrega; keep,
// si al subirla se deja para varios equipos.
func accountConfirmations(pv *HubAccountPreview, mode domain.AuthMode, keep bool) []domain.Confirmation {
	noPass := pv.Delivery.NoPassphrase()
	who := "Quien tenga el servidor y las dos frases (la del espacio y la de entrega) puede usar tu cuenta. ¿Seguir?"
	if pv.Delivery.PassOnly() {
		who = "Va cifrada solo con la frase de entrega: quien entre en el servidor y la sepa puede usar tu cuenta. ¿Seguir?"
	}
	if noPass {
		who = "Va sin frase de entrega: quien tenga la llave de tu espacio (o su frase) y entre en el servidor puede usar tu " +
			"cuenta. ¿Seguir?"
	}
	out := []domain.Confirmation{{ID: domain.ConfirmAccountShare, Danger: true, Text: who}}
	if noPass && pv.Action == AuthHubPush {
		out = append(out, domain.Confirmation{ID: domain.ConfirmNoDeliveryPass, Danger: true, Text: "Sin la frase de entrega se " +
			"pierde la segunda cerradura: quien entre en cualquiera de tus equipos conectados, o robe la llave de tu espacio, " +
			"podrá abrir esta cuenta mientras no caduque ni se use. El servidor solo sigue sin poder abrirla. ¿Subirla sin frase?"})
	}
	if noPass && pv.Action == AuthHubPull {
		out = append(out, unverifiedAsk(pv.Delivery))
	}
	if mode == domain.AuthCreds {
		out = append(out, domain.Confirmation{ID: domain.ConfirmCredsShared, Danger: true, Text: "Es «Copiar mi sesión»: " +
			"cuando uno de los dos equipos renueve la sesión, el otro se quedará fuera. La llave de acceso " +
			"(claude setup-token) no tiene ese problema. ¿Seguir?"})
	}
	if keep {
		out = append(out, domain.Confirmation{ID: domain.ConfirmKeepDelivery, Danger: true, Text: "La entrega " +
			"se conserva: no se borra al instalarla: podrá usarse en varios equipos hasta que caduque. ¿Seguir?"})
	}
	if keep && noPass {
		out = append(out, domain.Confirmation{ID: domain.ConfirmKeepNoPass, Danger: true, Text: "Sin frase y para varios equipos: " +
			"hasta que caduque, cada equipo que tenga la llave de tu espacio puede instalar esta cuenta las veces que quiera, sin " +
			"que se te pregunte nada. ¿Dejarla así?"})
	}
	return out
}

// unverifiedAsk: lo que hay que saber antes de instalar una entrega sin frase.
func unverifiedAsk(d *domain.HubDelivery) domain.Confirmation {
	return domain.Confirmation{ID: domain.ConfirmUnverifiedDelivery, Danger: true, Text: fmt.Sprintf("La entrega %s va sin frase. "+
		"Dice que la dejó %s el %s, pero eso no se puede comprobar: cualquiera que tenga la llave de tu espacio pudo dejarla con "+
		"OTRA cuenta, y entonces lo que hagas aquí quedaría en la suya. ¿Instalarla?", shownDelivery(d),
		text.Trunc(text.Sanitize(d.From.Label()), 80), d.CreatedAt.Local().Format("2006-01-02 15:04"))}
}

// PushAccount deja la sesión de una cuenta en el espacio personal, con
// doble cifrado: dentro, la frase de entrega (que se pide ahora y nunca se
// guarda); fuera, la identidad del espacio. Con NoPassphrase, solo lo de
// fuera. Caduca y, por defecto, solo se puede instalar una vez.
func (h *Hub) PushAccount(ctx context.Context, req AccountPushRequest, c Confirmer) (*AccountPushResult, error) {
	ttl, err := checkAccountRequest(req.Team, req.Hub.Space, req.TTL)
	if err != nil {
		return nil, err
	}
	v, err := h.openUsed(ctx, req.Hub)
	if err != nil {
		return nil, err
	}
	if v.plain && req.NoPassphrase {
		return nil, errPlainAccount
	}
	mode := h.accountMode(ctx, req)
	acc, p, ws, err := h.d.Auth.payload(ctx, req.Local, mode)
	if err != nil {
		return nil, err
	}
	now := h.now()
	d := &domain.HubDelivery{ID: deliveryID(v, h.d.NewID()[:8], req.NoPassphrase), Tool: p.Tool, Account: acc.Name, Mode: p.Mode,
		From: h.d.Me(), CreatedAt: now, ExpiresAt: now.Add(ttl), Keep: req.Keep}
	pv := &HubAccountPreview{Action: AuthHubPush, Server: v.srv, Space: v.space, Account: acc, Payload: payloadInfo(p),
		Delivery: d, Warnings: append(ws, h.deviceWarning()...)}
	if err := gateAsk(ctx, c, pv, accountConfirmations(pv, p.Mode, req.Keep)...); err != nil {
		return nil, err
	}
	inner, err := h.sealInner(ctx, v, d, p)
	if err != nil {
		return nil, err
	}
	rev, err := h.storeDelivery(ctx, v, d, inner)
	if err != nil {
		return nil, err
	}
	return &AccountPushResult{Server: v.srv.Name, Rev: rev, Delivery: *d, Preview: pv}, nil
}

// errPlainAccount: una cuenta nunca queda sin cifrar.
var errPlainAccount = flagsError("--no-delivery-passphrase no vale en un workspace sin cifrar: una cuenta nunca se guarda sin cifrar",
	"en un workspace sin cifrar una cuenta lleva siempre su frase: nunca se guarda sin cifrar")

// deliveryID dice, además de cuál es, cómo va cifrada (hub_delivery.go).
func deliveryID(v *view, rnd string, noPass bool) string {
	if v.plain {
		return domain.NewPassOnlyDeliveryID(rnd)
	}
	return domain.NewDeliveryID(rnd, noPass)
}

// sealInner es la capa interna de la entrega: con frase de entrega (que se
// pide) o, sin ella, autenticada con la llave del espacio.
func (h *Hub) sealInner(ctx context.Context, v *view, d *domain.HubDelivery, p domain.SecretPayload) ([]byte, error) {
	if d.NoPassphrase() {
		return h.d.Pass.WrapDelivery(v.identity, p, d.Seal())
	}
	pass, err := h.d.Phrases.Passphrase(ctx, PassDelivery, true)
	if err != nil {
		return nil, err
	}
	if !v.plain { // sin cifrar no hay frase del espacio con la que confundirla
		if err := h.checkDeliveryPass(ctx, v, pass); err != nil {
			return nil, err
		}
	}
	return h.d.Pass.LockDelivery(p, d.Seal(), pass)
}

// checkDeliveryPass rechaza una frase de entrega que abre key.age: sería
// la del espacio, y quien la conociera tendría las dos capas de la entrega.
func (h *Hub) checkDeliveryPass(ctx context.Context, v *view, pass string) error {
	wrapped, err := h.d.Reader.SpaceKey(ctx, v.srv, v.space)
	if err != nil {
		return fmt.Errorf("comprobar que la frase de entrega no es la del espacio: %w", err)
	}
	defer clear(wrapped)
	_, err = h.d.Pass.UnlockKey(wrapped, pass)
	switch {
	case errors.Is(err, ErrWrongPassphrase):
		return nil
	case err == nil:
		return errors.New("la frase de entrega no puede ser la del espacio: elige otra distinta " +
			"(si alguien conociera una, tendría las dos capas de la entrega)")
	}
	return fmt.Errorf("comprobar que la frase de entrega no es la del espacio: %w", err)
}

func checkAccountRequest(team, space string, ttl time.Duration) (time.Duration, error) {
	if team != "" {
		return 0, usageHint("las cuentas nunca van a un grupo", ": --account no se puede usar con --team")
	}
	if space != "" && space != domain.PersonalSpace {
		return 0, usageError("las cuentas solo van a tus workspaces, nunca a un grupo")
	}
	if ttl == 0 {
		ttl = domain.DefaultDeliveryTTL
	}
	if err := domain.ValidDeliveryTTL(ttl); err != nil {
		return 0, flagsError("--ttl debe estar entre 1h y 168h (7 días)", err.Error())
	}
	return ttl, nil
}

// accountMode: la llave de acceso si la cuenta tiene una guardada (no rota
// y no deja fuera a nadie); si no, Copiar mi sesión.
func (h *Hub) accountMode(ctx context.Context, req AccountPushRequest) domain.AuthMode {
	if req.Mode != "" {
		return req.Mode
	}
	if ok, err := h.d.Auth.d.Tokens.HasToken(ctx, req.Local.Tool, accountName(req.Local.Account)); err == nil && ok {
		return domain.AuthToken
	}
	return domain.AuthCreds
}

func accountName(name string) string {
	if name == "" {
		return domain.DefaultAccount
	}
	return name
}

// storeDelivery cifra la entrega para el espacio y la confirma en el
// índice (con reintentos si HEAD cambió). inner se pone a cero.
func (h *Hub) storeDelivery(ctx context.Context, v *view, d *domain.HubDelivery, inner []byte) (rev int, err error) {
	dir, done, err := h.scratch()
	if err != nil {
		clear(inner)
		return 0, err
	}
	defer done(&err)
	name, path, err := h.sealOuter(v, inner, dir, strconv.FormatInt(d.ExpiresAt.Unix(), 10)+"-")
	clear(inner)
	if err != nil {
		return 0, err
	}
	d.Object = name
	return h.retryCommit(ctx, v, func(next *domain.HubIndex) HubCommit {
		next.Accounts = pruneDeliveries(append(next.Accounts, d), h.now())
		return HubCommit{Creds: []HubUpload{{Name: name, Path: path}}}
	})
}

// sealOuter es la capa de fuera: la llave del espacio. En un workspace sin
// cifrar no la hay, y queda la de la frase.
func (h *Hub) sealOuter(v *view, inner []byte, dir, prefix string) (name, path string, err error) {
	if v.plain {
		return h.d.Objects.StoreBytes(inner, dir, prefix)
	}
	return h.d.Objects.SealBytes(v.recipient, inner, dir, prefix)
}

// retryCommit aplica change sobre una copia del índice y confirma; si HEAD
// cambió, vuelve a leer y lo intenta otra vez (como mucho maxCommitTries).
func (h *Hub) retryCommit(ctx context.Context, v *view, change func(*domain.HubIndex) HubCommit) (int, error) {
	for try := 1; ; try++ {
		next, err := cloneIndex(v.index)
		if err != nil {
			return 0, err
		}
		rev, err := h.commit(ctx, v, next, change(next))
		if err == nil {
			return rev, h.saveState(ctx, v)
		}
		if !errors.Is(err, ErrHubStale) {
			return 0, err
		}
		if try == maxCommitTries {
			return 0, fmt.Errorf("%w: el servidor cambió %d veces mientras subías", ErrHubLocked, try)
		}
		if err := h.reload(ctx, v); err != nil {
			return 0, err
		}
	}
}

// pruneDeliveries deja el registro en KeepDeliveries entradas, quitando
// primero las ya usadas o caducadas (nunca una pendiente).
func pruneDeliveries(list []*domain.HubDelivery, now time.Time) []*domain.HubDelivery {
	for extra := len(list) - domain.KeepDeliveries; extra > 0; extra-- {
		i := 0
		for i < len(list) && list[i].State(now) == domain.DeliveryPending {
			i++
		}
		if i == len(list) {
			break
		}
		list = append(list[:i], list[i+1:]...)
	}
	return list
}
