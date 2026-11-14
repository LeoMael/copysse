package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
	"copysse/internal/present"
)

// cliConfirmer contesta las confirmaciones por la terminal (o con -y) y
// muestra cada plan con present.Preview antes de la primera pregunta. Se
// pasa en cada llamada a la app.
type cliConfirmer struct {
	out    io.Writer
	in     *os.File // nil = stdin
	yes    bool
	denied string // ID de la última pregunta contestada con "no"
}

var (
	_ app.Confirmer = (*cliConfirmer)(nil)
	_ app.Reviewer  = (*cliConfirmer)(nil)
)

// confirmer crea el confirmador de un comando (-y = yes), que lee de stdin.
func (c *cli) confirmer(yes bool) *cliConfirmer {
	return &cliConfirmer{out: c.out, yes: yes}
}

// Review imprime el plan. Con -y las preguntas no se muestran, así que el
// plan repite lo que ya se dio por confirmado.
func (c *cliConfirmer) Review(_ context.Context, p app.Preview) error {
	printLines(c.out, present.PreviewWith(p, present.PlanOptions{AssumeYes: c.yes}))
	return nil
}

// Confirm hace la pregunta (las peligrosas, destacadas). Si se cancela ctx
// (Ctrl-C) mientras espera la respuesta, sys.TerminalConfirmer devuelve el
// error de ctx sin esperar a la lectura.
func (c *cliConfirmer) Confirm(ctx context.Context, q domain.Confirmation) (bool, error) {
	shown := domain.Confirmation{ID: q.ID, Text: "\n" + present.Confirmation(q), Danger: q.Danger}
	ok, err := sys.TerminalConfirmer{In: c.in, Out: c.out, AssumeYes: c.yes}.Confirm(ctx, shown)
	if err != nil {
		return false, fmt.Errorf("confirmación %s: %w", q.ID, err)
	}
	if !ok {
		c.denied = q.ID
	}
	return ok, nil
}

// canceled traduce la cancelación del usuario al mensaje de la CLI.
func (c *cliConfirmer) canceled(err error) error {
	if !errors.Is(err, app.ErrCanceled) {
		return err
	}
	if c.denied == domain.ConfirmDestCwd {
		return errors.New("cancelado: indica la carpeta con --cwd")
	}
	return errors.New("cancelado")
}
