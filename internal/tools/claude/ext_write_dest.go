package claude

import (
	"errors"
	"io/fs"
	"os"

	"copysse/internal/infra/extfs"
	"copysse/internal/infra/extkit"
)

// destState es lo que ya hay en el destino de una extensión.
type destState struct {
	exists bool
	link   bool   // el destino es un enlace simbólico
	hash   string // hash de lo que hay (comparable con extTarget.hash)
	stale  []string
	err    error
}

// inspectDest lee (sin escribir) lo que hay en el destino. Si es un enlace
// simbólico no mira más: no se escribe a través de él.
func inspectDest(tg extTarget) destState {
	fi, err := os.Lstat(tg.dest)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return destState{}
	case err != nil:
		return destState{exists: true, err: err}
	case fi.Mode()&fs.ModeSymlink != 0:
		return destState{exists: true, link: true}
	case tg.tree:
		return inspectTree(tg)
	}
	return inspectFile(tg)
}

// inspectTree lee la carpeta del destino y anota los archivos que ya no
// forman parte de la versión nueva.
func inspectTree(tg extTarget) destState {
	files, warns, err := extfs.ReadTree(tg.dest, extfs.Limits{})
	if err != nil {
		return destState{exists: true, err: err}
	}
	if len(warns) > 0 {
		// Un enlace a una carpeta (o roto, o hacia fuera) dentro de la
		// extensión: escribir en su ruta saldría de ella.
		return destState{exists: true, err: errors.New("tiene enlaces simbólicos o archivos especiales dentro y copysse no escribe a través de ellos")}
	}
	keep := map[string]bool{}
	for _, f := range tg.files {
		keep[f.Path] = true
	}
	st := destState{exists: true, hash: extkit.HashTree(files)}
	for _, f := range files {
		if !keep[f.Path] {
			st.stale = append(st.stale, f.Path)
		}
	}
	return st
}

func inspectFile(tg extTarget) destState {
	data, err := extfs.ReadLimited(tg.dest, maxDocBytes)
	if err != nil {
		return destState{exists: true, err: err}
	}
	return destState{exists: true, hash: extkit.HashTree(singleFile(tg.files[0].Path, data))}
}
