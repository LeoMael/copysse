package trash

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/fsx"
	"copysse/internal/infra/owned"
)

// lineTries es cuántas veces se reintenta si otro proceso escribe a la vez.
const lineTries = 3

// maxShared es lo más grande que puede ser un registro compartido para
// reescribirlo.
const maxShared = 1 << 30

// errChanged: el registro cambió mientras se preparaba.
var errChanged = errors.New("cambió mientras se leía")

// dropLines quita de los registros compartidos las líneas de ls, apuntándolas
// antes en el manifiesto. Un registro que no se puede reescribir con
// seguridad (un enlace, uno que no deja de cambiar) se queda como está: es un
// resto, no un error.
func dropLines(dir string, e *domain.TrashEntry, ls []app.PurgeLines) error {
	for _, l := range ls {
		rel, err := filepath.Rel(e.Base, l.Path)
		if err != nil {
			return err
		}
		for range lineTries {
			if err = dropFrom(dir, e, l, filepath.ToSlash(rel)); !errors.Is(err, errChanged) {
				break
			}
		}
		if err != nil && !errors.Is(err, errChanged) {
			return fmt.Errorf("quitar las líneas de %s: %w", l.Path, err)
		}
	}
	return nil
}

func dropFrom(dir string, e *domain.TrashEntry, l app.PurgeLines, rel string) error {
	data, fi, err := readShared(e.Base, l.Path)
	if err != nil || data == nil {
		return err
	}
	kept, dropped := pickLines(data, l)
	if len(dropped) == 0 {
		return nil
	}
	next := *e
	next.Lines = append(append([]domain.TrashLines(nil), e.Lines...), domain.TrashLines{Path: rel, Lines: dropped})
	if err := writeManifest(dir, next); err != nil {
		return err
	}
	if err := replaceShared(l.Path, fi, kept); err != nil {
		return errors.Join(err, writeManifest(dir, *e))
	}
	*e = next
	return nil
}

// readShared lee un registro compartido (nil si no existe o no es un archivo
// normal al que se llega sin enlaces).
func readShared(base, path string) ([]byte, fs.FileInfo, error) {
	ok, err := owned.Reachable(base, path)
	if err != nil || !ok {
		return nil, nil, err
	}
	fi, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if !fi.Mode().IsRegular() || fi.Size() > maxShared {
		return nil, nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	if data == nil {
		data = []byte{}
	}
	return data, fi, nil
}

// replaceShared reescribe el registro si nadie lo cambió desde fi. Entre esta
// comprobación y el rename queda la misma ventana que en la limpieza de un
// traspaso (infra/handoff, purgeLines).
func replaceShared(path string, fi fs.FileInfo, data []byte) error {
	now, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if now.Size() != fi.Size() || !now.ModTime().Equal(fi.ModTime()) {
		return errChanged
	}
	return fsx.WriteAtomic(path, data, fi.Mode().Perm())
}

// pickLines separa las líneas de l de las demás (que quedan igual).
func pickLines(data []byte, l app.PurgeLines) (kept []byte, dropped [][]byte) {
	want := map[string]bool{}
	for _, v := range l.Values {
		want[v] = true
	}
	for _, line := range bytes.SplitAfter(data, []byte{'\n'}) {
		if raw := bytes.TrimSpace(line); want[keyOf(raw, l.Key)] {
			dropped = append(dropped, bytes.Clone(raw))
		} else {
			kept = append(kept, line...)
		}
	}
	return kept, dropped
}

// keyOf es el texto en la ruta de claves key de un objeto JSON ("" si no hay).
func keyOf(raw []byte, key []string) string {
	for _, k := range key {
		var m map[string]json.RawMessage
		if json.Unmarshal(raw, &m) != nil {
			return ""
		}
		raw = m[k]
	}
	var v string
	_ = json.Unmarshal(raw, &v)
	return v
}

// putLines devuelve a los registros compartidos las líneas apuntadas en e
// que falten, al final.
func putLines(e domain.TrashEntry) error {
	for _, l := range e.Lines {
		path := filepath.Join(e.Base, filepath.FromSlash(l.Path))
		var err error
		for range lineTries {
			if err = putInto(e.Base, path, l.Lines); !errors.Is(err, errChanged) {
				break
			}
		}
		if err != nil {
			return fmt.Errorf("devolver las líneas de %s: %w", path, err)
		}
	}
	return nil
}

func putInto(base, path string, lines [][]byte) error {
	data, fi, err := readShared(base, path)
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for _, l := range bytes.Split(data, []byte{'\n'}) {
		have[string(bytes.TrimSpace(l))] = true
	}
	out := bytes.Clone(data)
	if len(out) > 0 && out[len(out)-1] != '\n' {
		out = append(out, '\n')
	}
	added := false
	for _, l := range lines {
		if !have[string(l)] {
			out, added = append(append(out, l...), '\n'), true
		}
	}
	switch {
	case !added:
		return nil
	case fi != nil:
		return replaceShared(path, fi, out)
	}
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("%s no es un archivo normal", path)
	}
	return fsx.WriteExclusive(path, out, 0o600)
}
