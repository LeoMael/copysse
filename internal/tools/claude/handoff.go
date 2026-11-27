package claude

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

var (
	_ app.AgentQuitter  = (*Tool)(nil)
	_ app.SessionPurger = (*Tool)(nil)
)

// historyFile son los mensajes escritos en la cuenta (una línea por
// mensaje, con la carpeta en "project").
const historyFile = "history.jsonl"

// QuitKeys (app.AgentQuitter): con Claude Code esperando (ya terminó su
// respuesta), dos Ctrl+C lo cierran sin perder nada [LOCAL].
func (t *Tool) QuitKeys() []string { return []string{"C-c", "C-c"} }

// SessionPurge (app.SessionPurger) es lo que el traspaso dejó en la cuenta
// del servidor, solo en la carpeta de trabajo cwd (que es de copysse): su
// carpeta de proyecto entera (las conversaciones, sus carpetas hermanas y
// la memoria), los restos por id de esas conversaciones (addLeftovers), las
// líneas de history.jsonl de esa carpeta, lo pegado que solo nombran esas
// líneas (addPastes) y los sessions/<pid>.json de sus procesos ya
// terminados (addPidFiles). Una copia de la conversación id en otro
// proyecto nunca se toca, ni sus restos por id. ~/.claude.json (la entrada
// del proyecto) se deja: Claude lo reescribe entero mientras corre, y otra
// sesión de la misma cuenta podría perder lo suyo; solo lleva la ruta y
// ajustes, no mensajes. Las fotos del shell (shell-snapshots/) también se
// dejan: van por proceso y nada las une a una conversación.
func (t *Tool) SessionPurge(ctx context.Context, acc domain.Account, cwd, id string) (*app.SessionPurge, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !isSessionID(id) || !filepath.IsAbs(cwd) {
		return nil, fmt.Errorf("conversación o carpeta no válidas para borrar")
	}
	out := &app.SessionPurge{Lines: []app.PurgeLines{{Path: filepath.Join(acc.Home, historyFile), Key: []string{"project"},
		Values: []string{cwd}}}}
	addPastes(out, acc.Home, cwd)
	own := map[string]bool{}
	if enc, err := projectDirName(acc.Home, cwd); err == nil { // si no se encuentra, no hay nada suyo
		if own, err = addProject(out, acc.Home, enc, id); err != nil {
			return nil, err
		}
	}
	addPidFiles(out, acc.Home, cwd, own)
	return out, nil
}

// addProject añade la carpeta de proyecto enc y los restos de sus
// conversaciones, y devuelve las que son solo de ella.
func addProject(out *app.SessionPurge, home, enc, id string) (map[string]bool, error) {
	dir := filepath.Join(projectsDir(home), enc)
	chats, err := projectChats(dir)
	if err != nil {
		return nil, err
	}
	out.Paths = append(out.Paths, dir)
	own := map[string]bool{}
	for _, c := range chats {
		if c != id {
			out.Others = append(out.Others, c)
		}
		if !inOtherProject(home, enc, c) {
			own[c] = true
			addLeftovers(out, home, filepath.Join(dir, c+".jsonl"), c)
		}
	}
	return own, nil
}

// addLeftovers añade los restos de la conversación c (en el .jsonl chat)
// fuera de su carpeta de proyecto, todos con el id en el nombre: los
// checkpoints (file-history/<id>), las tareas (todos/<id>-*.json), el
// entorno de su shell (session-env/<id>) y su registro de depuración
// (debug/<id>.txt), que puede llevar salidas de órdenes [LOCAL, 2026-11];
// y sus planes (addPlans).
func addLeftovers(out *app.SessionPurge, home, chat, c string) {
	out.Paths = append(out.Paths, filepath.Join(home, "file-history", c), filepath.Join(home, "session-env", c),
		filepath.Join(home, "debug", c+".txt"))
	out.Match = append(out.Match, app.PurgeMatch{Dir: filepath.Join(home, "todos"), Prefix: c + "-", Suffix: ".json"})
	addPlans(out, home, chat)
}

// inOtherProject: la conversación c también está en otra carpeta de
// proyecto (una copia con el mismo id, auditoría M3): sus restos por id son
// de las dos, así que se dejan. Si no se puede mirar, también.
func inOtherProject(home, enc, c string) bool {
	entries, err := os.ReadDir(projectsDir(home))
	if err != nil {
		return true
	}
	for _, e := range entries {
		if e.Name() == enc || !e.IsDir() {
			continue
		}
		if _, err := os.Lstat(filepath.Join(projectsDir(home), e.Name(), c+".jsonl")); err == nil {
			return true
		}
	}
	return false
}

// projectChats son los ids de las conversaciones de una carpeta de
// proyecto (ninguna si no existe).
func projectChats(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if c, ok := strings.CutSuffix(e.Name(), ".jsonl"); ok && e.Type().IsRegular() && isSessionID(c) {
			out = append(out, c)
		}
	}
	return out, nil
}
