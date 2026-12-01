package domain

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDevice(t *testing.T) {
	d := Device{Name: "torre"}.WithAliases("fedora", "fedora", "", "torre", "a@b")
	if len(d.Aliases) != 1 || !d.Known("fedora") || d.Known("") || d.Known("otro") {
		t.Fatalf("%+v", d)
	}
	r := d.Renamed("nuevo")
	if r.Name != "nuevo" || !r.Known("torre") || !r.Known("fedora") || d.Name != "torre" {
		t.Fatalf("%+v", r)
	}
	if back := r.Renamed("torre"); back.Known("torre") && len(back.Aliases) != 2 {
		t.Fatalf("%+v", back)
	}
	// Uno de fábrica no entra como alias (otro equipo puede tener el mismo).
	if g := (Device{Name: "fedora", Aliases: []string{"viejo"}}).Renamed("torre"); g.Name != "torre" || g.Known("fedora") || !g.Known("viejo") {
		t.Fatalf("%+v", g)
	}
	for i := 0; i < 2*MaxDeviceAliases; i++ {
		r = r.Renamed("n" + strconv.Itoa(i))
	}
	if len(r.Aliases) != MaxDeviceAliases || r.Known("fedora") {
		t.Fatalf("tope de alias: %d", len(r.Aliases))
	}
	me := Member{Name: "mael", Device: "torre"}
	for m, want := range map[Member]bool{me: true, {Name: "mael", Device: "fedora"}: true, {Name: "ana", Device: "fedora"}: false,
		{Name: "mael", Device: "otro"}: false, {Name: "mael"}: false} {
		if d.Own(me, m) != want {
			t.Errorf("%v: %v", m, !want)
		}
	}
	for in, want := range map[string]string{"pc.local": "pc.local", " a@b ": "a-b", "\x1b[0m": "0m", "@@": "", strings.Repeat("x", 99): strings.Repeat("x", 64)} {
		if got := CleanDeviceName(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestProcRef(t *testing.T) {
	start := time.Unix(1764500000, 0).UTC()
	p := RemoteProc{Tool: ToolClaude, PID: 1234, Started: start}
	if p.Ref() != "claude:1234@1764500000" {
		t.Fatal(p.Ref())
	}
	got, pinned, ok := ParseProcRef(p.Ref())
	if !ok || !pinned || got != p {
		t.Fatalf("%+v %v %v", got, pinned, ok)
	}
	if _, pinned, ok := ParseProcRef("codex:77"); !ok || pinned {
		t.Fatal("sin inicio")
	}
	for _, bad := range []string{"claude:1", "claude:0", "claude:-5", "claude:1234@", "claude:1234@x", "1234", "claude:1234; rm", "Claude:1234",
		"claude:9999999", "claude:99999999", "-x:22"} {
		if _, _, ok := ParseProcRef(bad); ok {
			t.Errorf("%q debería rechazarse", bad)
		}
	}
	if !SameStart(start, start.Add(time.Second)) || SameStart(start, start.Add(3*time.Second)) || SameStart(time.Time{}, time.Time{}) {
		t.Fatal("SameStart")
	}
}

func TestHandoffThere(t *testing.T) {
	h := HandoffThere{ID: "h-20261130-1200-abcd", Tool: ToolClaude, Work: "web-0a1b2c", Tmux: "copysse-claude-web-0a1b2c", From: "mael@pc"}
	if err := h.Validate(); err != nil {
		t.Fatal(err)
	}
	for cwd, want := range map[string]bool{"/home/u/copysse-work/web-0a1b2c": true, "/home/u/copysse-work/web-0a1b2c/sub": true,
		"/home/u/copysse-work/web-0a1b2c9": false, "/home/u/web-0a1b2c": false, "": false} {
		if h.Holds(cwd) != want {
			t.Errorf("%q: %v", cwd, !want)
		}
	}
	for _, edit := range []func(*HandoffThere){func(h *HandoffThere) { h.ID = "h-1; rm" }, func(h *HandoffThere) { h.Tmux = "x" },
		func(h *HandoffThere) { h.From = "a\nb" }, func(h *HandoffThere) { h.Tool = "Claude!" }, func(h *HandoffThere) { h.Work = "../x" }} {
		bad := h
		edit(&bad)
		if bad.Validate() == nil {
			t.Errorf("%+v debería rechazarse", bad)
		}
	}
}

func TestDeviceFactoryName(t *testing.T) {
	id := "1a2b3c4d-0000-4000-8000-000000000000"
	for _, c := range []struct {
		d    Device
		want string
	}{
		{Device{ID: id, Name: "fedora-1a2b"}, "fedora"},
		{Device{ID: id, Name: "torre", Aliases: []string{"x", "fedora-1a2b"}}, "fedora"},
		{Device{ID: id, Name: "fedora-9999"}, ""},
		{Device{ID: id, Name: "torre-1a2b"}, ""},
		{Device{Name: "fedora-"}, ""},
	} {
		if got := c.d.FactoryName(); got != c.want {
			t.Errorf("%+v: %q", c.d, got)
		}
	}
	if d := (Device{ID: id}); d.FromFactory("fedora") != "fedora-1a2b" {
		t.Error(d.FromFactory("fedora"))
	}
}
