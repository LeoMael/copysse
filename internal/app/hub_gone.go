package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
)

// Un chat que se borra del servidor mientras otro equipo lo tiene o lo usa
// (`server chat rm`): nada de lo local se pierde y el otro equipo lo ve como
// «Solo aquí».

var (
	// ErrObjectGone: el servidor ya no tiene un objeto que nombraba el índice
	// leído. Es un fallo de integridad, salvo que el índice haya avanzado
	// (alguien subió o borró a la vez): ver goneObjects.
	ErrObjectGone = fmt.Errorf("%w: falta un objeto en el servidor", ErrIntegrity)
	// ErrChatChanged: otro equipo subió o borró la conversación en el
	// servidor mientras tanto; no se hizo nada con ella.
	ErrChatChanged = errors.New("la conversación cambió en el servidor mientras tanto")
)

// dropStaleBases olvida lo último sincronizado de cada chat que ya no está
// en el índice, o que se borró y se volvió a subir desde la última vez que
// este equipo miró (HubChat.Continues). Sin esto, la base de la línea borrada
// se compararía con la nueva y una subida podría pisar versiones de otro
// equipo. Sin base, un chat distinto del servidor se separa: nunca se pisa
// nada. A las bases que siguen valiendo y no tienen objeto (de un copysse
// anterior) se les anota.
func dropStaleBases(v *view) {
	for key, b := range v.state.Chats {
		if b == nil || b.Rev == 0 {
			continue // una rama que aún no se subió
		}
		ch := v.index.Chats[key]
		if ch.Head() == nil || !ch.Continues(b, v.state.MaxRev) {
			delete(v.state.Chats, key)
			continue
		}
		if r := ch.Rev(b.Rev); r != nil {
			b.Object = r.Object
		}
	}
}

// goneObjects explica un objeto que falta: si al releer el índice alguno de
// los chats ya no tiene la versión pedida, otro equipo lo subió o lo borró
// mientras se bajaba; si no, es un fallo de integridad (err).
func (h *Hub) goneObjects(ctx context.Context, v *view, chats []*domain.HubChat, err error) error {
	if rerr := h.reload(ctx, v); rerr != nil {
		return rerr
	}
	for _, ch := range chats {
		now := v.index.Chats[domain.ChatKey(ch.Tool, ch.ID)].Head()
		if now == nil || now.Object != ch.Head().Object {
			return fmt.Errorf("%w (%s): otro equipo la subió o la borró del servidor. No se bajó; vuelve a intentarlo",
				ErrChatChanged, shortID(ch.ID))
		}
	}
	return err
}

// goneSince falla si alguno de los chats que se están subiendo estaba en el
// servidor (before) y otro equipo lo borró mientras tanto: subirlo ahora lo
// volvería a poner sin que el usuario lo sepa (en un grupo, además, sin
// preguntar). La siguiente subida lo trata como «Solo aquí».
func goneSince(before, now *domain.HubIndex, chats []localChat) error {
	for _, lc := range chats {
		if before.Chats[lc.key()].Head() != nil && now.Chats[lc.key()].Head() == nil {
			return fmt.Errorf("%w (%s): otro equipo la borró del servidor. No se subió; la de este equipo sigue igual",
				ErrChatChanged, shortID(lc.session.ID))
		}
	}
	return nil
}
