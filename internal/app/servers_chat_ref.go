package app

import (
	"fmt"
	"strconv"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// Referencias de las conversaciones guardadas en el servidor:
// «herramienta:id@versión» (HubStoredChat.Ref) nombra una y la versión que se
// vio de ella.

// Ref es la referencia exacta de lo que se ve del chat: si otro equipo lo
// sube o lo borra después, deja de valer.
func (c HubStoredChat) Ref() string {
	return domain.ChatKey(c.Tool, c.ID) + "@" + strconv.Itoa(c.Rev)
}

// Refs son las referencias exactas de lo que se va a borrar.
func (pv *ChatRemovePreview) Refs() []string {
	out := make([]string, 0, len(pv.Chats))
	for _, c := range pv.Chats {
		out = append(out, c.Ref())
	}
	return out
}

// splitRef separa «id@versión»; sin «@», rev es 0.
func splitRef(ref string) (id string, rev int, err error) {
	id, v, pinned := strings.Cut(ref, "@")
	if !pinned {
		return id, 0, nil
	}
	if rev, err = strconv.Atoi(v); err != nil || rev < 1 {
		return "", 0, usageError("la versión de %s no es válida: la referencia es HERRAMIENTA:ID@VERSIÓN", text.Sanitize(ref))
	}
	return id, rev, nil
}

// pickStored son los chats de refs, sin repetir, y si todas las referencias
// llevan la versión. Si la de alguna ya no es la última, es ErrChatChanged.
func pickStored(v *view, refs []string) (chats []*domain.HubChat, pinned bool, err error) {
	pinned = true
	seen := map[string]bool{}
	for _, ref := range refs {
		ch, rev, err := pinnedStored(v, ref)
		if err != nil {
			return nil, false, err
		}
		pinned = pinned && rev != 0
		if key := domain.ChatKey(ch.Tool, ch.ID); !seen[key] {
			seen[key] = true
			chats = append(chats, ch)
		}
	}
	return chats, pinned, nil
}

func pinnedStored(v *view, ref string) (*domain.HubChat, int, error) {
	id, rev, err := splitRef(ref)
	if err != nil {
		return nil, 0, err
	}
	if rev != 0 && len(findStored(v.index, id)) == 0 {
		return nil, 0, fmt.Errorf("%w (%s): ya no está en %s. No se borró nada", ErrChatChanged, text.Sanitize(ref), storedPlace(v))
	}
	ch, err := oneStored(v, id)
	if err != nil {
		return nil, 0, err
	}
	if rev != 0 && ch.Head().N != rev {
		return nil, 0, chatChanged(ch)
	}
	return ch, rev, nil
}

// chatChanged: lo que hay ahora de ch no es lo que se vio.
func chatChanged(ch *domain.HubChat) error {
	return fmt.Errorf("%w (%s): otro equipo la subió o la borró. No se borró nada; vuelve a mirar antes de borrar",
		ErrChatChanged, shortID(ch.ID))
}

// requirePinned: un borrado que nadie va a confirmar viéndolo (--accept) solo
// borra las versiones que se nombran, o se llevaría también las que otro
// equipo subió después de la vista previa.
func requirePinned(cf Confirmer, pv *ChatRemovePreview, pinned bool) error {
	g, ok := cf.(*ConfirmGate)
	if pinned || !ok || !g.accept[domain.ConfirmServerChatRm] {
		return nil
	}
	return usageHint("falta decir qué versión de cada conversación se borra", fmt.Sprintf(
		": con --accept %s se nombra cada una con la versión que se vio (server chat rm --dry-run). Ahora mismo son: %s",
		domain.ConfirmServerChatRm, strings.Join(pv.Refs(), " ")))
}
