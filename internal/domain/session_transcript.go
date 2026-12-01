package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

// Tipos de ChatMessage.
const (
	MsgText       = "text"
	MsgThinking   = "thinking"
	MsgToolUse    = "tool_use"
	MsgToolResult = "tool_result"
	MsgSystem     = "system" // lo que añadió la herramienta, no la persona
)

// Papeles de ChatMessage.
const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleSystem    = "system"
	RoleTool      = "tool" // el resultado de una herramienta
)

// MaxMessageText es lo más que se guarda del texto de un mensaje.
const MaxMessageText = 16 << 10

// maxToolName es lo más largo que se guarda del nombre de una herramienta.
const maxToolName = 200

// ChatMessage es un mensaje de una conversación, tal como está en su
// registro: Text y ToolName no son confiables (se sanean al mostrarlos).
type ChatMessage struct {
	N         int // posición en la conversación, desde 1
	Role      string
	At        time.Time
	Kind      string
	Text      string
	ToolName  string
	Truncated bool
	Sidechain bool // de un subagente
}

// Cut recorta Text a MaxMessageText, y ToolName, sin partir un carácter.
func (m ChatMessage) Cut() ChatMessage {
	if len(m.ToolName) > maxToolName {
		m.ToolName = strings.ToValidUTF8(strings.Clone(m.ToolName[:maxToolName]), "")
	}
	if len(m.Text) <= MaxMessageText {
		return m
	}
	n := MaxMessageText
	for n > 0 && !utf8.RuneStart(m.Text[n]) {
		n--
	}
	m.Text, m.Truncated = strings.Clone(m.Text[:n]), true // sin retener el texto entero
	return m
}

// Transcript es una página de una conversación.
type Transcript struct {
	Messages []ChatMessage
	// Total son los mensajes de la conversación (-1: no se leyó hasta el
	// final) y More, que hay más después de esta página.
	Total int
	More  bool
	// BadLines son las líneas ilegibles o demasiado largas que se saltaron.
	BadLines int
}
