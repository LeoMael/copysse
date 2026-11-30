# API y JSON de la v0.4.0 (para la app y para retomar)

Sale de los informes de los agentes A, B y C (2026-11-30). **Sin revisión independiente.** Ante la duda manda el código. Común: sobre `v:1`; opción mala = `usage`, código 2; falta confirmar = código 3 con `preview`/`confirm`; lo de peligro solo con `--accept`.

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

## C. Servidor, cuentas y equipo

`Graph.ServerSessions`: `List(ServerSessionsRequest{Server,All})`, `Attach(server,id)`, `Stop(ServerStopRequest, c)`, `Remove(ServerSessionRmRequest, c)` · `Hub.RemoveDelivery(AccountRemoveRequest{Server,ID,DryRun}, c)`, `Hub.Deliveries`, `AccountPushRequest.NoPassphrase`, `HubDelivery.NoPassphrase()` · `Servers.Check` → `.Status *ServerStatus` (también en `CheckFailed.Status`) · `ServerShowResult.Accounts` y `.Skills` · `Graph.Devices.Show/Rename`. `present.ServerSessions(r, PlanOptions)`.

- `server check`: `copysse{installed,path,version,here,outdated,state(missing|current|newer|outdated|unknown)}, user{name,dedicated,can_root}, agents{}, tmux, git, free`. Un copysse antiguo es aviso (`copysse_outdated`): **la app debe mirar `Status.Copysse.State`**, porque hoy «Subir copysse» solo sale con la comprobación en fallo.
- `server sessions [--all]` → `{server,target,copysse,missing?,handoffs[],sessions[],processes[],truncated?,handoffs_error?,sessions_error?}`. `server session attach [--print] | stop | rm`; `server account ls | rm`; `device`, `device rename`; `push --account --no-delivery-passphrase`.
- Confirmaciones normales: `handoff_stop, server_session_rm, server_account_rm`. De peligro: `server_stop` (referencia `tool:pid@inicio`), `no_delivery_passphrase, keep_no_passphrase`. Error: `process_changed`. Copysse antiguo en el servidor: código 6.
- **Pasar el trabajo exige copysse v0.3.1 o posterior en el servidor**, comprobado por `features` de `handoff inspect` o por comportamiento, no solo por la versión declarada.
- **Entrega sin frase:** id `dn-…`, HMAC dentro y sello; una v0.3.1 falla sin consumirla (comprobado con su binario).
- **Límites:** un nombre antiguo del equipo que no conste en el estado local (el de tipo MAC) no se deduce: `device rename VIEJO` y volver a renombrar. `stop` de Codex no cierra solo (E10). Volver el servidor a v0.3.1 con traspasos nuevos en marcha da su estado por dañado. Windows y macOS solo compilan.
- **Docs por actualizar:** SERVIDOR.md §7, §13 (decisión 2), §14, §17, §18, EXTENSIONES.md, DESKTOP_BRIDGE.md, UX_DESKTOP.md, GUIA_SERVIDOR.md y `DISENO_v0.4.0.md` §5 (ver una skill pasa por una carpeta temporal).
