package claude

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestSessionPurgeLeftovers (B4 y nota de M3 de la auditoría de la fase 3):
// además de la carpeta de proyecto, la limpieza nombra los restos por id
// de sus conversaciones (file-history, session-env, debug y todos), pero
// no los de una conversación que también está en otra carpeta de proyecto.
func TestSessionPurgeLeftovers(t *testing.T) {
	home, cwd := t.TempDir(), "/home/yo/copysse-work/web-abcdef"
	enc, _ := encodeProjectDir(cwd)
	writeSession(t, home, enc, idA, userLine(t, cwd, "2.1.0", "hola", nil))
	writeSession(t, home, enc, idB, userLine(t, cwd, "2.1.0", "tras /clear", nil))
	writeSession(t, home, "-src-web", idB, userLine(t, "/src/web", "2.1.0", "copia", nil))
	acc := domain.Account{Tool: domain.ToolClaude, Name: domain.DefaultAccount, Home: home}
	p, err := (&Tool{}).SessionPurge(context.Background(), acc, cwd, idA)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]bool{}
	for _, x := range p.Paths {
		paths[x] = true
	}
	for _, want := range []string{filepath.Join(home, "file-history", idA), filepath.Join(home, "session-env", idA),
		filepath.Join(home, "debug", idA+".txt")} {
		if !paths[want] {
			t.Errorf("falta %s en %v", want, p.Paths)
		}
	}
	if paths[filepath.Join(home, "file-history", idB)] || paths[filepath.Join(home, "debug", idB+".txt")] {
		t.Errorf("borraría los restos de una conversación que también está en otro proyecto: %v", p.Paths)
	}
	want := app.PurgeMatch{Dir: filepath.Join(home, "todos"), Prefix: idA + "-", Suffix: ".json"}
	if len(p.Match) != 1 || p.Match[0] != want {
		t.Errorf("todos: %+v", p.Match)
	}
	if len(p.Others) != 1 || p.Others[0] != idB {
		t.Errorf("otras: %v", p.Others)
	}
}

// TestSessionPurgePlansPastesPids (B4, lo que quedaba): la limpieza nombra
// también los planes de las conversaciones de la carpeta (por su «slug»),
// lo pegado que solo nombran sus líneas de history.jsonl y los
// sessions/<pid>.json de sus procesos terminados; nunca lo que comparte con
// otra carpeta, un slug que saldría de plans/ ni el de un proceso vivo.
func TestSessionPurgePlansPastesPids(t *testing.T) {
	home, cwd := t.TempDir(), "/home/yo/copysse-work/web-abcdef"
	enc, _ := encodeProjectDir(cwd)
	slug := func(s string) map[string]any { return map[string]any{"slug": s} }
	writeSession(t, home, enc, idA, userLine(t, cwd, "2.1.0", "hola", slug("kind-crafting-stream")),
		userLine(t, cwd, "2.1.0", "x", slug("../fuera")))
	writeSession(t, home, enc, idB, userLine(t, cwd, "2.1.0", "copia", slug("otro-plan")))
	writeSession(t, home, "-src-web", idB, userLine(t, "/src/web", "2.1.0", "copia", slug("otro-plan")))
	paste := func(project, h string) string {
		return jsonLine(t, map[string]any{"project": project, "pastedContents": map[string]any{
			"1": map[string]any{"id": 1, "type": "text", "contentHash": h}}})
	}
	write(t, filepath.Join(home, historyFile), paste(cwd, "aaaa1111bbbb2222")+paste(cwd, "cccc3333dddd4444")+
		paste("/src/web", "cccc3333dddd4444")+paste(cwd, "eeee5555ffff6666")+paste(cwd, "../../x")+
		`{"project":"/otra","pastedContents":{"1":{"contentHash":"eeee5555ffff6666"`+"\n")
	pidFile := func(pid int, id, dir string) {
		write(t, filepath.Join(home, "sessions", fmt.Sprintf("%d.json", pid)),
			jsonLine(t, map[string]any{"pid": pid, "sessionId": id, "cwd": dir}))
	}
	pidFile(999999991, idA, "/home/yo") // su conversación, aunque se abrió en otra carpeta
	pidFile(999999992, idC, cwd)        // en la carpeta de trabajo
	pidFile(999999993, idC, "/otra")
	pidFile(999999994, idB, "/src/web") // la copia de otro proyecto
	pidFile(os.Getpid(), idA, cwd)      // vivo
	acc := domain.Account{Tool: domain.ToolClaude, Name: domain.DefaultAccount, Home: home}
	p, err := (&Tool{}).SessionPurge(context.Background(), acc, cwd, idA)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, x := range p.Paths {
		got[strings.TrimPrefix(x, home+string(filepath.Separator))] = true
	}
	for _, want := range []string{"plans/kind-crafting-stream.md", "paste-cache/aaaa1111bbbb2222.txt",
		"sessions/999999991.json", "sessions/999999992.json"} {
		if !got[filepath.FromSlash(want)] {
			t.Errorf("falta %s en %v", want, p.Paths)
		}
	}
	for _, no := range []string{"plans/otro-plan.md", "paste-cache/cccc3333dddd4444.txt",
		"paste-cache/eeee5555ffff6666.txt", "sessions/999999993.json", "sessions/999999994.json",
		fmt.Sprintf("sessions/%d.json", os.Getpid())} {
		if got[filepath.FromSlash(no)] {
			t.Errorf("borraría %s: %v", no, p.Paths)
		}
	}
	for x := range got {
		if strings.Contains(x, "..") {
			t.Errorf("ruta que sale de su carpeta: %s", x)
		}
	}
	match := map[app.PurgeMatch]bool{}
	for _, m := range p.Match {
		match[m] = true
	}
	for _, want := range []app.PurgeMatch{{Dir: filepath.Join(home, "plans"), Prefix: "kind-crafting-stream-agent-", Suffix: ".md"},
		{Dir: filepath.Join(home, "sessions"), Prefix: "999999992.", Suffix: ".key"}} {
		if !match[want] {
			t.Errorf("falta %+v en %+v", want, p.Match)
		}
	}
}
