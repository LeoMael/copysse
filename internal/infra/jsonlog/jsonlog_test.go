package jsonlog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestEach(t *testing.T) {
	in := "uno\n\n  \n" + strings.Repeat("x", 600<<10) + "\r\ndos\n" + strings.Repeat("y", 300<<10) + "\ntres"
	var got []string
	skipped, err := Each(context.Background(), strings.NewReader(in), 400<<10, func(b []byte) error {
		got = append(got, string(b[:min(len(b), 4)]))
		return nil
	})
	if err != nil || skipped != 1 || strings.Join(got, ",") != "uno,dos,yyyy,tres" {
		t.Fatalf("%v %d %v", got, skipped, err)
	}
	n := 0
	if _, err := Each(context.Background(), strings.NewReader("a\nb\nc\n"), 10, func([]byte) error { n++; return ErrStop }); err != nil || n != 1 {
		t.Fatalf("ErrStop: %d %v", n, err)
	}
	bad := errors.New("x")
	if _, err := Each(context.Background(), strings.NewReader("a\n"), 10, func([]byte) error { return bad }); err != bad {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Each(ctx, strings.NewReader("a\n"), 10, func([]byte) error { return nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestDecode(t *testing.T) {
	var v struct {
		A string
		B string
	}
	if !Decode([]byte(`{"A":{"x":1},"B":"b"}`), &v) || v.B != "b" {
		t.Errorf("un tipo inesperado no invalida lo demás: %+v", v)
	}
	for _, bad := range []string{`{"A":`, `nada`, strings.Repeat("[", 20000)} {
		if Decode([]byte(bad), &v) {
			t.Errorf("Decode(%.10q)", bad)
		}
	}
}

func TestRead(t *testing.T) {
	read := func(data []byte) *Sample {
		t.Helper()
		s, err := Read(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	if s := read([]byte("a\nb")); !s.Whole || len(s.Lines()) != 2 || s.Scale(7) != 7 {
		t.Errorf("pequeño: %+v", s)
	}
	if s := read(nil); !s.Whole || len(s.Lines()) != 0 {
		t.Errorf("vacío: %+v", s)
	}
	line := strings.Repeat("z", 999) + "\n"
	big := read([]byte("primera\n" + strings.Repeat(line, 5000) + "última\n"))
	ls := big.Lines()
	if big.Whole || string(ls[0]) != "primera" || string(ls[len(ls)-1]) != "última" || big.Bytes > 2*window {
		t.Errorf("grande: %d líneas, %d bytes", len(ls), big.Bytes)
	}
	if n := big.Scale(len(ls)); n < 4900 || n > 5100 {
		t.Errorf("estimación: %d", n)
	}
	// Una punta con una sola línea enorme: la ventana crece.
	huge := strings.Repeat("w", 2<<20) + "\n"
	s := read([]byte("a\n" + strings.Repeat(line, 3000) + huge + "fin\n"))
	if ls := s.Lines(); string(ls[len(ls)-1]) != "fin" {
		t.Errorf("final: %.20q", ls[len(ls)-1])
	}
	s = read([]byte(strings.Repeat(line, 3000) + strings.Repeat("w", 900<<10) + "\n"))
	if len(s.Head) == 0 || len(s.Tail) == 0 {
		t.Errorf("última línea grande: %d %d", len(s.Head), len(s.Tail))
	}
	// Sin ningún salto no hay líneas, y no falla.
	if s := read(bytes.Repeat([]byte("q"), 40<<20)); len(s.Lines()) != 0 || s.Scale(0) != 0 {
		t.Errorf("sin saltos: %d", len(s.Lines()))
	}
}

func parseText(line []byte) ([]domain.ChatMessage, bool) {
	var v struct{ T []string }
	if json.Unmarshal(line, &v) != nil {
		return nil, false
	}
	var out []domain.ChatMessage
	for _, s := range v.T {
		out = append(out, domain.ChatMessage{Role: "user", Kind: domain.MsgText, Text: s})
	}
	return out, true
}

func TestReadPage(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.jsonl")
	var b strings.Builder
	for i := 1; i <= 10; i += 2 {
		fmt.Fprintf(&b, `{"T":["m%d","m%d"]}`+"\nrota {\n", i, i+1)
	}
	if err := os.WriteFile(p, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	page := func(from, limit int) (string, *domain.Transcript) {
		t.Helper()
		tr, err := ReadPage(context.Background(), p, app.TranscriptPage{From: from, Limit: limit}, parseText)
		if err != nil {
			t.Fatal(err)
		}
		var ns []string
		for _, m := range tr.Messages {
			if m.Text != fmt.Sprintf("m%d", m.N) {
				t.Errorf("%+v", m)
			}
			ns = append(ns, fmt.Sprint(m.N))
		}
		return strings.Join(ns, " "), tr
	}
	for _, c := range []struct {
		from, limit int
		want        string
		more        bool
		total       int
	}{{0, 3, "1 2 3", true, -1}, {4, 3, "4 5 6", true, -1}, {9, 5, "9 10", false, 10}, {11, 5, "", false, 10}, {-3, 0, "8 9 10", false, 10},
		{-50, 0, "1 2 3 4 5 6 7 8 9 10", false, 10}, {1, 10, "1 2 3 4 5 6 7 8 9 10", false, 10}} {
		got, tr := page(c.from, c.limit)
		if got != c.want || tr.More != c.more || tr.Total != c.total {
			t.Errorf("from %d limit %d: %q more=%v total=%d", c.from, c.limit, got, tr.More, tr.Total)
		}
	}
	if _, tr := page(1, 0); tr.BadLines != 5 {
		t.Errorf("líneas rotas: %d", tr.BadLines)
	}
}

// Un registro hostil: una línea gigante, textos enormes y miles de mensajes
// por línea; la página nunca pasa de sus topes.
func TestReadPageHostile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.jsonl")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprintf(f, `{"T":["%s"]}`+"\n", strings.Repeat("g", MaxLine))
	for range 500 {
		fmt.Fprintf(f, `{"T":["%s"]}`+"\n", strings.Repeat("ñ", 10<<10))
	}
	fmt.Fprintf(f, `{"T":[%s"z"]}`+"\n", strings.Repeat(`"z",`, 5000))
	f.Close()
	for _, from := range []int{1, -100000} {
		tr, err := ReadPage(context.Background(), p, app.TranscriptPage{From: from, Limit: 1 << 30}, parseText)
		if err != nil || len(tr.Messages) == 0 || len(tr.Messages) > MaxPage {
			t.Fatalf("%d: %v", from, err)
		}
		n := 0
		for _, m := range tr.Messages {
			n += len(m.Text)
			if len(m.Text) > domain.MaxMessageText || strings.ContainsRune(m.Text, '�') || m.Truncated != (len(m.Text) > 100) {
				t.Fatalf("mensaje de %d bytes, truncated=%v", len(m.Text), m.Truncated)
			}
		}
		if n > maxPageBytes || from > 0 && (!tr.More || tr.BadLines != 1) || from < 0 && tr.Total != 5501 {
			t.Errorf("%d: %d bytes, %+v", from, n, tr.Total)
		}
	}
	link := p + ".l"
	if os.Symlink(p, link) == nil {
		if _, err := ReadPage(context.Background(), link, app.TranscriptPage{}, parseText); err == nil {
			t.Error("leyó a través de un enlace")
		}
	}
}
