package launcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/shell"
	"copysse/internal/infra/sys"
)

// FunctionSource da las funciones de shell de las cuentas (lo cumple
// *shell.Integration): los lanzadores son las mismas, ya validadas.
type FunctionSource interface {
	Functions(accs []domain.Account) ([]shell.Function, error)
}

// Installer crea, actualiza y quita los lanzadores (app.LauncherInstaller).
// Functions es obligatorio; el resto, nil o "", usa los del sistema.
type Installer struct {
	Functions FunctionSource
	// BinDir es la carpeta de los lanzadores (nil = sys.UserBinDir).
	BinDir func() (string, error)
	// Target es el copysse al que apuntan (nil = os.Executable). "" o un
	// error: no hay copysse que enlazar y los lanzadores faltan.
	Target func() (string, error)
	// Manifest es la ruta de launchers.json ("" = sys.ConfigDir()).
	Manifest string

	goos string // "" = runtime.GOOS (pruebas)
}

var _ app.LauncherInstaller = (*Installer)(nil)

func (i *Installer) os() string {
	if i.goos != "" {
		return i.goos
	}
	return runtime.GOOS
}

// plan es lo que necesita una pasada: carpeta, copysse, el manifiesto
// anterior y los lanzadores que deberían existir.
type plan struct {
	binDir, target, manifest string
	targetErr                error
	old                      *Manifest
	oldExists                bool
	want                     []Entry
}

func (i *Installer) plan(accs []domain.Account) (*plan, error) {
	if i.Functions == nil {
		return nil, fmt.Errorf("%w: lanzadores sin funciones de shell", app.ErrMisconfig)
	}
	p := &plan{}
	var err error
	if p.manifest, err = manifestPath(i.Manifest); err != nil {
		return nil, err
	}
	binDir := sys.UserBinDir
	if i.BinDir != nil {
		binDir = i.BinDir
	}
	if p.binDir, err = binDir(); err != nil {
		return nil, fmt.Errorf("carpeta de comandos: %w", err)
	}
	p.target, p.targetErr = i.target()
	if p.old, p.oldExists, err = readManifest(p.manifest); err != nil {
		return nil, err
	}
	p.want, err = i.wanted(accs, p.binDir)
	return p, err
}

// target es el copysse al que apuntan los lanzadores (resuelto si es un
// enlace simbólico).
func (i *Installer) target() (string, error) {
	get := os.Executable
	if i.Target != nil {
		get = i.Target
	}
	t, err := get()
	if err != nil {
		return "", err
	}
	if t == "" {
		return "", errors.New("no hay ningún copysse instalado al que apuntar")
	}
	if real, err := filepath.EvalSymlinks(t); err == nil {
		t = real
	}
	fi, err := os.Stat(t)
	if err != nil || !fi.Mode().IsRegular() {
		return "", fmt.Errorf("no encontré %s", t)
	}
	return t, nil
}

// wanted son los lanzadores de las cuentas extra: los de sus funciones de
// shell, salvo la del comando de la herramienta a secas (la de la cuenta
// activa o la de la principal con llave), que nunca tiene lanzador.
func (i *Installer) wanted(accs []domain.Account, binDir string) ([]Entry, error) {
	fns, err := i.Functions.Functions(accs)
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, f := range fns {
		if f.Active || f.Account.IsMain() || f.Command == f.Bin || f.Command == string(f.Account.Tool) {
			continue
		}
		out = append(out, Entry{Command: f.Command, Tool: f.Bin, Account: f.Account.Name, Home: f.Home,
			Launch: f.Launch,
			EnvVar: f.HomeVar, TokenVar: f.TokenVar, TokenFile: f.TokenFile,
			Path: filepath.Join(binDir, fileName(i.os(), f.Command))})
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Command < out[b].Command })
	return out, nil
}

// LauncherStatus dice qué lanzadores de accs faltan o están desactualizados.
func (i *Installer) LauncherStatus(ctx context.Context, accs []domain.Account) (*app.LauncherReport, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p, err := i.plan(accs)
	if err != nil {
		return nil, err
	}
	rep := &app.LauncherReport{BinDir: p.binDir}
	for _, e := range p.want {
		rep.Commands = append(rep.Commands, e.Command)
		prev, _ := p.old.find(e.Command)
		if p.targetErr != nil || i.state(e, prev, p.target) != stateCurrent || entryChanged(prev, e) {
			rep.Missing = append(rep.Missing, e.Command)
		}
	}
	if p.targetErr != nil && len(p.want) > 0 {
		rep.Warnings = append(rep.Warnings, targetWarning(p.targetErr))
	}
	return rep, nil
}

func entryChanged(prev, e Entry) bool {
	return prev.Path != e.Path || prev.Home != e.Home || prev.TokenFile != e.TokenFile ||
		prev.EnvVar != e.EnvVar || !reflect.DeepEqual(prev.Launch, e.Launch)
}

func targetWarning(err error) domain.Warning {
	return domain.Warning{Code: domain.WarnGeneric, Text: fmt.Sprintf("no hay un copysse al que apunten los comandos de "+
		"las cuentas (%v): instala el comando copysse en la carpeta de comandos", err)}
}
