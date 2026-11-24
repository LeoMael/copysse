package main

import (
	"bytes"
	"context"
	"os"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// pipeIn es una tubería con lo escrito ya dentro y el extremo de escritura
// cerrado: leer de ella da lo escrito y después el fin de la entrada.
func pipeIn(t *testing.T, data string) *os.File {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteString(data); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	t.Cleanup(func() { _ = r.Close() })
	return r
}

func askPipe(t *testing.T, data string) (ok bool, c *cliConfirmer, out string) {
	t.Helper()
	var buf bytes.Buffer
	c = &cliConfirmer{out: &buf, in: pipeIn(t, data)}
	ok, err := c.Confirm(context.Background(), domain.Confirmation{ID: "apply", Text: "¿Instalar?"})
	if err != nil {
		t.Fatal(err)
	}
	return ok, c, buf.String()
}

// Una tubería que contesta «n» es un «no» leído, no «no hay terminal».
func TestConfirmPipeAnswerNo(t *testing.T) {
	ok, c, out := askPipe(t, "n\n")
	if ok || c.denied != "apply" || c.noTTY != "" {
		t.Fatalf("ok=%v denied=%q noTTY=%q", ok, c.denied, c.noTTY)
	}
	mustContain(t, out, "¿Instalar?")
	mustNotContain(t, out, "sin entrada")
	if err := c.canceled(app.ErrCanceled); err.Error() != "cancelado" {
		t.Errorf("un «no» leído debe ser un cancelado sin más: %q", err)
	}
}

// Con «s» la tubería acepta; con la entrada cerrada no hay nadie que conteste.
func TestConfirmPipeYesAndClosed(t *testing.T) {
	if ok, c, _ := askPipe(t, "s\n"); !ok || c.noTTY != "" {
		t.Errorf("«s» debe aceptar: ok=%v noTTY=%q", ok, c.noTTY)
	}
	ok, c, out := askPipe(t, "")
	if ok || c.noTTY != "preguntar" {
		t.Fatalf("entrada cerrada: ok=%v noTTY=%q", ok, c.noTTY)
	}
	mustContain(t, out, "sin entrada")
	err := c.canceled(app.ErrCanceled)
	mustContain(t, err.Error(), "no hay terminal para preguntar ni entrada que leer", "usa -y")
}

func TestConfirmPipeKeepsRest(t *testing.T) {
	in := pipeIn(t, "s\nfrase-de-paso\n")
	c := &cliConfirmer{out: &bytes.Buffer{}, in: in}
	if ok, err := c.Confirm(context.Background(), domain.Confirmation{ID: "apply", Text: "?"}); err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	rest := make([]byte, 64)
	n, _ := in.Read(rest)
	if got := string(rest[:n]); got != "frase-de-paso\n" {
		t.Errorf("la confirmación se tragó lo que venía después: %q", got)
	}
}
