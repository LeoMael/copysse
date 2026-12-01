package claude

import (
	"bytes"
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// maxPromptRunes es el largo máximo que se guarda de FirstPrompt y LastPrompt.
const maxPromptRunes = 200

// userMessage se decodifica aparte y solo mientras falta FirstPrompt, para
// no copiar el contenido de cada mensaje.
type userMessage struct {
	Message struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

// userPrompt devuelve el texto de un mensaje del usuario o "" si es una
// orden, su salida o un recordatorio del sistema.
func userPrompt(b []byte) string {
	var m userMessage
	if json.Unmarshal(b, &m) != nil {
		return ""
	}
	text := strings.TrimSpace(contentText(m.Message.Content))
	for _, skip := range []string{"<command-", "<local-command-", "<system-reminder>"} {
		if strings.HasPrefix(text, skip) {
			return ""
		}
	}
	return cleanPrompt(text)
}

// contentText une el texto de un content que puede ser string o lista de bloques.
func contentText(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return ""
	}
	if raw[0] == '"' {
		var s string
		if json.Unmarshal(raw, &s) == nil {
			return s
		}
		return ""
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &blocks) != nil {
		return ""
	}
	var parts []string
	for _, bl := range blocks {
		if bl.Type == "text" && bl.Text != "" {
			parts = append(parts, bl.Text)
		}
	}
	return strings.Join(parts, "\n")
}

// cleanPrompt colapsa espacios y recorta a maxPromptRunes.
func cleanPrompt(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= maxPromptRunes {
		return s
	}
	n := 0
	for i := range s {
		if n == maxPromptRunes {
			return strings.Clone(s[:i]) // sin retener el mensaje entero
		}
		n++
	}
	return s
}
