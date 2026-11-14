package main

import (
	"strings"
	"testing"
)

func TestDoctorAndUI(t *testing.T) {
	home := isolate(t)
	fakeBin(t, home, "claude", claudeLogger(home+"/log"))
	out, err := runOut(t, "doctor", "--rc", home+"/.bashrc")
	if !strings.Contains(out, "claude") || (err != nil && !strings.Contains(err.Error(), "problema")) {
		t.Fatalf("doctor: %v\n%s", err, out)
	}
	if _, err := runOut(t, "ui"); err == nil || !strings.Contains(err.Error(), "terminal") {
		t.Errorf("ui sin terminal: %v", err)
	}
	if _, err := runOut(t, "ui", "suelto"); err == nil {
		t.Error("ui con argumentos sin error")
	}
}
