//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuthStatusLive(t *testing.T) {
	home := isolate(t)
	logs := t.TempDir()
	e2eClaude(t, home, logs)
	writeToken(t, "", goodToken)
	if _, err := runOut(t, "account", "add", "--count", "1", "-y"); err != nil {
		t.Fatal(err)
	}
	writeToken(t, "2", goodToken)
	if err := os.WriteFile(filepath.Join(home, ".claude-2", ".claude.json"), []byte(`{"hasCompletedOnboarding":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := runOut(t, "auth", "status", "--account", "2")
	if err != nil || !strings.Contains(out, "no se comprobó contra el servidor") || strings.Contains(out, "Comprobado") {
		t.Fatalf("sin --live: %v\n%s", err, out)
	}
	out, err = runOut(t, "auth", "status", "--account", "2", "--live")
	if err != nil || !strings.Contains(out, "Comprobado contra el servidor") || !strings.Contains(out, "cuota") {
		t.Fatalf("--live: %v\n%s", err, out)
	}
	writeToken(t, "2", otherToken)
	out, err = runOut(t, "auth", "status", "--account", "2", "--live")
	if err == nil || !strings.Contains(out, "rechazó") || strings.Contains(out, otherToken) {
		t.Fatalf("--live rechazada: %v\n%s", err, out)
	}
}

func TestAccountLoginNeedsTerminalAndCountRules(t *testing.T) {
	home := isolate(t)
	e2eClaude(t, home, t.TempDir())
	if _, err := runOut(t, "account", "login"); err == nil || !strings.Contains(err.Error(), "terminal") {
		t.Fatalf("account login sin terminal: %v", err)
	}
	if _, err := runOut(t, "account", "add", "x", "--count", "2", "-y"); err == nil {
		t.Fatal("--count con NOMBRE sin error")
	}
}

func TestSetupCommand(t *testing.T) {
	home := isolate(t)
	e2eClaude(t, home, t.TempDir())
	out, err := runOut(t, "setup", "-y")
	if err != nil || !strings.Contains(out, "Equipo preparado") {
		t.Fatalf("setup: %v\n%s", err, out)
	}
	out, err = runOut(t, "setup", "-y")
	if err != nil || !strings.Contains(out, "Equipo preparado") {
		t.Fatalf("setup otra vez: %v\n%s", err, out)
	}
}
