package codex

import (
	"context"
	"encoding/json"
	"hash/maphash"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/jsonlog"
)

// ReadTranscript (app.TranscriptReader) lee el rollout. Los de sus
// subagentes son otros archivos y no entran.
func (t *Tool) ReadTranscript(ctx context.Context, _ domain.Account, c domain.Chat, p app.TranscriptPage) (*domain.Transcript, error) {
	tr := &transcript{}
	return jsonlog.ReadPage(ctx, c.Log, p, func(line []byte) ([]domain.ChatMessage, bool) {
		_, ms, ok := tr.parse(line)
		return ms, ok
	})
}

const (
	// maxToolIDs es de cuántos usos de herramienta se recuerda el nombre.
	maxToolIDs = 100_000
	// maxPending es cuántos mensajes sin pareja se recuerdan.
	maxPending = 100_000
)

// transcript convierte las líneas, en orden, en mensajes. Codex escribe lo
// que dicen la persona y el agente dos veces, como response_item y como
// event_msg (y no siempre las dos): se queda con la primera.
type transcript struct {
	tools   map[string]string
	pending map[uint64]int // huella → cuántas veces llegó sin su pareja
	seed    maphash.Seed
}

// rolloutLine es lo que interesa de una línea.
type rolloutLine struct {
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`
	Payload   struct {
		Type      string          `json:"type"`
		Role      string          `json:"role"`
		Name      string          `json:"name"`
		CallID    string          `json:"call_id"`
		Model     string          `json:"model"`
		Message   json.RawMessage `json:"message"`
		Content   json.RawMessage `json:"content"`
		Summary   json.RawMessage `json:"summary"`
		Arguments json.RawMessage `json:"arguments"`
		Input     json.RawMessage `json:"input"`
		Action    json.RawMessage `json:"action"`
		Output    json.RawMessage `json:"output"`
		Item      *struct {
			Type    string          `json:"type"`
			Content json.RawMessage `json:"content"`
			Text    string          `json:"text"`
		} `json:"item"`
		Git struct {
			Branch string `json:"branch"`
		} `json:"git"`
	} `json:"payload"`
}

// parse da la línea y sus mensajes; false si no se entiende.
func (t *transcript) parse(b []byte) (l rolloutLine, ms []domain.ChatMessage, ok bool) {
	if !jsonlog.Decode(b, &l) {
		return l, nil, false
	}
	var m domain.ChatMessage
	switch l.Type {
	case "response_item":
		m = t.item(l)
	case "event_msg":
		m = eventMessage(l)
	case "compacted":
		m = domain.ChatMessage{Role: domain.RoleSystem, Kind: domain.MsgSystem, Text: anyText(l.Payload.Message)}
	}
	if m.Text == "" && m.Kind != domain.MsgToolUse && m.Kind != domain.MsgToolResult {
		return l, nil, true
	}
	if m.Kind == domain.MsgText && t.twin(l.Type, m) {
		return l, nil, true
	}
	m.At, _ = time.Parse(time.RFC3339Nano, l.Timestamp)
	return l, []domain.ChatMessage{m}, true
}

// item convierte un response_item.
func (t *transcript) item(l rolloutLine) domain.ChatMessage {
	p := l.Payload
	switch {
	case p.Type == "message":
		return message(p.Role, anyText(p.Content))
	case p.Type == "reasoning":
		return domain.ChatMessage{Role: domain.RoleAssistant, Kind: domain.MsgThinking, Text: anyText(p.Summary)}
	case strings.HasSuffix(p.Type, "_call_output"), p.Type == "tool_search_output":
		name := t.tools[p.CallID]
		delete(t.tools, p.CallID)
		return domain.ChatMessage{Role: domain.RoleTool, Kind: domain.MsgToolResult, ToolName: name, Text: anyText(p.Output)}
	case strings.HasSuffix(p.Type, "_call"):
		return t.call(l)
	}
	return domain.ChatMessage{}
}

// call convierte el uso de una herramienta.
func (t *transcript) call(l rolloutLine) domain.ChatMessage {
	p := l.Payload
	name := p.Name
	if name == "" {
		name = strings.TrimSuffix(p.Type, "_call")
	}
	if t.tools == nil {
		t.tools = map[string]string{}
	}
	if len(t.tools) < maxToolIDs && len(p.CallID) <= 200 && len(name) <= 200 {
		t.tools[p.CallID] = name
	}
	m := domain.ChatMessage{Role: domain.RoleAssistant, Kind: domain.MsgToolUse, ToolName: name}
	for _, raw := range []json.RawMessage{p.Arguments, p.Input, p.Action} {
		if m.Text == "" {
			m.Text = anyText(raw)
		}
	}
	return m
}

// message es un mensaje con papel: lo que Codex mete como mensaje de la
// persona (AGENTS.md, el entorno…) es del sistema.
func message(role, text string) domain.ChatMessage {
	switch {
	case role == domain.RoleAssistant:
		return domain.ChatMessage{Role: role, Kind: domain.MsgText, Text: text}
	case role == domain.RoleUser && !injected(text):
		return domain.ChatMessage{Role: role, Kind: domain.MsgText, Text: text}
	}
	return domain.ChatMessage{Role: domain.RoleSystem, Kind: domain.MsgSystem, Text: text}
}

// injected dice si un mensaje «de la persona» lo escribió Codex.
func injected(text string) bool {
	if instructionText.MatchString(text) {
		return true
	}
	text = strings.TrimSpace(text)
	for _, tag := range systemTags {
		if strings.HasPrefix(text, tag) {
			return true
		}
	}
	return false
}

// eventMessage es lo que dijeron la persona o el agente según un event_msg
// (vacío si es otra cosa).
func eventMessage(l rolloutLine) domain.ChatMessage {
	p := l.Payload
	switch {
	case p.Type == "user_message":
		return message(domain.RoleUser, anyText(p.Message))
	case p.Type == "agent_message":
		return message(domain.RoleAssistant, anyText(p.Message))
	case p.Type != "item_completed" || p.Item == nil:
	case p.Item.Type == "UserMessage":
		return message(domain.RoleUser, anyText(p.Item.Content))
	case p.Item.Type == "AgentMessage":
		return message(domain.RoleAssistant, p.Item.Text+anyText(p.Item.Content))
	}
	return domain.ChatMessage{}
}

// twin dice si m ya llegó por el otro camino (response_item o event_msg).
func (t *transcript) twin(from string, m domain.ChatMessage) bool {
	if t.pending == nil {
		t.pending, t.seed = map[uint64]int{}, maphash.MakeSeed()
	}
	key := func(src string) uint64 {
		return maphash.String(t.seed, src+"\x00"+m.Role+"\x00"+strings.TrimSpace(m.Text))
	}
	other := "event_msg"
	if from == other {
		other = "response_item"
	}
	if k := key(other); t.pending[k] > 0 {
		if t.pending[k]--; t.pending[k] == 0 {
			delete(t.pending, k)
		}
		return true
	}
	if len(t.pending) < maxPending {
		t.pending[key(from)]++
	}
	return false
}

// anyText es el texto de un valor: un texto, una lista de bloques (los de
// texto) o, si es otra cosa, su JSON.
func anyText(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &blocks) != nil {
		return string(raw)
	}
	var parts []string
	for _, b := range blocks {
		switch {
		case b.Text != "":
			parts = append(parts, b.Text)
		case strings.HasSuffix(b.Type, "_image") || b.Type == "image":
			parts = append(parts, "[imagen]")
		}
	}
	return strings.Join(parts, "\n")
}
