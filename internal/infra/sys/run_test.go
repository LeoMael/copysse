package sys

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"copysse/internal/domain"
)

// script crea un ejecutable sh de prueba y devuelve su ruta.
func script(t *testing.T, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("usa sh")
	}
	p := filepath.Join(t.TempDir(), "prog")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRunOutputAndExitCode(t *testing.T) {
	bin := script(t, `cat; echo "$1" "$COPYSSE_X" "$PWD"; echo err >&2; exit 3`)
	dir := t.TempDir()
	out, err := Runner{}.Run(context.Background(), Cmd{Bin: bin, Args: []string{"a1"}, Env: []string{"COPYSSE_X=v"},
		Dir: dir, Stdin: strings.NewReader("in\n")})
	if err != nil || out.ExitCode != 3 || string(out.Stderr) != "err\n" {
		t.Fatalf("Run = %+v %v", out, err)
	}
	real, _ := filepath.EvalSymlinks(dir)
	if got := string(out.Stdout); got != "in\na1 v "+dir+"\n" && got != "in\na1 v "+real+"\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestRunErrors(t *testing.T) {
	bg := context.Background()
	if _, err := (Runner{}).Run(bg, Cmd{Bin: "no-existe-copysse-xyz"}); !errors.Is(err, ErrNotInstalled) {
		t.Errorf("ausente: %v", err)
	}
	if _, err := (Runner{}).Run(bg, Cmd{Bin: filepath.Join(t.TempDir(), "nada")}); !errors.Is(err, ErrNotInstalled) {
		t.Errorf("ruta ausente: %v", err)
	}
	slow := script(t, "exec sleep 5")
	_, err := Runner{Timeout: 50 * time.Millisecond}.Run(bg, Cmd{Bin: slow, Args: []string{"secreto"}})
	if !errors.Is(err, ErrTimeout) || strings.Contains(err.Error(), "secreto") {
		t.Errorf("timeout: %v", err)
	}
	ctx, cancel := context.WithCancel(bg)
	cancel()
	if _, err := (Runner{}).Run(ctx, Cmd{Bin: slow}); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelado: %v", err)
	}
	big := script(t, "while :; do echo xxxxxxxxxxxxxxxx; done")
	out, err := Runner{MaxOutput: 1000}.Run(bg, Cmd{Bin: big})
	if !errors.Is(err, ErrOutputTooLarge) || len(out.Stdout) != 1000 {
		t.Errorf("salida grande: %d %v", len(out.Stdout), err)
	}
	var w strings.Builder
	if _, err := (Runner{}).Run(bg, Cmd{Bin: script(t, "echo hola"), Stdout: &w}); err != nil || w.String() != "hola\n" {
		t.Errorf("Stdout = %q %v", w.String(), err)
	}
}

func TestRunnerEnv(t *testing.T) {
	r := Runner{Unset: []string{"DROP"}, Environ: func() []string {
		return []string{"KEEP=1", "drop=2", "OVER=old", "GONE=3"}
	}}
	got := strings.Join(r.Env(Cmd{Unset: []string{"gone"}, Env: []string{"OVER=new"}}), " ")
	if got != "KEEP=1 OVER=new" {
		t.Errorf("Env = %q", got)
	}
}

func TestRunInteractiveExit(t *testing.T) {
	bin := script(t, "exit 2")
	if err := (Runner{}).RunInteractive(context.Background(), Cmd{Bin: bin}); err == nil || !strings.Contains(err.Error(), "código 2") {
		t.Errorf("RunInteractive = %v", err)
	}
	if err := (Runner{}).RunInteractive(context.Background(), Cmd{Bin: script(t, "exit 0")}); err != nil {
		t.Errorf("RunInteractive = %v", err)
	}
}

func TestCurrentShell(t *testing.T) {
	if shellFor("windows") != domain.ShellPowerShell || shellFor("linux") != domain.ShellSh {
		t.Error("shellFor")
	}
	if CurrentShell() != shellFor(runtime.GOOS) {
		t.Error("CurrentShell")
	}
}

func TestTerminalConfirmerCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out strings.Builder
	ok, err := TerminalConfirmer{Out: &out, AssumeYes: true}.Confirm(ctx, domain.Confirmation{Text: "¿?"})
	if ok || !errors.Is(err, context.Canceled) {
		t.Errorf("Confirm = %v %v", ok, err)
	}
}
