package claude

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestEachLine(t *testing.T) {
	long := strings.Repeat("x", 3*lineBuffer+7)
	var got []int
	err := eachLine(strings.NewReader("a\n\n  \n"+long+"\nbb\n"+long[:lineBuffer]+"\n"+long[:lineBuffer-1]+"\nfin"), func(b []byte) {
		got = append(got, len(strings.TrimSpace(string(b))))
	})
	want := fmt.Sprint([]int{1, len(long), 2, lineBuffer, lineBuffer - 1, 3})
	if err != nil || fmt.Sprint(got) != want {
		t.Errorf("%v %v, se esperaba %s", got, err, want)
	}
	got = nil
	if err := eachLine(strings.NewReader(long), func(b []byte) { got = append(got, len(b)) }); err != nil || len(got) != 1 || got[0] != len(long) {
		t.Errorf("sin salto final: %v %v", got, err)
	}
}

// Listar muchas conversaciones con registros grandes ni pide memoria por cada
// línea ni retiene los mensajes enteros.
func TestListMemory(t *testing.T) {
	dir := t.TempDir()
	prompt := `{"type":"user","cwd":"/p","message":{"role":"user","content":"` + strings.Repeat("palabra ", 64<<10) + `"}}` + "\n"
	line := `{"type":"assistant","cwd":"/p","message":{"content":"` + strings.Repeat("y", 100<<10) + `"}}` + "\n"
	var paths []string
	for i := range 40 {
		p := filepath.Join(dir, fmt.Sprintf("%08d-0000-4000-8000-000000000000.jsonl", i))
		if err := os.WriteFile(p, []byte(prompt+strings.Repeat(line, 10)), 0o600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, p)
	}
	heap := func() (live, total uint64) {
		var m runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&m)
		return m.HeapAlloc, m.TotalAlloc
	}
	live0, total0 := heap()
	list, warns := scanAll(paths)
	live1, total1 := heap()
	if len(list) != 40 || len(warns) != 0 || len(list[0].FirstPrompt) == 0 {
		t.Fatalf("%d %v", len(list), warns)
	}
	if n := int64(live1) - int64(live0); n > 2<<20 {
		t.Errorf("la lista retiene %d KB", n>>10)
	}
	if n := (total1 - total0) >> 20; n > 170 { // 60 MB de registros; sin reutilizar, más de 300
		t.Errorf("listar pidió %d MB", n)
	}
	runtime.KeepAlive(list)
}
