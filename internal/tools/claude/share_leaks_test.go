package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func shareRun(t *testing.T, r app.ShareRules, lines ...string) string {
	t.Helper()
	f := (&Tool{}).ShareFilter(bundleSessions+"/x.jsonl", r)
	var out []string
	for _, l := range lines {
		got := f([]byte(l))
		if got == nil {
			continue
		}
		if !json.Valid(got) {
			t.Errorf("no es JSON: %s", got)
		}
		out = append(out, string(got))
	}
	return strings.Join(out, "\n")
}

// H3: todo lo que el informe encontró que se escapaba (LEAK-n), y lo que
// debe quedar (KEEP-n).
func TestShareLeaks(t *testing.T) {
	const c = "/h/.claude/CLAUDE.md"
	lines := []string{
		`{"type":"attachment","uuid":"1","parentUuid":"0","attachment":{"type":"edited_text_file","filename":"` + c + `","snippet":"LEAK-1"},"rendered":[{"content":"LEAK-2"}]}`,
		`{"type":"attachment","uuid":"2","attachment":{"type":"edited_text_file","filename":"/h/.claude/projects/-h-r/memory/nota.md","snippet":"LEAK-3"}}`,
		`{"type":"attachment","uuid":"3","attachment":{"type":"file","filename":"/r/AGENTS.md","content":{"type":"text","file":{"filePath":"/r/AGENTS.md","content":"LEAK-4"}}}}`,
		`{"type":"attachment","uuid":"3b","attachment":{"type":"edited_text_file","filename":"/h/.claude/skills/x/SKILL.md","snippet":"LEAK-4b"}}`,
		`{"type":"system","subtype":"compact_boundary","uuid":"4","compactMetadata":{"trigger":"KEEP-1","preCompactOrganizations":["LEAK-5"],"preCompactOrganizationsCoverStart":true}}`,
		`{"type":"session-owner","email":"LEAK-6","organizationName":"LEAK-7","account_uuid":"LEAK-8","orgId":"LEAK-9","sessionId":"KEEP-2"}`,
		`{"type":"user","uuid":"5","isMeta":true,"message":{"role":"user","content":"<system-reminder>\nContents of /h/.claude/rules/mias.md (user rules):\nLEAK-10\n</system-reminder>"}}`,
		`{"type":"user","uuid":"6","message":{"role":"user","content":[{"type":"text","text":"<system-reminder>\nContents of /r/AGENTS.md:\nLEAK-11\n</system-reminder>\nKEEP-3"}]}}`,
		`{"type":"user","uuid":"7","isMeta":true,"message":{"role":"user","content":"<system-reminder>\n# userEmail\nThe user's email address is LEAK-12@x.com.\n# currentDate\nKEEP-4</system-reminder>"}}`,
		`{"type":"user","uuid":"8","isMeta":true,"message":{"role":"user","content":[{"type":"text","text":"Base directory for this skill: /h/x\n\nLEAK-13"}]}}`,
		`{"type":"assistant","uuid":"9","message":{"role":"assistant","content":[{"type":"text","text":"KEEP-5"},{"type":"tool_use","id":"t1","name":"Skill","input":{"skill":"KEEP-6"}},{"type":"tool_use","id":"t2","name":"Edit","input":{"file_path":"` + c + `","old_string":"LEAK-14","new_string":"LEAK-15"}},{"type":"tool_use","id":"t3","name":"Read","input":{"file_path":"` + c + `"}}]}}`,
		`{"type":"user","uuid":"10","isMeta":true,"sourceToolUseID":"t1","message":{"role":"user","content":[{"type":"text","text":"LEAK-16"}]}}`,
		`{"type":"user","uuid":"11","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t2","content":"LEAK-17"}]},"toolUseResult":{"filePath":"` + c + `","oldString":"LEAK-18","originalFile":"LEAK-19","structuredPatch":[{"oldStart":1,"lines":["+LEAK-20"]}]}}`,
		`{"type":"user","uuid":"12","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t3","content":[{"type":"text","text":"LEAK-21"}]}]}}`,
		`{"type":"content-replacement","replacements":[{"kind":"tool-result","toolUseId":"t3","replacement":"LEAK-22"}]}`,
		`{"type":"user","uuid":"13","message":{"role":"user","content":"<command-name>/mia</command-name><command-args>KEEP-7</command-args>"}}`,
		`{"type":"user","uuid":"14","parentUuid":"13","isMeta":true,"message":{"role":"user","content":[{"type":"text","text":"LEAK-23"}]}}`,
		`{"type":"progress","uuid":"15","data":{"type":"agent_progress","normalizedMessages":[{"type":"attachment","attachment":{"type":"instructions","content":"LEAK-24"}}],"message":{"type":"user","message":{"role":"user","content":"<system-reminder>Contents of /h/CLAUDE.md LEAK-25</system-reminder>"}}}}`,
		`{"type":"attachment","attachment":{"type":"instructions","content":"LEAK-26"`,
		`[{"type":"attachment","attachment":{"type":"instructions","content":"LEAK-27"}}]`,
		`{"type":"user"}{"type":"user","x":"LEAK-28"}`,
	}
	st := &app.ShareStats{}
	got := shareRun(t, app.ShareRules{Stats: st}, lines...)
	for _, l := range strings.Split(got, "\n") {
		if i := strings.Index(l, "LEAK-"); i >= 0 {
			t.Errorf("se escapa %s", l)
		}
	}
	for _, keep := range []string{"KEEP-1", "KEEP-2", "KEEP-3", "KEEP-4", "KEEP-5", "KEEP-6", "KEEP-7", c, `"parentUuid":"0"`, `"parentUuid":"13"`, `"tool_use_id":"t2"`, `"id":"t3"`} {
		if !strings.Contains(got, keep) {
			t.Errorf("falta %s", keep)
		}
	}
	if n := strings.Count(got, "\n") + 1; n != len(lines)-3 || st.Invalid != 3 || st.Identity != 7 || st.KeptMemory != 0 || len(st.Other) != 0 {
		t.Errorf("%d líneas, %+v", n, st)
	}
	again := &app.ShareStats{}
	if twice := shareRun(t, app.ShareRules{Stats: again}, strings.Split(got, "\n")...); twice != got || !again.Empty() {
		t.Errorf("filtrar otra vez cambió algo: %+v\n%s", again, twice)
	}
	kept := &app.ShareStats{}
	got = shareRun(t, app.ShareRules{WithMemory: true, Stats: kept}, lines...)
	for _, gone := range []string{"LEAK-5", "LEAK-6", "LEAK-7", "LEAK-8", "LEAK-9", "LEAK-12", "LEAK-26"} {
		if strings.Contains(got, gone+`"`) || strings.Contains(got, gone+"@") {
			t.Errorf("con memoria, la cuenta nunca viaja: %s", gone)
		}
	}
	if !strings.Contains(got, "LEAK-1\"") || !strings.Contains(got, "LEAK-14") || kept.Memory != 0 || kept.KeptMemory == 0 {
		t.Errorf("con memoria: %+v", kept)
	}
}

// R4: entre dos recordatorios, lo que escribe el usuario viaja; ante la duda
// (uno sin cierre, uno citado dentro de otro), se tapa hasta el final. R5: el
// email, también tras una línea en blanco o en la misma.
func TestShareReminders(t *testing.T) {
	const open, end = "<system-reminder>\n", "</system-reminder>"
	const mine = open + "Contents of /h/CLAUDE.md\nLEAK\n" + end
	for name, c := range map[string]struct {
		text string
		keep bool // KEEP viaja
		meta bool
	}{
		"entre dos":             {mine + "\nKEEP\n" + open + "fecha\n" + end, true, false},
		"entre dos personales":  {mine + "\nKEEP\n" + mine + "\n", true, false},
		"antes y en medio":      {"hola\n" + open + "fecha\n" + end + "\n" + mine + "\nKEEP\n" + open + "x\n" + end, true, false},
		"detrás de uno":         {mine + "\nKEEP", true, false},
		"cierre citado":         {open + "Contents of /h/CLAUDE.md\nusa " + end + " y\nLEAK\n" + end + "\nKEEP", true, false},
		"citado dentro":         {open + "Contents of /h/CLAUDE.md\n" + open + "x\n" + end + "\nLEAK\n" + end + "\nKEEP", true, false},
		"citado y otro":         {open + "Contents of /h/CLAUDE.md\n" + open + "x\n" + end + "\nLEAK\n" + end + "\nKEEP\n" + open + "y\n" + end, false, false},
		"cierre citado y otro":  {open + "Contents of /h/CLAUDE.md\n" + end + "\nLEAK\n" + open + "x\n" + end + "\n" + end, false, false},
		"sin cierre":            {open + "Contents of /h/CLAUDE.md\nLEAK\nKEEP", false, false},
		"sin cierre y otro":     {open + "Contents of /h/CLAUDE.md\nLEAK\nKEEP\n" + open + "x\n" + end, false, false},
		"no lo escribió él":     {mine + "\nKEEP\n" + open + "x\n" + end, false, true},
		"email tras un blanco":  {open + "# userEmail\n\nThe user's email is LEAK\n# fecha\nKEEP" + end, true, true},
		"email en la línea":     {open + "# userEmail: LEAK" + end + "\nKEEP", true, false},
		"email en las dos":      {open + "# userEmail (LEAK)\nes LEAK" + end + "\nKEEP", true, true},
		"email vacío":           {open + "# userEmail\n# KEEP\n" + end, true, true},
		"email tras CLAUDE.md":  {mine + "\nKEEP\n" + open + "# userEmail\n\nLEAK\n" + end, true, false},
		"email tras CLAUDE.md2": {open + "# userEmail\r\n\r\nLEAK\r\n" + end + "\nKEEP\n" + mine, true, false},
	} {
		msg, _ := json.Marshal(map[string]any{"type": "user", "isMeta": c.meta, "message": map[string]any{"role": "user", "content": c.text}})
		r := app.ShareRules{Stats: &app.ShareStats{}}
		got := shareRun(t, r, string(msg))
		if strings.Contains(got, "LEAK") || strings.Contains(got, "KEEP") != c.keep {
			t.Errorf("%s: %s", name, got)
		}
		again := &app.ShareStats{}
		if twice := shareRun(t, app.ShareRules{Stats: again}, got); twice != got || !again.Empty() {
			t.Errorf("%s, otra vez: %s", name, twice)
		}
	}
}

// Lo que el usuario escribe y lo que el agente lee o edita de otros archivos
// viaja byte a byte.
func TestShareKeepsConversation(t *testing.T) {
	lines := []string{
		`{"type":"user","uuid":"1","message":{"role":"user","content":"mira mi CLAUDE.md: <system-reminder> Contents of /h/CLAUDE.md"}}`,
		`{"type":"user","uuid":"2","message":{"role":"user","content":[{"type":"text","text":"Base directory for this skill: lo escribo yo"}]}}`,
		`{"type":"assistant","uuid":"3","message":{"role":"assistant","content":[{"type":"tool_use","id":"a","name":"Read","input":{"file_path":"/r/share.go"}},{"type":"tool_use","id":"b","name":"mcp__x","input":{"account":"a","email":"e","organization":"o"}}]}}`,
		`{"type":"user","uuid":"4","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"a","content":"  12\t<system-reminder>Contents of /h/CLAUDE.md"}]},"toolUseResult":{"type":"text","file":{"filePath":"/r/share.go","content":"<system-reminder>\nContents of /h/CLAUDE.md"}}}`,
		`{"type":"user","uuid":"5","mcpMeta":{"structuredContent":{"email":"x","account":1}},"message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"b","content":"x"}]},"toolUseResult":{"accountName":"x"}}`,
		`{"type":"attachment","uuid":"6","attachment":{"type":"edited_text_file","filename":"/r/src/memory/pool.go","snippet":"x"}}`,
		`{"type":"file-history-snapshot","messageId":"m","snapshot":{"trackedFileBackups":{"account":{"v":1},"docs/CLAUDE.md":{"v":2}}}}`,
		`{"type":"user","uuid":"7","isMeta":true,"message":{"role":"user","content":[{"type":"text","text":"[Image: source: /r/a.png]"}]}}`,
		`{"type":"attachment","uuid":"8","attachment":{"type":"queued_command","prompt":"sigue con AGENTS.md"}}`,
		``,
	}
	st := &app.ShareStats{}
	f := (&Tool{}).ShareFilter(bundleSessions+"/x.jsonl", app.ShareRules{Stats: st})
	for _, l := range lines {
		if got := string(f([]byte(l))); got != l {
			t.Errorf("cambió:\n%s\n%s", l, got)
		}
	}
	if !st.Empty() {
		t.Errorf("%+v", st)
	}
}

// B1: los títulos, sin posibles secretos.
func TestShareTitles(t *testing.T) {
	r := app.ShareRules{Stats: &app.ShareStats{}, Redact: func(s string) string { return strings.ReplaceAll(s, "LLAVE", "[x]") }}
	got := shareRun(t, r, `{"type":"ai-title","aiTitle":"a LLAVE"}`, `{"type":"custom-title","customTitle":"b LLAVE"}`,
		`{"type":"summary","summary":"c LLAVE","leafUuid":"u"}`, `{"type":"user","message":{"content":"LLAVE"}}`, `{"type":"ai-title"}`)
	if strings.Count(got, "LLAVE") != 1 || !strings.Contains(got, `"a [x]"`) || !strings.Contains(got, `"leafUuid":"u"`) ||
		!strings.HasSuffix(got, `{"type":"ai-title"}`) {
		t.Error(got)
	}
}

// Al compartir, de la carpeta hermana solo va lo de la conversación: ni
// session-memory ni lo que copysse no conoce. Para uno mismo, entera.
func TestShareSidecar(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"subagents", "tool-results", "session-memory", "nuevo"} {
		if err := os.Mkdir(filepath.Join(dir, n), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	s := &session{ID: testID, Path: filepath.Join(dir, "x.jsonl"), SidecarDir: dir}
	for _, c := range []struct {
		req  app.ExportRequest
		n    int
		left string
	}{
		{app.ExportRequest{}, 2, ""},
		{app.ExportRequest{Share: true}, 3, "nuevo,session-memory"},
		{app.ExportRequest{ForTeam: true, NoSubagents: true}, 2, "nuevo,session-memory"},
		{app.ExportRequest{ForTeam: true, WithMemory: true}, 2, ""},
		{app.ExportRequest{NoSubagents: true}, 4, ""},
	} {
		es, left, err := sessionEntries(s, sidecarRule(c.req))
		if err != nil || len(es) != c.n || strings.Join(left, ",") != c.left || (len(sidecarLeft(s, left)) == 1) != (c.left != "") {
			t.Errorf("%+v: %v %v %v", c.req, es, left, err)
		}
	}
	if ws := sidecarLeft(s, []string{"session-memory"}); ws[0].Code != domain.WarnNotIncluded {
		t.Error(ws)
	}
}
