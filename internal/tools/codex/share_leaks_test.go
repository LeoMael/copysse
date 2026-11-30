package codex

import (
	"encoding/json"
	"strings"
	"testing"

	"copysse/internal/app"
)

func shareRun(t *testing.T, r app.ShareRules, lines ...string) string {
	t.Helper()
	f := (&Tool{}).ShareFilter(bundleSessions+"x.jsonl", r)
	var out []string
	for _, l := range lines {
		if got := f([]byte(l)); got != nil {
			if !json.Valid(got) {
				t.Errorf("no es JSON: %s", got)
			}
			out = append(out, string(got))
		}
	}
	return strings.Join(out, "\n")
}

// H3: lo que se escapaba en los rollouts (LEAK-n) y lo que debe quedar.
func TestShareLeaks(t *testing.T) {
	lines := []string{
		`{"type":"session_meta","payload":{"id":"KEEP-1","account_scoped":true,"user_instructions":"LEAK-1","creator_user_id":"LEAK-2","git":{"account_id":"LEAK-3"}}}`,
		`{"type":"turn_context","payload":{"cwd":"KEEP-2","user_instructions":"LEAK-4","developer_instructions":"LEAK-5","collaboration_mode":{"mode":"KEEP-3","settings":{"model":"KEEP-4","developer_instructions":"LEAK-6"}}}}`,
		`{"type":"event_msg","payload":{"type":"thread_settings_applied","thread_settings":{"developer_instructions":"LEAK-7","collaboration_mode":{"settings":{"developer_instructions":"LEAK-8"}}}}}`,
		`{"type":"compacted","payload":{"message":"KEEP-5","replacement_history":[{"type":"message","role":"developer","content":[{"type":"input_text","text":"LEAK-9"},{"type":"input_text","text":"<permissions instructions>KEEP-6"}]},{"type":"message","role":"user","content":[{"type":"input_text","text":"# AGENTS.md instructions for /p LEAK-10"}]},{"type":"message","role":"user","content":[{"type":"input_text","text":"KEEP-7"}]}]}}`,
		`{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"<INSTRUCTIONS>\nLEAK-11"},{"type":"input_text","text":"<skill>\n<name>x</name>\nLEAK-12"}]}}`,
		`{"type":"event_msg","payload":{"type":"item_completed","item":{"changes":{"/p/AGENTS.md":{"type":"update","unified_diff":"LEAK-13","move_path":null},"/p/a.go":{"type":"update","unified_diff":"KEEP-8"}}}}}`,
		`{"type":"response_item","payload":{"type":"custom_tool_call","name":"apply_patch","input":"*** Begin Patch\n*** Update File: AGENTS.md\n@@\n-LEAK-14\n*** Add File: b.go\n+KEEP-9\n*** Add File: /h/.codex/memories/m.md\n+LEAK-15\n*** End Patch"}}`,
		`{"type":"response_item","payload":{"type":"function_call","name":"shell","arguments":"{\"command\":[\"apply_patch\",\"*** Begin Patch\\n*** Update File: AGENTS.md\\n-LEAK-16\\n*** End Patch KEEP-10\"]}"}}`,
		`{"type":"response_item","payload":{"type":"function_call","name":"shell","arguments":"{\"command\":[\"*** Update File: AGENTS.md\\n-LEAK-17\"]}"}}`,
		`{"type":"compacted","payload":{"message":"LEAK-18`,
	}
	st := &app.ShareStats{}
	got := shareRun(t, app.ShareRules{Stats: st}, lines...)
	for _, l := range strings.Split(got, "\n") {
		if strings.Contains(l, "LEAK-") {
			t.Errorf("se escapa %s", l)
		}
		var rec struct {
			Payload struct{ Arguments string }
		}
		if err := json.Unmarshal([]byte(l), &rec); err != nil || (rec.Payload.Arguments != "" && !json.Valid([]byte(rec.Payload.Arguments))) {
			t.Errorf("argumentos rotos: %v %s", err, l)
		}
	}
	for _, keep := range []string{"KEEP-1", "KEEP-2", "KEEP-3", "KEEP-4", "KEEP-5", "KEEP-6", "KEEP-7", "KEEP-8", "KEEP-9", "KEEP-10",
		`"account_scoped":true`, "AGENTS.md", `"move_path":null`} {
		if !strings.Contains(got, keep) {
			t.Errorf("falta %s", keep)
		}
	}
	if st.Invalid != 1 || st.Identity != 2 || st.Memory == 0 || strings.Count(got, "\n")+2 != len(lines) {
		t.Errorf("%+v", st)
	}
	again := &app.ShareStats{}
	if twice := shareRun(t, app.ShareRules{Stats: again}, strings.Split(got, "\n")...); twice != got || !again.Empty() {
		t.Errorf("filtrar otra vez cambió algo: %+v\n%s", again, twice)
	}
}

// R5: rutas con comillas, archivos renombrados y marcas citadas dentro del
// contenido; con los saltos reales, escapados o escapados dos veces.
func TestSharePatches(t *testing.T) {
	esc := strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\r", `\r`, `"`, `\"`)
	for name, p := range map[string]string{
		"apóstrofo":   "*** Begin Patch\n*** Add File: l'app/AGENTS.md\n+LEAK\n*** Add File: b.go\n+KEEP\n*** End Patch",
		"comillas":    "*** Begin Patch\n*** Add File: la \"app\"/`x`/AGENTS.md\n+LEAK\n*** Add File: b.go\n+KEEP\n*** End Patch",
		"renombrado":  "*** Begin Patch\n*** Update File: notas.md\n*** Move to: l'app/AGENTS.md\n@@\n+LEAK\n*** Add File: b.go\n+KEEP\n*** End Patch",
		"a otro":      "*** Begin Patch\n*** Update File: AGENTS.md\n*** Move to: notas.md\n@@\n+LEAK\n*** Add File: b.go\n+KEEP\n*** End Patch",
		"fin citado":  "*** Begin Patch\n*** Add File: AGENTS.md\n+usa *** End Patch al final\n+LEAK\n*** Add File: b.go\n+KEEP\n*** End Patch",
		"otro citado": "*** Begin Patch\n*** Add File: AGENTS.md\n+usa *** Add File: x.go\n+\\n*** End Patch\n+LEAK\n*** Add File: b.go\n+KEEP\n*** End Patch",
		"crlf":        "*** Begin Patch\r\n*** Add File: AGENTS.md\r\n+LEAK\r\n*** Add File: b.go\r\n+KEEP\r\n*** End Patch",
	} {
		for level, in := range []string{p, esc.Replace(p), esc.Replace(esc.Replace(p))} {
			line, _ := json.Marshal(map[string]any{"type": "response_item", "payload": map[string]any{"type": "custom_tool_call", "name": "apply_patch", "input": in}})
			got := shareRun(t, app.ShareRules{Stats: &app.ShareStats{}}, string(line))
			if strings.Contains(got, "LEAK") || !strings.Contains(got, "KEEP") {
				t.Errorf("%s, nivel %d: %s", name, level, got)
			}
			again := &app.ShareStats{}
			if twice := shareRun(t, app.ShareRules{Stats: again}, got); twice != got || !again.Empty() {
				t.Errorf("%s, nivel %d, otra vez: %s", name, level, twice)
			}
		}
	}
}

func TestShareKeepsConversation(t *testing.T) {
	lines := []string{
		`{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"mi AGENTS.md dice <INSTRUCTIONS>"}]}}`,
		`{"type":"response_item","payload":{"type":"custom_tool_call","name":"apply_patch","input":"*** Begin Patch\n*** Update File: docs/agents.md\n+x\n*** End Patch"}}`,
		`{"type":"response_item","payload":{"type":"function_call","name":"mcp","arguments":"{\"account_id\":\"a\"}"}}`,
		`{"type":"event_msg","payload":{"type":"mcp_tool_call_end","result":{"account_id":"a","email":"e"}}}`,
		`{"type":"turn_context","payload":{"collaboration_mode":{"settings":{"developer_instructions":null}}}}`,
	}
	st := &app.ShareStats{}
	if got := shareRun(t, app.ShareRules{Stats: st}, lines...); got != strings.Join(lines, "\n") || !st.Empty() {
		t.Errorf("%+v\n%s", st, got)
	}
}

// B1: el nombre del chat, sin posibles secretos, en el índice y en el rollout.
func TestShareTitles(t *testing.T) {
	r := app.ShareRules{Stats: &app.ShareStats{}, Redact: func(s string) string { return strings.ReplaceAll(s, "LLAVE", "[x]") }}
	f := (&Tool{}).ShareFilter(bundleIndex, r)
	if got := string(f([]byte(`{"id":"i","thread_name":"a LLAVE","updated_at":"u"}`))); strings.Contains(got, "LLAVE") || !strings.Contains(got, `"id":"i"`) {
		t.Error(got)
	}
	got := shareRun(t, r, `{"type":"event_msg","payload":{"type":"thread_name_updated","thread_name":"LLAVE"}}`,
		`{"type":"event_msg","payload":{"type":"user_message","message":"LLAVE"}}`)
	if strings.Count(got, "LLAVE") != 1 {
		t.Error(got)
	}
	if (&Tool{}).ShareFilter("otro", r) != nil {
		t.Error("filtra lo que no es suyo")
	}
}
