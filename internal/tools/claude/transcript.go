package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/jsonlog"
)

// ReadTranscript (app.TranscriptReader) lee el .jsonl. Los subagentes que
// guardan su registro aparte (carpeta hermana) no entran.
func (t *Tool) ReadTranscript(ctx context.Context, _ domain.Account, c domain.Chat, p app.TranscriptPage) (*domain.Transcript, error) {
	tr := &transcript{}
	return jsonlog.ReadPage(ctx, c.Log, p, func(line []byte) ([]domain.ChatMessage, bool) {
		_, ms, ok := tr.parse(line)
		return ms, ok
	})
}

// maxToolIDs es de cuántos usos de herramienta se recuerda el nombre.
const maxToolIDs = 100_000

// transcript convierte las líneas, en orden, en mensajes: recuerda el
// nombre de cada uso de herramienta para su resultado.
type transcript struct{ tools map[string]string }

// entryLine es lo que interesa de una línea del registro.
type entryLine struct {
	Type             string          `json:"type"`
	Timestamp        string          `json:"timestamp"`
	GitBranch        string          `json:"gitBranch"`
	IsMeta           bool            `json:"isMeta"`
	IsSidechain      bool            `json:"isSidechain"`
	IsCompactSummary bool            `json:"isCompactSummary"`
	Content          json.RawMessage `json:"content"` // system
	Message          struct {
		Model   string          `json:"model"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

// block es un bloque de contenido.
type block struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	Thinking  string          `json:"thinking"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
}

// systemPrefixes empiezan lo que Claude Code mete como mensaje del usuario.
var systemPrefixes = []string{"<command-", "<local-command-", "<system-reminder>"}

// parse da la línea y sus mensajes; false si no se entiende.
func (t *transcript) parse(b []byte) (l entryLine, ms []domain.ChatMessage, ok bool) {
	if !jsonlog.Decode(b, &l) {
		return l, nil, false
	}
	at, _ := time.Parse(time.RFC3339Nano, l.Timestamp)
	switch l.Type {
	case "system":
		ms = []domain.ChatMessage{{Role: domain.RoleSystem, Kind: domain.MsgSystem, Text: contentText(l.Content)}}
	case "user", "assistant":
		ms = t.message(l)
	}
	out := ms[:0]
	for _, m := range ms {
		if m.Text != "" || m.Kind == domain.MsgToolUse || m.Kind == domain.MsgToolResult {
			m.At, m.Sidechain = at, l.IsSidechain
			out = append(out, m)
		}
	}
	return l, out, true
}

// message son los mensajes de un turno, uno por bloque.
func (t *transcript) message(l entryLine) []domain.ChatMessage {
	system := l.IsMeta || l.IsCompactSummary
	var out []domain.ChatMessage
	for _, bl := range chatBlocks(l.Message.Content) {
		m := t.block(l.Type, bl)
		if m.Kind == domain.MsgText && l.Type == domain.RoleUser && (system || systemText(m.Text)) {
			m.Role, m.Kind = domain.RoleSystem, domain.MsgSystem
		}
		out = append(out, m)
	}
	return out
}

// block convierte un bloque; sin texto que enseñar, un mensaje vacío.
func (t *transcript) block(role string, bl block) domain.ChatMessage {
	m := domain.ChatMessage{Role: role, Kind: domain.MsgText}
	switch bl.Type {
	case "text":
		m.Text = bl.Text
	case "thinking":
		m.Kind, m.Text = domain.MsgThinking, bl.Thinking
	case "tool_use", "server_tool_use":
		t.remember(bl)
		m.Kind, m.ToolName, m.Text = domain.MsgToolUse, bl.Name, compactJSON(bl.Input)
	case "tool_result":
		m.Role, m.Kind, m.ToolName, m.Text = domain.RoleTool, domain.MsgToolResult, t.tools[bl.ToolUseID], resultText(bl.Content)
		delete(t.tools, bl.ToolUseID)
	case "image", "document":
		m.Text = attachmentText[bl.Type]
	}
	return m
}

// attachmentText es lo que se enseña de un adjunto.
var attachmentText = map[string]string{"image": "[imagen]", "document": "[documento]"}

func (t *transcript) remember(bl block) {
	if t.tools == nil {
		t.tools = map[string]string{}
	}
	if len(t.tools) < maxToolIDs && len(bl.ID) <= 200 && len(bl.Name) <= 200 {
		t.tools[bl.ID] = bl.Name
	}
}

// chatBlocks son los bloques de un content (un texto suelto es uno de texto).
func chatBlocks(raw json.RawMessage) []block {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil
	}
	if raw[0] == '"' {
		return []block{{Type: "text", Text: contentText(raw)}}
	}
	var out []block
	_ = json.Unmarshal(raw, &out)
	return out
}

// resultText es el texto de un resultado, con sus adjuntos nombrados.
func resultText(raw json.RawMessage) string {
	var parts []string
	for _, bl := range chatBlocks(raw) {
		if s := bl.Text + attachmentText[bl.Type]; s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, "\n")
}

func systemText(s string) bool {
	s = strings.TrimSpace(s)
	for _, p := range systemPrefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func compactJSON(raw json.RawMessage) string {
	var b bytes.Buffer
	if len(raw) == 0 || json.Compact(&b, raw) != nil {
		return ""
	}
	return b.String()
}
