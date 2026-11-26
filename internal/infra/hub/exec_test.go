package hub

import (
	"context"
	"io"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// countExec cuenta las órdenes que van por Exec y por ExecShared.
type countExec struct{ plain, shared int }

func (e *countExec) Exec(_ context.Context, _ domain.Server, _ []string, _ io.Reader, w io.Writer) (int, error) {
	e.plain++
	_, err := io.WriteString(w, mark+app.SudoRoot+"\n")
	return 0, err
}

func (e *countExec) ExecShared(_ context.Context, _ domain.Server, _ []string, _ io.Reader, w io.Writer) (int, error) {
	e.shared++
	_, err := io.WriteString(w, mark)
	return 0, err
}

// Las órdenes del almacén (usuario dedicado) se multiplexan; las del
// administrador en `server setup` nunca: no dejan una conexión maestra viva.
func TestStoreSharesAdminDoesNot(t *testing.T) {
	e := &countExec{}
	c := Client{SSH: e}
	ctx := context.Background()
	if _, err := c.Spaces(ctx, domain.Server{Name: "vps", Target: "copysse@h"}); err != nil {
		t.Fatal(err)
	}
	if mode, err := c.SudoMode(ctx, domain.Server{Target: "admin@h"}); err != nil || mode != app.SudoRoot {
		t.Fatalf("sudomode: %q %v", mode, err)
	}
	if e.shared != 1 || e.plain != 1 {
		t.Fatalf("almacén por ExecShared %d, administrador por Exec %d", e.shared, e.plain)
	}
}
