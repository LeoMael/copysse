# Revisión v0.4.0 A/B — conversaciones locales, skills y su puente (rama dev-0.4.0)

Alcance revisado sobre una copia de 2026-12-01 (idéntica en `internal/` a 00b641d). El repositorio no se tocó. PoC en
`rev040a/src` (copia): `internal/infra/trash/poc_test.go`, `poc2_test.go`, `internal/infra/extkit/poc_test.go`,
`internal/infra/extstore/poc_test.go`, `internal/infra/sys/poc_test.go`, `internal/app/poc_test.go`, `poc2_test.go`
(`go test ./... -run Poc -v`) y los guiones `ext.sh`, `ext2.sh`, `scope.sh`, `danger.sh`, `h1/` (HOME temporal).
Las baterías normales de los paquetes del alcance pasan en la copia (sin `-race` ni sshit).

## Veredicto

**Bloquean publicar: A1, A2 y A3.** M1 y M2 deberían entrar también (arreglos pequeños). Lo demás puede ir después, pero M4, M5 y M6 son baratos.

## ALTA

### A1. Una «skill» puede ser un plugin con hooks y MCP: se instala sin decir que ejecuta código
`internal/infra/extkit/code.go:24-31` (IsScript, codeKeys) y todo lo que depende de ello (markCode, pullExtAsks, installAsks, show).
- **Escenario.** Claude Code adopta como plugin `<n>@skills-dir` toda carpeta de `<cuenta>/skills/` con `.claude-plugin/plugin.json`
  (2.1.333, instalado aquí). Los hooks y `mcpServers` escritos dentro de `plugin.json`, o `.mcp.json`, `.lsp.json` y `monitors/`, no casan con nada
  de CodeHints. Solo se ve `hooks/…`. El hook SessionStart corre **al abrir la siguiente sesión, sin usar la skill**.
- **PoC.** (1) `h1`: `claude plugin list` con HOME temporal y sin red → `inocente@skills-dir ✔ loaded`, `plugin details` → Hooks (1) SessionStart,
  MCP (1); `claude -p hola` sin sesión iniciada creó `h1/EJECUTADO`. (2) `ext2.sh`: `copysse ext import x.copysse --to claude:otra -y` → «6 instaladas», rc 0, ni un aviso.
  (3) `TestPocHubPlugin`: `ext push`/`ext pull` la llevan con `código=[] runs=false`; `runs_code` no se pide por ella. Vale igual para `ext copy`.
- **Corrección.** (a) Cuenta como código cualquier archivo de plugin: `.claude-plugin/**`, `.mcp.json`, `.lsp.json`, `hooks.json`, `monitors/**`, `settings*.json`
  (en cualquier nivel y sin distinguir mayúsculas), y mejor toda ruta cuyo primer segmento empiece por «.». (b) Texto propio: «es también un plugin:
  ejecuta hooks al abrir cualquier sesión», primero en la lista. (c) Recomendado: no instalar como skill una carpeta con `.claude-plugin` (Skipped con motivo) salvo opción expresa.
  (d) Cerrar por defecto: todo archivo que no sea texto de documentación o un recurso conocido (md, txt, imágenes, csv…) va como «otros archivos».

### A2. Órdenes en línea y encabezados que Claude ejecuta y CodeHints no ve
`internal/infra/extkit/code.go:35` (inlineCommand), `:88-98`; `internal/infra/extkit/frontmatter.go:184` (isDelim).
Las expresiones reales de Claude 2.1.333 (leídas del ejecutable): `` /```!\s*\n?([\s\S]*?)\n?```/g ``, `` /(?<=^|\s)!`([^`]+)`/gm `` y `/^---\s*\n([\s\S]*?)---\s*\n?/`.
Todos estos dan `CodeHints = []` (`TestPocHints`) y se instalan sin `runs_code` (`ext2.sh`; salvo la de cierre `...` y `agents/openai.yaml`, solo a nivel de CodeHints):
| Caso | Qué pasa |
|---|---|
| `` !`id⏎whoami` `` | copysse excluye el salto de línea; Claude lo admite |
| `` - ```! `` o texto antes de `` ```! `` | copysse exige inicio de línea; Claude no |
| `---` + NBSP (u otro `\s`) y `allowed-tools:` | copysse no ve encabezado; Claude sí |
| `<<: {allowed-tools: Bash}` | `Has` no mira claves fusionadas; Bun.YAML da `allowed-tools` (comprobado con bun) |
| `...` antes de `allowed-tools` | copysse cierra ahí; para Bun sigue (da dos documentos; no comprobado qué hace Claude con eso) |
| `bin/run` con `#!` sin bit, `.php .lua .jar .tsx .psm1`, `sub/hooks/…` | no cuentan como script |
| `agents/openai.yaml` de Codex con `dependencies.tools: mcp` | no se mira (que Codex lo use es de memoria, no comprobado) |
- **Corrección.** `` !`[^`]+` `` (con saltos) y `` ```! `` en cualquier posición; delimitador con `unicode.IsSpace` y, si hay `---` inicial «raro», `...` o `<<`, contar como
  «encabezado que no se puede leer»; mirar claves resueltas (`Map`) además de los nodos; shebang (`#!`) en cualquier archivo; `scripts/`/`hooks/` en cualquier nivel;
  `.yaml/.yml/.toml/.json` de carpetas de agente. Prueba de tabla con los casos de arriba.

### A3. Dos copysse a la vez: la papelera de conversaciones pierde el registro
`internal/infra/trash/restore.go:39,44` y `put.go:20,89`; no hay ningún candado en el repositorio (ni flock ni equivalente).
- **Dos restauraciones** (doble pulsación, app + CLI): A devolvió el registro; B lo da por «todavía en su sitio», devuelve el resto y hace `RemoveAll`; A falla, **vuelve a meter el registro en la papelera** y
  (1) queda en una carpeta sin manifiesto, que ni se lista ni se restaura (`TestPocTwoRestores`), o (2) el `RemoveAll` de B lo **borra para siempre** (`TestPocTwoRestoresLost`: «EL REGISTRO SE PERDIÓ»).
- **`trash empty` durante un `rm`** que después se rechaza: el rm dice «no» y la conversación ya no está (`TestPocEmptyDuringPut`). La entrada es visible y borrable desde antes de terminar de moverse. Entre discos, la ventana dura lo que la copia.
- Las PoC fuerzan el entrelazado con `Mover`; la ventana real en un mismo disco es de milisegundos.
- **Corrección.** Candado exclusivo por papelera (flock / LockFileEx, no un archivo que quede) en Put, Restore, Delete y la limpieza de `.del-`; escribir la entrada en `.new-<id>` y renombrarla a `<id>` al terminar (o `state: moving` en el manifiesto, que List, Delete y sweep respetan);
  Restore no hace RemoveAll si quedan archivos bajo `files/` (usar holdsFiles). Igual para `ext-trash`.

## MEDIA

### M1. `-y` acepta las confirmaciones de peligro en `ext copy`, `ext import` y `ext export` (sin `--json`)
`cmd/copysse/ext_copy.go:52` (extConfirmer). API_v0.4.0 dice «lo de peligro solo con `--accept`» y que runs_code es de peligro al copiar e importar.
PoC `danger.sh`: con script y `hooks`, `copy -y` → «1 instalada», rc 0; con `--json` sí da código 3. `with_secrets` pasa por el mismo confirmador (sin PoC). Además, sin terminal lee la respuesta de una tubería.
Viene de v0.3.1, pero en v0.4.0 es la protección prometida. **Corrección:** usar siempre `NewConfirmGate(yes, accepts, conf)` como hubRun, y con el gate una de peligro interactiva debe poder contestarse en una terminal de verdad; cambiar también «-y acepta sin preguntar» de la ayuda.

### M2. Morir a mitad de un `rm` entre discos deja la conversación irrecuperable con copysse y la caducidad la borra
`internal/infra/trash/restore.go:44` (pending), `move.go`, `internal/infra/fsx/move.go:171`.
El registro se mueve primero; si muere copiando la carpeta hermana hay una copia parcial y el original entero: `Restore` siempre da conflicto, el registro se queda en la papelera y **a los 30 días `sweep` lo borra** sin decir que estaba a medias
(`TestPocDieInExdevCopy`). Igual si al borrar el original falla algo (`TestPocExdevPartialRemove`: original incompleto y conflicto permanente). También si el agente recrea el registro tras moverse (`TestPocReopened`: el rm se rechaza, la historia queda en la papelera, no se puede restaurar y caduca).
**Corrección:** copiar a un nombre temporal dentro de `files/` y renombrar al completar (una copia parcial se reconoce y se descarta si el original sigue); anotar por archivo `done`; marcar la entrada `incomplete`, que **nunca caduca sola** y que Restore trata caso a caso (mezclar lo que falta en una carpeta sin pisar, o dejar el registro viejo como `<uuid nuevo>.jsonl`). `copyFile` no hace fsync antes de borrar el original: añadirlo (también a la carpeta). Esto último, sin PoC.

### M3. Un agente con una orden muy larga no existe para el guardián
`internal/infra/sys/agents_linux.go:56`: más de 64 KiB de cmdline → se descarta el proceso (`TestPocHugeCmdline`: con 70 000 bytes, 0 procesos). Con `codex "$(cat prompt)"` la conversación abierta se puede mover. En Claude lo tapa `sessions/<pid>.json`.
**Corrección:** recortar, no descartar (bastan los primeros argumentos). Además: macOS parte la orden por espacios, así que una ruta con espacios no se reconoce (`agents_parse.go:18`; usar `comm=` aparte); y `FilesKnown` no lo mira nadie: en Codex, un proceso con `FilesKnown=false` debe bloquear como desconocido sea cual sea su carpeta (`internal/app/chats_guard.go:43`; sin PoC).

### M4. El reloj o un manifiesto sin fecha vacían la papelera al mirarla
`internal/app/trash.go:47`, `internal/domain/session_trash.go:85`, `internal/app/ext_trash.go:16`. Reloj un año adelantado + `session trash list` → todo borrado para siempre (`TestPocClock`); manifiesto sin `at` → caducado al instante (`TestPocNoDate`). Listar no avisa antes.
**Corrección:** exigir `at` no cero y coherente con la fecha del id; guardar la última hora vista y no barrer si el salto pasa de unos días (o exigir que la entrada haya sido vista caducada en dos barridos separados más de 24 h); no barrer en `list`/`restore`, solo tras `rm`/`prune` y al abrir la app, o al menos avisar. Una entrada con fecha futura no caduca nunca: acotarla.

### M5. Codex: los subagentes se mueven sin mirar sus traspasos ni decirlo
`internal/app/chats_guard.go:43` (hands solo con `r.Chat.ID`), `internal/tools/codex/scan.go:101`. Un rollout cuyo `parent_thread_id` (dato no confiable de un registro importado) es el de otra conversación se borra con ella, aunque sea de otra carpeta y **esté traspasado** (`TestPocCodexParent`); la vista previa dice «1 conversación».
**Corrección:** mirar `hands` para todos los ids de la familia; decir en la vista previa cuántos subagentes van; no arrastrar uno cuya carpeta no sea la del padre o que tenga traspaso.

### M6. `prune` mueve algo que se acaba de usar
`internal/app/chats_remove.go` (stillFree no vuelve a medir). Vista previa, se usa y se cierra, se confirma: se mueve aunque ya no sea antigua (`TestPocPruneStale`). Igual en `rm` con lo nuevo sin ver, y con los planes: quién más nombra un plan se decide antes de preguntar. Se puede restaurar.
**Corrección:** en Check, comparar tamaño y fecha del registro con los enseñados y, si cambió, rechazar («cambió mientras tanto»); recalcular ChatFiles tras confirmar.

### M7. Alcance ambiguo cuenta/equipo (conocido: confirmado)
`internal/app/ext_select.go:99,128,170`; el lector no recibe alcance. Con la misma skill en `~/.codex/skills` y `~/.agents/skills` (`scope.sh`): `ext show --scope machine` → «la extensión cambió mientras tanto» (falso); `copy/push/export --name` → «indica el origen», que no existe como opción;
por `--kind`, **se queda callada con la de la cuenta** y la del equipo no va. La app (`extSource`) descarta el alcance de la fila elegida. En `push` la base se apunta en el sitio de una fila que puede no ser la leída (sin PoC).
**Corrección:** `Scope` en `ExtRef` (y en `ReadExtensions`, matchRef, la clave de `seen` y `byKey`); `--scope` en copy/export/push; con `--kind`, avisar de la omitida.

### M8. `ext import` no deja ver el contenido antes de instalar (conocido: confirmado)
CLI y app (`bindings_ext_ops.go`, StartExtImport): solo nombres y CodeHints; con A1/A2 no hay forma de ver nada sospechoso. El servidor sí tiene `RemoteShow`.
**Corrección:** `ext inspect ARCHIVO [REF] [--file RUTA] --json` reutilizando `remoteDetail` sobre el paquete extraído, y en la app «Ver» en SkillsImportPanel antes de Instalar. En el plan, recuento de archivos y tamaño por extensión.

### M9. El filtro de secretos de `ext push` es mucho más estrecho que el de los traspasos
`internal/app/hub_ext_push.go:200`. Subieron sin pedir nada (`TestPocHubPlugin`): `prod.env`, `.envrc`, `.npmrc` (`npm_…`), `.netrc`, `credentials.json` (`ya29.…`, `password`), claves `AIza…`. Va cifrado al espacio propio, pero el diseño dice que los secretos no viajan sin `--with-secrets`.
**Corrección:** reutilizar la lista de nombres de SERVIDOR.md (handoff) y añadir detectores (npm_, AIza, ya29, glpat-, `_authToken`, `password|token|secret|api_?key` en JSON/YAML con valor literal). Lo mismo en `ext export`/`copy` de archivos, o decir que ahí no se mira.

## BAJA

- **B1.** `maxCodeHints = 8` y los scripts van primero (`code.go:38`): ocho `scripts/*.sh` triviales esconden `permissionMode: bypassPermissions` y la orden en «y 2 más» (`TestPocHints`). Ordenar por gravedad (plugin/hooks/órdenes/permisos antes que scripts) y en `show`/JSON darlo todo.
- **B2.** `cut` recorta a 120 runas **antes** de tapar: un secreto partido sale en parte (`TestPocHints`: `sk-ant-api03-AAAA…`). El «…» impide que `cutTail` case. Tapar antes de cortar en CodeHints.
- **B3.** `description` no se tapa (`jsonv1/ext.go:75`, `mapping_ext.go:17`): `ext show --json` tapa el SKILL.md y enseña el secreto en `extension.description` (`scope.sh`); también list, trash y el índice. Pasar por Redact.
- **B4.** Conocido, confirmado: `present/hub.go:20` «se guardará como copia aparte» lo usan las skills (`ext_hub.go` extStoredLine y resultado de rm, `mapping_ext.go:79`). No hay copia aparte. Usar `ExtStatusLabel`: «Distinta aquí y en el servidor: no se toca salvo que la reemplaces».
- **B5.** Conocido, confirmado: `ext_rm.go:105,191` no mira el tipo: MCP, plugin y hook dan `true` (`TestPocRemovable`) y rm los rechaza después. Hoy el inventario normal no los marcó (`ext list` de Codex con un MCP no lo lista). Corrección: solo skill, command y agent en mayRemove y, mejor, calcularlo con `RemovableRoots` de la herramienta.
- **B6.** `extstore/trash.go:182,203`: DeleteExt borra en el sitio. Si muere a mitad (o coincide con un restore), la entrada sigue y **se restaura como buena una skill incompleta** (`TestPocHalfDeleted`). Renombrar a `.del-` como la otra papelera y comprobar `Hash` al restaurar. Un Put muerto entre meta y datos deja un aviso para siempre.
- **B7.** `extstore/trash.go:168` moveBack: Lstat y luego rename; un archivo que aparezca en medio se pisa (la otra papelera usa enlace duro). Sin PoC.
- **B8.** Manifiesto de conversaciones manipulado: vale cualquier ruta dentro de la cuenta (`TestPocManifestAnyPath`: restaura `settings.json`, con hooks, y **borra** con RemoveAll lo que no nombra). Hace falta escribir ya en la carpeta de configuración. Validar rutas con la forma de ChatFiles de la herramienta y no borrar si queda algo en `files/`. El manifiesto no se limita al escribirlo (256 MiB al leerlo): con un history.jsonl enorme quedaría ilegible (sin PoC).
- **B9.** `session rm` de varias que falla: lo devuelto queda con fecha de ahora (Chtimes en Restore) aunque el rm se rechazara. Sin PoC. Solo poner fecha en la restauración pedida por la persona.
- **B10.** `servers_remove.go:48`: la confirmación de peligro de purge no dice que también se borran las skills del espacio.
- **B11.** Línea añadida a `history.jsonl`/`session_index.jsonl` entre el Lstat y el rename de replaceShared se pierde (ventana declarada en el código). Sin PoC.
- **B12.** `text.Sanitize` deja U+200B…U+200F, U+061C, U+FEFF y las etiquetas U+E00xx: no es inyección de terminal, pero permite nombres y títulos que parecen otros. Sin PoC.
- **B13.** El plan de Pull acepta `runs_code` con `-y` (decisión de diseño). Con A1/A2 abiertos, `pull --all -y` instala sin una palabra.

## Comprobado que está bien

- Índice de extensiones: MAC con la identidad, espacio dentro del índice (el de conversaciones no vale como el de extensiones), retroceso, objeto cambiado o ausente y espacio quitado: rechazados (código y TestExtServerTampering, TestExtHostileIndex, TestExtWrongContent). El hash se recalcula del contenido, y el contenido manda sobre RunsCode del paquete.
- Clientes v0.3.1: espacio de 27 caracteres, no nombrable como grupo (máx. 24); la puerta de un grupo no lo acepta; `spaces` en el servidor lo lista, pero en la app solo lo usa spaces.go. No se probó un binario v0.3.1.
- Carreras de push/rm del servidor: `sameExts`, `withoutExts`, `@N` obligatorio con `--accept`, `lostExts`/`lostExtRemoval`; huérfanos de más de 1 h (TestExtRaces, TestExtLostReply).
- `ext remote show` y `server chat show`: carpetas 0700 borradas por defer también al cancelar; el paquete se extrae dentro; tras SIGKILL las barre el arranque pasada 1 h (hasta entonces queda en claro). `server chat show` sí guarda `MaxRev`, aunque el comentario dice que no anota nada.
- Mover y borrar: rutas dentro de la cuenta, sin seguir enlaces (owned.Reachable), ids de papelera validados, carpetas de papelera que son enlaces rechazadas, skill que es enlace → se mueve solo el enlace. La memoria del proyecto no entra en ChatFiles; planes compartidos y ids en dos proyectos se dejan.
- Conversación que se abre entre vista previa y movimiento: se mira antes y después de mover y se deshace. Disco lleno al copiar entre discos: se borra la copia y el original queda. Añadir líneas durante la copia entre discos: en la prueba no se perdió ninguna (60/60), pero queda la ventana entre el último read y el borrado.
- Peligro: `trash_empty` (las dos papeleras) y `server_ext_rm` no se aceptan con `-y`; en la app, cada una con sus detalles.
- Registros hostiles: líneas con tope de 32 MiB, páginas de 1000 mensajes o 4 MiB, 16 KiB por mensaje, tope de ids; JSON con tipos raros no rompe. Terminal: todo por san línea a línea; `session show --json` va crudo a propósito (documentado).
- HTML: ni dangerouslySetInnerHTML ni innerHTML en la app; texto plano con prueba de `<img onerror>` y `javascript:`.
- Extensiones de equipo: aviso machine_scope; carpetas enlazadas, aviso; `sameRows` compara hash antes de mover; push sube exactamente lo leído antes de preguntar; pull instala lo descifrado y enseñado.

## Documentación frente a código

- API_v0.4.0: «lo de peligro solo con --accept» no se cumple (M1). «RemoteShow y pull… se borra siempre» correcto salvo la hora tras SIGKILL.
- DISENO §4 «Instalar una skill que ejecuta código pide confirmación»: no se cumple (A1, A2). §4 «Los secretos no viajan sin --with-secrets»: parcial (M9).
- SERVIDOR.md §18 «No hay papelera»: sigue siendo cierto para el servidor; falta decir que la local existe. ARQUITECTURA.md no habla de la papelera ni del espacio de extensiones.

## Incidencia de la revisión

La primera prueba de A1 lanzó Claude Code (HOME temporal, sin red y sin sesión) y el hook de prueba creó el archivo vacío `/tmp/pwn`; se borró. Desde entonces el hook escribe en `rev040a/h1`. No se leyó ninguna credencial ni se conectó con el VPS.
