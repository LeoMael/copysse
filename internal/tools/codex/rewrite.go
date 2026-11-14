package codex

import (
	"copysse/internal/fsplan"
	"copysse/internal/infra/pathmap"
)

// CwdKeyPaths son las rutas de claves cuyos valores son carpetas de trabajo
// en los rollouts de Codex (formato visto en cli 0.104 y 0.167). Solo se
// traducen las que caen dentro de la carpeta (o la raíz) de origen; el resto
// de cada línea se conserva byte a byte y los textos libres no se tocan.
// payload.item.cwd de item_completed es un URI file://: pathmap lo traduce
// como URI.
var CwdKeyPaths = []pathmap.KeyPath{
	{"payload", "cwd"},                                   // session_meta, turn_context, eventos con cwd
	{"payload", "runtime_workspace_roots", "*"},          // session_meta
	{"payload", "sandbox_policy", "writable_roots", "*"}, // turn_context
	{"payload", "permission_profile", "file_system", "entries", "*", "path", "path"},
	{"payload", "file_system_sandbox_policy", "entries", "*", "path", "path"},
	{"payload", "thread_settings", "cwd"}, // event_msg/thread_settings_applied
	{"payload", "thread_settings", "runtime_workspace_roots", "*"},
	{"payload", "thread_settings", "permission_profile", "file_system", "entries", "*", "path", "path"},
	{"payload", "state", "environments", "environments", "local", "cwd"}, // world_state
	{"payload", "item", "cwd"},                                           // event_msg/item_completed (CommandExecution), URI file://
}

// cwdRewrite traduce primero la carpeta de lanzamiento (para que caiga
// exactamente en dstCwd) y después la raíz del proyecto (subcarpetas).
func cwdRewrite(srcCwd, dstCwd, srcRoot, dstRoot string) fsplan.Transform {
	m := pathmap.New(pathmap.Pair{From: srcCwd, To: dstCwd}, pathmap.Pair{From: srcRoot, To: dstRoot})
	return pathmap.JSONL(CwdKeyPaths, m)
}
