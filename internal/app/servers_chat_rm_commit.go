package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
)

// removeLoop confirma el índice sin los chats y reintenta si otro equipo
// escribió a la vez, siempre que ninguno de ellos haya cambiado.
func (c *ServerContent) removeLoop(ctx context.Context, v *view, chats []*domain.HubChat, res *ChatRemoveResult) error {
	h := c.d.Hub
	for try := 1; ; try++ {
		if err := c.removable(ctx, v, chats); err != nil {
			return err
		}
		next, drop, err := withoutChats(v.index, chats)
		if err != nil {
			return err
		}
		rev, err := h.commit(ctx, v, next, HubCommit{Drop: drop})
		if err != nil && !errors.Is(err, ErrHubStale) {
			rev, err = h.lostCommit(ctx, v, chats, err)
		}
		switch {
		case err == nil:
			res.Rev = rev
			forgetBases(v, chats)
			return nil
		case !errors.Is(err, ErrHubStale):
			return err
		case try == maxCommitTries:
			return fmt.Errorf("%w: el servidor cambió %d veces mientras se borraba", ErrHubLocked, try)
		}
		if err := h.reload(ctx, v); err != nil {
			return err
		}
	}
}

// notCommitted son los fallos de una confirmación que dicen seguro que el
// servidor no la hizo.
var notCommitted = []error{ErrHubLocked, ErrEnvIncomplete, ErrHubMissing, ErrMisconfig, ErrUsage}

// lostCommit dice si se borró cuando la confirmación falló sin que se sepa si
// el servidor llegó a hacerla (p. ej. se cortó la conexión antes de la
// respuesta): relee el índice. Devuelve la revisión si ya no está ninguna; si
// no, ErrRemovalUnknown: que sigan todas no dice que no se vayan a borrar (lo
// que ya llegó puede estar esperando el candado allí).
func (h *Hub) lostCommit(ctx context.Context, v *view, chats []*domain.HubChat, err error) (int, error) {
	for _, e := range notCommitted {
		if errors.Is(err, e) {
			return 0, err
		}
	}
	if ctx.Err() != nil || h.reload(ctx, v) != nil {
		return 0, unknownRemoval(err)
	}
	gone := 0
	for _, ch := range chats {
		if v.index.Chats[domain.ChatKey(ch.Tool, ch.ID)].Head() == nil {
			gone++
		}
	}
	if gone == len(chats) {
		return v.head.Rev, nil
	}
	if _, _, cerr := withoutChats(v.index, chats); cerr != nil {
		return 0, unknownRemoval(err)
	}
	const kept = "al volver a mirar seguían en el servidor, pero aún podría borrarse: vuelve a mirar en un momento"
	return 0, removalUnknown(kept, kept, err)
}

func unknownRemoval(err error) error {
	const what = "se perdió la respuesta del servidor"
	return removalUnknown(what+" (míralo con «copysse server show»)", what+": vuelve a mirar lo que hay en el servidor", err)
}

// removalUnknown es ErrRemovalUnknown con cli en la terminal y base en la app.
// La app no añade la causa si es una cancelación (Go la da en inglés).
func removalUnknown(cli, base string, err error) error {
	out := hintContext(cli, base, err)
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		out = WithSteps(fmt.Errorf("%s: %w", cli, err), base)
	}
	return fmt.Errorf("%w; %w", ErrRemovalUnknown, out)
}

// forgetBases: lo borrado deja de tener una versión sincronizada. En el
// espacio personal se recuerda de qué conversación era rama, para la próxima
// subida; en un grupo no (volver a compartirla se pregunta como la primera vez).
func forgetBases(v *view, chats []*domain.HubChat) {
	for _, ch := range chats {
		key := domain.ChatKey(ch.Tool, ch.ID)
		delete(v.state.Chats, key)
		if ch.Parent != nil && !v.team {
			v.state.Chats[key] = &domain.SyncBase{Parent: ch.Parent}
		}
	}
}

// withoutChats es el índice sin chats y los objetos que deja de nombrar. Si
// alguno no está como se vio (otro equipo lo subió o lo borró), es
// ErrChatChanged.
func withoutChats(idx *domain.HubIndex, chats []*domain.HubChat) (*domain.HubIndex, []string, error) {
	next, err := cloneIndex(idx)
	if err != nil {
		return nil, nil, err
	}
	for _, ch := range chats {
		key := domain.ChatKey(ch.Tool, ch.ID)
		now := next.Chats[key].Head()
		if now == nil || now.Object != ch.Head().Object || now.N != ch.Head().N {
			return nil, nil, chatChanged(ch)
		}
		delete(next.Chats, key)
	}
	return next, unreferenced(idx, next), nil
}
