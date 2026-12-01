package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"copysse/internal/domain"
)

// ChatsDeps son las dependencias de Chats. Todas son obligatorias salvo
// Clock (nil = la hora del sistema). Servers, Keys y State son solo lo
// guardado en este equipo: Chats nunca se conecta.
type ChatsDeps struct {
	Tools    ToolSource
	Accounts AccountLookup
	Procs    ProcessLister
	Records  HandoffRecords // traspasos de este equipo
	Here     HandoffsHere   // traspasos que llegaron a este equipo
	Servers  ServerRepo
	Keys     SpaceKeys
	State    HubState
	Trash    TrashStore
	Rand     func() string // 8 cifras hexadecimales (ids de la papelera)
	Clock    func() time.Time
}

// Chats gestiona las conversaciones de este equipo: listarlas, leerlas y
// moverlas a la papelera. Se construye con NewChats.
type Chats struct{ d ChatsDeps }

// NewChats valida las dependencias y construye el servicio.
func NewChats(d ChatsDeps) (*Chats, error) {
	err := requireDeps("Chats", has("Tools", d.Tools != nil), has("Accounts", d.Accounts != nil), has("Procs", d.Procs != nil),
		has("Records", d.Records != nil), has("Here", d.Here != nil), has("Servers", d.Servers != nil),
		has("Keys", d.Keys != nil), has("State", d.State != nil), has("Trash", d.Trash != nil), has("Rand", d.Rand != nil))
	if err != nil {
		return nil, err
	}
	return &Chats{d: d}, nil
}

func (c *Chats) now() time.Time { return clockNow(c.d.Clock) }

// ChatRow es una conversación de este equipo con su estado.
type ChatRow struct {
	Chat    domain.Chat
	Account domain.Account
	State   string           // domain.ChatOpen, ChatHandedOff o ChatIdle
	Open    *domain.OpenChat // abierta ahora
	Handoff *ChatHandoff     // algún traspaso de este equipo
	Hub     *ChatHub         // subida, según este equipo
	// Subagents son los de sus subagentes que van con ella a la papelera
	// (solo en TrashPreview).
	Subagents []string
}

// Ref nombra la conversación sin ambigüedad.
func (r ChatRow) Ref() ChatRef {
	return ChatRef{Tool: r.Chat.Tool, Account: r.Account.Name, ID: r.Chat.ID}
}

// ChatHandoff es el traspaso de una conversación.
type ChatHandoff struct {
	ID     string
	Server string // "" = llegó a este equipo
}

// ChatHub es lo que este equipo sabe de la copia del servidor, sin
// conectarse. Status compara solo el tamaño del registro con el de la última
// sincronización: SyncUpToDate o SyncLocalNewer.
type ChatHub struct {
	Server string
	Space  string
	Status SyncStatus
}

// ChatRef elige una conversación. Sin Tool o Account se busca en todas; ID
// puede ser el principio (8 caracteres o más) o «herramienta:id».
type ChatRef struct {
	Tool    domain.ToolID
	Account string
	ID      string
}

// chatScope es una cuenta en la que mirar.
type chatScope struct {
	tool Tool
	acc  domain.Account
}

// key identifica una conversación dentro de este equipo.
type chatKey struct {
	tool    domain.ToolID
	account string
	id      string
}

func (r ChatRow) key() chatKey { return chatKey{r.Chat.Tool, r.Account.Name, r.Chat.ID} }

// scopes son las cuentas de tg: sin Tool, todas las herramientas con
// conversaciones; sin Account, todas las suyas.
func (c *Chats) scopes(ctx context.Context, tg Target) ([]chatScope, error) {
	var out []chatScope
	for _, t := range c.d.Tools.All() {
		if _, ok := As[SessionCatalog](t); !ok || tg.Tool != "" && t.ID() != tg.Tool {
			continue
		}
		accs, err := c.accounts(ctx, t.ID(), tg.Account)
		if errors.Is(err, ErrUnknownAccount) && tg.Tool == "" {
			continue // la cuenta nombrada es de otra herramienta
		}
		if err != nil {
			return nil, fmt.Errorf("cuentas de %s: %w", t.ID(), err)
		}
		for _, a := range accs {
			out = append(out, chatScope{t, a})
		}
	}
	switch {
	case len(out) > 0:
		return out, nil
	case tg.Tool == "":
		return nil, usageError("no hay ninguna cuenta %s", tg.Account)
	}
	if _, err := lookupTool(c.d.Tools, tg.Tool); err != nil {
		return nil, err
	}
	return nil, c.unsupported(tg.Tool, "ver las conversaciones")
}

func (c *Chats) accounts(ctx context.Context, tool domain.ToolID, name string) ([]domain.Account, error) {
	if name == "" {
		return c.d.Accounts.ListAccounts(ctx, tool)
	}
	acc, err := c.d.Accounts.Resolve(ctx, tool, name)
	return []domain.Account{acc}, err
}

// unsupported es el error de una herramienta que no sabe hacer what.
func (c *Chats) unsupported(tool domain.ToolID, what string) error {
	return &chatUnsupportedError{msg: fmt.Sprintf("%s no está disponible para %s", what, toolName(c.d.Tools, tool))}
}

// absent dice si la herramienta no está instalada (para no avisar de lo que
// no se pudo leer de ella).
func absent(ctx context.Context, t Tool) bool {
	_, ok := t.Detect(ctx)
	return !ok
}
