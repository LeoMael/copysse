package claude

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

const (
	chatA = "aaaaaaaa-1111-4000-8000-000000000001"
	chatB = "bbbbbbbb-2222-4000-8000-000000000002"
)

// chatHome es una cuenta con dos conversaciones del proyecto /p; chatA tiene
// de todo.
func chatHome(t *testing.T) (*Tool, domain.Account) {
	t.Helper()
	home := filepath.Join(isolate(t), "home", ".claude")
	proj := filepath.Join(home, "projects", "-p")
	write(t, filepath.Join(proj, chatA+".jsonl"), strings.Join([]string{
		`{"type":"user","cwd":"/p","version":"2.1.0","gitBranch":"main","slug":"plan-a","timestamp":"2026-10-01T10:00:00Z","message":{"role":"user","content":"hola"}}`,
		`{"type":"assistant","timestamp":"2026-10-01T10:00:05.5Z","gitBranch":"rama","message":{"role":"assistant","model":"opus","content":[` +
			`{"type":"thinking","thinking":"pienso"},{"type":"text","text":"voy"},{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"ls"}}]}}`,
		`{"type":"user","timestamp":"2026-10-01T10:00:06Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":[{"type":"text","text":"a\u001b[31m"},{"type":"image"}]}]}}`,
		`{"type":"user","isMeta":true,"message":{"role":"user","content":"meta"}}`,
		`rota {`,
		`{"type":"assistant","isSidechain":true,"message":{"role":"assistant","model":"<synthetic>","content":[{"type":"text","text":"sub"}]}}`,
		`{"type":"user","message":{"role":"user","content":"<command-name>/x</command-name>"}}`,
		`{"type":"system","content":"aviso del sistema"}`,
		`{"type":"user","message":"raro"}`,
		`{"type":"attachment","timestamp":"2026-10-02T00:00:00Z","message":{"role":"user","content":"no sale"}}`,
		`{"type":"ai-title","aiTitle":"Título A"}`}, "\n")+"\n")
	write(t, filepath.Join(proj, chatB+".jsonl"), `{"type":"user","cwd":"/p","slug":"plan-b","message":{"role":"user","content":"b"}}`+"\n")
	write(t, filepath.Join(proj, chatA, "subagents", "agent-1.jsonl"), "12345")
	write(t, filepath.Join(proj, "memory", "MEMORY.md"), "memoria")
	write(t, filepath.Join(home, "file-history", chatA, "f"), "123")
	write(t, filepath.Join(home, "todos", chatA+"-agent.json"), "1234")
	write(t, filepath.Join(home, "todos", chatB+"-agent.json"), "no es suyo")
	write(t, filepath.Join(home, "debug", chatA+".txt"), "12")
	write(t, filepath.Join(home, "plans", "plan-a.md"), "plan a")
	write(t, filepath.Join(home, "plans", "plan-a-agent-1.md"), "x")
	return newTestTool(t, nil), account(home)
}

func findChat(t *testing.T, tool *Tool, acc domain.Account, id string) domain.Chat {
	t.Helper()
	found, err := tool.FindChats(context.Background(), acc, id)
	if err != nil || len(found) != 1 {
		t.Fatalf("FindChats(%s) = %d, %v", id, len(found), err)
	}
	return found[0]
}

func TestChatSummary(t *testing.T) {
	tool, acc := chatHome(t)
	c := findChat(t, tool, acc, chatA[:8])
	logFi, _ := os.Stat(c.Log)
	want := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	if c.Title != "Título A" || c.Messages != 2 || c.Branch != "rama" || !slices.Equal(c.Models, []string{"opus"}) || !c.Created.Equal(want) ||
		!c.LastUsed.Equal(time.Date(2026, 10, 2, 0, 0, 0, 0, time.UTC)) || c.Cwd != "/p" || c.BadLines != 1 || len(c.Approx) != 0 {
		t.Errorf("%+v", c)
	}
	if c.LogSize != logFi.Size() || c.Size != logFi.Size()+5+3+4+2+6 {
		t.Errorf("tamaño %d, registro %d", c.Size, c.LogSize)
	}
	b := findChat(t, tool, acc, chatB)
	if !b.LastUsed.IsZero() || b.Used().IsZero() || !slices.Equal(b.Approx, []string{domain.ApproxCreated, domain.ApproxLastUsed}) {
		t.Errorf("sin fechas: %+v", b)
	}
	if list, ws, err := tool.ListChats(context.Background(), acc, app.SessionQuery{All: true}); err != nil || len(ws) != 0 || len(list) != 2 {
		t.Errorf("%d %v %v", len(list), ws, err)
	}
	if list, _, err := tool.ListChats(context.Background(), acc, app.SessionQuery{Cwd: "/no/hay"}); err != nil || len(list) != 0 {
		t.Errorf("otro proyecto: %v %v", list, err)
	}
	if _, err := tool.InspectChat(context.Background(), acc, c); err != nil {
		t.Error(err)
	}
}

// Un registro grande no se lee entero: las fechas, el título y la carpeta son
// exactos; los mensajes, una estimación, e info da los de verdad.
func TestChatSummaryLarge(t *testing.T) {
	tool, acc := chatHome(t)
	var b strings.Builder
	b.WriteString(`{"type":"user","cwd":"/p","timestamp":"2026-01-01T00:00:00Z","message":{"role":"user","content":"primero"}}` + "\n")
	const turns = 20000
	for range turns {
		b.WriteString(`{"type":"assistant","timestamp":"2026-02-01T00:00:00Z","message":{"content":[{"type":"text","text":"` + strings.Repeat("x", 100) + `"}]}}` + "\n")
	}
	b.WriteString(`{"type":"ai-title","aiTitle":"Final","timestamp":"2026-03-01T00:00:00Z"}` + "\n")
	id := "cccccccc-3333-4000-8000-000000000003"
	write(t, filepath.Join(acc.Home, "projects", "-p", id+".jsonl"), b.String())
	c := findChat(t, tool, acc, id)
	if c.Title != "Final" || c.FirstPrompt != "primero" || c.Created.Month() != 1 || c.LastUsed.Month() != 3 ||
		!slices.Equal(c.Approx, []string{domain.ApproxMessages}) || c.Messages < turns*9/10 || c.Messages > turns*11/10 {
		t.Errorf("%+v", c)
	}
	if d, err := tool.InspectChat(context.Background(), acc, c); err != nil || d.Messages != turns+1 || len(d.Approx) != 0 {
		t.Errorf("exacto: %d %v %v", d.Messages, d.Approx, err)
	}
}

func rels(t *testing.T, acc domain.Account, f app.ChatFiles) []string {
	t.Helper()
	var out []string
	for _, p := range f.Owned.Paths {
		rel, err := filepath.Rel(acc.Home, p)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, filepath.ToSlash(rel))
	}
	return out
}

func TestChatFiles(t *testing.T) {
	tool, acc := chatHome(t)
	ctx := context.Background()
	a, b := findChat(t, tool, acc, chatA), findChat(t, tool, acc, chatB)
	files, err := tool.ChatFiles(ctx, acc, []domain.Chat{a, b})
	if err != nil || len(files) != 2 {
		t.Fatal(err)
	}
	got := rels(t, acc, files[0])
	for _, want := range []string{"projects/-p/" + chatA + ".jsonl", "projects/-p/" + chatA, "file-history/" + chatA, "debug/" + chatA + ".txt",
		"session-env/" + chatA, "plans/plan-a.md"} {
		if !slices.Contains(got, want) {
			t.Errorf("falta %s en %v", want, got)
		}
	}
	for _, p := range append(got, rels(t, acc, files[1])...) {
		if strings.Contains(p, "memory") || strings.Contains(p, "history.jsonl") || p == "projects/-p" {
			t.Errorf("no es solo suyo: %s", p)
		}
	}
	// Otra conversación (o el subagente de otra) usa el mismo plan: se queda.
	write(t, filepath.Join(acc.Home, "projects", "-otro", chatB+".jsonl"), `{"type":"user","slug":"plan-a"}`+"\n")
	files, err = tool.ChatFiles(ctx, acc, []domain.Chat{a})
	if err != nil || slices.Contains(rels(t, acc, files[0]), "plans/plan-a.md") {
		t.Errorf("plan compartido: %v %v", rels(t, acc, files[0]), err)
	}
	for _, m := range files[0].Owned.Match {
		if strings.HasPrefix(m.Prefix, "plan-a") {
			t.Errorf("plan compartido: %+v", m)
		}
	}
	// El mismo id en otro proyecto: sus restos son de los dos.
	write(t, filepath.Join(acc.Home, "projects", "-otro", chatA+".jsonl"), "{}\n")
	if files, err = tool.ChatFiles(ctx, acc, []domain.Chat{a}); err != nil || len(files[0].Owned.Paths) != 2 || len(files[0].Owned.Match) != 0 {
		t.Errorf("id repetido: %+v %v", files[0], err)
	}
	for name, edit := range map[string]func(*domain.Chat){
		"id":      func(c *domain.Chat) { c.ID = "../x" },
		"carpeta": func(c *domain.Chat) { c.Extra = map[string]string{ExtraProjectDir: "../.."} },
		"log":     func(c *domain.Chat) { c.Log = "/etc/passwd" },
	} {
		bad := a
		edit(&bad)
		if _, err := tool.ChatFiles(ctx, acc, []domain.Chat{bad}); err == nil {
			t.Errorf("%s hostil: sin error", name)
		}
	}
}

func TestOpenChats(t *testing.T) {
	tool, acc := chatHome(t)
	me := strconv.Itoa(os.Getpid())
	write(t, filepath.Join(acc.Home, "sessions", me+".json"), `{"pid":`+me+`,"sessionId":"`+chatA+`","cwd":"/p"}`)
	write(t, filepath.Join(acc.Home, "sessions", "999999999.json"), `{"pid":999999999,"sessionId":"`+chatB+`"}`)
	write(t, filepath.Join(acc.Home, "sessions", "x.json"), `basura`)
	got, err := tool.OpenChats(context.Background(), acc, []domain.Process{{PID: os.Getpid()}})
	if err != nil || len(got) != 1 || got[0] != (domain.OpenChat{ID: chatA, PID: os.Getpid(), Cwd: "/p"}) {
		t.Errorf("%+v %v", got, err)
	}
	// El pid ya no es de Claude (o no se sabe): abierta, pero sin pid.
	if got, err = tool.OpenChats(context.Background(), acc, nil); err != nil || len(got) != 1 || got[0].PID != 0 {
		t.Errorf("%+v %v", got, err)
	}
	if got, err = tool.OpenChats(context.Background(), account(t.TempDir()), nil); err != nil || len(got) != 0 {
		t.Errorf("sin carpeta: %+v %v", got, err)
	}
}

// B2: un sessions/<pid>.json de antes de que empezara el proceso que ahora
// tiene ese pid es de otro: la conversación se da por abierta, sin pid.
func TestOpenChatsReusedPID(t *testing.T) {
	tool, acc := chatHome(t)
	me, started := strconv.Itoa(os.Getpid()), time.Now()
	procs := []domain.Process{{PID: os.Getpid(), Started: started}}
	for at, want := range map[string]int{
		strconv.FormatInt(started.Add(-time.Hour).UnixMilli(), 10):           0,
		`"` + started.Add(-time.Hour).UTC().Format(time.RFC3339) + `"`:       0,
		strconv.FormatInt(started.Add(time.Second).UnixMilli(), 10):          os.Getpid(),
		strconv.FormatInt(started.Add(-startSlack/2).UnixMilli(), 10) + ".5": os.Getpid(),
		`"ayer"`: os.Getpid(), `{}`: os.Getpid(), "null": os.Getpid(),
	} {
		write(t, filepath.Join(acc.Home, "sessions", me+".json"), `{"pid":`+me+`,"sessionId":"`+chatA+`","startedAt":`+at+`}`)
		got, err := tool.OpenChats(context.Background(), acc, procs)
		if err != nil || len(got) != 1 || got[0].PID != want {
			t.Errorf("%s: %+v %v", at, got, err)
		}
	}
}

func TestAgentProcess(t *testing.T) {
	tool := newTestTool(t, nil)
	for _, c := range []struct {
		p    domain.Process
		want bool
	}{{domain.Process{Argv: []string{"claude", "--resume"}}, true},
		{domain.Process{Argv: []string{"node", "/x/@anthropic-ai/claude-code/cli.js"}}, true},
		{domain.Process{Argv: []string{"claude", "mcp", "serve"}}, false},
		{domain.Process{Argv: []string{"node", "/x/@anthropic-ai/claude-code/cli.js", "mcp", "serve"}}, false},
		{domain.Process{Argv: []string{"claude"}, Exe: "/h/.local/share/claude/versions/2.1.0"}, true},
		{domain.Process{Argv: []string{`C:\A\claude.exe`}, Exe: `C:\Users\u\AppData\Local\AnthropicClaude\claude.exe`}, false},
		{domain.Process{Argv: []string{"rg"}, Exe: "/h/.local/share/claude/versions/2.1.0"}, false}} {
		if got := tool.AgentProcess(c.p); got != c.want {
			t.Errorf("AgentProcess(%+v) = %v", c.p, got)
		}
		if got := tool.GenuineAgent(c.p); got != c.want {
			t.Errorf("GenuineAgent(%+v) = %v", c.p, got)
		}
	}
	// Ante la duda cuenta como abierto, pero no se puede parar.
	fake := domain.Process{Argv: []string{"claude"}, Exe: "/usr/bin/sleep"}
	if !tool.AgentProcess(fake) || tool.GenuineAgent(fake) {
		t.Error("un argv[0] engañoso")
	}
}

func TestTranscript(t *testing.T) {
	tool, acc := chatHome(t)
	tr, err := tool.ReadTranscript(context.Background(), acc, findChat(t, tool, acc, chatA), app.TranscriptPage{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range tr.Messages {
		s := m.Role + "/" + m.Kind + "/" + m.ToolName + "/" + m.Text
		if m.Sidechain {
			s += "/sub"
		}
		got = append(got, s)
	}
	want := []string{"user/text//hola", "assistant/thinking//pienso", "assistant/text//voy", `assistant/tool_use/Bash/{"command":"ls"}`,
		"tool/tool_result/Bash/a\x1b[31m\n[imagen]", "system/system//meta", "assistant/text//sub/sub",
		"system/system//<command-name>/x</command-name>", "system/system//aviso del sistema"}
	if !slices.Equal(got, want) || tr.BadLines != 1 || tr.Total != len(want) {
		t.Errorf("%d rotas\n%s\nquiero\n%s", tr.BadLines, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !tr.Messages[2].At.Equal(time.Date(2026, 10, 1, 10, 0, 5, 5e8, time.UTC)) {
		t.Error(tr.Messages[2].At)
	}
}

// Lo hostil no hace fallar la lista ni la lectura.
func TestChatHostile(t *testing.T) {
	tool, acc := chatHome(t)
	id := "dddddddd-4444-4000-8000-000000000004"
	write(t, filepath.Join(acc.Home, "projects", "-p", id+".jsonl"), strings.Join([]string{strings.Repeat("[", 30000), "\x00\xff\xfe",
		`{"type":5,"timestamp":{},"message":{"content":[{"type":"text","text":7},1,null]}}`, `{"type":"user","message":{"content":{"a":1}}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":null,"input":"x"},{"type":"tool_result","content":5}]}}`,
		`{"type":"user","timestamp":"9999-99-99","slug":"../../x","cwd":"` + "\\u001b" + `","message":{"content":"` + "\\ud800" + `"}}`}, "\n"))
	c := findChat(t, tool, acc, id)
	if c.Messages != 1 {
		t.Errorf("%+v", c)
	}
	tr, err := tool.ReadTranscript(context.Background(), acc, c, app.TranscriptPage{})
	if err != nil || tr.BadLines < 2 {
		t.Errorf("%+v %v", tr, err)
	}
	files, err := tool.ChatFiles(context.Background(), acc, []domain.Chat{c})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range rels(t, acc, files[0]) {
		if strings.Contains(p, "..") || strings.HasPrefix(p, "plans/") {
			t.Errorf("ruta hostil: %s", p)
		}
	}
}
