package sys

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestParseChoice(t *testing.T) {
	cases := []struct {
		in   string
		want int
		ok   bool
	}{{"\n", 1, true}, {" 3 \n", 2, true}, {"1", 0, true}, {"4", 0, false}, {"0", 0, false}, {"dos", 0, false}}
	for _, c := range cases {
		if got, ok := parseChoice(c.in, 3, 2); got != c.want || ok != c.ok {
			t.Errorf("parseChoice(%q) = %d %v", c.in, got, ok)
		}
	}
}

func TestTerminalChooserYesAndNoTTY(t *testing.T) {
	ctx := context.Background()
	if i, err := (TerminalChooser{AssumeYes: true}).Choose(ctx, "¿?", 3, 2); err != nil || i != 1 {
		t.Errorf("-y = %d %v", i, err)
	}
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	var out bytes.Buffer
	if _, err := (TerminalChooser{In: null, Out: &out}).Choose(ctx, "Elige:", 3, 1); !errors.Is(err, ErrNoTerminal) {
		t.Errorf("sin terminal: %v", err)
	}
	if !strings.Contains(out.String(), "usa -y") {
		t.Errorf("sin la pista de -y: %q", out.String())
	}
	if _, err := (TerminalChooser{}).Choose(ctx, "x", 2, 3); err == nil {
		t.Error("por defecto fuera de rango sin error")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := (TerminalChooser{AssumeYes: true}).Choose(canceled, "x", 2, 1); !errors.Is(err, context.Canceled) {
		t.Errorf("ctx cancelado: %v", err)
	}
}
