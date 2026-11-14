package text

import "testing"

func TestTermCleaner(t *testing.T) {
	tests := []struct {
		name   string
		chunks []string
		want   string
	}{
		{"texto", []string{"hola\r\nmundo\n"}, "hola\nmundo\n"},
		{"colores", []string{"\x1b[1;32m✓ listo\x1b[0m\n"}, "✓ listo\n"},
		{"cr suelto", []string{"a\rb"}, "a\nb"},
		{"crlf partido", []string{"a\r", "\nb"}, "a\nb"},
		{"cursor adelante", []string{"Paste\x1b[1Ccode"}, "Paste code"},
		{"csi partida", []string{"x\x1b[3", "8;5;12", "my"}, "xy"},
		{"osc título", []string{"\x1b]0;título\x07ok"}, "ok"},
		{"osc 8", []string{"\x1b]8;;https://claude.ai/x\x1b\\aquí\x1b]8;;\x1b\\"}, " https://claude.ai/x aquí"},
		{"osc 8 partido", []string{"\x1b]8;id=1;https://a", ".b/c\x07t"}, " https://a.b/c t"},
		{"dcs", []string{"a\x1bPq#0;2\x1b\\b"}, "ab"},
		{"esc charset", []string{"\x1b(Bz"}, "z"},
		{"utf8 partido", []string{"c\xc3", "\xb3digo"}, "código"},
		{"utf8 de 3 bytes", []string{"a\xe2\x9c", "\x93b"}, "a✓b"},
		{"controles", []string{"a\x00\x07\x08b\tc\u202ed"}, "ab cd"},
		{"inválido", []string{"a\xffb"}, "ab"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c TermCleaner
			got := ""
			for _, ch := range tt.chunks {
				got += c.Clean([]byte(ch))
			}
			if got != tt.want {
				t.Errorf("Clean = %q, quiero %q", got, tt.want)
			}
		})
	}
}

func TestTermCleanerOSCCap(t *testing.T) {
	var c TermCleaner
	long := make([]byte, maxOSC*2)
	for i := range long {
		long[i] = 'a'
	}
	got := c.Clean(append(append([]byte("\x1b]8;;https://x/"), long...), 0x07))
	if len(got) > maxOSC+2 {
		t.Errorf("OSC sin tope: %d bytes", len(got))
	}
}
