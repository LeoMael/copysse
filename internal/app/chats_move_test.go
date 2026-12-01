package app_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/tools"
	"copysse/internal/tools/claude"
)

// countingClaude cuenta cuántas veces se pregunta qué es de cada conversación
// (cada vez puede leer la cuenta entera). bad no se puede mirar.
type countingClaude struct {
	*claude.Tool
	calls int
	bad   string
}

func (c *countingClaude) ChatFiles(ctx context.Context, acc domain.Account, cs []domain.Chat) ([]app.ChatFiles, error) {
	c.calls++
	for _, chat := range cs {
		if c.calls > 1 && chat.ID == c.bad {
			return nil, errors.New("no se puede mirar")
		}
	}
	return c.Tool.ChatFiles(ctx, acc, cs)
}

// N1: la limpieza pregunta una vez para la vista previa y otra antes de mover,
// sean las que sean; si una falla, la busca sin volver a mirarlas todas una a
// una, y mueve las demás.
func TestPruneLinear(t *testing.T) {
	const n = 64
	for name, tc := range map[string]struct {
		bad  string
		max  int
		kept int
	}{"bien": {max: 2}, "una falla": {bad: fmt.Sprintf("%08d-0000-4000-8000-000000000000", 20), max: 2 + 2*7, kept: 1}} {
		t.Run(name, func(t *testing.T) {
			w := newChatWorld(t)
			for i := range n {
				w.claude("default", fmt.Sprintf("%08d-0000-4000-8000-000000000000", i), wProj, 400*24*time.Hour)
			}
			tool := &countingClaude{Tool: claude.New(claude.Options{Bin: "claude"}), bad: tc.bad}
			reg, err := tools.New(tool)
			if err != nil {
				t.Fatal(err)
			}
			chats := w.buildWith(reg, w.store)
			res, err := chats.Prune(context.Background(), app.PruneRequest{List: app.ChatListRequest{All: true,
				Target: app.Target{Tool: domain.ToolClaude}, OlderThan: 300 * 24 * time.Hour}}, gate(true))
			if err != nil || len(res.Moved) != n-tc.kept || len(res.Preview.Kept) != tc.kept {
				t.Fatalf("%d movidas, %d se quedan, %v", len(res.Moved), len(res.Preview.Kept), err)
			}
			if tool.calls > tc.max {
				t.Errorf("%d llamadas para %d conversaciones (máximo %d)", tool.calls, n, tc.max)
			}
		})
	}
}
