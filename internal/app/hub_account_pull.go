package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/domain"
)

// AccountPullRequest es `copysse pull --account`.
type AccountPullRequest struct {
	Hub      HubTarget
	Local    Target // herramienta (filtro; "" = cualquiera) y cuenta de destino
	Delivery string // id de la entrega ("" = la más reciente pendiente)
	Team     string // siempre es un error
	// NoPassphrase: se acepta una entrega sin frase, que se nombra por su id
	// (peligro unverified_delivery). Sin él, una así es un error: quien robe
	// la llave del espacio podría cambiar la que espera una frase por otra.
	NoPassphrase bool
}

// AccountPullResult es el resultado de PullAccount.
type AccountPullResult struct {
	Server   string
	Rev      int
	Delivery domain.HubDelivery
	Install  *AuthInstallResult
	Preview  *HubAccountPreview
}

// PullAccount toma una entrega de cuenta, la descifra con la identidad del
// espacio y con la frase de entrega, e instala la sesión con el flujo de
// siempre (Auth). Una que se subió sin frase (lo dice el registro) solo se toma
// si se pidió así (req.NoPassphrase y su id), y nunca vale como «sin frase» una
// que se subió con ella, ni al revés. Sin
// --keep la entrega se aparta en el servidor antes de
// bajarla (ningún otro equipo puede tomarla) y se borra al instalarla bien;
// si algo falla, vuelve a su sitio. Una frase incorrecta no revela nada.
func (h *Hub) PullAccount(ctx context.Context, req AccountPullRequest, c Confirmer) (*AccountPullResult, error) {
	if _, err := checkAccountRequest(req.Team, req.Hub.Space, domain.DefaultDeliveryTTL); err != nil {
		return nil, err
	}
	v, err := h.openUsed(ctx, req.Hub)
	if err != nil {
		return nil, err
	}
	d, err := pickDelivery(v.index, req, h.now())
	if err != nil {
		return nil, err
	}
	pv := &HubAccountPreview{Action: AuthHubPull, Server: v.srv, Space: v.space, Delivery: d}
	asks := accountConfirmations(pv, d.Mode, false)
	if err := gateAsk(ctx, c, pv, asks...); err != nil {
		return nil, err
	}
	pass, err := h.deliveryPass(ctx, d)
	if err != nil {
		return nil, err
	}
	ir, err := h.takeAndInstall(ctx, v, d, pass, req.Local, c)
	if errors.Is(err, ErrDeliveryGone) {
		h.forgetDelivery(ctx, v, d)
	}
	if err != nil {
		return nil, gated(c, pv, err)
	}
	rev, err := h.consume(ctx, v, d)
	if err != nil {
		return nil, fmt.Errorf("la cuenta se instaló, pero no se pudo marcar la entrega como usada: %w", err)
	}
	for _, o := range v.index.Accounts {
		if o.ID == d.ID {
			d = o
		}
	}
	return &AccountPullResult{Server: v.srv.Name, Rev: rev, Delivery: *d, Install: ir, Preview: pv}, nil
}

// deliveryPass pide la frase de la entrega ("" si se subió sin ella).
func (h *Hub) deliveryPass(ctx context.Context, d *domain.HubDelivery) (string, error) {
	if d.NoPassphrase() {
		return "", nil
	}
	return h.d.Phrases.Passphrase(ctx, PassDelivery, false)
}

// openInner abre la capa interna según lo que dice el registro. Una entrega
// con frase no se puede abrir como si no la llevara (va cifrada con ella), ni
// una sin frase como si la llevara: las dos formas no se confunden.
func (h *Hub) openInner(v *view, d *domain.HubDelivery, inner []byte, pass string) (domain.SecretPayload, domain.DeliverySeal, error) {
	if d.NoPassphrase() {
		return h.d.Pass.UnwrapDelivery(v.identity, inner)
	}
	return h.d.Pass.UnlockDelivery(inner, pass)
}

// takeAndInstall baja la entrega, la abre e instala la sesión. Cualquier
// fallo después de apartarla la devuelve a su sitio.
func (h *Hub) takeAndInstall(ctx context.Context, v *view, d *domain.HubDelivery, pass string, tg Target, c Confirmer) (*AuthInstallResult, error) {
	var sealed bytes.Buffer
	if err := h.d.Creds.TakeCred(ctx, v.srv, v.space, d.Object, d.Keep, &sealed); err != nil {
		return nil, err
	}
	p, err := h.openDelivery(v, d, sealed.Bytes(), pass)
	clear(sealed.Bytes())
	if err == nil && tg.Tool != "" && tg.Tool != p.Tool {
		err = usageError("la entrega es de %s, no de %s", p.Tool, tg.Tool)
	}
	var ir *AuthInstallResult
	if err == nil {
		ir, err = h.d.Auth.install(ctx, p, Target{Tool: p.Tool, Account: tg.Account},
			installOpts{act: AuthHubPull, explicit: tg.Account != ""}, scope(c, domain.ConfirmInstallAuth))
	}
	if err != nil && !d.Keep {
		if rerr := h.d.Creds.ReturnCred(context.WithoutCancel(ctx), v.srv, v.space, d.Object); rerr != nil {
			err = errors.Join(err, fmt.Errorf("devolver la entrega a su sitio: %w", rerr))
		}
	}
	return ir, err
}

// openDelivery comprueba el sha256 del nombre antes de descifrar, abre las
// dos capas (la identidad del espacio y la frase de entrega) y exige que la
// carga sea la del registro: mismo id y caducidad (sellados dentro) y misma
// herramienta y modo (el modo decide las confirmaciones de peligro).
func (h *Hub) openDelivery(v *view, d *domain.HubDelivery, sealed []byte, pass string) (domain.SecretPayload, error) {
	if err := checkCredSum(d, sealed); err != nil {
		return domain.SecretPayload{}, err
	}
	if d.PassOnly() != v.plain {
		return domain.SecretPayload{}, integrityError("la entrega no va cifrada como las de este workspace: no la abro")
	}
	inner, err := h.openOuter(v, sealed)
	if err != nil {
		return domain.SecretPayload{}, err
	}
	defer clear(inner)
	p, seal, err := h.openInner(v, d, inner, pass)
	if err != nil {
		return domain.SecretPayload{}, fmt.Errorf("abrir la entrega: %w", err)
	}
	if !d.Sealed(p, seal) {
		return domain.SecretPayload{}, integrityError("la entrega no es la que dice el registro del servidor " +
			"(otro id, otra caducidad, otra herramienta u otro modo): no la instalo")
	}
	return p, nil
}

// checkCredSum: lo bajado es lo que dice el nombre de la entrega.
func checkCredSum(d *domain.HubDelivery, sealed []byte) error {
	sum := sha256.Sum256(sealed)
	if hex.EncodeToString(sum[:]) != strings.TrimSuffix(d.Object[strings.IndexByte(d.Object, '-')+1:], ".age") {
		return integrityError("la entrega no coincide con su sha256")
	}
	return nil
}

// openOuter quita la capa de la llave del espacio, si la hay (sealOuter).
func (h *Hub) openOuter(v *view, sealed []byte) ([]byte, error) {
	if v.plain {
		return bytes.Clone(sealed), nil
	}
	var inner bytes.Buffer
	err := h.d.Cipher.Open(v.identity, bytes.NewReader(sealed), &inner)
	return inner.Bytes(), err
}

// consume anota el uso en el registro y, sin --keep, borra la entrega.
func (h *Hub) consume(ctx context.Context, v *view, d *domain.HubDelivery) (int, error) {
	ctx = context.WithoutCancel(ctx)
	use := domain.DeliveryUse{By: h.d.Me(), At: h.now()}
	return h.retryCommit(ctx, v, func(next *domain.HubIndex) HubCommit {
		for _, o := range next.Accounts {
			if o.ID == d.ID {
				o.Uses = append(o.Uses, use)
				o.Consumed = !o.Keep
			}
		}
		if d.Keep {
			return HubCommit{}
		}
		return HubCommit{Drop: []string{"credenciales/" + d.Object + ".taken"}}
	})
}

// forgetDelivery marca como caducada en el registro una entrega que ya no
// está en el servidor (lo borró por caducada), para que no tape a las demás.
// Si falla, no pasa nada: la próxima vez se vuelve a intentar.
func (h *Hub) forgetDelivery(ctx context.Context, v *view, d *domain.HubDelivery) {
	now := h.now()
	_, _ = h.retryCommit(context.WithoutCancel(ctx), v, func(next *domain.HubIndex) HubCommit {
		for _, o := range next.Accounts {
			if o.ID == d.ID && o.ExpiresAt.After(now) {
				o.ExpiresAt = now
			}
		}
		return HubCommit{}
	})
}

// DeliveryLine es una entrega del registro con su estado.
type DeliveryLine struct {
	Delivery domain.HubDelivery
	State    string
	Space    string // el workspace donde está
}

// Deliveries es el registro de entregas de cuenta de un workspace
// (`server ls --accounts`): nunca lleva secretos.
func (h *Hub) Deliveries(ctx context.Context, tg HubTarget) ([]DeliveryLine, error) {
	v, err := h.open(ctx, tg)
	if err != nil {
		return nil, err
	}
	return h.deliveryLines(v), h.saveState(ctx, v)
}

func (h *Hub) deliveryLines(v *view) []DeliveryLine {
	now := h.now()
	out := make([]DeliveryLine, 0, len(v.index.Accounts))
	for _, d := range v.index.Accounts {
		out = append(out, DeliveryLine{Delivery: *d, State: d.State(now), Space: v.space})
	}
	return out
}
