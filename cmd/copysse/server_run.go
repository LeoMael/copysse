package main

import (
	"context"
	"flag"

	"copysse/internal/app"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// cmdServerRun es `server run ID[@N]`: usa en el servidor una conversación
// guardada en él.
func (c *cli) cmdServerRun(ctx context.Context, args []string) error {
	const name = "server run"
	req := app.ServerRunRequest{}
	var tg *targetFlags
	ref, hf, err := c.idFlags(name, args, func(fs *flag.FlagSet) {
		tg = addTargetOptional(fs, `cuenta de aquí a la que volverá ("default" = la principal)`)
		fs.StringVar(&req.Space, "space", "", "workspace en el que está (por defecto, en el que se encuentre)")
		fs.StringVar(&req.ProjectDir, "project", "", "carpeta del proyecto que se lleva (por defecto la actual)")
		fs.BoolVar(&req.NoProject, "no-project", false, "sin proyecto: trabaja en una carpeta propia")
		fs.StringVar(&req.RemoteAccount, "remote-account", "", "cuenta en el servidor (por defecto la principal)")
		fs.StringVar(&req.Auth, "auth", "auto", "cuenta allí: auto, none, login (la inicias allí) o token (la llave de acceso)")
		fs.BoolVar(&req.Replace, "replace", false, "reemplazar un traspaso de este proyecto que ya esté allí (--accept replace)")
		fs.BoolVar(&req.DryRun, "dry-run", false, "revisar y mostrar lo que se haría sin arrancar nada")
		fs.BoolVar(&req.InstallCopysse, "install-copysse", false, "subir este copysse al servidor si falta, es más antiguo o no se puede saber")
	})
	if err != nil {
		return err
	}
	if req.Local, err = tg.target(); err != nil {
		return c.optionErr(name, args, err)
	}
	req.Server, req.Ref = hf.server, ref
	return c.hubRun(ctx, name, hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.runs.Run(ctx, req, g)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.ServerRun(res)
		return &hubOutput{data: data, warnings: ws, lines: present.HandoffResult(res)}, nil
	})
}
