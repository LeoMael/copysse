package handoff

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

const remoteChat = "7f3c2a10-1b2c-4d3e-8f40-5a6b7c8d9e0f"

var linkSrv = domain.Server{Name: "vps", Target: "copysse@vps"}

// TestLinkSessions: lo que dice el servidor se valida, se sanea y se recorta;
// lo que no tiene forma se descarta, y un copysse que no conoce la orden es
// ErrRemoteOld.
func TestLinkSessions(t *testing.T) {
	ctx := context.Background()
	long := strings.Repeat("x", 5000)
	sh := &fakeShell{out: "Bienvenido\n{\"v\":2}\n" + `{"v":1,"ok":true,"cmd":"session list","data":{"sessions":[` +
		`{"tool":"claude","account":"default","id":"` + remoteChat + `","title":"hola \u001b[31mrojo` + long + `","project":{"name":"web","cwd":"/w"},` +
		`"last_used":"2026-11-30T10:00:00Z","size":-5,"messages":7,"state":"open","open":{"pid":4321,"cwd":"/w","started":"2026-11-30T09:00:00Z"}},` +
		`{"tool":"claude","account":"default","id":"../../etc/passwd","title":"x"},{"tool":"CLAUDE;rm","account":"default","id":"` + remoteChat + `"},` +
		`{"tool":"claude","account":"a b;c","id":"` + remoteChat + `"}],"processes":[{"tool":"codex","pid":77,"cwd":"/c","started":"ayer"},` +
		`{"tool":"codex","pid":1,"cwd":"/c"},{"tool":"codex","pid":-9,"cwd":"/c"}]}}` + "\n"}
	l := Link{SSH: sh}
	got, err := l.Sessions(ctx, linkSrv, "/opt/copysse", false)
	if err != nil || strings.Join(sh.argv, " ") != "/opt/copysse session list --all --all-accounts --open --json" {
		t.Fatalf("%v %v", sh.argv, err)
	}
	if len(got.Sessions) != 1 || len(got.Processes) != 1 || got.Truncated {
		t.Fatalf("se descarta lo que no vale: %+v", got)
	}
	s := got.Sessions[0]
	if strings.Contains(s.Title, "\x1b") || len(s.Title) > 4*maxField || s.Size != 0 || s.Open == nil || s.Open.PID != 4321 || s.Open.Started.IsZero() {
		t.Fatalf("%+v", s)
	}
	if !got.Processes[0].Started.IsZero() {
		t.Fatal("una fecha que no vale es cero")
	}
	if _, err := l.Sessions(ctx, linkSrv, "", true); err != nil || strings.Contains(strings.Join(sh.argv, " "), "--open") {
		t.Fatalf("todas: %v %v", sh.argv, err)
	}
	for name, c := range map[string]fakeShell{
		"no conoce la opción": {out: "flag provided but not defined: -all-accounts\n", code: 2},
		"uso":                 {out: `{"v":1,"ok":false,"error":{"code":"usage","text":"opción"}}` + "\n", code: 2},
	} {
		l.SSH = &c
		if _, err := l.Sessions(ctx, linkSrv, "", false); !errors.Is(err, app.ErrRemoteOld) || !errors.Is(err, app.ErrEnvIncomplete) {
			t.Errorf("%s: %v", name, err)
		}
	}
	l.SSH = &fakeShell{code: 127}
	if _, err := l.Sessions(ctx, linkSrv, "", false); !errors.Is(err, app.ErrEnvIncomplete) || errors.Is(err, app.ErrRemoteOld) {
		t.Errorf("sin copysse: %v", err)
	}
}

func TestLinkSessionsLimits(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"v":1,"ok":true,"data":{"sessions":[`)
	for i := 0; i < maxSessions+10; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"tool":"claude","account":"default","id":"%08x-1b2c-4d3e-8f40-5a6b7c8d9e0f"}`, i)
	}
	b.WriteString("]}}\n")
	got, err := Link{SSH: &fakeShell{out: b.String()}}.Sessions(context.Background(), linkSrv, "", true)
	if err != nil || len(got.Sessions) != maxSessions || !got.Truncated {
		t.Fatalf("%v", err)
	}
	huge := `{"v":1,"ok":true,"data":{"sessions":[{"title":"` + strings.Repeat("x", maxSessionsReply) + `"}]}}`
	if _, err := (Link{SSH: &fakeShell{out: huge}}).Sessions(context.Background(), linkSrv, "", true); err == nil {
		t.Fatal("una respuesta enorme se corta y falla")
	}
}

func TestLinkThere(t *testing.T) {
	ctx := context.Background()
	good := `{"id":"` + testID + `","tool":"claude","chat":"` + remoteChat + `","account":"default","work":"web-abcdef","cwd":"/h/w",` +
		`"tmux":"copysse-claude-web-abcdef","from":"mael@portátil","started_at":"2026-11-30T10:00:00Z","live":{"id":"otro","state":"running","changes":-3}}`
	bad := strings.Replace(good, "copysse-claude-web-abcdef", "x; rm -rf ~", 1)
	odd := strings.Replace(good, `"running"`, `"loquesea"`, 1)
	sh := &fakeShell{out: domain.HandoffMark + "\n" + `{"v":1,"ok":true,"data":{"handoffs":[` + good + "," + bad + "," + odd + `],"agents":[` +
		`{"tool":"claude","pid":4321,"started":"2026-11-30T09:00:00Z","cwd":"/w"},{"tool":"claude","pid":1},{"tool":"x;y","pid":77}]}}` + "\n"}
	l := Link{SSH: sh}
	there, err := l.There(ctx, linkSrv, "")
	if err != nil || len(there.Agents) != 1 || there.Agents[0].PID != 4321 {
		t.Fatalf("agentes: %+v %v", there, err)
	}
	got := there.Handoffs
	if err != nil || len(got) != 2 || strings.Join(sh.argv, " ") != "copysse handoff list --hub-dir ~/.copysse-hub" {
		t.Fatalf("%+v %v %v", got, sh.argv, err)
	}
	if got[0].Live.ID != testID || got[0].Live.Changes != 0 || got[0].From != "mael@portátil" || got[1].Live.State != domain.HandoffMissing {
		t.Fatalf("%+v", got)
	}
	l.SSH = &fakeShell{out: "flag provided but not defined: -hub-dir\n", code: 2}
	if _, err := l.There(ctx, linkSrv, ""); !errors.Is(err, app.ErrRemoteOld) {
		t.Fatalf("antiguo: %v", err)
	}
}

func TestLinkStopAndRemove(t *testing.T) {
	ctx := context.Background()
	sh := &fakeShell{out: domain.HandoffMark + "\n" + `{"v":1,"ok":true}` + "\n"}
	l := Link{SSH: sh}
	p := domain.RemoteProc{Tool: domain.ToolClaude, PID: 4321, Started: time.Unix(1764500000, 0)}
	if err := l.StopProc(ctx, linkSrv, "", p); err != nil ||
		strings.Join(sh.argv, " ") != "copysse handoff stop-proc --hub-dir ~/.copysse-hub --tool claude --pid 4321 --started 1764500000" {
		t.Fatalf("%v %v", sh.argv, err)
	}
	sh.out = domain.HandoffMark + "\n" + `{"v":1,"ok":false,"error":{"code":"process_changed","text":"ya no es"}}` + "\n"
	if err := l.StopProc(ctx, linkSrv, "", p); !errors.Is(err, app.ErrProcessChanged) {
		t.Fatalf("otro proceso: %v", err)
	}
	sh.argv = nil
	for _, bad := range []domain.RemoteProc{{Tool: "claude; rm", PID: 4321, Started: p.Started}, {Tool: "claude", PID: 1, Started: p.Started},
		{Tool: "claude", PID: -1, Started: p.Started}, {Tool: "claude", PID: 4321}} {
		if err := l.StopProc(ctx, linkSrv, "", bad); err == nil || sh.argv != nil {
			t.Errorf("%+v: no debería llegar al servidor (%v)", bad, err)
		}
	}
	for _, bad := range []domain.RemoteSession{{Tool: "claude", Account: "default", ID: "x;y"}, {Tool: "claude", Account: "a;b", ID: remoteChat},
		{Tool: "-t", Account: "default", ID: remoteChat}} {
		if err := l.RemoveSession(ctx, linkSrv, "", bad); err == nil || sh.argv != nil {
			t.Errorf("%+v: no debería llegar al servidor (%v)", bad, err)
		}
	}
	sh.out = `{"v":1,"ok":true,"cmd":"session rm","data":{}}` + "\n"
	if err := l.RemoveSession(ctx, linkSrv, "", domain.RemoteSession{Tool: "claude", Account: "default", ID: remoteChat}); err != nil ||
		strings.Join(sh.argv, " ") != "copysse session rm "+remoteChat+" -t claude --account default -y --json" {
		t.Fatalf("%v %v", sh.argv, err)
	}
}

func TestLinkRefusesEmptyToken(t *testing.T) {
	ctx := context.Background()
	for out, want := range map[string]bool{`{"v":1,"ok":false,"error":{"code":"usage","text":"llave"}}`: true, `{"v":1,"ok":true,"data":{}}`: false} {
		sh := &fakeShell{out: domain.HandoffMark + "\n" + out + "\n"}
		got, err := Link{SSH: sh}.RefusesEmptyToken(ctx, linkSrv, "copysse")
		if err != nil || got != want || len(sh.in) != 0 || !strings.Contains(strings.Join(sh.argv, " "), "clean --hub-dir ~/.copysse-hub "+noHandoff+" --keep-auth") {
			t.Errorf("%s: %v %v %v", out, got, sh.argv, err)
		}
	}
	if _, err := (Link{SSH: &fakeShell{out: "?"}}).RefusesEmptyToken(ctx, linkSrv, ""); err == nil {
		t.Fatal("sin respuesta no se sabe")
	}
}

// TestProcsTerminate: solo SIGTERM a un proceso de verdad; uno que no existe
// no se puede coger.
func TestProcsTerminate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("señales Unix")
	}
	cmd := exec.Command("sleep", "60")
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	h, err := Procs{}.Hold(cmd.Process.Pid)
	if err != nil || !h.Alive() {
		t.Fatalf("coger: %v", err)
	}
	if err := h.Terminate(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil || !strings.Contains(err.Error(), "terminated") {
		t.Fatalf("terminó con %v", err)
	}
	if h.Alive() {
		t.Fatal("sigue vivo")
	}
	h.Release()
	if _, err := (Procs{}).Hold(cmd.Process.Pid); err == nil {
		t.Fatal("ya no existe")
	}
}

// TestInstallScriptUpdate: actualizar deja la copia del de antes, y si el
// nuevo no arranca en su sitio, lo devuelve.
func TestInstallScriptUpdate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("script de shell")
	}
	home := t.TempDir()
	mustAll(t, os.Chmod(home, 0o700))
	bin := filepath.Join(home, ".local", "bin")
	mustAll(t, os.MkdirAll(bin, 0o700), os.Chmod(filepath.Join(home, ".local"), 0o700))
	write := func(p, body string) { mustAll(t, os.WriteFile(p, []byte(body), 0o700)) }
	read := func(p string) string { b, _ := os.ReadFile(p); return string(b) }
	cur, prev := filepath.Join(bin, "copysse"), filepath.Join(bin, "copysse.prev")
	const old = "#!/bin/sh\necho viejo\n"
	write(cur, old)
	src := filepath.Join(t.TempDir(), "copysse")
	l := Link{SSH: localShell{home: home}}
	write(src, "#!/bin/sh\necho nuevo\n")
	if _, err := l.Install(context.Background(), linkSrv, src, ""); err != nil || read(cur) != read(src) || read(prev) != old {
		t.Fatalf("actualizar: %v %q %q", err, read(cur), read(prev))
	}
	// Arranca como temporal, pero no en su sitio: vuelve el de antes.
	before := read(cur)
	write(src, "#!/bin/sh\ncase \"$0\" in */copysse) exit 1;; esac\nexit 0\n")
	if _, err := l.Install(context.Background(), linkSrv, src, ""); !errors.Is(err, app.ErrEnvIncomplete) ||
		!strings.Contains(err.Error(), "se dejó el que había") || read(cur) != before {
		t.Fatalf("no arranca: %v %q", err, read(cur))
	}
	// Ni como temporal: no se toca nada.
	write(src, "#!/bin/sh\nexit 1\n")
	if _, err := l.Install(context.Background(), linkSrv, src, ""); err == nil || read(cur) != before {
		t.Fatalf("no arranca nunca: %v", err)
	}
	left, _ := os.ReadDir(bin)
	if len(left) != 2 {
		t.Fatalf("quedan restos: %v", left)
	}
	// Sin uno anterior y que no arranca en su sitio: no deja nada.
	mustAll(t, os.Remove(cur), os.Remove(prev))
	write(src, "#!/bin/sh\ncase \"$0\" in */copysse) exit 1;; esac\nexit 0\n")
	if _, err := l.Install(context.Background(), linkSrv, src, ""); err == nil || fileExists(cur) || fileExists(prev) {
		t.Fatalf("primera vez sin arrancar: %v", err)
	}
}

// TestLinkThereUnreadable (B1 y B7): un traspaso ilegible llega como tal, con
// lo que no vale en blanco, y el corte se dice.
func TestLinkThereUnreadable(t *testing.T) {
	sh := &fakeShell{out: domain.HandoffMark + "\n" + `{"v":1,"ok":true,"data":{"truncated":true,"handoffs":[` +
		`{"id":"h-20261130-1200-abcd","unreadable":true,"tool":"x;y","work":"../x","tmux":"a;b","from":"sin arroba","chat":"` + remoteChat +
		`","live":{"state":"running"},"live_error":"dañado"},{"id":"x","unreadable":true}],"agents":[]}}` + "\n"}
	got, err := Link{SSH: sh}.There(context.Background(), linkSrv, "")
	if err != nil || len(got.Handoffs) != 1 || !got.Truncated {
		t.Fatalf("%+v %v", got, err)
	}
	if h := got.Handoffs[0]; !h.Unreadable || h.Tool != "" || h.Work != "" || h.Tmux != "" || h.Chat != remoteChat || h.LiveErr != "dañado" || !h.MayRun() {
		t.Fatalf("%+v", h)
	}
	var b strings.Builder
	for i := 0; i < maxThere+1; i++ {
		fmt.Fprintf(&b, `,{"id":"h-20261130-1200-%04x","unreadable":true}`, i)
	}
	sh.out = domain.HandoffMark + "\n" + `{"v":1,"ok":true,"data":{"handoffs":[` + b.String()[1:] + `]}}` + "\n"
	if got, err := (Link{SSH: sh}).There(context.Background(), linkSrv, ""); err != nil || len(got.Handoffs) != maxThere || !got.Truncated {
		t.Fatalf("%v", err)
	}
}
