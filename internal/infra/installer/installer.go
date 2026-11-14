// Package installer implementa app.Installer: ejecuta un fsplan.Plan con
// fsx.Apply y, si quien llama no indica dónde respaldar, usa una carpeta de
// respaldo nueva de copysse (sys.NewBackupDir).
package installer

import (
	"context"
	"fmt"
	"os"

	"copysse/internal/app"
	"copysse/internal/fsplan"
	"copysse/internal/infra/fsx"
	"copysse/internal/infra/sys"
)

// Installer es el app.Installer de copysse. El valor cero es válido.
type Installer struct {
	// NewBackupDir crea una carpeta de respaldo nueva; nil = sys.NewBackupDir.
	NewBackupDir func() (string, error)
	// BackupsDir es la carpeta de respaldos que se muestra en un simulacro
	// (DryRun no crea nada); nil = sys.BackupsDir.
	BackupsDir func() (string, error)
}

var _ app.Installer = Installer{}

// Apply ejecuta plan. Si opts.BackupRoot está vacío, crea una carpeta de
// respaldo nueva y, si al final no se usó (nada que respaldar), la borra.
// En un simulacro no crea nada: BackupRoot pasa a ser la carpeta de respaldos.
func (in Installer) Apply(ctx context.Context, plan fsplan.Plan, opts fsplan.ApplyOptions) (*fsplan.Result, error) {
	if opts.BackupRoot != "" {
		return fsx.Apply(ctx, plan, opts)
	}
	if opts.DryRun {
		dir, err := call(in.BackupsDir, sys.BackupsDir)
		if err != nil {
			return &fsplan.Result{}, fmt.Errorf("carpeta de respaldos: %w", err)
		}
		opts.BackupRoot = dir
		return fsx.Apply(ctx, plan, opts)
	}
	dir, err := call(in.NewBackupDir, sys.NewBackupDir)
	if err != nil {
		return &fsplan.Result{}, fmt.Errorf("crear la carpeta de respaldo: %w", err)
	}
	opts.BackupRoot = dir
	res, err := fsx.Apply(ctx, plan, opts)
	// os.Remove solo borra la carpeta si quedó vacía.
	if rmErr := os.Remove(dir); rmErr == nil && res != nil && res.BackupDir == dir {
		res.BackupDir = ""
	}
	return res, err
}

func call(f, def func() (string, error)) (string, error) {
	if f == nil {
		f = def
	}
	return f()
}
