package app

import "copysse/internal/domain"

// nextIndex es el índice siguiente con las versiones preparadas: cada chat
// gana una versión (y conserva las KeepChatRevs últimas). Un chat que no
// estaba numera desde la revisión del índice en la que entra: si antes se
// borró del servidor, ninguna versión nueva repite un número que otro equipo
// (también uno con un copysse anterior, que no sabe de Born) recuerde como
// sincronizado. Un chat nuevo lleva como autor a quien sube y, si es una rama, su padre y el título
// "<título> · rama de <nombre>".
func (h *Hub) nextIndex(v *view, preps []*preparedRev) (*domain.HubIndex, []HubUpload, error) {
	next, err := cloneIndex(v.index)
	if err != nil {
		return nil, nil, err
	}
	me, now := h.member(v), h.now()
	if !h.hasMember(v, next) {
		m := me
		m.JoinedAt = now
		next.Members = append(next.Members, m)
	}
	var objs []HubUpload
	for _, p := range preps {
		key := p.lc.key()
		ch := next.Chats[key]
		if ch == nil {
			ch = h.newChat(v, p, me)
			next.Chats[key] = ch
		}
		ch.Title = h.shown(v, ch.Title) // también el que dejó un copysse que no lo tapaba
		n := v.head.Rev + 1
		if head := ch.Head(); head != nil {
			n = head.N + 1
		}
		ch.AddRev(domain.HubChatRev{N: n, Object: p.object, Size: p.size, LogSize: p.stat.Size, LogSHA: p.stat.SHA,
			By: me, PushedAt: now, ToolVersion: p.toolVersion, WithMemory: p.withMemory})
		objs = append(objs, HubUpload{Name: p.object + ".age", Path: p.path})
	}
	return next, objs, nil
}

func (h *Hub) newChat(v *view, p *preparedRev, me domain.Member) *domain.HubChat {
	ch := &domain.HubChat{Tool: p.lc.tool.ID(), ID: p.lc.session.ID, Title: p.title, Project: p.project, Author: me,
		Born: v.head.Rev + 1}
	if b := v.state.Chats[p.lc.key()]; b != nil && b.Parent != nil {
		parent := *b.Parent
		ch.Parent = &parent
		if orig := v.index.Chats[domain.ChatKey(ch.Tool, parent.ID)]; orig != nil {
			ch.Title = orig.Title
		}
		ch.Title += " · rama de " + me.Name
	}
	return ch
}
