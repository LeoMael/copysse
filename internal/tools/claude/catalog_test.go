package claude

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

const (
	idA = "11111111-1111-4111-8111-111111111111"
	idB = "22222222-2222-4222-8222-222222222222"
	idC = "33333333-3333-4333-8333-333333333333"
)

func writeSession(t *testing.T, home, proj, id string, lines ...string) string {
	t.Helper()
	p := filepath.Join(home, "projects", proj, id+".jsonl")
	write(t, p, strings.Join(lines, ""))
	return p
}

func userLine(t *testing.T, cwd, ver string, content any, extra map[string]any) string {
	m := map[string]any{"type": "user", "cwd": cwd, "version": ver,
		"message": map[string]any{"role": "user", "content": content}}
	for k, v := range extra {
		m[k] = v
	}
	return jsonLine(t, m)
}

func TestScanSessionFull(t *testing.T) {
	home := t.TempDir()
	launch := "/home/u/my proj"
	other := "/home/u/my proj/sub"
	p := writeSession(t, home, enc(launch), idA,
		jsonLine(t, map[string]any{"type": "session-owner", "accountUuid": "acc-1"}),
		userLine(t, other, "1.0.0", "<system-reminder>ignorar</system-reminder>", nil),
		userLine(t, other, "1.0.0", "meta", map[string]any{"isMeta": true}),
		userLine(t, other, "1.0.0", "lateral", map[string]any{"isSidechain": true}),
		userLine(t, launch, "1.0.0", "  <command-name>/clear</command-name>", nil),
		userLine(t, launch, "1.0.0", "<local-command-stdout>x</local-command-stdout>", nil),
		userLine(t, launch, "1.0.1", []any{map[string]any{"type": "tool_result", "content": "r"}}, nil),
		"{esto no es json\n",
		userLine(t, launch, "1.0.1", []any{
			map[string]any{"type": "text", "text": "Hola\n\n  mundo"},
			map[string]any{"type": "image"},
			map[string]any{"type": "text", "text": "segundo\tbloque"},
		}, nil),
		jsonLine(t, map[string]any{"type": "ai-title", "aiTitle": "Primero"}),
		jsonLine(t, map[string]any{"type": "assistant", "cwd": other, "version": "1.0.2"}),
		userLine(t, launch, "1.0.2", "otro prompt", nil),
		jsonLine(t, map[string]any{"type": "ai-title", "aiTitle": "Último"}),
		jsonLine(t, map[string]any{"type": "last-prompt", "lastPrompt": "final   prompt"}),
		"\n",
	)
	side := strings.TrimSuffix(p, ".jsonl")
	write(t, filepath.Join(side, "subagents", "a.jsonl"), strings.Repeat("x", 1000))

	s, err := scanSession(p)
	if err != nil {
		t.Fatal(err)
	}
	fi, _ := os.Stat(p)
	if s.ID != idA || s.ProjectDir != enc(launch) || s.Path != p || s.SidecarDir != side {
		t.Errorf("id/proyecto/ruta/hermana: %q %q %q %q", s.ID, s.ProjectDir, s.Path, s.SidecarDir)
	}
	if s.Size != fi.Size()+1000 || !s.ModTime.Equal(fi.ModTime()) {
		t.Errorf("Size = %d ModTime = %v", s.Size, s.ModTime)
	}
	if s.FirstPrompt != "Hola mundo segundo bloque" || s.Title != "Último" || s.LastPrompt != "final prompt" {
		t.Errorf("FirstPrompt=%q Title=%q LastPrompt=%q", s.FirstPrompt, s.Title, s.LastPrompt)
	}
	if s.AccountUUID != "acc-1" || s.LaunchCwd != launch || s.BadLines != 1 || s.Running {
		t.Errorf("AccountUUID=%q LaunchCwd=%q BadLines=%d Running=%v", s.AccountUUID, s.LaunchCwd, s.BadLines, s.Running)
	}
	if !reflect.DeepEqual(s.Cwds, []string{other, launch}) || !reflect.DeepEqual(s.Versions, []string{"1.0.0", "1.0.1", "1.0.2"}) {
		t.Errorf("Cwds=%q Versions=%q", s.Cwds, s.Versions)
	}
	d := toDomain(s)
	if d.Cwd != launch || d.Extra[ExtraProjectDir] != enc(launch) || d.Extra[ExtraBadLines] != "1" || d.Tool != domain.ToolClaude {
		t.Errorf("toDomain = %+v", d)
	}
}

func TestScanSessionPromptTruncateAndLongLine(t *testing.T) {
	home := t.TempDir()
	long := strings.Repeat("ñ", 250)
	p := writeSession(t, home, "-x", idA, userLine(t, "/y", "2", "  "+long+"  ", nil))
	s, err := scanSession(p)
	if err != nil || s.FirstPrompt != strings.Repeat("ñ", 200) || s.LaunchCwd != "" || s.SidecarDir != "" {
		t.Fatalf("%+v %v", s, err)
	}
	big := strings.Repeat("a", 3<<20) // más que el búfer del lector
	p = writeSession(t, home, "-x", idB,
		jsonLine(t, map[string]any{"type": "assistant", "cwd": "/a", "blob": big}),
		jsonLine(t, map[string]any{"type": "ai-title", "aiTitle": "T"}))
	if s, err = scanSession(p); err != nil || s.Title != "T" || s.BadLines != 0 || len(s.Cwds) != 1 {
		t.Fatalf("línea larga: %+v %v", s, err)
	}
}

func TestListAndFindSessions(t *testing.T) {
	base := isolate(t)
	home := filepath.Join(base, "c")
	p1 := filepath.Join(base, "p1")
	mkdir(t, p1)
	pa := writeSession(t, home, enc(p1), idA, jsonLine(t, map[string]any{"type": "ai-title", "aiTitle": "A"}))
	pb := writeSession(t, home, enc(p1), idB, jsonLine(t, map[string]any{"type": "ai-title", "aiTitle": "B"}))
	writeSession(t, home, "-p2", idC, jsonLine(t, map[string]any{"type": "ai-title", "aiTitle": "C"}))
	writeSession(t, home, "-p2", idA, jsonLine(t, map[string]any{"type": "ai-title", "aiTitle": "A2"}))
	writeSession(t, home, enc(p1), "no-es-uuid")
	write(t, filepath.Join(home, "projects", enc(p1), "memory", "MEMORY.md"), "x")
	now := time.Now()
	_ = os.Chtimes(pa, now, now.Add(-time.Hour))
	_ = os.Chtimes(pb, now, now)
	// Sesión en curso: este mismo proceso; un pid muerto no cuenta.
	pid := os.Getpid()
	write(t, filepath.Join(home, "sessions", fmt.Sprintf("%d.json", pid)), fmt.Sprintf(`{"pid":%d,"sessionId":%q}`, pid, idA))
	write(t, filepath.Join(home, "sessions", "999999999.json"), `{"pid":999999999,"sessionId":"`+idB+`"}`)
	write(t, filepath.Join(home, "sessions", "x.key"), "no json")

	tool, acc, ctx := newTestTool(t, nil), account(home), context.Background()
	got, warns, err := tool.ListSessions(ctx, acc, app.SessionQuery{Cwd: p1})
	if err != nil || warns != nil || len(got) != 2 || got[0].ID != idB || got[1].ID != idA {
		t.Fatalf("ListSessions(p1) = %v %v %v", got, warns, err)
	}
	if !got[1].Running || got[0].Running {
		t.Errorf("Running: %v %v", got[0].Running, got[1].Running)
	}
	if all, _, err := tool.ListSessions(ctx, acc, app.SessionQuery{All: true, Limit: 3}); err != nil || len(all) != 3 {
		t.Errorf("All+Limit: %d %v", len(all), err)
	}
	if none, _, err := tool.ListSessions(ctx, acc, app.SessionQuery{Cwd: filepath.Join(base, "nada")}); err != nil || len(none) != 0 {
		t.Errorf("proyecto inexistente: %v %v", none, err)
	}
	found, err := tool.FindSession(ctx, acc, idA)
	if err != nil || len(found) != 2 || found[0].Extra[ExtraProjectDir] != "-p2" && found[1].Extra[ExtraProjectDir] != "-p2" {
		t.Fatalf("FindSession duplicada: %v %v", found, err)
	}
	if _, err := tool.FindSession(ctx, acc, "../x"); err == nil {
		t.Error("esperaba error con id inválido")
	}
	if got := runningSessionIDs(home); len(got) != 1 || got[idA] != pid {
		t.Errorf("runningSessionIDs = %v", got)
	}
}

func TestLayout(t *testing.T) {
	base := isolate(t)
	l := newTestTool(t, nil).Layout()
	home := filepath.Join(base, "home")
	t.Setenv(EnvConfigDir, "/tmp/otra/config/")
	if d, err := l.Home("default"); err != nil || d != filepath.Clean("/tmp/otra/config") {
		t.Errorf("Home(default) con variable = %q %v", d, err)
	}
	if d, _ := l.Home("trabajo"); d != filepath.Join(home, ".claude-trabajo") {
		t.Errorf("Home(trabajo) = %q", d)
	}
	if _, err := l.Home("../x"); err == nil {
		t.Error("nombre inválido aceptado")
	}
	t.Setenv(EnvConfigDir, "")
	if d, _ := l.Home(domain.DefaultAccount); d != filepath.Join(home, ".claude") || l.EnvVar() != EnvConfigDir {
		t.Errorf("Home(default) = %q", d)
	}
}

func TestResumeArgs(t *testing.T) {
	tool := newTestTool(t, nil)
	main := domain.Account{Tool: domain.ToolClaude, Name: domain.DefaultAccount, IsDefault: true}
	tests := []struct {
		acc       domain.Account
		cfg, argv string
		env       []string
	}{
		{main, "", "claude --resume " + testID, nil},
		{main, "/cfg/../cfg d", "claude --resume " + testID, []string{"CLAUDE_CONFIG_DIR=/cfg d"}},
		{domain.Account{Tool: domain.ToolClaude, Name: "w", Command: "claude-w"}, "/cfg", "claude-w --resume " + testID, nil},
		{domain.Account{}, "", "claude --resume " + testID, nil},
	}
	for _, tt := range tests {
		t.Setenv(EnvConfigDir, tt.cfg)
		argv, env := tool.ResumeArgs(tt.acc, testID)
		if strings.Join(argv, " ") != tt.argv || strings.Join(env, "|") != strings.Join(tt.env, "|") {
			t.Errorf("ResumeArgs(%+v) con %q = %q %q", tt.acc, tt.cfg, argv, env)
		}
	}
	// El id va como un solo argumento y sin citar: lo cita present.
	if argv, _ := tool.ResumeArgs(main, "x y"); len(argv) != 3 || argv[2] != "x y" {
		t.Errorf("argv = %q", argv)
	}
}

// Rutas de más de 200 caracteres codificados: la carpeta real lleva un hash y
// se encuentra por el prefijo enc[:200]+"-".
func TestProjectDirNameLong(t *testing.T) {
	home := t.TempDir()
	long := "/home/u/" + strings.Repeat("carpeta-larga/", 20) + "repo"
	e, tooLong := encodeProjectDir(long)
	if !tooLong {
		t.Fatal("la ruta de prueba debía ser larga")
	}
	if _, err := projectDirName(home, long); err != errNoProjectDir {
		t.Fatalf("sin carpeta: err = %v", err)
	}
	dirName := e[:maxProjectDirLen] + "-abc123"
	writeSession(t, home, dirName, idA, userLine(t, long, "2.1.0", "hola", nil))
	if got, err := projectDirName(home, long); err != nil || got != dirName {
		t.Fatalf("projectDirName = %q %v", got, err)
	}
	if list, _, err := listSessions(home, dirName); err != nil || len(list) != 1 || list[0].LaunchCwd != long {
		t.Fatalf("LaunchCwd con hash: %v %v", list, err)
	}
	writeSession(t, home, e[:maxProjectDirLen]+"x", idB, userLine(t, "/otra", "2.1.0", "x", nil))
	other := long + "-otro"
	otherDir := e[:maxProjectDirLen] + "-def456"
	writeSession(t, home, otherDir, idC, userLine(t, other, "2.1.0", "y", nil))
	if got, err := projectDirName(home, other); err != nil || got != otherDir {
		t.Fatalf("desempate: %q %v", got, err)
	}
	if got, err := projectDirName(home, long); err != nil || got != dirName {
		t.Fatalf("desempate (original): %q %v", got, err)
	}
	if got, err := projectDirName(home, "/a/b"); err != nil || got != "-a-b" {
		t.Errorf("ruta corta: %q %v", got, err)
	}
}
