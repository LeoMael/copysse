package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/infra/sys"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// cmdExtExport guarda extensiones en un paquete .copysse.
func (c *cli) cmdExtExport(ctx context.Context, args []string) error {
	fs := c.newFlags("ext export")
	from := fs.String("from", "", "cuenta de origen: HERRAMIENTA[:CUENTA]")
	project := fs.String("project", "", "carpeta de un proyecto cuyas extensiones también se exportan")
	req := app.ExtExportRequest{}
	fs.StringVar(&req.Output, "o", "", "archivo de salida (por defecto extensiones-<herramienta>-<fecha>.copysse)")
	fs.BoolVar(&req.WithSecrets, "with-secrets", false, "llevar también los valores secretos (cifrados con una frase de paso) y las que llevan posibles secretos en sus archivos (sin cifrar)")
	withFiles := fs.String("with-files", "", "llevar también estas, aunque sus archivos parezcan llevar secretos (sin cifrar): TIPO:NOMBRE, o TIPO:NOMBRE/ARCHIVO para dar por bueno solo uno; separadas por comas")
	sel := addSelection(fs, true)
	hf := addExtSecretJSON(fs)
	pos, err := parse(fs, args)
	if err == nil {
		err = noPositional(pos, extExportCmd)
	}
	if err == nil {
		req.WithFiles, err = parseWithFiles(*withFiles)
	}
	if err == nil {
		req.From, err = parseEnd("--from", *from)
	}
	if err == nil {
		req.Select, err = sel.selection(true)
	}
	if err == nil && *project != "" {
		req.Select.Project, err = sys.RealPath(*project)
	}
	if err == nil {
		err = needsPassStdin(hf, req.WithSecrets)
	}
	if err != nil {
		return c.optionErr(extExportCmd, args, err)
	}
	return c.extExport(ctx, hf, req)
}

// parseWithFiles separa --with-files.
func parseWithFiles(v string) ([]string, error) {
	if v == "" {
		return nil, nil
	}
	refs := strings.Split(v, ",")
	if _, err := parseExtRefs(refs); err != nil {
		return nil, fmt.Errorf("--with-files: %w", err)
	}
	return refs, nil
}

// Nombres en --json.
const (
	extExportCmd = "ext export"
	extImportCmd = "ext import"
)

func (c *cli) extExport(ctx context.Context, hf *hubFlags, req app.ExtExportRequest) error {
	x, err := c.extEnv(ctx, wireOpts{quiet: hf.json, stdin: hf.passStdin})
	if err != nil {
		return c.extFail(extExportCmd, hf, err)
	}
	conf := c.confirmer(false)
	res, err := x.svc.Export(ctx, req, extConfirmer(hf, conf))
	switch {
	case err != nil && hf.json:
		return c.hubFail(extExportCmd, hf, extFailure(err, req.From))
	case err != nil:
		return c.extStopped(extExportCmd, hf, conf, extFailure(err, req.From))
	case hf.json:
		data, warns := jsonv1.ExtExport(res)
		return jsonv1.Encode(c.out, jsonv1.Envelope{OK: true, Cmd: extExportCmd, Data: data, Warnings: warns})
	}
	printLines(c.out, present.ExtExportResult(res))
	return nil
}

// addExtSecretJSON es addConfirmJSON con --passphrase-stdin.
func addExtSecretJSON(fs *flag.FlagSet) *hubFlags {
	hf := addConfirmJSON(fs)
	fs.BoolVar(&hf.passStdin, "passphrase-stdin", false, "leer la frase de paso de --with-secrets de la entrada estándar (necesario con --json)")
	return hf
}

// needsPassStdin: con --json no se pregunta nada, tampoco la frase de paso.
func needsPassStdin(hf *hubFlags, withSecrets bool) error {
	if hf.json && withSecrets && !hf.passStdin {
		return errors.New("--with-secrets con --json necesita --passphrase-stdin")
	}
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
	hf := addExtSecretJSON(fs)
	pos, err := parse(fs, args)
	var file string
	if err == nil {
		file, err = onePositional(pos, "indica un archivo .copysse de extensiones: copysse ext import ARCHIVO")
	}
	req := app.ExtImportRequest{Path: file, Install: inst.request(), DryRun: inst.dryRun}
	if err == nil && *to != "" {
		req.To, err = parseImportEnd(*to)
	}
	if err == nil {
		req.Select, err = sel.selection(false)
	}
	if err == nil {
		err = needsPassStdin(hf, inst.withSecrets && !inst.dryRun)
	}
	if err != nil {
		return c.optionErr(extImportCmd, args, err)
	}
	return c.extImport(ctx, hf, req)
}

func (c *cli) extImport(ctx context.Context, hf *hubFlags, req app.ExtImportRequest) error {
	tmp, done, err := sys.TempWorkDir("copysse-ext-import-")
	if err != nil {
		return c.extFail(extImportCmd, hf, err)
	}
	defer func() { _ = done() }()
	x, err := c.extEnv(ctx, wireOpts{tempDir: tmp, quiet: hf.json, stdin: hf.passStdin})
	if err != nil {
		return c.extFail(extImportCmd, hf, err)
	}
	conf := c.confirmer(false)
	res, err := x.svc.Import(ctx, req, extConfirmer(hf, conf))
	return c.finishInstall(ctx, extImportCmd, hf, conf, res, err, func(err error) error { return extImportFailure(err, req.Path) })
}
