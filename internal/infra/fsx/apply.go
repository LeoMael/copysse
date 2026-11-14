package fsx

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"copysse/internal/fsplan"
)

// Applier ejecuta planes. Su Mover hace los renombrados (el valor cero usa
// los reales); las pruebas inyectan fallos con él en vez de con variables
// globales.
type Applier struct {
	Mover Mover
}

// Apply es Applier{}.Apply: ejecuta el plan con los renombrados reales.
func Apply(ctx context.Context, p fsplan.Plan, o fsplan.ApplyOptions) (*fsplan.Result, error) {
	return Applier{}.Apply(ctx, p, o)
}

// Apply ejecuta el plan como una unidad (ver la documentación del paquete).
// Con error, el Result devuelto describe el estado real: lo que quedó
// instalado, lo que sigue en el respaldo y los conflictos.
func (a Applier) Apply(ctx context.Context, p fsplan.Plan, o fsplan.ApplyOptions) (*fsplan.Result, error) {
	res := &fsplan.Result{}
	if err := ctx.Err(); err != nil {
		return res, fmt.Errorf("cancelado antes de empezar: %w", err)
	}
	items, err := expand(p, res)
	if err != nil {
		return res, err
	}
	s := newStager(o.DryRun)
	defer s.cleanup()
	if err := s.stageAll(ctx, items, res); err != nil {
		return res, err
	}
	if needsBackup(items) && o.BackupRoot == "" {
		return res, errors.New("hay destinos que respaldar y no se indicó la carpeta de respaldo")
	}
	if o.DryRun {
		dryRunResult(items, o, res)
		return res, nil
	}
	return res, a.install(ctx, items, o, res)
}

// install hace las fases 2 a 4: respaldo, instalación y fecha.
func (a Applier) install(ctx context.Context, items []*item, o fsplan.ApplyOptions, res *fsplan.Result) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("cancelado antes de respaldar: %w", err)
	}
	c := &committer{mv: a.Mover.withDefaults(), res: res, items: items}
	if err := c.backupAll(o.BackupRoot); err != nil {
		return errors.Join(err, c.rollback())
	}
	if err := ctx.Err(); err != nil {
		return errors.Join(fmt.Errorf("cancelado antes de instalar: %w", err), c.rollback())
	}
	if err := c.commitAll(); err != nil {
		return err
	}
	now := o.Now
	if now.IsZero() {
		now = time.Now()
	}
	touchAll(items, now, res)
	return nil
}

func needsBackup(items []*item) bool {
	for _, it := range items {
		if it.decision == dWrite && it.exists {
			return true
		}
	}
	return false
}

// dryRunResult rellena lo que Apply haría sin tocar el disco.
func dryRunResult(items []*item, o fsplan.ApplyOptions, res *fsplan.Result) {
	for _, it := range items {
		if it.decision != dWrite {
			continue
		}
		if it.kind != kindMove {
			res.Written = append(res.Written, it.dst)
		}
		if !it.exists {
			continue
		}
		res.BackupDir = o.BackupRoot
		if it.kind == kindAppend {
			res.CopiedToBackup = append(res.CopiedToBackup, it.dst)
		} else {
			res.MovedToBackup = append(res.MovedToBackup, it.dst)
		}
	}
}

// abortError construye el error de las políticas que abortan el plan.
func abortError(exists, conflicts []string) error {
	var errs []error
	if len(exists) > 0 {
		errs = append(errs, fmt.Errorf("%w: %s", fsplan.ErrExists, strings.Join(exists, ", ")))
	}
	if len(conflicts) > 0 {
		errs = append(errs, fmt.Errorf("%w: %s", fsplan.ErrConflict, strings.Join(conflicts, ", ")))
	}
	return errors.Join(errs...)
}
