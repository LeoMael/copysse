package claude

import (
	"encoding/json"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// A1: el filtro de un grupo deja la conversación byte a byte, tapa las
// instrucciones, la memoria y el contexto que Claude Code añade solo, quita
// la cuenta y conserva cada línea como JSON válido con su uuid y parentUuid.
func TestShareFilter(t *testing.T) {
	tool := &Tool{}
	if tool.ShareFilter("claude/memory", app.ShareRules{Stats: &app.ShareStats{}}) != nil {
		t.Fatal("la memoria (ya confirmada con --with-memory) no se filtra")
	}
	st := &app.ShareStats{}
	f := tool.ShareFilter("claude/session/x.jsonl", app.ShareRules{Stats: st})
	user := `{"type":"user","uuid":"a","parentUuid":null,"message":{"role":"user","content":"hola <b>"}}`
	if got := string(f([]byte(user))); got != user {
		t.Fatalf("la conversación cambió: %s", got)
	}
	cases := []struct{ in, gone, kept string }{
		{`{"type":"attachment","uuid":"b","parentUuid":"a","attachment":{"type":"instructions","files":[{"path":"p","content":"SECRETO-MD","type":"User"}]},"rendered":[{"content":"SECRETO-MD"}]}`, "SECRETO-MD", `"parentUuid":"a"`},
		{`{"type":"attachment","uuid":"c","attachment":{"type":"session_context","context":{"userEmail":"yo@x.invalid"}}}`, "yo@x.invalid", `"uuid":"c"`},
		{`{"type":"session-owner","accountUuid":"CUENTA-1","organizationUuid":"ORG-1","sessionId":"s"}`, "CUENTA-1", `"sessionId":"s"`},
		{`{"type":"api-request-blob","hash":"h","message":{"role":"user","content":"PROMPT-SISTEMA"},"sessionId":"s"}`, "PROMPT-SISTEMA", `"sessionId":"s"`},
		{`{"type":"attachment","uuid":"d","attachment":{"type":"skill_listing","content":"MIS-HABILIDADES"}}`, "MIS-HABILIDADES", `"type":"skill_listing"`},
		{`{"type":"user","uuid":"e","message":{"role":"user","content":[{"type":"text","text":"<system-reminder>Contents of /h/.claude/CLAUDE.md: VIEJO</system-reminder>"}]}}`, "VIEJO", `"type":"text"`},
	}
	for _, c := range cases {
		got := string(f([]byte(c.in)))
		if strings.Contains(got, c.gone) || !strings.Contains(got, c.kept) || !json.Valid([]byte(got)) {
			t.Errorf("%s\n→ %s", c.in, got)
		}
	}
	file := `{"type":"attachment","uuid":"f","attachment":{"type":"file","filename":"a.go","content":"package a"}}`
	if got := string(f([]byte(file))); got != file {
		t.Errorf("un archivo que leyó el agente es parte de la conversación: %s", got)
	}
	if st.Memory != 2 || st.Identity != 3 || st.Other["api-request-blob"] != 1 || st.Other["attachment:skill_listing"] != 1 {
		t.Fatalf("recuento: %+v", st)
	}
	for _, marker := range []string{domain.ShareMarker, "[omitido al compartir con el grupo]"} {
		line := `{"type":"attachment","uuid":"f","attachment":{"type":"instructions","content":"` + marker + `"}}`
		again := &app.ShareStats{}
		if got := string(tool.ShareFilter(bundleSessions+"/x.jsonl", app.ShareRules{Stats: again})([]byte(line))); got != line || again.Memory != 0 {
			t.Errorf("lo ya tapado con %q se volvió a tapar: %s %+v", marker, got, again)
		}
	}
	kept := &app.ShareStats{}
	g := tool.ShareFilter("claude/session/x/subagents/y.jsonl", app.ShareRules{WithMemory: true, Stats: kept})
	if got := string(g([]byte(cases[0].in))); !strings.Contains(got, "SECRETO-MD") || kept.KeptMemory != 1 {
		t.Fatalf("con --with-memory: %s %+v", got, kept)
	}
	if got := string(g([]byte(cases[2].in))); strings.Contains(got, "CUENTA-1") {
		t.Fatalf("la cuenta nunca viaja: %s", got)
	}
}
