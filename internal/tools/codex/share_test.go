package codex

import (
	"encoding/json"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// A1 e I1: el filtro de un grupo tapa el AGENTS.md y las instrucciones de la
// persona, quita el prompt de sistema y la cuenta de session_meta y las
// credenciales del remoto, y deja la conversación igual.
func TestShareFilter(t *testing.T) {
	tool := &Tool{}
	st := &app.ShareStats{}
	f := tool.ShareFilter(bundleSessions+"2026/11/26/rollout-x.jsonl", app.ShareRules{Stats: st})
	msg := `{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"arregla <b>"}]}}`
	if got := string(f([]byte(msg))); got != msg {
		t.Fatalf("la conversación cambió: %s", got)
	}
	cases := []struct{ in, gone, kept string }{
		{`{"type":"session_meta","payload":{"id":"i","cwd":"/p","base_instructions":{"text":"SISTEMA"},"creator_user_id":"U-1",` +
			`"creator_account_id":"A-1","instructions":"VIEJAS","git":{"repository_url":"https://tok:ghp_X@github.com/o/r.git"}}}`,
			"SISTEMA", `"id":"i"`},
		{`{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text",` +
			`"text":"# AGENTS.md instructions for /p\n\nMI-AGENTS"}]}}`, "MI-AGENTS", `"type":"input_text"`},
		{`{"type":"response_item","payload":{"type":"message","role":"developer","content":[{"type":"input_text","text":"MIS-REGLAS"},` +
			`{"type":"input_text","text":"<permissions instructions>sandbox</permissions instructions>"}]}}`, "MIS-REGLAS", "sandbox"},
		{`{"type":"world_state","timestamp":"t","payload":{"state":"OPACO"}}`, "OPACO", `"timestamp":"t"`},
	}
	for _, c := range cases {
		got := string(f([]byte(c.in)))
		if strings.Contains(got, c.gone) || !strings.Contains(got, c.kept) || !json.Valid([]byte(got)) {
			t.Errorf("%s\n→ %s", c.in, got)
		}
	}
	for _, marker := range []string{domain.ShareMarker, "[omitido al compartir con el grupo]"} {
		again := &app.ShareStats{}
		g := tool.ShareFilter(bundleSessions+"x.jsonl", app.ShareRules{Stats: again})
		for _, line := range []string{
			`{"type":"response_item","payload":{"type":"message","role":"developer","content":[{"type":"input_text","text":"` + marker + `"}]}}`,
			`{"type":"world_state","payload":{"state":"` + marker + `"}}`,
		} {
			if got := string(g([]byte(line))); got != line || again.Memory != 0 || len(again.Other) != 0 {
				t.Errorf("lo ya tapado con %q se volvió a tapar: %s %+v", marker, got, again)
			}
		}
	}
	meta := string(f([]byte(cases[0].in)))
	for _, gone := range []string{"U-1", "A-1", "VIEJAS", "ghp_X"} {
		if strings.Contains(meta, gone) {
			t.Errorf("session_meta lleva %s: %s", gone, meta)
		}
	}
	if !strings.Contains(meta, "github.com/o/r.git") {
		t.Errorf("el remoto sin credenciales sí viaja: %s", meta)
	}
	kept := &app.ShareStats{}
	g := tool.ShareFilter(bundleSessions+"x.jsonl", app.ShareRules{WithMemory: true, Stats: kept})
	if got := string(g([]byte(cases[1].in))); !strings.Contains(got, "MI-AGENTS") || kept.KeptMemory != 1 {
		t.Fatalf("con --with-memory: %s", got)
	}
}
