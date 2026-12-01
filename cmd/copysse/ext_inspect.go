package main

import (
	"context"
	"errors"

	"copysse/internal/app"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// cmdExtInspect enseña qué trae un paquete de extensiones y qué ejecuta, sin
// instalar nada.
func (c *cli) cmdExtInspect(ctx context.Context, args []string) error {
	const name = "ext inspect"
	fs := c.newFlags(name)
	req := app.ExtInspectRequest{}
	fs.StringVar(&req.File, "file", "", "archivo de la extensión que se enseña (por defecto SKILL.md o el único que tenga)")
	hf := addJSON(fs)
	pos, err := parse(fs, args)
	if err == nil && (len(pos) == 0 || len(pos) > 2) {
		err = errors.New("uso: copysse ext inspect ARCHIVO [TIPO:NOMBRE | NÚMERO] [--file RUTA]")
	}
	if err != nil {
		return c.optionErr(name, args, err)
	}
	req.Path = pos[0]
	if len(pos) == 2 {
		req.Ref = pos[1]
	}
	return c.hubRun(ctx, name, hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.skills.Inspect(ctx, req)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.ExtInspect(res)
		return &hubOutput{data: data, warnings: ws, lines: present.ExtInspect(res)}, nil
	})
}
