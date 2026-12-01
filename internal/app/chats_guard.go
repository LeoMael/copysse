package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// chatGuard decide si una conversación se puede mover, con lo que se sabe
// ahora. Si algo no se puede saber, no se mueve nada.
type chatGuard struct {
	c     *Chats
	open  *openState
	hands map[string]ChatHandoff
}

// guard mira qué está abierto, en todas las cuentas de las herramientas de
// rows, y qué está traspasado.
func (c *Chats) guard(ctx context.Context, rows ...ChatRow) (*chatGuard, error) {
	var scopes []chatScope
	for _, r := range rows {
		t, err := lookupTool(c.d.Tools, r.Chat.Tool)
		if err != nil {
			return nil, err
		}
		scopes = append(scopes, chatScope{tool: t})
	}
	open, err := c.openState(ctx, scopes)
	if err != nil {
		return nil, fmt.Errorf("no se pudo comprobar si la conversación está abierta, así que no se ha movido nada: %w", err)
	}
	hands, err := c.handoffs(ctx)
	if err != nil {
		return nil, fmt.Errorf("leer los traspasos de este equipo: %w", err)
	}
	return &chatGuard{c: c, open: open, hands: hands}, nil
}

// removable dice por qué no se puede mover r (nil = se puede). ids son, si se
// saben, los de todo lo que se movería (la conversación y sus subagentes).
func (g *chatGuard) removable(r ChatRow, ids ...string) error {
	if _, err := g.c.owner(r.Chat.Tool); err != nil {
		return err
	}
	all := append([]string{r.Chat.ID}, ids...)
	for _, id := range all {
		if h, ok := g.hands[domain.ChatKey(r.Chat.Tool, id)]; ok {
			return g.handedOff(r, id, h)
		}
	}
	for _, id := range all {
		if _, ok := g.open.open[chatKey{r.Chat.Tool, r.Account.Name, id}]; ok {
			return fmt.Errorf("%w (%s): ciérrala y vuelve a intentarlo", ErrChatOpen, shortID(r.Chat.ID))
		}
	}
	for _, p := range g.open.unknown {
		if p.Tool == r.Chat.Tool && mayHold(p.Process, r.Chat.Cwd) {
			return fmt.Errorf("%w o puede estarlo (%s): hay un %s abierto (pid %d) y no se sabe con qué conversación; ciérralo "+
				"y vuelve a intentarlo", ErrChatOpen, shortID(r.Chat.ID), toolName(g.c.d.Tools, p.Tool), p.PID)
		}
	}
	return nil
}

// mayHold dice si un agente del que no se sabe la conversación puede tener
// abierta una de la carpeta cwd: si trabaja allí, o si no se pudo saber dónde
// trabaja o qué archivos tiene abiertos.
func mayHold(p domain.Process, cwd string) bool {
	return p.Cwd == "" || !p.FilesKnown || p.Cwd == cwd
}

func (g *chatGuard) handedOff(r ChatRow, id string, h ChatHandoff) error {
	where := "llegó a este equipo con un traspaso"
	if h.Server != "" {
		where = "tiene un traspaso en " + text.Sanitize(h.Server)
	}
	base := fmt.Sprintf("la conversación %s %s: no se borra hasta cerrarlo", shortID(r.Chat.ID), where)
	if id != r.Chat.ID {
		base = fmt.Sprintf("un subagente (%s) de la conversación %s %s: no se borra hasta cerrarlo", shortID(id), shortID(r.Chat.ID), where)
	}
	cli := ""
	if h.Server != "" {
		cli = fmt.Sprintf(" (tráela con «copysse handoff back --id %s»)", h.ID)
	}
	return WithSteps(fmt.Errorf("%w: %s%s", ErrChatHandedOff, base, cli), base, StepHandoffs)
}

// stillFree vuelve a mirarlo todo para una conversación (justo antes de
// moverla y con ella ya movida).
func (c *Chats) stillFree(ctx context.Context, it trashItem) error {
	g, err := c.guard(ctx, it.row)
	if err != nil {
		return err
	}
	return g.removable(it.row, it.files.IDs...)
}
