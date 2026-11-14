package pathmap

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func runJSONL(t *testing.T, paths []KeyPath, m Mapper, in string) (string, int, int) {
	t.Helper()
	var out bytes.Buffer
	st, err := JSONL(paths, m)(&out, strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	return out.String(), st.Changed, st.Invalid
}

func TestJSONLRoundTrip(t *testing.T) {
	m := New(Pair{"/home/a/repo", `C:\Users\b\repo`})
	tests := []struct {
		name, in, want string
		changed        int
	}{
		{"LF con salto final",
			"{\"cwd\":\"/home/a/repo\"}\n{\"type\":\"x\"}\n{\"cwd\":\"/home/a/repo/s\"}\n",
			"{\"cwd\":\"C:\\\\Users\\\\b\\\\repo\"}\n{\"type\":\"x\"}\n{\"cwd\":\"C:\\\\Users\\\\b\\\\repo\\\\s\"}\n", 2},
		{"CRLF sin salto final",
			"{\"cwd\":\"/home/a/repo\"}\r\n{\"type\":\"é\\u00e9\"}\r\n{\"cwd\":\"/home/a/repo\"}",
			"{\"cwd\":\"C:\\\\Users\\\\b\\\\repo\"}\r\n{\"type\":\"é\\u00e9\"}\r\n{\"cwd\":\"C:\\\\Users\\\\b\\\\repo\"}", 2},
		{"mezcla CRLF/LF y líneas en blanco",
			"{\"cwd\":\"/home/a/repo\"}\r\n\n\r\n{\"cwd\":\"/other\"}\n",
			"{\"cwd\":\"C:\\\\Users\\\\b\\\\repo\"}\r\n\n\r\n{\"cwd\":\"/other\"}\n", 1},
		{"sin cambios byte a byte",
			"{\"a\":\"\\\"\\\\\"}\n{\"message\":{\"cwd\":\"/home/a/repo\"}}",
			"{\"a\":\"\\\"\\\\\"}\n{\"message\":{\"cwd\":\"/home/a/repo\"}}", 0},
		{"vacío", "", "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, n, bad := runJSONL(t, topCwd, m, tt.in)
			if got != tt.want || n != tt.changed || bad != 0 {
				t.Errorf("out = %q (%d, %d)\nwant %q (%d, 0)", got, n, bad, tt.want, tt.changed)
			}
		})
	}
}

func TestJSONLInvalidLinesPassThrough(t *testing.T) {
	in := "{\"cwd\":\"/a\"}\n\n{\"type\":\"x\"}\n{\"cwd\": oops}\r\n{\"cwd\":\"/a/s\"}\n{\"x\":1, \"cwd\":\"/a\""
	want := "{\"cwd\":\"/b\"}\n\n{\"type\":\"x\"}\n{\"cwd\": oops}\r\n{\"cwd\":\"/b/s\"}\n{\"x\":1, \"cwd\":\"/a\""
	got, n, bad := runJSONL(t, topCwd, New(Pair{"/a", "/b"}), in)
	if got != want || n != 2 || bad != 2 {
		t.Errorf("out = %q (%d, %d)\nwant %q (2, 2)", got, n, bad, want)
	}
}

func TestJSONLCodexEndings(t *testing.T) {
	in := "{\"payload\":{\"cwd\":\"/a\"}}\r\nroto{\n{\"payload\":{\"cwd\":\"/z\"}}"
	got, n, bad := runJSONL(t, codexPaths, New(Pair{"/a", "/b"}), in)
	if got != "{\"payload\":{\"cwd\":\"/b\"}}\r\nroto{\n{\"payload\":{\"cwd\":\"/z\"}}" || n != 1 || bad != 1 {
		t.Errorf("salida: %q (%d, %d)", got, n, bad)
	}
}

func TestJSONLBigLine(t *testing.T) {
	big := strings.Repeat(`abc \"q\" \\ \u00e9 ñ `, 5*1024*1024/20)
	line := `{"type":"assistant","message":{"cwd":"/home/a/repo","content":"` + big + `"},"cwd":"/home/a/repo/sub"}`
	in := `{"cwd":"/home/a/repo"}` + "\n" + line + "\n" + `{"x":1}`
	got, n, _ := runJSONL(t, topCwd, New(Pair{"/home/a/repo", "/srv/r"}), in)
	wantLine := strings.Replace(line, `"cwd":"/home/a/repo/sub"`, `"cwd":"/srv/r/sub"`, 1)
	want := `{"cwd":"/srv/r"}` + "\n" + wantLine + "\n" + `{"x":1}`
	if n != 2 || got != want {
		t.Fatalf("changed=%d, salida distinta (len got=%d want=%d)", n, len(got), len(want))
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("disco lleno") }

type failReader struct{}

func (failReader) Read([]byte) (int, error) { return 0, errors.New("fallo de lectura") }

func TestJSONLErrors(t *testing.T) {
	tr := JSONL(topCwd, New(Pair{"/a", "/b"}))
	if _, err := tr(failWriter{}, strings.NewReader("{\"cwd\":\"/a\"}\n")); err == nil {
		t.Error("se esperaba error de escritura")
	}
	if _, err := tr(&bytes.Buffer{}, failReader{}); err == nil {
		t.Error("se esperaba error de lectura")
	}
}
