package setupmark

import (
	"path/filepath"
	"testing"
)

func TestMarker(t *testing.T) {
	m := Marker{Dir: filepath.Join(t.TempDir(), "cfg")}
	if done, err := m.Done(); err != nil || done {
		t.Fatalf("antes: %v %v", done, err)
	}
	if err := m.MarkDone(); err != nil {
		t.Fatal(err)
	}
	if done, err := m.Done(); err != nil || !done {
		t.Fatalf("después: %v %v", done, err)
	}
}
