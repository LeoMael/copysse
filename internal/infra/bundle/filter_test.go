package bundle

import (
	"bytes"
	"testing"
)

// Una línea que el filtro quita (nil) se va con su salto; una vacía, no.
func TestFilterLinesDrops(t *testing.T) {
	f := func(l []byte) []byte {
		if bytes.HasPrefix(l, []byte("x")) {
			return nil
		}
		return l
	}
	for in, want := range map[string]string{"a\nx1\r\n\nb\nx2": "a\n\nb\n", "x\n": "", "a": "a", "a\r\nx\nb": "a\r\nb"} {
		if got := string(filterLines([]byte(in), f)); got != want {
			t.Errorf("%q → %q, quiero %q", in, got, want)
		}
	}
}
