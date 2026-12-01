//go:build !windows

package sys

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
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
	got := parsePS("  12     1 Mon Nov 30 08:01:02 2026 /usr/local/bin/codex resume x\nbasura\n 7 x Mon Nov 30 08:01:02 2026 y\n")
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
