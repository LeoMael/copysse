package handoff

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/infra/secretwrite"
)

// Purge borra lo de p (dentro de base) sin seguir enlaces y quita las
// líneas que nombran el traspaso. Sigue aunque algo falle y junta los
// errores. Lo que está tras un enlace, o un registro que no es un archivo
// normal, no se toca y se devuelve (un aviso, no un error: la limpieza
// termina igual).
func (Space) Purge(base string, p app.SessionPurge) ([]string, error) {
	var skipped []string
	var errs []error
	note := func(path string, skip bool, err error) {
		if skip {
			skipped = append(skipped, path)
		}
		errs = append(errs, err)
	}
	for _, path := range p.Paths {
		skip, err := purgePath(base, path)
		note(path, skip, err)
	}
	for _, m := range p.Match {
		got, err := purgeMatch(base, m)
		skipped, errs = append(skipped, got...), append(errs, err)
	}
	for _, l := range p.Lines {
		skip, err := reachable(base, l.Path)
		if err == nil && !skip {
			skip, err = purgeLines(l)
		}
		note(l.Path, skip, err)
	}
	return skipped, errors.Join(errs...)
}

// inside: p está dentro de base.
func inside(base, p string) error {
	rel, err := filepath.Rel(base, p)
	if err != nil || !filepath.IsLocal(rel) {
		return fmt.Errorf("no borro %s: está fuera de %s", p, base)
	}
	return nil
}

// reachable: p está dentro de base y se llega a él sin pasar por un
// enlace. Un enlace (o un archivo) por medio da skip: no se sigue. Una
// carpeta que falta no es un error: luego no habrá nada que borrar.
func reachable(base, p string) (skip bool, err error) {
	if err := inside(base, p); err != nil {
		return false, err
	}
	rel, _ := filepath.Rel(base, p)
	cur := base
	for _, part := range strings.Split(filepath.Dir(rel), string(filepath.Separator)) {
		if part == "." {
			continue
		}
		cur = filepath.Join(cur, part)
		fi, err := os.Lstat(cur)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return false, nil
		case err != nil:
			return false, err
		case !fi.IsDir():
			return true, nil
		}
	}
	return false, nil
}

// purgePath borra path entero (sin seguir enlaces) si se llega a él sin
// pasar por un enlace. Si era una carpeta (la del proyecto en
// ~/.claude/projects, file-history/<id>…), la carpeta que la contenía se
// quita también si queda vacía (rmdir): la creó el traspaso, y la
// herramienta la vuelve a crear cuando la necesita. Las de los archivos
// sueltos (sessions/…) se dejan: suelen estar desde antes.
func purgePath(base, path string) (bool, error) {
	skip, err := reachable(base, path)
	if err != nil || skip {
		return skip, err
	}
	fi, lerr := os.Lstat(path)
	if err := removeTree(path); err != nil {
		return false, err
	}
	if parent := filepath.Dir(path); lerr == nil && fi.IsDir() && parent != filepath.Clean(base) {
		rmdirEmpty(parent)
	}
	return false, nil
}

// purgeMatch borra de m.Dir (una carpeta de verdad) lo que no es una
// carpeta y tiene el nombre de m; un enlace se borra como enlace.
func purgeMatch(base string, m app.PurgeMatch) ([]string, error) {
	if m.Prefix == "" || strings.ContainsAny(m.Prefix+m.Suffix, `/\`) {
		return nil, fmt.Errorf("nombre no válido para borrar en %s", m.Dir)
	}
	skip, err := reachable(base, filepath.Join(m.Dir, "x"))
	if err != nil || skip {
		return skipList(skip, m.Dir), err
	}
	entries, err := os.ReadDir(m.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var errs []error
	for _, e := range entries {
		n := e.Name()
		if !e.IsDir() && len(n) >= len(m.Prefix)+len(m.Suffix) && strings.HasPrefix(n, m.Prefix) && strings.HasSuffix(n, m.Suffix) {
			errs = append(errs, ignoreMissing(os.Remove(filepath.Join(m.Dir, n))))
		}
	}
	return nil, errors.Join(errs...)
}

func skipList(skip bool, p string) []string {
	if skip {
		return []string{p}
	}
	return nil
}

func ignoreMissing(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// purgeLines quita del JSONL las líneas de l. Solo reescribe si hay algo que
// quitar y si nadie lo cambió mientras se leía (otra sesión de la misma
// cuenta puede estar añadiendo líneas): en ese caso se deja como está, que
// es un resto. Un registro que no es un archivo normal (un enlace de
// dotfiles) no se toca: skip.
//
// Ventana de carrera (auditoría B-5): entre la última comprobación (Lstat)
// y el rename de secretwrite.Replace, que antes escribe el temporal entero,
// otra sesión de la misma cuenta puede añadir una línea al archivo viejo, y
// esa línea se pierde con el rename. No hay candado que Claude o Codex
// respeten para cerrarla; es corta (lo que tarda escribir el registro) y
// lo que se perdería es una línea del historial de lo escrito, no una
// conversación.
func purgeLines(l app.PurgeLines) (skip bool, err error) {
	before, err := os.Lstat(l.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !before.Mode().IsRegular() {
		return true, nil
	}
	data, err := os.ReadFile(l.Path)
	if err != nil {
		return false, err
	}
	kept, dropped := dropLines(data, l.Key, l.Values)
	if dropped == 0 {
		return false, nil
	}
	after, err := os.Lstat(l.Path)
	if err != nil || after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) ||
		int64(len(data)) != before.Size() {
		return false, nil
	}
	return false, secretwrite.Writer{}.Replace(l.Path, kept)
}

// dropLines quita las líneas cuyo valor en key es uno de values (las que no
// son JSON se quedan) y dice cuántas quitó.
func dropLines(data []byte, key, values []string) ([]byte, int) {
	want := map[string]bool{}
	for _, v := range values {
		want[v] = true
	}
	var out bytes.Buffer
	dropped := 0
	for len(data) > 0 {
		line := data
		if i := bytes.IndexByte(data, '\n'); i >= 0 {
			line = data[:i+1]
		}
		data = data[len(line):]
		if v, ok := valueAt(bytes.TrimSpace(line), key); ok && want[v] {
			dropped++
			continue
		}
		out.Write(line)
	}
	return out.Bytes(), dropped
}

// valueAt es el texto en la ruta de claves key de un objeto JSON.
func valueAt(line []byte, key []string) (string, bool) {
	cur := json.RawMessage(line)
	for _, k := range key {
		var m map[string]json.RawMessage
		if json.Unmarshal(cur, &m) != nil || m[k] == nil {
			return "", false
		}
		cur = m[k]
	}
	var v string
	return v, len(key) > 0 && json.Unmarshal(cur, &v) == nil
}
