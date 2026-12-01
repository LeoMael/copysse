# Hoja de ruta de copysse

Estado del proyecto y decisiones ya tomadas para lo que viene. Si se pierde el contexto de una sesión, se retoma desde aquí.

Fecha: 2026-11-30.

## 1. Estado actual (v0.3.1)

La v0.3.1 es la última versión publicada. Lo hecho desde la v0.2.0 (el servidor propio, fases 1 a 3, y lo de la v0.3.0) está en [NOTAS_v0.3.1.md](NOTAS_v0.3.1.md). Para usarlo, [GUIA_SERVIDOR.md](GUIA_SERVIDOR.md).

- **Herramientas:** Claude Code (completo), Codex, Antigravity CLI y OpenCode. Para cada una: cuentas múltiples, inicio de sesión, conversaciones y extensiones, según lo que permita.
- **App de escritorio:** rediseñada. No hay selector global de herramienta: hay un selector de cuenta agrupado por herramienta. Inicio muestra las cuentas, Mis cuentas tiene vista de lista o de tarjetas, los asistentes van por secciones numeradas y tienen un panel lateral de resumen. Ver [UX_DESKTOP.md](UX_DESKTOP.md).
- **Marca:** isotipo «C de capas» (violeta y azul sobre azul noche). Ver [EMPAQUETADO.md](EMPAQUETADO.md) §5.
- **Licencia:** MIT.
- **Instalables:** `make package` genera, para Linux, tar.gz, AppImage, deb y rpm, y para Windows, zip e instalador NSIS. macOS solo se compila en CI (`.github/workflows/release.yml`). La prueba manual del workflow (`workflow_dispatch`) pasó en los tres sistemas. Ver [EMPAQUETADO.md](EMPAQUETADO.md).

### v0.4.0: en curso (2026-11-30). Retomar desde aquí

Diseño aprobado: [DISENO_v0.4.0.md](DISENO_v0.4.0.md) y maqueta [diseno-v0.4.0.html](diseno-v0.4.0.html). **Pausa pedida por el usuario:** A, B y C han terminado y no hay agentes en marcha; no lanzar más bloques hasta que diga «continúa con la v0.4.0». El código de A, B y C está en la rama **`dev-0.4.0`** (subida a GitHub el 2026-12-01, sin revisar); `master` solo tiene los documentos. La rama no se llama `v0.4.0` para no chocar con la etiqueta.

| Bloque | Qué | Estado al escribir esto |
|---|---|---|
| A | Motor y CLI: `session list/info/show/rm/prune/trash`, procesos abiertos, papelera de 30 días | Hecho según su informe; sin revisar |
| B | Motor y CLI: skills (`ext show/rm/trash/fav/push/pull/remote`, `--json`) | Hecho según su informe, con `ext remote show` y el aviso de código unificado; sin revisar |
| C | Motor y CLI: `server check` con versiones, `server sessions/session`, `server account ls/rm`, frase de entrega opcional (encendida por defecto), nombre de equipo fijo | Hecho según su informe (sshit 19/19); sin revisar |
| D | App: menú Inicio · Gestión · Llevar · Traer · Servidor · Este equipo, sin pantallas repetidas | Sin empezar; depende de A, B y C |
| E | Revisión de seguridad independiente, correcciones, docs, `make test-full`, CI a mano en los tres sistemas, etiqueta, release e instalación | Sin empezar |

API y JSON: [API_v0.4.0.md](API_v0.4.0.md). Comprobado el 2026-11-30 sobre el árbol conjunto: `make fmt-check vet lint-strict` y `make test` (45 paquetes) en verde. Falta `make test-full` (con `-race`) y la revisión de seguridad.

**Pasos para retomar, por orden:**
1. `git switch dev-0.4.0` y `make lint-strict test`, para confirmar que sigue en verde. Go está en `~/.local/go/bin`.
2. Encargo corto de motor: `server chat show` (los pendientes de abajo).
3. **Bloque D**, la app. Primero un agente hace el puente (`internal/desktop`: conversaciones, skills, sesiones del servidor, cuentas subidas, equipo, estado) con sus mocks y tipos; después, en paralelo y por carpetas, (a) menú, Inicio y Este equipo, (b) Gestión con el visor del chat, (c) Llevar y Traer unificados, (d) Servidor con sus pestañas. Al final se borran las pantallas que sobran y una prueba comprueba que cada acción de hoy sigue accesible. La casilla de la frase de la cuenta, **encendida por defecto**. El texto del chat, saneado y nunca como HTML. «Actualizar copysse» mira `Status.Copysse.State`.
4. **Bloque E:** revisión de seguridad independiente en `docs/AUDITORIA_v0.4.0.md` (borrados y papelera, skills que ejecutan código, parar procesos, entrega sin frase, alias de equipo, clientes v0.3.1 mezclados), correcciones, segunda revisión corta y documentación (la lista está al final de API_v0.4.0.md, más `NOTAS_v0.4.0.md` y el diagrama).
5. `make test-full` una vez, versión 0.4.0 en `desktop/wails.json` y el frontend, unir `dev-0.4.0` a `master`, push, **CI a mano (`gh workflow run release.yml --ref master`) hasta que pasen los tres sistemas**, etiqueta `v0.4.0`, comprobar el borrador, publicar e instalar en el PC.
6. Prueba real en el VPS, **avisando antes**: actualizar allí copysse, `server sessions`, skills y cuenta sin frase; y la fase 3 con llave si el usuario ya la creó.

**Falta encargar o comprobar:**
- [ ] «Ver» una conversación del servidor sin bajarla (`server chat show`): lo pide el diseño §5 y no está en el encargo de A ni de C.
- [ ] El contrato entre A y C (`session list --all --all-accounts --open --json` por ssh): C lo usa y `sshit` pasa, según su informe; comprobarlo en la revisión.
- [ ] Quitar la ambigüedad del diseño con «Ver» del servidor: `ext remote show` pasa un momento por una carpeta temporal 0700.
- [ ] Nombre de equipo viejo del PC del usuario (`DA-B6-C7-8E-B2-08`): apuntarlo como alias con `device rename` de ida y vuelta, tras instalar la v0.4.0.
- [ ] Fallos menores de la v0.3.1: 14 errores que nombran órdenes de la CLI (`clihints_scan_test.go`), una rama de más si se pierde la respuesta de un `push`, y «Borrar del servidor…» en conversaciones de otras personas de un grupo.

**Decisión del bloque B:** las skills van en un espacio aparte del servidor (`personal-copysse-extensions`), porque un copysse v0.3.1 borraría los objetos que su índice no nombra. Regresión: `TestExtOldClientSafe`.

**Avisos:**
- El copysse del VPS es `0.1.0-dev`: no pasar trabajo a ese servidor hasta actualizarlo. Actualizarlo toca el VPS: avisar antes al usuario.
- Hay una sesión de Claude subida sin usar (`d-cd022c8b`, del 27-nov); el usuario no ha dicho si quitarla. Caduca el 4-dic a las 10:42.
- `Presentación de marca Copysse IA.png` sigue fuera de git: el usuario no ha dicho si subirlo.
- La prueba de la fase 3 con llave sigue esperando `copysse auth token setup --account 2`, que ejecuta el usuario.

### Idea del usuario: ver los límites de cada cuenta (2026-12-01). Viable; por decidir cuándo

- **Claude Code:** `.claude.json` de cada cuenta guarda `cachedUsageUtilization` (`fetchedAtMs`, `accountUuid`, `utilization.five_hour|seven_day{utilization,resets_at}` y otros que pueden ser nulos). Comprobado en la cuenta principal; la cuenta 2 no lo tiene. Formato interno, sin documentar.
- **Codex:** los rollouts llevan `payload.rate_limits{primary,secondary{used_percent,window_minutes,resets_at},plan_type}`. Comprobado (1207 registros).
- **agy (Antigravity):** `agy --output-format json -p "/usage"` (comprobado con 1.5.21): `command.data.groups[]{name,buckets[]{id,window(weekly|5h),remaining_fraction,reset_time}}`, con 0 turnos y 0 tokens. Grupos: modelos Gemini, y modelos Claude y GPT. Es lo que **queda**, no lo usado; `reset_time` 1970 = sin empezar a gastar; puede faltar (ventana «disabled», p. ej. la de 5 h con la semana agotada). No guarda la cuota en disco: hay que preguntar (usa la sesión de la cuenta, por su propia orden oficial). Otra cuenta: `--gemini_dir` y `AGY_CLI_FORCE_FILE_TOKEN_STORAGE=1`. Exigir una versión que lo soporte: en una antigua, `-p "/usage"` podría llegar al modelo como mensaje.
- **OpenCode:** no visto.
- **Diseño:** puerto opcional `UsageReader` por adaptador; `copysse account usage [--json]` y una barra por cuenta en Gestión → Cuentas. Solo lee lo que ya está en disco, con «a las HH:MM» y «ya se renovó» si pasó `resets_at`; sin dato, se dice. Preguntar en vivo usaría la sesión de la cuenta con una dirección sin documentar: no hacerlo por defecto.

### Pendiente inmediato

- [x] Etiqueta `v0.2.0`, creada y empujada. Su release en borrador se borró el 2026-11-30 con permiso del usuario; lo sustituye la v0.3.1.
- [x] v0.3.1, publicada el 2026-11-30 (CI en verde en Linux, Windows y macOS; instalada en el PC del usuario) (la etiqueta `v0.3.0`, del 2026-11-30, se borró sin llegar a tener release: CI falló en Windows y macOS por `HandoffForm.tsx` y `handoffForm.ts`, iguales sin mayúsculas; lo vigila ahora la regla `case-clash`): la app está terminada, con «En tu servidor», y las dos revisiones de seguridad, corregidas ([AUDITORIA_v0.3.0.md](AUDITORIA_v0.3.0.md)).
- [ ] Probar en un Windows y un macOS **reales**. No están firmados: Windows mostrará «editor desconocido» y macOS pedirá abrir con clic derecho → Abrir.

### Pendiente (resumen, 2026-11-30)

| Qué | De quién depende |
|---|---|
| Prueba de la **fase 3 con llave** en el VPS: el agente trabajando de verdad con la llave de acceso | el usuario crea la llave (`copysse auth token setup --account 2`) |
| **E7** con la cuenta de otra persona y un chat con razonamiento | otra persona |
| **E8** (Codex con `encrypted_content`), **E9** (`--fork-session` con `--session-id`) y **E10** (`--stop` con Codex) | pruebas reales |
| `server show`, `server chat rm` y un usuario que ya existe, en el VPS real | prueba real |
| Windows y macOS reales | equipos |
| **Fase 4**, SSHorus ([SERVIDOR.md](SERVIDOR.md) §11), con «Abrir en SSHorus» | — |
| **Gestión de conversaciones** y **skills favoritas** (abajo) | — |

### Servidor propio: estado

- [x] Fase 1, en el motor y en la CLI (commit `15c0bc4`) y en la app (commit `063efad`).
- [x] **Corregir la auditoría de seguridad** ([AUDITORIA_FASE1.md](AUDITORIA_FASE1.md)): A1, M1, M2 y B1-B8 corregidos el 2026-11-26, con una revisión independiente.
- [x] Reservas de severidad baja R1-R10 de la revisión, corregidas el 2026-11-26.
- [x] **Prueba real en el VPS (2026-11-26, Rocky Linux 10.2, OpenSSH 9.9, SELinux).**
  - **Usuario dedicado:** la parte de root se hizo por SSHorus (MCP) con los mismos `setup.sh`/`setup_user.sh` y sudo de `leo`. Resultado: `copysse` creado, contraseña bloqueada (`L`), sin sudo, linger activo, 0700/0600, `restrict,pty` y GECOS `copysse`. Los scripts se borraron después del home de `leo`.
  - **Registro y comprobación:** `server add vps copysse@2.25.131.217 --identity ~/.ssh/copysse_ed25519` crea el espacio. `server check` da bien todo lo del almacén y solo avisa de lo que hará falta para la fase 3 (tmux, claude, codex y copysse en el servidor).
  - **Subir y bajar:** `push` de un chat (57 KB → 16 KB cifrado, rev 1). En el servidor, `grep` del id, la ruta y el email no encuentra nada, y no queda nada en `/tmp`. Un «segundo PC» (HOME vacío) se une con la frase (`created:false`), lo ve con `pull --list` y lo baja con `--cwd` a otra carpeta: las 18 líneas `cwd` quedan reescritas.
  - **Fallos encontrados:**
    - [x] `attachment.snapshot.workingDirectory` (registro `environment` de Claude) no se reescribe al bajar. Corregido: está en las reglas de reescritura de Claude (`TestImportRewritesEnvironmentSnapshot`).
    - [x] La vista previa de `push --dry-run` da `project.name` vacío; `pull --list` sí lo da. Corregido: un chat que aún no está en el servidor toma el proyecto de su carpeta (`TestHubFlowChats`).
    - [x] `server key --create` no crea la llave dedicada si ya hay otra (`id_ed25519`), y `--create` no va con `--key`: falta una forma de pedir siempre la dedicada. **Corregido:** `server key --dedicated` usa siempre `~/.ssh/copysse_ed25519` y la crea si falta (`create_key`); no va con `--key`. La app la usa en «Mostrar mi llave pública» (`TestServerKeyDedicated`). `server setup` necesita, además, acceso de administrador por ssh desde este equipo, y en este VPS solo lo había por SSHorus. Lo resuelve la fase 4: SSHorus hace el paso de root.
  - **E7, parcial (2026-11-26):** se bajó el chat del VPS a la cuenta 2 (`pull --account 2`), y `claude2 -p --resume <id>` lo continuó con el mismo id y el contexto intacto. Una copia «tapada» como la de un grupo, sin `accountUuid`, `organizationUuid` ni `userEmail`, también se reanudó bien con `claude2`.
    - Límite: las dos cuentas tienen el mismo email y el chat no tenía bloques de razonamiento firmados. Falta probarlo con una cuenta de **otra persona** y con un chat con razonamiento.
  - **Grupo real (2026-11-26).** Se creó `copysse-prueba` (por SSHorus, con los scripts de `copysse`) con ana (la llave dedicada) y beto (una llave temporal), y un tope de 1 GiB. Resultado: `/bin/sh`, sin sudo, `sshd=ok`.
    - **Ataques de beto, todos fallidos:**
      - `id`, `;` con `cat`, leer `gate.sh`, entrar sin orden y `hub fetch ../../../etc/passwd` → código 10;
      - `-tt bash` → no hay pty;
      - sftp y scp → «Connection closed»;
      - `-W`, `-R` y `-L` → «administratively prohibited».

      `hub probe` sí funciona.
    - **Flujo:**
      - `team init` sin `--accept team_share` → código 3; con él, crea el grupo;
      - la vista previa del push avisa de lo que se tapa (10 registros);
      - beto se une con `team join` y `pull`, y recibe la orden de rama (`--fork-session`, `fork:true`);
      - en el chat recibido no aparecen el email, `accountUuid`, `organizationUuid`, `userEmail`, el texto del CLAUDE.md global ni `/home/mael`, y hay 11 registros «omitido al compartir».
    - **Quitar a beto** → «Permission denied», y ana sigue entrando.
    - **Limpieza:** se borraron el usuario y los archivos de la prueba, y solo queda el usuario `copysse` personal.
    - **Fallos menores:**
      - [x] El texto de `team_share` en `team init` termina en «…que el agente leyó del grupo prueba». Ahora empieza por «Grupo prueba: …» (`TestTeamFlow`).
      - [x] `server add --team … --default` devuelve `"default":false`. Ahora es un error de uso (código 2), también en `server setup --team`: el servidor de un grupo se elige con `--team` y el de por defecto es el personal (`TestAddTeamChecks`).
      - [x] `push --team --dry-run` no enseña los avisos (`team_share` y `team_scrub`); solo los enseña la vista previa sin `-y`. Ahora `--dry-run --json` (push y pull) lleva los avisos de la vista previa y `data.preview`, como el código 3 (`TestAuditLeakEmbedded`).
  - [ ] Falta: E7 con otra persona, E8 (Codex), E9 y la prueba desde Windows.
- [x] Fase 2, chat sin cuenta y grupo, en el motor y la CLI (commit `a84cbc8`). Ver [SERVIDOR.md](SERVIDOR.md) §16.
- [x] Auditoría independiente de la fase 2 ([AUDITORIA_FASE2.md](AUDITORIA_FASE2.md)): sin críticos. Hay 1 ALTO: la memoria, el CLAUDE.md, el AGENTS.md y el email viajan al grupo dentro del registro del chat. Hay 3 MEDIOS: un token en el remoto git, saltarse `team_new` y llenar el disco.
- [x] Auditoría de la fase 2 corregida (2026-11-26).
- [x] Fase 2 en la app (`863fbfd`), con Ver llaves, Mostrar mi llave pública y Salir del grupo.
- [x] `session export` a un archivo para otra persona: `--share` (en la app, «Es para otra persona») tapa lo mismo que hacia un grupo, deja fuera la memoria y los checkpoints y cuenta los posibles secretos. Sin `--share` el archivo no cambia ([SERVIDOR.md](SERVIDOR.md) §18.4).
- [x] Fase 3, pasar el trabajo, en el motor y la CLI (2026-11-26): `handoff`, `handoff status`, `handoff back`, `server check --install-copysse` y las órdenes del servidor. Ver [SERVIDOR.md](SERVIDOR.md) §17.
- [x] Fase 3 en la app (commit `ab0d471`): el asistente «Pasar el trabajo», la sección «En el servidor» de Inicio y «Traer de vuelta» con la pantalla de conflictos.
- [x] Fallos del motor que encontró la app, corregidos el 2026-11-26:
  - `Busy` ahora mira todos los fallos;
  - las pistas con órdenes de la CLI van aparte (`CLIHint`/`HintError`), y la app nunca las ve;
  - `Ignored` sale en la vista previa y en `--json`.

  - [x] También los poco frecuentes que quedaban (`servers_resolve.go`, `chat()` y `--keep-auth`): ya son `HintError` (`TestCLIHints`). También los de `servers.go`, `servers_setup.go` y `hub_account_pull.go`. `TestNoBareCLIErrors` impide que vuelvan.
  - [ ] Quedan 14, en la lista de `clihints_scan_test.go`: `accounts_add` (4), `accounts_remove`, `auth_import` (3), `ext_transfer`, `handoff_auth`, `handoff_plan`, `import_dest` y `team` (2).
- [ ] Pendiente de la fase 3: «Abrir en SSHorus», E10 (`--stop` con Codex) y repetir la prueba real **con llave**. Antes, el usuario tiene que guardar la llave de la cuenta 2.
- [x] **Auditoría de la fase 3 corregida** ([AUDITORIA_FASE3.md](AUDITORIA_FASE3.md)): tenía 3 ALTOS (la llave de Claude se quedaba en el servidor si fallaba la limpieza; la vuelta en modo tar escribía fuera del proyecto; git-crypt y transcrypt subían sus secretos en claro), 5 MEDIOS y 6 BAJOS. Tres rondas: la corrección, la revisión independiente (N-1…B-7) y la segunda revisión (R2-1…R2-7). Después, la prueba real en el VPS y sus 5 fallos. Está en el commit `f4a5eff`, con `make test-full` en verde.
- [ ] Fase 4, SSHorus ([SERVIDOR.md](SERVIDOR.md) §11).
- [ ] **Prueba real de la fase 3 en el VPS.** Hecha sin llave el 2026-11-26; **falta con llave**.
  - En el VPS hay tmux 3.3a, instalado **sin root** en `~copysse/.local/bin` con `dnf download` y `rpm2cpio`, y Claude Code 2.1.332, que instaló el usuario.
  - **Bien:** `--install-copysse`; el traspaso con git y con rsync, tmux y el agente arrancado; la vuelta con `--keep-remote` y luego una normal con conflicto y Held; `sensibles/ID` fuera de la rama; `--history` y el `.env` que no viaja; la limpieza (un grep de los ids no encuentra nada).
  - **Sin probar:** la llave y el agente trabajando de verdad, porque la cuenta 2 no tiene llave guardada. Hace falta `copysse auth token setup --account 2`, que tiene que ejecutar el usuario.
  - **Fallos, corregidos en `f4a5eff`:** `back --stop` cerraba el agente antes de confirmar; el texto de `busy` salía duplicado; faltaba la «y» en la confirmación de ida; la limpieza dejaba carpetas vacías y el socket de tmux; `changes` contaba el `.env` y las marcas de conflicto llevaban hashes.
  - Idea para más adelante: `server check --install-tmux` sin root, en servidores con dnf o apt.
- [x] **Guía de uso** (2026-11-30): `README.md`, [GUIA_SERVIDOR.md](GUIA_SERVIDOR.md) y los escenarios del diagrama.
- [x] **Instalado en el PC del usuario** (2026-11-27): la versión portable `v0.2.0-23-gf4a5eff` en `~/.local/opt/copysse`, con la CLI enlazada en `~/.local/bin/copysse` y el acceso en el menú (`install-menu.sh`). La CLI antigua se guardó como `~/.local/bin/copysse.old-20261114`. El rpm está en `dist/desktop/` por si prefiere el del sistema.
- [x] `copysse account ls --json` ([SERVIDOR.md](SERVIDOR.md) §18.5).
- [x] Diagrama de arquitectura: «Pasar el trabajo» (12 pasos reales), «Traer el trabajo de vuelta», «Un servidor hostil intenta colar archivos» y las fichas de gitsnap, tmux y Traspasos (2026-11-27); «Ver y borrar lo que hay en tu servidor» (2026-11-30).
- [x] Logo en el menú de Linux (2026-11-27): `install-menu.sh` instala todos los tamaños con `Icon=` absoluto y actualiza las cachés, hay un `uninstall-menu.sh` nuevo y `ProgramName` se fija antes de GTK para que coincida con `StartupWMClass`.

### Pruebas rápidas (pedido del usuario, 2026-11-25)

- [x] `make test` rápido para iterar: pasa de 1:12 y 2,2 GB a **9,4 s y 214 MB**, sin `-race`, con `-p 3` y con scrypt barato solo en las pruebas (ARQUITECTURA.md §4).
- [x] `make test-full` con `-race` y `test-ssh`, en 1:41: se ejecuta una vez antes del commit y en CI.
- [x] El candado de las pruebas SSH espera 1 s en lugar de 15 s.

### Idea del usuario: skills favoritas en el servidor (2026-11-26)

- [ ] Marcar skills (y otras extensiones) como **favoritas** en la CLI y en la app, sobre lo que ya hace `copysse ext`.
- [ ] Guardarlas **cifradas en el espacio personal del servidor** y reinstalarlas en cualquier PC o cuenta con una orden (`ext push` / `ext pull`, o `push --skills`). Mismo almacén, mismo cifrado y misma lista blanca de lo que puede viajar. Nunca secretos sin `--with-secrets`.
- [ ] Pendiente. Primero la CLI con `--json`; después la app.

### Idea del usuario: gestionar las conversaciones (2026-11-27). Entra en la v0.4.0

Una sección para ver y limpiar las conversaciones de todas las herramientas y cuentas, y borrar las que ya no se usan. Hoy solo existen `session list`, `export` e `import`, y no hay forma de borrar.

**Qué enseñar de cada conversación:**
- herramienta, cuenta, proyecto (carpeta) y título (el primer mensaje, recortado);
- **cuándo se usó por última vez** (la fecha del último registro, no la del archivo) y cuándo se creó;
- **cuánto pesa en total**: el `.jsonl` más lo que va con ella (`file-history/<id>`, `todos/<id>-*`, `session-env/<id>`, `debug/<id>.txt` y los planes; en Codex, el rollout y sus restos). Son las mismas listas que ya usa la limpieza del traspaso (`SessionPurge`), y hay que reutilizarlas, no duplicarlas;
- número de mensajes y, si se puede saber, tokens o modelo;
- **estado**:
  - **abierta ahora**: un proceso de la herramienta la está usando (ya existe `running.go`);
  - **en el servidor**: subida con `push`, con su revisión;
  - **traspasada**: hay un `handoff` vivo o `Kept`;
  - **sin uso** desde hace N días.

**Acciones:**
- ver el detalle; ordenar y filtrar por herramienta, cuenta, proyecto, antigüedad, tamaño y estado;
- **borrar** una o varias, con un respaldo recuperable (una papelera de copysse con fecha y `session restore`), una vista previa con el espacio que se libera y la confirmación normal. Nunca se borra:
  - una conversación **abierta**;
  - una **traspasada**;
  - la **memoria del proyecto**, que es de todas las conversaciones y no de una sola;
- **limpiar por antigüedad**: `session prune --older-than 90d [--tool …] [--account …] [--dry-run]`, siempre con vista previa;
- **vaciar la papelera** pasado un tiempo, o a mano.

**CLI primero (borrador):**
```
copysse session list  [--all] [--sort used|size|created] [--older-than 90d] [--json]   # campos nuevos: last_used, created, size, messages, state
copysse session info  ID [--json]
copysse session rm    ID... [--dry-run] [-y] [--json]        # a la papelera; rechaza las abiertas o traspasadas
copysse session prune --older-than DUR [--dry-run] [-y] [--json]
copysse session trash list|restore ID|empty [--older-than DUR]
```
En Codex, borrar quita también su línea de `session_index.jsonl`, igual que la purga del traspaso. En Antigravity y OpenCode, lo que permita cada adaptador (por puertos opcionales, como siempre).

**App:** una pantalla «Conversaciones» con:
- una tabla (título, herramienta y cuenta, proyecto, último uso, tamaño y estado);
- selección múltiple, «Borrar» y «Limpiar las que no uso»;
- el total de espacio que ocupan;
- un aviso cuando la conversación está abierta.

### Ver todo lo que hay en el VPS (pedido el 2026-11-27)

El usuario subió una conversación y no la encontró: `pull --list` mezclaba 9 filas y solo 1 estaba de verdad en el servidor. Pidió ver en un mismo sitio lo que trabaja allí y lo guardado.

- [x] **En el motor y la CLI** ([SERVIDOR.md](SERVIDOR.md) §18.1 a §18.3):
  - `server show`: «Trabajando allí» (traspasos) y «Guardado allí» (por espacio: fecha, autor, equipo, versión, tamaño cifrado, proyecto y estado). Lo que no se puede leer sale como error en su bloque;
  - `server show --versions ID`;
  - `server chat rm ID…`, con la confirmación de peligro `server_chat_rm`;
  - `pull --list --remote` y `--local`, con la fecha de subida.
- [x] **En la app:** la pantalla «En tu servidor» (puente `ServerShow`, `ServerChatVersions` y `StartChatRemove`) y, en «Conversaciones en tu servidor», las pestañas «Guardadas allí» y «Solo aquí».
- [x] **Borrar en dos pasos** (`ID@REV`), versiones que no se repiten y lo que se tapa al compartir, tras la revisión ([SERVIDOR.md](SERVIDOR.md) §18.3 y §18.4).
- [ ] Sin hacer:
  - averiguar qué conversación subió el usuario y cómo (app o CLI, a su espacio o a un grupo): el 2026-11-27 en el espacio `personal` solo estaba la de la prueba de la fase 1;
  - que lo que **no se pudo subir** (error a medias o espacio lleno) quede a la vista: en la app, ya se queda en la pantalla hasta que se vuelve a intentar; no se guarda entre sesiones ni lo enseña `server show`;
  - en la app, no ofrecer «Borrar del servidor…» en lo de otras personas de un grupo;
  - si se pierde la respuesta de un `push` que llegó a hacerse, la conversación sale como separada y la siguiente subida crea una rama de más (ya pasaba antes; visto en la segunda revisión): dar por hecha la que coincida con la última del servidor;
  - avisar de que un `push` sin ids vuelve a subir lo que se borró del servidor y sigue en local;
  - unirlo con la gestión de conversaciones (apartado anterior): la misma tabla, con la columna «dónde está».

### Usar en el servidor un usuario normal que ya existe (pedido el 2026-11-27)

- [x] **Hecho** (2026-11-29; [SERVIDOR.md](SERVIDOR.md) §14, «Un usuario que ya existe»):
  - en la app, «Usar un usuario que ya tengo», al mismo nivel que «Crear el usuario de copysse (necesita administrador)»; en la CLI, `server add`, como antes;
  - al pasar el trabajo con un usuario que no consta como dedicado, un aviso («el agente podrá leer todo lo de este usuario») y la confirmación normal `handoff_shared_user`. Lo decide la marca de la cuenta en el servidor, no su nombre;
  - que el usuario pueda hacerse root sigue siendo un aviso de peligro.
- [ ] Probarlo en el VPS real.

## 2. Servidor propio, opcional: decisiones

Decisiones acordadas con el usuario antes de programar. El diseño y el estado real están en [SERVIDOR.md](SERVIDOR.md); las fases 1 a 3 están hechas y queda la 4.

### Principios

1. **El servidor es tuyo, no de copysse.** Es un VPS o una máquina propia a la que se accede por SSH. No hay nube ni cuentas de copysse. Es opcional: quien no tenga servidor sigue usando un archivo o SSH directo.
2. **Primero la CLI.** Cada función existe como comando con `--json` estable antes de aparecer en la app. La app no tiene nada que la CLI no tenga.
3. **El chat no depende de la cuenta.** En Claude Code y Codex las conversaciones son archivos locales y cualquier cuenta puede retomarlas (`claude --resume`). En Antigravity está **sin verificar**. Llevar la cuenta es opcional y va por separado.
4. **Se reutiliza lo existente:** formato de paquete, cifrado age, transporte SSH, reescritura de rutas Windows↔Linux, e importación con respaldo y vuelta atrás.

### Funciones

| Función | Qué hace |
|---|---|
| **Chats en tu servidor** | Sube y baja conversaciones cifradas a una carpeta del servidor, para no perder el contexto entre equipos. El servidor no puede leerlas. |
| **Pasar el trabajo** (handoff) | En el corte de un turno sube el proyecto (con lo que no tiene commit) y el chat, y arranca `claude --resume` en tmux en el servidor. «Traer de vuelta» baja el chat y los cambios. Un proceso a mitad de una respuesta **no** se puede migrar. |
| **Modo equipo** | Varias personas se pasan solo chats, cada una con su cuenta. Cada paquete lleva autor y equipo de origen. Si dos personas continúan el mismo chat, el segundo trabaja en una rama (fork) en vez de pisar al primero. Hay que confirmar la privacidad antes de compartir, y la memoria personal no se comparte por defecto. |

### Borrador de comandos

El de 2026-11-24. Lo que hay de verdad sale con `copysse server help`, `team help` y `handoff help`.

```
copysse server add <nombre> usuario@host
copysse push   [--chats <ids>|--all] [--project]
copysse pull   [--from <autor>]
copysse handoff <servidor>
copysse handoff back
copysse team   init|join|ls
```

### Riesgos conocidos

- **Misma sesión copiada en dos sitios a la vez** (PC y servidor): Claude rota la llave al renovarla y uno de los dos se queda fuera. En el servidor es mejor usar una llave de acceso (`claude setup-token`).
- **Entorno del proyecto:** el servidor necesita las mismas herramientas (Node, Go…) y las variables de `.env`. copysse puede avisar de lo que falta, pero no instalarlo todo.
- **Secretos:** mientras el trabajo está en el servidor, la cuenta y el código están allí, así que tiene que ser un servidor de confianza.

### Integración con SSHorus

SSHorus (`/home/mael/LEO/Projects/SSHorus`, cliente SSH/SFTP del mismo autor, con tmux persistente y MCP) **conecta**: con él ves y controlas desde cualquier PC el agente que corre en el servidor. copysse **lleva el estado**: cuenta, chats y proyecto. SSHorus usa la CLI `copysse … --json` y añade un botón «Pasar este proyecto al servidor».

### Orden y estimación

| Paso | Estimación |
|---|---|
| Diseño `docs/SERVIDOR.md` + revisión | 30-45 min |
| Chats en el servidor (CLI y después la app) | 2-3 h |
| Chat sin cuenta y modo equipo | 2-3 h |
| Pasar el trabajo (handoff) | 3-4 h |
| Integración con SSHorus | 1-2 h |

Las pruebas reales se hacen en el VPS del usuario, al que se accede con SSHorus (MCP).
