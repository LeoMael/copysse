package launcher

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// fileState es cómo está el archivo de un lanzador.
type fileState int

const (
	stateMissing fileState = iota // no existe
	stateCurrent                  // es nuestro y está al día
	stateStale                    // es nuestro pero desactualizado: se reemplaza
	stateForeign                  // es de otro programa: no se toca
)

// state compara el archivo de e con lo que debería ser. prev es su entrada
// en el launchers.json anterior (vacía si no estaba).
func (i *Installer) state(e Entry, prev Entry, target string) fileState {
	fi, err := os.Lstat(e.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return stateMissing
	}
	if err != nil || !fi.Mode().IsRegular() {
		return stateForeign
	}
	if i.os() != "windows" {
		return scriptState(e, target, fi.Mode().Perm())
	}
	switch {
	case target != "" && (sameFile(e.Path, target) || sameContent(e.Path, target)):
		return stateCurrent
	case prev.SHA256 != "" && fileSHA256(e.Path) == prev.SHA256:
		return stateStale
	}
	return stateForeign
}

// scriptState es state para un script Unix: nuestro si lleva la marca, y al
// día si es exactamente el que se escribiría y se puede ejecutar.
func scriptState(e Entry, target string, perm fs.FileMode) fileState {
	if !hasMarker(e.Path) {
		return stateForeign
	}
	b, err := os.ReadFile(e.Path)
	if err == nil && string(b) == string(script(target, e.Command)) && perm&0o111 != 0 {
		return stateCurrent
	}
	return stateStale
}

// ours dice si el archivo de un lanzador del manifiesto anterior sigue
// siendo nuestro (para quitarlo).
func (i *Installer) ours(e Entry, target string) bool {
	st := i.state(e, e, target)
	return st == stateCurrent || st == stateStale
}

// SyncLaunchers deja los lanzadores como dicen accs: crea los que faltan,
// reemplaza los nuestros desactualizados, quita los nuestros que ya no
// corresponden a ninguna cuenta y escribe launchers.json. Nunca toca un
// archivo que no creó copysse (queda como aviso).
func (i *Installer) SyncLaunchers(ctx context.Context, accs []domain.Account) (*app.LauncherReport, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p, err := i.plan(accs)
	if err != nil {
		return nil, err
	}
	rep := &app.LauncherReport{BinDir: p.binDir}
	if len(p.want) == 0 && !p.oldExists {
		return rep, nil
	}
	if len(p.want) > 0 && p.targetErr != nil {
		rep.Warnings = append(rep.Warnings, targetWarning(p.targetErr))
	}
	cleanAside(p.binDir)
	next := &Manifest{Version: manifestVersion, BinDir: p.binDir, Target: p.target}
	for _, e := range p.want {
		rep.Commands = append(rep.Commands, e.Command)
		if got, ok := i.install(p, e, rep); ok {
			next.Launchers = append(next.Launchers, got)
		} else {
			rep.Missing = append(rep.Missing, e.Command)
		}
	}
	next.Launchers = append(next.Launchers, i.removeStale(p, next, rep)...)
	if err := writeManifest(p.manifest, next); err != nil {
		return rep, fmt.Errorf("guardar %s: %w", p.manifest, err)
	}
	return rep, nil
}

// install deja al día el lanzador de e; ok = false si no se pudo (aviso en rep).
func (i *Installer) install(p *plan, e Entry, rep *app.LauncherReport) (Entry, bool) {
	if p.targetErr != nil {
		return Entry{}, false
	}
	prev, _ := p.old.find(e.Command)
	switch i.state(e, prev, p.target) {
	case stateCurrent:
		e.SHA256 = prev.SHA256
		if i.os() == "windows" && e.SHA256 == "" {
			e.SHA256 = fileSHA256(e.Path)
		}
		return e, true
	case stateForeign:
		rep.Warnings = append(rep.Warnings, domain.Warning{Code: domain.WarnGeneric, Text: fmt.Sprintf(
			"ya hay un %s que no es de copysse: no lo toco (cambia el comando de la cuenta o quita ese archivo)", e.Path)})
		return Entry{}, false
	}
	if err := i.write(p, &e); err != nil {
		rep.Warnings = append(rep.Warnings, domain.Warning{Code: domain.WarnGeneric,
			Text: fmt.Sprintf("no pude crear %s: %v", e.Path, err)})
		return Entry{}, false
	}
	rep.Written = append(rep.Written, e.Path)
	return e, true
}

// write escribe el archivo del lanzador (y, en Windows, guarda su sha256
// para reconocerlo después).
func (i *Installer) write(p *plan, e *Entry) error {
	if err := os.MkdirAll(p.binDir, 0o755); err != nil {
		return err
	}
	if i.os() != "windows" {
		return writeScript(e.Path, script(p.target, e.Command))
	}
	if _, err := linkOrCopy(p.target, e.Path); err != nil {
		return err
	}
	e.SHA256 = fileSHA256(e.Path)
	return nil
}

// removeStale quita los lanzadores del manifiesto anterior que ya no están
// en next y siguen siendo nuestros. Devuelve los que no se pudieron quitar
// (siguen en el manifiesto para reintentarlo, pero sin cuenta: no lanzan).
func (i *Installer) removeStale(p *plan, next *Manifest, rep *app.LauncherReport) []Entry {
	var keep []Entry
	for _, o := range p.old.Launchers {
		if e, ok := next.find(o.Command); ok && e.Path == o.Path {
			continue
		}
		if !i.ours(o, p.old.Target) && !i.ours(o, p.target) {
			continue // ya no es nuestro (o no existe): solo se olvida
		}
		if err := removeFile(o.Path); err != nil {
			rep.Warnings = append(rep.Warnings, domain.Warning{Code: domain.WarnGeneric,
				Text: fmt.Sprintf("no pude quitar el lanzador %s: %v", o.Path, err)})
			o.Removed = true
			keep = append(keep, o)
			continue
		}
		rep.Removed = append(rep.Removed, o.Path)
	}
	return keep
}

// IsLauncher dice si path es uno de los lanzadores de copysse (está en
// launchers.json y sigue siendo nuestro, o es un script con la marca).
func (i *Installer) IsLauncher(path string) bool {
	if i.os() != "windows" && hasMarker(path) {
		return true
	}
	mp, err := manifestPath(i.Manifest)
	if err != nil {
		return false
	}
	m, _, err := readManifest(mp)
	if err != nil {
		return false
	}
	for _, e := range m.Launchers {
		if sameFile(e.Path, path) {
			return true
		}
	}
	return false
}
