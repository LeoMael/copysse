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
	noTTY  bool   // una elección se canceló por no haber terminal
}

var (
	_ app.Confirmer = (*cliConfirmer)(nil)
	_ app.Reviewer  = (*cliConfirmer)(nil)
	_ app.Chooser   = (*cliConfirmer)(nil)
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

// Choose muestra la elección como un menú numerado y lee el número (Intro
// = la recomendada). Con -y elige la recomendada sin preguntar; sin
// terminal cancela. Ctrl-C mientras espera devuelve el error de ctx.
func (c *cliConfirmer) Choose(ctx context.Context, ch domain.Choice) (string, error) {
	rec, _ := ch.Recommended()
	def := 1
	for i, o := range ch.Options {
		if o.ID == rec.ID {
			def = i + 1
		}
	}
	if c.yes {
		printLines(c.out, present.Lines{{Kind: present.KindInfo, Text: "Elegida la opción recomendada (-y): " + present.ChoiceLabel(rec)}})
		return rec.ID, nil
	}
	printLines(c.out, present.ChoiceMenu(ch))
	i, err := sys.TerminalChooser{In: c.in, Out: c.out}.Choose(ctx, present.ChoicePrompt(ch), len(ch.Options), def)
	switch {
	case errors.Is(err, sys.ErrNoTerminal):
		c.denied, c.noTTY = ch.ID, true
		return "", app.ErrCanceled
	case errors.Is(err, sys.ErrNoChoice):
		c.denied = ch.ID
		return "", app.ErrCanceled
	case err != nil:
		return "", err
	}
	return ch.Options[i].ID, nil
}

// canceled traduce la cancelación del usuario al mensaje de la CLI.
func (c *cliConfirmer) canceled(err error) error {
	if !errors.Is(err, app.ErrCanceled) {
		return err
	}
	if c.denied == domain.ConfirmDestCwd {
		return errors.New("cancelado: indica la carpeta con --cwd")
	}
	if c.noTTY {
		return errors.New("cancelado: no hay terminal para elegir; usa -y para elegir la opción recomendada")
	}
	return errors.New("cancelado")
}
