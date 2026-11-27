package domain

import (
	"strings"
	"testing"
	"time"
)

func TestHandoffNames(t *testing.T) {
	id := NewHandoffID(time.Date(2026, 11, 24, 18, 30, 0, 0, time.UTC), "9f2e")
	if id != "h-20261124-1830-9f2e" || ValidHandoffID(id) != nil {
		t.Fatalf("id: %q", id)
	}
	for _, bad := range []string{"", "h-1-2-3", "h-20261124-1830-9F2E", "h-20261124-1830-9f2e;x"} {
		if ValidHandoffID(bad) == nil {
			t.Errorf("id válido: %q", bad)
		}
	}
	h6 := ProjectHash("github.com/leo/copysse", "/home/leo/x")
	if len(h6) != 6 || h6 != ProjectHash("github.com/leo/copysse", "/otra") || h6 == ProjectHash("", "/home/leo/x") {
		t.Fatalf("h6: %q", h6)
	}
	work := WorkName("Mi Proyecto $(rm -rf /) ÑAndú", h6)
	if ValidWorkName(work) != nil || strings.ContainsAny(work, " $()/") {
		t.Fatalf("carpeta: %q", work)
	}
	long := WorkName(strings.Repeat("abc-", 30), h6)
	tm := TmuxName(ToolClaude, long)
	if ValidWorkName(long) != nil || ValidTmuxName(tm) != nil || len(tm) > 48 {
		t.Fatalf("largo: %q %q", long, tm)
	}
	if TmuxName(ToolClaude, work) != TmuxName(ToolClaude, work) || WorkName("", h6) != "proyecto-"+h6 {
		t.Fatal("estable")
	}
	for _, bad := range []string{"copysse-", "copysse-a b", "tmux-x", "copysse-" + strings.Repeat("a", 41)} {
		if ValidTmuxName(bad) == nil {
			t.Errorf("tmux válido: %q", bad)
		}
	}
}

func TestValidRelPath(t *testing.T) {
	for _, ok := range []string{".env", "config/.env.local", "a/b/c.txt", ".gitignore", "a~b", "v1.2~rc", "~x", ".github/x"} {
		if ValidRelPath(ok, false) != nil {
			t.Errorf("rechaza %q", ok)
		}
	}
	bad := []string{"", "/etc/passwd", "../x", "a/../../x", `a\b`, "C:x", ".git/config", "a/.GIT/x", "./a", "a//b", "a/",
		// Lo que Windows y macOS normalizan (auditoría A2 de la fase 3).
		".git./config", ".git /HEAD", "GIT~1/config", "git~1", "PROGRA~1/x", "a/.env.", ".env ", "nota.",
		".g\u200cit/config", "a\ufeff/b"}
	for _, bad := range bad {
		if ValidRelPath(bad, false) == nil {
			t.Errorf("acepta %q", bad)
		}
	}
	if ValidRelPath("", true) != nil {
		t.Error("vacía con empty")
	}
}

func TestHandoffSpecValidate(t *testing.T) {
	ok := HandoffSpec{Format: HandoffSpecFormat, ID: "h-20261124-1830-9f2e", Tool: ToolClaude, Chat: "x", Account: "default",
		Work: "web-abcdef", Tmux: "copysse-claude-web-abcdef", Snapshot: SnapshotGit, Commit: strings.Repeat("a", 40),
		Files: []string{".env"}}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, f := range []func(*HandoffSpec){
		func(s *HandoffSpec) { s.Format = 9 },
		func(s *HandoffSpec) { s.Work = "../x" },
		func(s *HandoffSpec) { s.Tmux = "otra" },
		func(s *HandoffSpec) { s.Snapshot = "zip" },
		func(s *HandoffSpec) { s.Commit = "HEAD" },
		func(s *HandoffSpec) { s.Files = []string{"../../.ssh/authorized_keys"} },
		func(s *HandoffSpec) { s.Subdir = "/abs" },
		func(s *HandoffSpec) { s.Account = "a b" },
		func(s *HandoffSpec) { s.Tool = "Bad Tool" },
	} {
		bad := ok
		f(&bad)
		if bad.Validate() == nil {
			t.Errorf("acepta %+v", bad)
		}
	}
}
