package codex

import (
	"bytes"
	"encoding/json"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// maxPromptRunes es el largo máximo que se guarda de FirstPrompt.
const maxPromptRunes = 200

// metaLine es lo que interesa de la primera línea del rollout.
type metaLine struct {
	Type    string `json:"type"`
	Payload struct {
		ID         string          `json:"id"`
		Timestamp  string          `json:"timestamp"`
		Cwd        string          `json:"cwd"`
		CLIVersion string          `json:"cli_version"`
		Originator string          `json:"originator"`
		Source     json.RawMessage `json:"source"`
		Parent     string          `json:"parent_thread_id"`
	} `json:"payload"`
}

// promptLine reconoce el primer mensaje del usuario en sus dos formas:
// event_msg/user_message (versiones antiguas) y event_msg/item_completed con
// item.type "UserMessage" (versiones nuevas).
type promptLine struct {
	Type    string `json:"type"`
	Payload struct {
		Type    string `json:"type"`
		Message string `json:"message"`
		Item    *struct {
			Type    string `json:"type"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"item"`
	} `json:"payload"`
}

// scanMeta lee la cabecera session_meta; true si ya no hay que seguir (los
// subagentes no tienen mensaje propio del usuario).
func (r *rollout) scanMeta(b []byte) bool {
	var m metaLine
	if err := json.Unmarshal(b, &m); err != nil {
		r.BadLines++
		return false
	}
	if m.Type != "session_meta" {
		return false
	}
	p := m.Payload
	r.MetaID, r.Cwd, r.CLIVersion, r.Originator, r.ParentID = p.ID, p.Cwd, p.CLIVersion, p.Originator, p.Parent
	if t, err := time.Parse(time.RFC3339Nano, p.Timestamp); err == nil {
		r.StartedAt = t
	}
	r.Source = sourceString(p.Source)
	return r.ParentID != ""
}

// scanPrompt busca el primer mensaje del usuario; true si lo encontró.
func (r *rollout) scanPrompt(b []byte) bool {
	if !bytes.Contains(b, []byte(`"user_message"`)) && !bytes.Contains(b, []byte(`"UserMessage"`)) {
		return false
	}
	var l promptLine
	if err := json.Unmarshal(b, &l); err != nil {
		r.BadLines++
		return false
	}
	text := strings.TrimSpace(promptText(l))
	if text == "" {
		return false
	}
	r.FirstPrompt = cleanPrompt(text)
	return true
}

func promptText(l promptLine) string {
	if l.Type != "event_msg" {
		return ""
	}
	p := l.Payload
	switch {
	case p.Type == "user_message":
		return p.Message
	case p.Type == "item_completed" && p.Item != nil && p.Item.Type == "UserMessage":
		var parts []string
		for _, c := range p.Item.Content {
			if c.Text != "" {
				parts = append(parts, c.Text)
			}
		}
		return strings.Join(parts, "\n")
	}
	return ""
}

// sourceString convierte payload.source ("cli", "vscode" o {"subagent":…}).
func sourceString(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil {
		return ""
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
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
