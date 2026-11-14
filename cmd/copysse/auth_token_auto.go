package main

import (
	"context"
	"errors"
	"io"

	"copysse/internal/app"
	"copysse/internal/infra/secret"
	"copysse/internal/infra/sys"
	"copysse/internal/present"
)

// autoTokenSetup es `auth token setup --auto` (EXPERIMENTAL): el mismo
// flujo que la app de escritorio (app.Auth.AutoToken), en la terminal.
func (c *cli) autoTokenSetup(ctx context.Context, e *env, tg app.Target, ts *app.TokenSetup) error {
	printLines(c.out, present.TokenAutoIntro(ts))
	res, err := e.auth.AutoToken(ctx, tg, &cliTokenUI{out: c.out, prompt: e.prompt})
	printLines(c.out, present.AuthInstallResult(res))
	if errors.Is(err, app.ErrFallback) {
		printLines(c.out, present.TokenAutoFallback(ts.Account))
	}
	if err != nil {
		return err
	}
	c.offerUserEnv(ctx, e, tg, res)
	printLines(c.out, present.TokenNextSteps(ts.Account, false))
	return nil
}

// cliTokenUI es app.TokenFlowUI en la terminal: muestra la URL, pide el
// código sin eco y muestra el progreso. No abre el navegador: lo abre la
// propia herramienta (claude setup-token) y abrirlo también aquí daría dos
// pestañas.
type cliTokenUI struct {
	out    io.Writer
	prompt *secret.Prompt
}

var _ app.TokenFlowUI = (*cliTokenUI)(nil)

// OpenURL muestra la URL (solo https), por si el navegador no se abrió solo.
func (u *cliTokenUI) OpenURL(_ context.Context, url string) error {
	if !sys.IsSafeHTTPS(url) {
		return errors.New("la herramienta pidió abrir una dirección que no es https")
	}
	printLines(u.out, present.TokenFlowURL(url))
	return nil
}

// Input pide el dato sin eco. Si la herramienta sigue sola (ctx), la
// pregunta se retira y la terminal queda como estaba.
func (u *cliTokenUI) Input(ctx context.Context, _ string, _ bool) (string, error) {
	return u.prompt.ReadHiddenCtx(ctx, "Si el navegador muestra un código, pégalo aquí (no se verá al escribir): ")
}

// Progress muestra el paso.
func (u *cliTokenUI) Progress(_ context.Context, text string) {
	printLines(u.out, present.TokenFlowProgress(text))
}
