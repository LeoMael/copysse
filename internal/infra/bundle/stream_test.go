package bundle

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
)

func TestWholeLines(t *testing.T) {
	big := strings.Repeat("x", 3*tailChunk)
	for in, want := range map[string]string{
		"": "", "{}": "{}", "{": "", "{}\n": "{}\n", "{}\n{}": "{}\n{}", "{}\n{\"a\":": "{}\n", "\n": "\n",
		"{}\n\"" + big + "\"": "{}\n\"" + big + "\"", "{}\n\"" + big: "{}\n", big: "", "1\n" + big + "\n{": "1\n" + big + "\n",
	} {
		if got := string(cutPartialLine([]byte(in))); got != want {
			t.Errorf("%.20q (%d): quedan %d, se esperaban %d", in, len(in), len(got), len(want))
		}
	}
}

// Empaquetar un registro grande no lo mete entero en memoria.
func TestWriteStreams(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "grande.jsonl")
	f, err := os.Create(src)
	if err != nil {
		t.Fatal(err)
	}
	line := `{"t":"` + strings.Repeat("y", 1<<20-10) + "\"}\n"
	for range 64 {
		if _, err := f.WriteString(line); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.WriteString(`{"a medias`); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	io := IO{Version: "x", Hostname: func() string { return "h" }, Home: func() (string, error) { return dir, nil }, TempDir: dir}
	out := filepath.Join(dir, "p.copysse")
	if _, err := io.Write(context.Background(), out, app.Manifest{Tool: "claude"},
		[]app.ExportEntry{{Src: src, Dst: "s/x.jsonl", CutPartialLine: true}}); err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)
	if n := (after.TotalAlloc - before.TotalAlloc) >> 20; n > 16 {
		t.Errorf("empaquetar 64 MB pidió %d MB", n)
	}
	b, err := io.Extract(context.Background(), out)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if fi, err := os.Stat(filepath.Join(b.Root(), "s", "x.jsonl")); err != nil || fi.Size() != int64(64*len(line)) {
		t.Errorf("%v %v", fi, err)
	}
}
