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
	noTTY  string // cómo se canceló por no poder preguntar ("preguntar" o "elegir"); "" si no fue por eso
}

var (
	_ app.Confirmer = (*cliConfirmer)(nil)
	_ app.Reviewer  = (*cliConfirmer)(nil)
	_ app.Chooser   = (*cliConfirmer)(nil)
)

// confirmer crea el confirmador de un comando (-y = yes), que lee de
// promptIn (nil = stdin).
func (c *cli) confirmer(yes bool) *cliConfirmer {
	return &cliConfirmer{out: c.out, in: c.promptIn, yes: yes}
}

// Review imprime el plan. Con -y las preguntas no se muestran, así que el
// plan repite lo que ya se dio por confirmado.
func (c *cliConfirmer) Review(_ context.Context, p app.Preview) error {
	printLines(c.out, present.PreviewWith(p, present.PlanOptions{AssumeYes: c.yes}))
	return nil
}

// Confirm hace la pregunta (las peligrosas, destacadas). En una terminal
// espera la respuesta; si la entrada es una tubería o un archivo lee de ella
// una línea (askPiped). Si se cancela ctx (Ctrl-C) mientras espera, devuelve
// el error de ctx sin esperar a la lectura.
func (c *cliConfirmer) Confirm(ctx context.Context, q domain.Confirmation) (bool, error) {
	shown := domain.Confirmation{ID: q.ID, Text: "\n" + present.Confirmation(q), Danger: q.Danger}
	var ok bool
	var err error
	if in := c.input(); !c.yes && !sys.IsTerminal(in) {
		ok, err = c.askPiped(ctx, in, shown.Text)
	} else {
		ok, err = sys.TerminalConfirmer{In: c.in, Out: c.out, AssumeYes: c.yes}.Confirm(ctx, shown)
	}
	if err != nil {
		return false, fmt.Errorf("confirmación %s: %w", q.ID, err)
	}
	if !ok {
		c.denied = q.ID
	}
	return ok, nil
}

// input es la entrada de las respuestas (stdin si no se dio otra).
func (c *cliConfirmer) input() *os.File {
	if c.in != nil {
		return c.in
	}
	return os.Stdin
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
		c.denied, c.noTTY = ch.ID, "elegir"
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
func (c *cliConfirmer) canceled(err error) error { return c.canceledAs(err, "cancelado") }

// canceledAs es el único sitio donde la CLI distingue «dije que no» de «no se
// pudo preguntar» (sin terminal ni entrada que leer): head abre el mensaje ("cancelado", o con lo que
// quedó hecho).
func (c *cliConfirmer) canceledAs(err error, head string) error {
	if !errors.Is(err, app.ErrCanceled) {
		return err
	}
	switch {
	case c.denied == domain.ConfirmDestCwd:
		return errors.New("cancelado: indica la carpeta con --cwd")
	case c.noTTY == "elegir":
		return errors.New(head + ": no hay terminal para elegir; usa -y para elegir la opción recomendada")
	case c.noTTY != "":
		return errors.New(head + ": no hay terminal para preguntar ni entrada que leer (revisa el plan de arriba y usa -y para aceptarlo)")
	}
	return errors.New(head)
}
