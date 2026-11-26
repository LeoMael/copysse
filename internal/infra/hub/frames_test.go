package hub

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func frame(body string) (sha string, out []byte) {
	h := sha256.Sum256([]byte(body))
	sha = hex.EncodeToString(h[:])
	return sha, []byte(sha + " " + strconv.Itoa(len(body)) + "\n" + body)
}

// Un objeto solo se acepta con el tamaño que fija el índice: el servidor no
// puede mandar más (ni menos) de lo que se pidió.
func TestFrameWriterRequiresIndexSize(t *testing.T) {
	sha, data := frame("objeto cifrado")
	for name, size := range map[string]int64{"más grande": 13, "más pequeño": 15} {
		dir := t.TempDir()
		fw := &frameWriter{dir: dir, want: map[string]int64{sha: size}}
		fw.Write(data)
		if err := fw.close(); !errors.Is(err, app.ErrIntegrity) || !strings.Contains(err.Error(), "el índice dice") {
			t.Fatalf("%s: %v", name, err)
		}
		if left, _ := os.ReadDir(dir); len(left) != 0 {
			t.Fatalf("%s: quedó %v", name, left)
		}
	}
	dir := t.TempDir()
	fw := &frameWriter{dir: dir, want: map[string]int64{sha: 14}}
	fw.Write(data[:10])
	fw.Write(data[10:])
	if err := fw.close(); err != nil || !fw.done[sha] {
		t.Fatalf("tamaño correcto: %v", err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, sha+".age")); string(got) != "objeto cifrado" {
		t.Fatalf("objeto: %q", got)
	}
}

// replyExec responde a cualquier orden con la marca y out.
type replyExec []byte

func (r replyExec) Exec(_ context.Context, _ domain.Server, _ []string, _ io.Reader, w io.Writer) (int, error) {
	_, err := w.Write(append([]byte(mark), r...))
	return 0, err
}

// FetchObjects pasa al frameWriter los tamaños del índice: un servidor que
// manda el objeto pedido con otro tamaño no deja nada en la carpeta.
func TestFetchObjectsUsesIndexSizes(t *testing.T) {
	sha, data := frame("objeto cifrado")
	c := Client{SSH: replyExec(data)}
	srv := domain.Server{Name: "vps", Target: "u@h"}
	dir := t.TempDir()
	err := c.FetchObjects(context.Background(), srv, "personal", []app.HubObject{{Name: sha, Size: 9}}, dir)
	if !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("otro tamaño: %v", err)
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Fatalf("quedó %v", left)
	}
	if err := c.FetchObjects(context.Background(), srv, "personal", []app.HubObject{{Name: sha, Size: 14}}, dir); err != nil {
		t.Fatal(err)
	}
}

func TestWantedObjectsLimits(t *testing.T) {
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	cases := map[string]struct {
		objs []app.HubObject
		want error
	}{
		"sin tamaño":   {[]app.HubObject{{Name: a}}, app.ErrIntegrity},
		"negativo":     {[]app.HubObject{{Name: a, Size: -1}}, app.ErrIntegrity},
		"enorme":       {[]app.HubObject{{Name: a, Size: maxObject + 1}}, app.ErrIntegrity},
		"total":        {[]app.HubObject{{Name: a, Size: maxObject}, {Name: b, Size: maxObject}, {Name: strings.Repeat("c", 64), Size: maxObject}, {Name: strings.Repeat("d", 64), Size: maxObject}, {Name: strings.Repeat("e", 64), Size: 1}}, app.ErrUsage},
		"repetido":     {[]app.HubObject{{Name: a, Size: 1}, {Name: a, Size: 1}}, nil},
		"nombre falso": {[]app.HubObject{{Name: "../x", Size: 1}}, nil},
	}
	for name, c := range cases {
		_, err := wantedObjects(c.objs)
		if err == nil || (c.want != nil && !errors.Is(err, c.want)) {
			t.Errorf("%s: %v", name, err)
		}
	}
	got, err := wantedObjects([]app.HubObject{{Name: a, Size: 3}, {Name: b, Size: maxObject}})
	if err != nil || got[a] != 3 || got[b] != maxObject {
		t.Fatalf("válidos: %v %v", got, err)
	}
}
