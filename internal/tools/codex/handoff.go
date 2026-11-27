package codex

import (
	"context"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

var _ app.SessionPurger = (*Tool)(nil)

// historyFile son los mensajes escritos en la cuenta (con "session_id").
const historyFile = "history.jsonl"

// shellSnapshots es la carpeta de las fotos del shell de cada conversación.
const shellSnapshots = "shell_snapshots"

// SessionPurge (app.SessionPurger) son los rollouts de la carpeta de
// trabajo cwd (que es de copysse), sus líneas de session_index.jsonl (con
// el título) y de history.jsonl y sus restos por id (addLeftovers). Un
// rollout de la conversación id abierto en otra carpeta nunca se toca, ni
// los restos de un id que también está allí. Las bases sqlite de Codex
// (logs_2, thread_history_1, state_5…) no se tocan: no se reescribe la base
// de otro programa (SERVIDOR.md §17). No
// hay AgentQuitter: cómo cerrar Codex sin perder nada está por probar
// (E10), así que `handoff back --stop` no lo intenta.
func (t *Tool) SessionPurge(ctx context.Context, acc domain.Account, cwd, id string) (*app.SessionPurge, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := CheckAccountHome(acc); err != nil {
		return nil, err
	}
	all, _, err := scanHome(acc.Home)
	if err != nil {
		return nil, err
	}
	out := &app.SessionPurge{}
	var ids []string
	elsewhere := idsElsewhere(all, cwd)
	for _, r := range all {
		if r.Cwd == "" || filepath.Clean(r.Cwd) != filepath.Clean(cwd) {
			continue
		}
		out.Paths = append(out.Paths, r.Path)
		if !elsewhere[strings.ToLower(r.ID)] {
			addLeftovers(out, acc.Home, r.ID)
		}
		ids = append(ids, r.ID, strings.ToLower(r.ID))
		if r.MetaID != "" {
			ids = append(ids, r.MetaID)
		}
		if !strings.EqualFold(r.ID, id) {
			out.Others = append(out.Others, r.ID)
		}
	}
	if len(ids) > 0 {
		out.Lines = []app.PurgeLines{{Path: filepath.Join(acc.Home, IndexFile), Key: []string{"id"}, Values: ids},
			{Path: filepath.Join(acc.Home, historyFile), Key: []string{"session_id"}, Values: ids}}
	}
	return out, nil
}

// addLeftovers añade los restos de la conversación id fuera de su rollout
// [LOCAL, 2026-11]: sus fotos del shell (shell_snapshots/<id>.*.sh, con el
// entorno de la shell del agente), las imágenes que generó
// (generated_images/<id>) y su marca de la TUI
// (tui-thread-reference-capabilities/<id>, vacía).
func addLeftovers(out *app.SessionPurge, home, id string) {
	out.Match = append(out.Match, app.PurgeMatch{Dir: filepath.Join(home, shellSnapshots), Prefix: id + ".", Suffix: ".sh"})
	out.Paths = append(out.Paths, filepath.Join(home, "generated_images", id),
		filepath.Join(home, "tui-thread-reference-capabilities", id))
}

// idsElsewhere son los ids (en minúsculas) con un rollout abierto en otra
// carpeta que cwd: lo que va por id es también de esa copia.
func idsElsewhere(all []*rollout, cwd string) map[string]bool {
	out := map[string]bool{}
	for _, r := range all {
		if r.Cwd == "" || filepath.Clean(r.Cwd) != filepath.Clean(cwd) {
			out[strings.ToLower(r.ID)] = true
		}
	}
	return out
}
