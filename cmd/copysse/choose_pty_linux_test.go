//go:build linux

package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func testChoice() domain.Choice {
	return domain.Choice{ID: domain.ChoiceAuthTarget, Text: "¿Qué hago?\x1b[31m", Options: []domain.ChoiceOption{
		{ID: domain.OptionNew, Label: "Agregar", Detail: "crea otra", Recommended: true},
		{ID: domain.OptionReplace, Label: "Reemplazar"},
		{ID: domain.OptionCancel, Label: "Cancelar"},
	}}
}

// El menú se contesta con el número; una respuesta no válida se repite.
func TestCLIChooseByNumber(t *testing.T) {
	master, slave := openPTY(t)
	defer master.Close()
	defer slave.Close()
	var out bytes.Buffer
	c := &cliConfirmer{out: &out, in: slave}
	if _, err := master.Write([]byte("9\n2\n")); err != nil {
		t.Fatal(err)
	}
	id, err := c.Choose(context.Background(), testChoice())
	if err != nil || id != domain.OptionReplace {
		t.Fatalf("elegida = %q, %v\n%s", id, err, out.String())
	}
	s := out.String()
	for _, w := range []string{"1) Agregar (recomendada)", "     crea otra", "2) Reemplazar", "[1-3] (Intro = 1)", "del 1 al 3"} {
		if !strings.Contains(s, w) {
			t.Errorf("falta %q en:\n%s", w, s)
		}
	}
	if strings.Contains(s, "\x1b") {
		t.Errorf("texto sin sanear: %q", s)
	}
}

// Intro elige la recomendada; Ctrl-C (ctx) mientras espera devuelve el
// error de ctx sin elegir nada.
func TestCLIChooseDefaultAndCancel(t *testing.T) {
	master, slave := openPTY(t)
	defer master.Close()
	defer slave.Close()
	c := &cliConfirmer{out: &bytes.Buffer{}, in: slave}
	if _, err := master.Write([]byte("\n")); err != nil {
		t.Fatal(err)
	}
	if id, err := c.Choose(context.Background(), testChoice()); err != nil || id != domain.OptionNew {
		t.Fatalf("Intro = %q, %v", id, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := c.Choose(ctx, testChoice()); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("cancelar: %v", err)
	}
}

// Con -y se elige la recomendada sin leer nada; sin terminal se cancela con
// la pista de -y.
func TestCLIChooseYesAndNoTTY(t *testing.T) {
	var out bytes.Buffer
	c := &cliConfirmer{out: &out, yes: true}
	if id, err := c.Choose(context.Background(), testChoice()); err != nil || id != domain.OptionNew {
		t.Fatalf("-y = %q, %v", id, err)
	}
	if !strings.Contains(out.String(), "recomendada (-y): Agregar") {
		t.Errorf("salida con -y: %s", out.String())
	}
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	c = &cliConfirmer{out: &bytes.Buffer{}, in: null}
	_, err = c.Choose(context.Background(), testChoice())
	if !errors.Is(err, app.ErrCanceled) {
		t.Fatalf("sin terminal: %v", err)
	}
	if msg := c.canceled(err).Error(); !strings.Contains(msg, "usa -y") {
		t.Errorf("mensaje: %s", msg)
	}
}
