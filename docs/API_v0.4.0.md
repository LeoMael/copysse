# API y JSON de la v0.4.0 (para la app y para retomar)

Sale de los informes de los agentes A y B (2026-11-30). **Sin revisión independiente.** Ante la duda manda el código. Común: sobre `v:1`; opción mala = `usage`, código 2; falta confirmar = código 3 con `preview`/`confirm`; lo de peligro solo con `--accept`.

## A. Conversaciones: `compose.Graph.Chats` (`*app.Chats`, siempre con `ctx` antes)

`List(ChatListRequest{Target,AllAccounts,Cwd,All,Open,Sort,OlderThan})` · `Info(ChatRef{Tool,Account,ID})` · `Show(ref, TranscriptPage{From,Limit})` · `Remove(TrashRequest{Refs,DryRun}, Confirmer)` · `Prune(PruneRequest{List,DryRun}, Confirmer)` · `Trash()` · `Restore(ref)` · `EmptyTrash(EmptyTrashRequest{OlderThan,DryRun}, Confirmer)`. Previews: `*TrashPreview`, `*EmptyTrashPreview`. La app pasa `ChatRow.Ref()`. **El texto del chat va crudo: sanearlo, nunca como HTML.**

- `session list` → `data{sessions[],processes[],size}`; sesión: `tool, account, id, title, project{name,cwd}, last_used, created, size, messages, state(open|handed_off|idle)`, y si se sabe `open{pid?,cwd?,started?}`, `handoff{id,server}`, `hub{server,space,status}`, `archived`, `approx[…]`. `processes[]`: `{tool,pid,cwd,started}`.
- `session info` → + `versions[], models[], branch, log, log_size, bad_lines, files[], skipped[]`. `session show` → `{session, messages[{n,role,at,kind,text,tool_name,truncated,sidechain}], total, more, next, bad_lines}`; `--from -N` = los últimos N.
- `session rm|prune` (normal, `session_rm`) · `session trash list|restore|empty` (`trash_empty`, peligro). Errores: `trash_conflict`, `trash_missing`, `unsupported`. Avisos: `only_copy`, `server_copy_kept`, `left_behind`.
- **Límites:** agy y OpenCode solo se listan. En Windows, con un Codex abierto no se borra ninguna suya. En registros >1 MiB los mensajes se estiman (`approx`); `info` es exacto. El transcript de Codex sale de los formatos del repo, no de datos reales. `history.jsonl`, `tasks/<id>` e `image-cache/<id>` de Claude no se mueven.

## B. Skills: `compose.Graph.Extensions` (List, Matrix, Transfer, Export, Import) y `Graph.Skills` (`SkillsWith(ext)`)

`Show(ExtShowRequest{Pick,File})` · `Remove(ExtRemoveRequest{Pick,DryRun}, c)` con `ExtPick{Target,Refs,Scope,Project}` · `TrashList` · `TrashRestore(ids)` · `TrashEmpty({OlderThan,DryRun}, c)` · `FavoriteList/Add/Remove` · `Push(ExtPushRequest{Hub,From,Select,Fav,Replace,WithSecrets,DryRun}, c)` · `Pull(ExtPullRequest{Hub,To,Refs,Fav,All,Replace,DryRun}, c)` · `RemoteList(HubTarget) → *HubExtList` · `RemoteShow(HubTarget, ref, file) → *ExtDetail` · `RemoteRemove({Hub,Refs,DryRun}, c)`. Ayudas: `app.ExtCopyable`, `app.ExtRemovable`, `Extension.Size`.

- `preview.kind`: `ext_copy, ext_export, ext_import, ext_rm, ext_trash_empty, ext_push, ext_pull, server_ext_rm`; detalle en `preview.ext`. Confirmaciones normales: `apply, create, ext_rm, ext_push, ext_pull, runs_code` (pull). De peligro: `runs_code` (copy e import), `with_secrets, trash_empty, server_ext_rm` (cada REF con `@N`). Errores: `ext_not_found, no_extensions, ext_changed, ext_not_yours`.
- **Servidor:** espacio aparte `personal-copysse-extensions`, con la llave del personal. Motivo: v0.3.1 descarta del índice lo que no conoce y borra sus objetos (`TestExtOldClientSafe`).
- `RemoteShow` y `pull` descifran en una carpeta temporal 0700 (`copysse-hub-*`) que se borra siempre; tras un SIGKILL la limpia el siguiente arranque. (El diseño decía «sin escribir en disco».)
- **Límites:** MCP y plugins no van al servidor. `pull` solo instala la última versión. El buscador de secretos no es garantía.
