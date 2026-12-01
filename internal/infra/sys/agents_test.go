//go:build !windows

package sys

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"copysse/internal/domain"
)

func TestRunsCommand(t *testing.T) {
	for _, c := range []struct {
		argv []string
		want bool
	}{{[]string{"claude"}, true}, {[]string{"/home/u/.local/bin/claude", "--resume", "x"}, true}, {[]string{`C:\x\claude.exe`}, true},
		{[]string{"node", "--x", "/usr/lib/node_modules/@a/claude-code/cli.js"}, true}, {[]string{"node", "/usr/bin/claude"}, true},
		{[]string{"node", "server.js", "claude"}, false}, {[]string{"rg", "claude"}, false}, {[]string{"claude-desktop"}, false},
		{[]string{"vim", "claude"}, false}, {nil, false}, {[]string{"node"}, false}} {
		if got := RunsCommand(domain.Process{Argv: c.argv}, "claude", "@a/claude-code"); got != c.want {
			t.Errorf("RunsCommand(%q) = %v", c.argv, got)
		}
	}
}

func TestParsePS(t *testing.T) {
	got := parsePS("  12     1 Mon Nov 30 08:01:02 2026 /usr/local/bin/codex resume x\nbasura\n 7 x Mon Nov 30 08:01:02 2026 y\n", "")
	want := time.Date(2026, 11, 30, 8, 1, 2, 0, time.Local)
	if len(got) != 1 || got[0].PID != 12 || got[0].PPID != 1 || !got[0].Started.Equal(want) || got[0].Argv[1] != "resume" {
		t.Errorf("%+v", got)
	}
}

func TestParseLsof(t *testing.T) {
	got := parseLsof("p12\nfcwd\nn/home/u/p\nf3\nn/home/u/.codex/sessions/r.jsonl\nf4\nnpipe\np13\nfcwd\nn/x\n\n")
	if got[12].Cwd != "/home/u/p" || !slices.Equal(got[12].Files, []string{"/home/u/.codex/sessions/r.jsonl"}) || got[13].Cwd != "/x" {
		t.Errorf("%+v", got)
	}
}

// Un proceso de verdad de este usuario: su carpeta, su archivo abierto y
// cuándo empezó. Este mismo proceso nunca sale.
func TestProcessesLive(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("lo demás depende de ps y lsof")
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, "abierto.txt"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sleep", "30")
	cmd.Dir, cmd.Stdin = dir, f
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	f.Close()
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	var all []domain.Process
	for i := 0; i < 100 && len(all) == 0; i++ {
		all, err = Processes{}.Processes(context.Background(), func(p domain.Process) bool {
			return p.PID == cmd.Process.Pid && RunsCommand(p, "sleep", "-")
		})
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil || len(all) != 1 {
		t.Fatalf("%v %v", all, err)
	}
	p := all[0]
	if p.Cwd != dir || !p.FilesKnown || !slices.Contains(p.Files, f.Name()) || p.PPID != os.Getpid() ||
		time.Since(p.Started).Abs() > 2*time.Minute {
		t.Errorf("%+v", p)
	}
	mine, err := Processes{}.Processes(context.Background(), func(p domain.Process) bool { return p.PID == os.Getpid() || p.PID == 1 })
	if err != nil || len(mine) != 0 && os.Getuid() != 0 {
		t.Errorf("este proceso o uno de otro usuario: %+v %v", mine, err)
	}
}

// Una ruta con espacios (macOS: «Application Support») es la misma orden.
func TestCommandWithSpaces(t *testing.T) {
	const date = " Mon Nov 30 08:01:02 2026 "
	lib := "/Users/u/Library/Application Support/x/"
	for _, c := range []struct {
		command, comm string
		want          bool
	}{{lib + "codex resume y", lib + "codex", true}, {"node " + lib + "codex resume", "/usr/bin/node", true},
		{"node " + lib + "@openai/codex/bin/codex.js", "node", true}, {"/usr/bin/node " + lib + "codex", "", true},
		{"codex", lib + "codex", true}, {lib + "vim codex", lib + "vim", false}, {"node /x/server.js codex", "node", false},
		{"node /x/a --codex", "node", false}} {
		ps := parsePS("12 1"+date+c.command+"\n", " 12 "+c.comm+"\n13\n")
		if len(ps) != 1 || RunsCommand(ps[0], "codex", "@openai/codex") != c.want {
			t.Errorf("%q (%q) = %v: %+v", c.command, c.comm, !c.want, ps)
		}
	}
	if got := parsePS("12 1"+date+lib+"codex resume y", "12 "+lib+"codex"); got[0].Argv[0] != lib+"codex" || got[0].Argv[1] != "resume" {
		t.Errorf("%+v", got)
	}
}

// lsof dice que no pudo ver los archivos de uno.
func TestParseLsofUnknownFiles(t *testing.T) {
	got := parseLsof("p12\nfcwd\nn/x\nfNOFD\nn/proc/12/fd (opendir: Permission denied)\np13\nfcwd\nn/y\n")
	if got[12].FilesKnown || !got[13].FilesKnown {
		t.Errorf("%+v", got)
	}
}

// Un agente con una orden enorme se ve igual.
func TestHugeCommandLine(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("/proc")
	}
	// read es de la propia shell: no deja ningún hijo al matarla.
	cmd := exec.Command("sh", "-c", "read x; :", strings.Repeat("x", 100_000))
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	defer func() { _ = in.Close(); _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	ps, err := Processes{}.Processes(context.Background(), func(p domain.Process) bool {
		return p.PID == cmd.Process.Pid && RunsCommand(p, "sh", "-")
	})
	if err != nil || len(ps) != 1 || len(ps[0].Argv) != 4 || len(ps[0].Argv[3]) != 100_000 {
		t.Errorf("%d procesos, %v", len(ps), err)
	}
}
