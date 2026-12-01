# Segunda revisión v0.4.0 (rama dev-0.4.0): las correcciones sobre 00b641d

2026-12-01. Copia del árbol tomada a las 10:31 (antes de que el agente de fugas añadiera `infra/scratch`, `sys/running.go`, `remote/masters.go`…: **eso no está revisado**, ni tampoco el cambio de runs_code en `ext pull`, que en esta copia seguía siendo normal). El repositorio no se tocó. PoC en `rev040c/poc/`.

## Veredicto

**Nada bloquea publicar la v0.4.0.** 0 altos, 0 pérdidas de datos, 0 evasiones nuevas que ejecuten código sin decirlo en los sistemas comprobados. Conviene que entren antes **N1** (limpieza cuadrática), **N2** y **N3** (falsos positivos que dejan fuera skills normales): son pocas líneas. Queda pendiente lo ya decidido (runs_code de peligro en `ext pull`) y repetir la batería sobre el árbol final, porque otro agente lo sigue cambiando.

## 1. Estado de lo que había

| Hallazgo | Estado | Comprobado con |
|---|---|---|
| A1 plugin | **Cerrado** | ext.sh/ext2.sh/TestPocHubPlugin: no se instala por copy, import ni pull; con `--allow-plugin -y` código 3 (`ext_plugin`). Igual con un plugin subido por 00b641d o cuyo campo `plugin` borró un cliente viejo: manda el contenido (sshit). Ver N2 |
| A2 encabezados y órdenes | **Cerrado** | TestPocHints y ~45 variantes: CR/VT/NEL/LS/doble BOM, cierre en línea, clave escapada, `?`, flujo, ancho completo, «````!», SKILL.md hondo, openai.yaml en mayúsculas |
| A3 dos copysse | **Cerrado** | TestPoc* y prueba nueva: 3 procesos moviendo/restaurando/barriendo, 564 muertes con SIGKILL en un disco y 564 entre dos (ídem 2×429 en ext-trash): **ni un archivo perdido**, índice de líneas íntegro |
| M1 `-y` | Cerrado | danger.sh/skills.sh: copy/import/export con `-y` o por tubería → código 3; pull, a cargo de otro agente |
| M2 muerte entre discos | Cerrado | PoC y SIGKILL; lo incompleto se ve, no caduca y `--partial` lo devuelve. Restos: N5, N6 |
| M3 orden larga | Cerrado | TestPocHugeCmdline |
| M4 reloj | Cerrado | TestPocClock/NoDate. Ver N8 |
| M5 subagentes Codex | Cerrado | TestPocCodexParent |
| M6 prune | Cerrado | TestPocPruneStale. Ver N1 |
| M7 alcance | Cerrado | scope.sh |
| M8 inspect | Cerrado | inspect.sh: sin ESC ni bidi crudos, secretos tapados, `--file ../..` rechazado, sin restos |
| M9 secretos | Cerrado para lo pedido | TestPocHubPlugin. No ve `password: valor` sin comillas ni `Bearer eyJ…`. Ver N3 |
| A/B: B1-B7, B9, B10 | Cerrados | código y PoC. B8 cerrado en la app (OwnsPath + no borra lo no listado). B11 ventana declarada. **B12 sigue abierto** (text.Sanitize deja U+200B…) |
| Servidor M1 | Cerrado | TestPocDowngrade, sshit y app: sin id, sin opción o sin `unverified_delivery` no se instala |
| B1, B2, B3, B4, B5 | Cerrados | p6.sh, p3.sh, TestPocSamePid, TestPocHandoffsErr, TestPocTwoAccounts |
| B6, B7, B8, B9, B11, B12, B14 | Cerrados | TestPocDeadEnd (`reinstall_copysse`, peligro), código, tests propios, TestRevOld (candado) |
| B10 versiones | Cerrado en lo pedido | `v0.5.0+meta`/`-nightly`/`-9-g` ya son «newer». Ver N9 |
| **B13 alias genéricos** | **No cerrado** | Ver N4 |
| D1 docs | No revisado | — |

## 2. Nuevo

### N1. Media (rendimiento). `session prune` pasó a ser cuadrático
`internal/app/chats_move.go:78` (`unchanged` llama a `items` de una en una) + `internal/tools/claude/chats_plans.go:87` (`scan` lee **todos** los registros de la cuenta por cada conversación que tenga plan). En Codex, `scanHome` por conversación.
- **PoC** `prune_lento.sh`: 50 conversaciones de 2 MB: 2,6 s (00b641d) → 7,2 s; 100: 5,6 s → **25,3 s**. Unas 400 con 1 GB serían ~7 min tras confirmar, sin avance visible, y se repite si algo cambia (hasta 3 veces).
- **Corrección:** medir todo el grupo con una sola llamada a `items` y, solo si falla, una a una.

### N2. Baja-media. Skills normales que «son un plugin»
`internal/infra/extkit/plugin.go:24,50`: `plugin.json`, `hooks.json`, `.mcp.json`, `marketplace.json`, `monitors.json`… cuentan **a cualquier nivel**, pero Claude solo adopta la carpeta por `.claude-plugin/` en su raíz. `references/hooks.json`, `examples/.mcp.json` o `assets/plantilla/plugin.json` (plantilla de Grafana, WordPress…) no se instalan sin `--allow-plugin`, con un texto falso («ejecutaría código al abrir la siguiente sesión»), lo que acostumbra a aceptar la confirmación buena.
- **PoC** `TestRevEvasion` («FP ej. hooks.json», «ej. .mcp.json», «plantilla plugin»: plugin=true). En 62 skills oficiales de Anthropic: 0 afectadas.
- **Corrección:** plugin = carpetas de manifiesto a cualquier nivel (o el resto solo en la raíz de la skill o junto a una carpeta de manifiesto); esos nombres en otro sitio, pista normal de runs_code.

### N3. Baja-media. La lista de nombres de los traspasos deja fuera skills de documentación
`internal/app/ext_filesecrets.go:32` con `secretname.Sensitive`: los prefijos `secrets`, `credentials`, `secret.`, `service-account` casan con `references/secrets.md`, `credentials-and-failure-modes.md`, `scripts/credentials.py`. Y `API_KEY="tu-clave-aqui"` o `export OPENAI_API_KEY=your_api_key_here` de un ejemplo cuentan como secreto.
- **Efecto:** `ext export --all -y` (v0.3.1 las guardaba) las omite con **código 0** y un aviso: una copia de seguridad en un guion queda incompleta. Para incluirlas hay que pasar `--with-secrets`, que además mete los valores secretos reales de los MCP.
- **PoC** `TestRevSecretsCorpus`: 2 de 62 skills oficiales (una por nombre, otra por ejemplos).
- **Corrección:** en extensiones, los prefijos no valen para documentos (`.md .mdx .txt .rst`) ni código, solo para datos; descartar valores de relleno (`your_`, `tu-`, `xxx`, `changeme`, `<…>`); y separar «incluir estas» de «llevar valores» o que export devuelva aviso destacado/código distinto si omite algo pedido con `--name`/`--all`.

### N4. Baja. B13 sigue abierto: el nombre de fábrica entra como nombre, no como alias
`internal/infra/device/store.go:89` (`fresh`) pone `InitialName()` = `fedora` como **Name**, y `Device.Known` mira Name y Aliases; al cambiarlo, `Renamed` lo guarda de alias. `GenericDeviceName` solo filtra el alias.
- **PoC** `sshit_rev_old.log`: dos equipos `name:"fedora"`; tras `rename`, `aliases:["fedora"]`. Mismo alcance que en v0.3.1 (solo afecta a quien usa el mismo usuario y equipo en el grupo): no es regresión.
- **Corrección:** con nombre genérico, `fedora-ab12` como nombre inicial, y no meterlo como alias salvo que conste en Known. No tocar los device.json ya creados.

### N5. Baja. Una restauración que muere al borrar su entrada deja un aviso para siempre
`internal/infra/trash/restore.go:52` (`os.RemoveAll(dir)` sobre el nombre visible; `settle` no mira entradas sin manifiesto, y `empty`/`restore` no las alcanzan).
- **PoC** `TestRevKill` (13 entradas en 564 muertes; sin pérdida) y `sinmanifiesto.sh` (list, restore y empty: ninguno la quita).
- **Corrección:** `remove(dir)` (pasa por `.del-`), y que `settle` quite una entrada visible sin manifiesto **y** sin archivos. Que `trash empty` cuente también las ilegibles.

### N6. Baja. Copias a medias entre discos que nadie recoge
- `internal/infra/trash/move.go:84` (`dropParts` mira solo la carpeta de cada archivo del manifiesto; con una mezcla, `merge.go` copia archivos más adentro): queda `projects/p/c2/sub/.copysse-part-t-…/a17.jsonl`, y como es «algo de más» provoca después un conflicto estricto.
- `internal/infra/extstore/restore.go:30`: en un `undo` la marca es `.copysse-part-.new-x-…`, y la limpieza posterior busca `.copysse-part-x-…`: queda dentro de `skills/`. Al morir borrando el original tras copiar, la entrada queda y solo dice «ya hay otra» o «dañada».
- **PoC** `TestRevKill` con `REV_DISK=/dev/shm` en los dos paquetes.
- **Corrección:** recorrer la carpeta en `dropParts`; marca con el id sin `.new-`; en extstore, si lo vivo tiene el mismo hash que la entrada, quitarla.

### N7. Baja. Un `description` con «: » sin comillas pide runs_code
`internal/infra/extkit/code.go:171`: `description: Úsalo cuando: el usuario pida algo` (YAML no válido, muy corriente y que Claude acepta) sale como «encabezado que no se puede leer» y pide la confirmación de peligro «Esto instala programas que se ejecutan». También `- -----` en un bloque, `"a --- b"`, anclas, y un `references/*.md` que empieza por una regla `---` o la lleva tras líneas en blanco. Es «ante la duda», pero gasta la confirmación. **PoC** `TestRevEvasion` (líneas FP); 0 de 62 oficiales por esto.
- **Corrección:** texto propio («no se puede leer su encabezado») y, si el YAML falla solo por «: » dentro de un escalar y `grantLine` no ve nada, no contarlo; en archivos que no son SKILL.md, comando o agente, no mirar el encabezado.

### N8. Baja. La papelera ya no caduca sola, y la app dice que sí
`desktop/frontend/src/screens/manage/chats/TrashPanel.tsx:46` («después se borra sola»), `internal/present/chats_trash.go:24` («o a los 30 días»). Solo barren `rm`/`prune` (`chats_remove.go:141`, `ext_trash.go:38`), dos veces con 24 h de diferencia: quien no borre nada más conserva las conversaciones para siempre. **Sin PoC** (lectura). **Corrección:** barrer también al abrir la app (con la gracia de 24 h basta) o corregir el texto.

### N9. Baja. Entre previas, «nunca cambia uno más nuevo» no se cumple
`internal/app/servers_version.go:150`: `v0.4.0-rc2` allí y `v0.4.0-rc1` aquí = `unknown` → sube encima (confirmación normal). **PoC** `TestRevVer`. **Corrección:** comparar el número de la previa.

### N10. Baja. Sueltos
- `internal/infra/sys/agents_linux.go:129`: `err != syscall.ESRCH` compara un `*PathError`, nunca casa: un proceso que termina al mirarlo da FilesKnown=false y ahora **bloquea** rm/prune de esa herramienta (antes no importaba). `errors.Is`. Sin PoC.
- `internal/infra/fsx/move.go` + `owned.measureTree`: tras deshacer un prune **entre discos**, las carpetas vuelven con fecha nueva y las demás conversaciones salen como «cambió mientras tanto» y se quedan. Sin PoC; sin pérdida.
- `internal/app/handoff_server_clean.go:198`: un traspaso ilegible del mismo proyecto impide pasar el trabajo («arréglalo o quítalo en el servidor») y no hay orden para quitarlo. Lo mismo un `h-*.json` suelto ilegible en el equipo: bloquea todo rm/prune. Es lo pedido (falla cerrado); falta decir la ruta/el remedio en la app. Sin PoC.
- `internal/desktop/bindings_ext_ops.go:182`: la app no puede devolver una skill «dañada» (solo la CLI con `--damaged`). Sin PoC.
- `internal/app/hub.go:115` (`seen`): abrir un espacio escribe el estado local, sin candado y leído antes; dos copysse a la vez pueden pisar una base recién anotada. Ya pasaba en v0.3.1 (hub_list); hay lockfile para cerrarlo. Sin PoC.
- A1(a): no se miran `.claude/settings.json` ni `.vscode/` dentro de una skill (no se ejecutan por estar ahí). `SKILL.toml`/`SKILL.json` de Codex antiguos, sin comprobar.

## 3. Candado, papelera, rm/prune: lo mirado y bien

- flock por descripción, O_NOFOLLOW, archivo fuera de la carpeta y que nunca se borra; muerte del dueño lo suelta; los hijos no lo heredan (O_CLOEXEC). Un solo candado por papelera y ninguno dentro de otro: sin interbloqueo. Dos órdenes a la vez: espera 5 s y «otra orden…». NFS/FUSE sin flock: rm falla con error claro, listar sigue (lectura).
- Entradas de `.new-` a medias: se hacen visibles o se quitan; nunca se listan ni caducan antes. `--partial` no pisa nada.
- rm/prune no se niegan de más en el uso normal: dos conversaciones con plan común, carpeta hermana, subagentes, Codex con índice: rm y restore byte a byte iguales (salvo el orden de session_index.jsonl).
- `gitsnap` **no ha perdido ningún nombre** frente a v0.3.1: las listas son las mismas y además `_netrc`; el resto del cambio es mover el código.
- ConfirmGate: con `-y` las de peligro solo se contestan en una terminal de verdad o con `--accept`; tubería → código 3. Export/copy/import coherentes.
- Scope en ExtRef: copy/export/push/show por nombre exigen `--scope`; por tipo va la de la cuenta con aviso.
- Parar: pid falso (argv[0]) ni listado como parable ni señalado; inicio ±1 a ±4 s rechazado; pid 0/1/-1; agente de un traspaso ilegible, no.
- Reinstalar: solo si no se porta como dice, con peligro propio y copia en `.prev`.
- Puente y app: las confirmaciones nuevas (ext_plugin, unverified_delivery, runs_code, with_secrets) enseñan lo del plan real; la entrega elegida no cambia sola; `noPassphrase` viaja y un desacuerdo es error.

## 4. Compatibilidad (binarios reales; `sshit_rev_old.log`, `sesstrash.sh`, `exttrash.sh`)

- **00b641d → nueva:** device.json (id, nombre, alias), favoritos, papelera de skills y de conversaciones, bases («al día») y estado local valen tal cual. Papelera de 00b641d restaurada por la nueva y al revés: idéntica (también 8 skills raras por herramienta en Claude, Codex cuenta/equipo y agy: ninguna sale «dañada»). 00b641d sobre la papelera nueva: la lista y restaura. Único roce: 00b641d no puede `device rename` en los 10 s siguientes a uno de la nueva (device.lock ahora se queda). `settle`/`sweep.json` no le molestan.
- **v0.3.1:** con el índice de extensiones con `plugin`, device.json, papeleras y estado nuevos: `server ls/check/show`, `pull --list`, `push`, `pull`, `account list`, `session list`, bien; no ve ni toca las extensiones. La entrega `dn-` la rechaza sin consumirla.
- **00b641d escribe el índice:** pierde el campo `plugin` (la lista deja de marcarlo hasta bajarla), pero al traerla se vuelve a mirar el contenido y se bloquea.
- Un `copysse` nuevo con un servidor en v0.3.1 o 00b641d anterior a la auditoría: cubierto por sshit `old_remote`.

## 5. Pruebas

`go test ./internal/... ./cmd/...`: 47 paquetes ok. `-race` en lockfile, trash, extstore, device, sys, extkit, handoff, desktop y app: ok. `sshit` entera con binarios v0.3.1 y 7a6048d: 19 subpruebas ok, 0 saltadas (170 s), más `TestRevOld` (30 s). `go vet` con GOOS=windows y darwin: sin avisos del código.
**No probado:** Windows y macOS de verdad, NFS real, ventana de Wails, vitest, la app corriendo, lo que el agente de fugas cambió después de las 10:31.

## Incidencia

Para cortar una PoC antigua que esperaba un candado usé una vez `pkill -f` con el patrón `trash.test`, que también pudo alcanzar otra batería igual en marcha (del agente de fugas); si a él se le cortó una hacia las 10:40, fue eso. Después solo se señalaron pids propios comprobados. De `~/.claude/plugins/marketplaces` (público) se leyeron las skills oficiales como muestra; nada se escribió. No se tocó el VPS ni credenciales.
