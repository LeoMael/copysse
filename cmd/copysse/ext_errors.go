package main

import (
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/infra/text"
	"copysse/internal/present"
)

// extSupport dice qué herramientas pueden con las extensiones, para la pista
// de un error de «no soportado».
func extSupport() string {
	return fmt.Sprintf("pueden listar y leer extensiones: %s; pueden recibirlas: %s",
		toolIDs(helpRegistry().WithExtensions()), toolIDs(helpRegistry().WithExtInstall()))
}

// toolIDs es "claude, codex o agy" (o "ninguna").
func toolIDs(ts []app.Tool) string {
	ids := make([]string, len(ts))
	for i, t := range ts {
		ids[i] = string(t.ID())
	}
	if len(ids) == 0 {
		return "ninguna"
	}
	return joinOr(ids)
}

// extFailure añade a un error de la app la pista de qué hacer. src es la
// cuenta de origen de la operación (la pista de «no hay extensiones» o «no
// encuentro» dice cómo ver lo que tiene).
func extFailure(err error, src app.Target) error {
	switch {
	case errors.Is(err, app.ErrUnsupported):
		return fmt.Errorf("%w (%s)", err, extSupport())
	case errors.Is(err, app.ErrExtNotFound) && src.Tool != "":
		return fmt.Errorf("%w (mira lo que hay con: copysse ext list%s)", err, present.CLIFlags(src.Tool, src.Account))
	case errors.Is(err, app.ErrNoExtensions) && src.Tool != "":
		return fmt.Errorf("%w (mira lo que hay con: copysse ext list%s --all-info)", err, present.CLIFlags(src.Tool, src.Account))
	}
	return err
}

// extImportFailure es extFailure para ext import: file es el paquete, que
// es donde hay que mirar lo que hay.
func extImportFailure(err error, file string) error {
	if errors.Is(err, app.ErrExtNotFound) {
		return fmt.Errorf("%w (mira lo que trae el paquete con: copysse ext import %s --dry-run)", err, text.QuoteSh(file))
	}
	return extFailure(err, app.Target{})
}

// extStopped es un fallo sin --json: lo que faltó por confirmar (código 3), un
// uso incorrecto (código 2), la cancelación o el error.
func (c *cli) extStopped(name string, hf *hubFlags, conf *cliConfirmer, err error) error {
	var nc *app.NeedsConfirmation
	if errors.As(err, &nc) || errors.Is(err, app.ErrUsage) {
		return c.hubFail(name, hf, err)
	}
	return c.extCanceled(conf, err)
}

// extCanceled traduce la cancelación: dice que no se escribió nada (o que no
// hay terminal para preguntar).
func (c *cli) extCanceled(conf *cliConfirmer, err error) error {
	return conf.canceledAs(err, "cancelado, no se escribió nada")
}
