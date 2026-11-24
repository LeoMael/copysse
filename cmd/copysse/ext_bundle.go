package main

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/infra/sys"
	"copysse/internal/present"
)

// cmdExtExport guarda extensiones en un paquete .copysse.
func (c *cli) cmdExtExport(ctx context.Context, args []string) error {
	fs := c.newFlags("ext export")
	from := fs.String("from", "", "cuenta de origen: HERRAMIENTA[:CUENTA]")
	project := fs.String("project", "", "carpeta de un proyecto cuyas extensiones también se exportan")
	req := app.ExtExportRequest{}
	fs.StringVar(&req.Output, "o", "", "archivo de salida (por defecto extensiones-<herramienta>-<fecha>.copysse)")
	fs.BoolVar(&req.WithSecrets, "with-secrets", false, "llevar también los valores secretos, cifrados con una frase de paso")
	sel := addSelection(fs, true)
	yes := addYes(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if err := noPositional(pos, "ext export"); err != nil {
		return err
	}
	if req.From, err = parseEnd("--from", *from); err != nil {
		return err
	}
	if req.Select, err = sel.selection(true); err != nil {
		return err
	}
	if *project != "" {
		if req.Select.Project, err = sys.RealPath(*project); err != nil {
			return err
		}
	}
	x, err := c.extEnv(ctx, wireOpts{})
	if err != nil {
		return err
	}
	conf := c.confirmer(*yes)
	res, err := x.svc.Export(ctx, req, conf)
	if err != nil {
		return c.extCanceled(conf, extFailure(err, req.From))
	}
	printLines(c.out, present.ExtExportResult(res))
	return nil
}

// cmdExtImport instala las extensiones de un paquete. Ctrl-C mientras se
// abre el paquete o en una pregunta cancela ctx y el defer borra la carpeta
// temporal; una vez aceptado el plan, la app termina la instalación.
func (c *cli) cmdExtImport(ctx context.Context, args []string) error {
	fs := c.newFlags("ext import")
	to := fs.String("to", "", "cuenta de destino: HERRAMIENTA[:CUENTA], o :CUENTA para la herramienta del paquete (por defecto, esa herramienta y su cuenta principal)")
	sel := addSelection(fs, false)
	inst := addInstall(fs)
	yes := addYes(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	file, err := onePositional(pos, "indica un archivo .copysse de extensiones: copysse ext import ARCHIVO")
	if err != nil {
		return err
	}
	req := app.ExtImportRequest{Path: file, Install: inst.request(), DryRun: inst.dryRun}
	if *to != "" {
		if req.To, err = parseImportEnd(*to); err != nil {
			return err
		}
	}
	if req.Select, err = sel.selection(false); err != nil {
		return err
	}
	tmp, done, err := sys.TempWorkDir("copysse-ext-import-")
	if err != nil {
		return err
	}
	defer func() { _ = done() }()
	x, err := c.extEnv(ctx, wireOpts{tempDir: tmp})
	if err != nil {
		return err
	}
	conf := c.confirmer(*yes)
	res, err := x.svc.Import(ctx, req, conf)
	return c.finishInstall(ctx, conf, res, err, func(err error) error { return extImportFailure(err, file) })
}
