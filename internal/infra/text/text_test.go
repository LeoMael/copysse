package text

import "testing"

func TestSanitize(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},
		{"hola mundo", "hola mundo"},
		{"ñandú – café ☕ 日本", "ñandú – café ☕ 日本"},
		{"a\x1b[31mrojo\x1b[0m", "a?[31mrojo?[0m"},
		{"línea1\nlínea2\r\t", "línea1?línea2??"},
		{"\x00\x07\x7f", "???"},
		{"c1\u0085\u009b2J", "c1??2J"},
		{"x\u2028y\u2029z", "x?y?z"},
		{"bidi\u202ate\u202bx\u202c\u202d\u202e", "bidi?te?x???"},
		{"iso\u2066a\u2067b\u2068c\u2069", "iso?a?b?c?"},
		{"\u200b\u2065\u206a\u2027 ", "\u200b\u2065\u206a\u2027 "},
		{"roto\xff", "roto\uFFFD"},
	}
	for _, c := range cases {
		if got := Sanitize(c.in); got != c.want {
			t.Errorf("Sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestTrunc(t *testing.T) {
	cases := []struct {
		in   string
		n    int
		want string
	}{
		{"hola", 10, "hola"},
		{"hola", 4, "hola"},
		{"hola mundo", 5, "hola…"},
		{"ñandú日本", 3, "ña…"},
		{"abc", 1, "…"},
		{"abc", 0, ""},
		{"abc", -3, ""},
		{"", 3, ""},
	}
	for _, c := range cases {
		if got := Trunc(c.in, c.n); got != c.want {
			t.Errorf("Trunc(%q, %d) = %q, want %q", c.in, c.n, got, c.want)
		}
	}
}

func TestHumanSize(t *testing.T) {
	cases := []struct {
		n    int64
		want string
	}{
		{0, "0 B"},
		{1023, "1023 B"},
		{1024, "1 KB"},
		{1536, "2 KB"},
		{5 << 20, "5.0 MB"},
		{3 << 30, "3.0 GB"},
	}
	for _, c := range cases {
		if got := HumanSize(c.n); got != c.want {
			t.Errorf("HumanSize(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}

func TestQuoteSh(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", "''"},
		{"/a/b-c_d.e", "/a/b-c_d.e"},
		{"/a b", "'/a b'"},
		{"it's", `'it'\''s'`},
		{"$HOME", "'$HOME'"},
		{"a;rm -rf", "'a;rm -rf'"},
		{"ñ", "'ñ'"},
	}
	for _, c := range cases {
		if got := QuoteSh(c.in); got != c.want {
			t.Errorf("QuoteSh(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	if got := QuoteShAlways("abc"); got != "'abc'" {
		t.Errorf("QuoteShAlways = %q", got)
	}
}

func TestQuotePS(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", "''"},
		{`C:\a b`, `'C:\a b'`},
		{`C:\a'b`, `'C:\a''b'`},
		{"x\u2018y\u2019z\u201a\u201b", "'x\u2018\u2018y\u2019\u2019z\u201a\u201a\u201b\u201b'"},
		{"$env:X", "'$env:X'"},
	}
	for _, c := range cases {
		if got := QuotePS(c.in); got != c.want {
			t.Errorf("QuotePS(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestPlural(t *testing.T) {
	for _, c := range []struct {
		n    int
		want string
	}{{0, "0 sesiones abiertas"}, {1, "1 sesión abierta"}, {2, "2 sesiones abiertas"}} {
		if got := Pluralf(c.n, "%d sesión abierta", "%d sesiones abiertas"); got != c.want {
			t.Errorf("Pluralf(%d) = %q, want %q", c.n, got, c.want)
		}
		if got := Plural(c.n, "x", "xs"); (c.n == 1) != (got == "x") {
			t.Errorf("Plural(%d) = %q", c.n, got)
		}
	}
}
