package hub

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// cutExec es un ssh que lee un poco de la subida y se corta.
type cutExec struct{}

func (cutExec) Exec(_ context.Context, _ domain.Server, _ []string, in io.Reader, _ io.Writer) (int, error) {
	_, _ = io.ReadFull(in, make([]byte, 4<<10))
	return 0, app.ErrConnect
}

// Cuando Commit vuelve con un error, ya nadie lee los archivos de la subida:
// quien llama borra su carpeta enseguida (en Windows no se puede borrar un
// archivo abierto).
func TestCommitCutReleasesFiles(t *testing.T) {
	dir := t.TempDir()
	data := bytes.Repeat([]byte("x"), 1<<20)
	p := filepath.Join(dir, "o")
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	cm := app.HubCommit{BaseRev: 0, Index: []byte("i"), IndexSHA: sum([]byte("i")),
		Objects: []app.HubUpload{{Name: sum(data) + ".age", Path: p}}}
	buf := make([]byte, 1<<20)
	for _, team := range []string{"", "acme"} {
		s := domain.Server{Name: "vps", Target: "copysse@h", Team: team}
		for range 100 {
			if _, err := (Client{SSH: cutExec{}}).Commit(context.Background(), s, "personal", cm); !errors.Is(err, app.ErrConnect) {
				t.Fatal(err)
			}
			if st := string(buf[:runtime.Stack(buf, true)]); strings.Contains(st, "hub.writeCommit") {
				t.Fatal("la gorutina que lee los archivos sigue tras volver Commit")
			}
		}
	}
}
