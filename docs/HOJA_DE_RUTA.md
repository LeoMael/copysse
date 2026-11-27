# Hoja de ruta de copysse

Estado del proyecto y decisiones ya tomadas para lo que viene. Si se pierde el contexto de una sesión, se retoma desde aquí.

Fecha: 2026-11-24.

## 1. Estado actual (v0.2.0)

- **Herramientas:** Claude Code (completo), Codex, Antigravity CLI y OpenCode. Para cada una: cuentas múltiples, inicio de sesión, conversaciones y extensiones, según lo que permita.
- **App de escritorio:** rediseñada. No hay selector global de herramienta: hay un selector de cuenta agrupado por herramienta. Inicio muestra las cuentas, Mis cuentas tiene vista de lista o de tarjetas, los asistentes van por secciones numeradas y tienen un panel lateral de resumen. Ver [UX_DESKTOP.md](UX_DESKTOP.md).
- **Marca:** isotipo «C de capas» (violeta y azul sobre azul noche). Ver [EMPAQUETADO.md](EMPAQUETADO.md) §5.
- **Licencia:** MIT.
- **Instalables:** `make package` genera, para Linux, tar.gz, AppImage, deb y rpm, y para Windows, zip e instalador NSIS. macOS solo se compila en CI (`.github/workflows/release.yml`). La prueba manual del workflow (`workflow_dispatch`) pasó en los tres sistemas. Ver [EMPAQUETADO.md](EMPAQUETADO.md).

### Pendiente inmediato

- [ ] Crear y empujar la etiqueta `v0.2.0` (`git tag -a v0.2.0 -m "copysse 0.2.0" && git push origin v0.2.0`). CI compila los tres sistemas y deja el release en **borrador**, que hay que revisar y publicar a mano.
- [ ] Probar en un Windows y un macOS reales. No están firmados: Windows mostrará «editor desconocido» y macOS pedirá abrir con clic derecho → Abrir.

### Servidor propio: estado a 2026-11-25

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
- [ ] Revisar si `session export` a un archivo, que viene de antes de la fase de servidor, debe tapar también lo que va dentro del registro (CLAUDE.md, memoria, email) cuando el archivo se da a otra persona.
- [x] Fase 3, pasar el trabajo, en el motor y la CLI (2026-11-26): `handoff`, `handoff status`, `handoff back`, `server check --install-copysse` y las órdenes del servidor. Ver [SERVIDOR.md](SERVIDOR.md) §17.
- [x] Fase 3 en la app (commit `ab0d471`): el asistente «Pasar el trabajo», la sección «En el servidor» de Inicio y «Traer de vuelta» con la pantalla de conflictos.
- [x] Fallos del motor que encontró la app, corregidos el 2026-11-26:
  - `Busy` ahora mira todos los fallos;
  - las pistas con órdenes de la CLI van aparte (`CLIHint`/`HintError`), y la app nunca las ve;
  - `Ignored` sale en la vista previa y en `--json`.

  Quedan órdenes de la CLI en algunos errores poco frecuentes: `servers_resolve.go` (servidor que no existe), `chat()` («elige una con su id») y los errores de `--keep-auth`.
- [ ] Pendiente de la fase 3: «Abrir en SSHorus», E10 (`--stop` con Codex) y repetir la prueba real **con llave**. Antes, el usuario tiene que guardar la llave de la cuenta 2.
- [x] **Corregir la auditoría de la fase 3** ([AUDITORIA_FASE3.md](AUDITORIA_FASE3.md)) antes de subir `7a6048d`. Tiene 3 ALTOS: la llave de Claude se queda en el servidor si falla la limpieza; la vuelta en modo tar escribe fuera del proyecto; git-crypt y transcrypt suben sus secretos en claro. Hay además 5 MEDIOS y 6 BAJOS. La corrección se lanzó el 2026-11-26 y se detuvo a petición del usuario, sin cambios.
  - **Terminada el 2026-11-26.** Tuvo tres rondas: la corrección, la revisión independiente con N-1…B-7 y la segunda revisión con R2-1…R2-7. Después vinieron la prueba real en el VPS y sus 5 fallos, ya corregidos. `make test-full` pasa y está en un commit.
  - **Relanzada el 2026-11-26 con dos agentes en paralelo, sin commit.** Si se corta (por ejemplo, porque se acaban los tokens), los cambios quedan a medias en el árbol de trabajo: hay que mirar `git status` y `git diff` y relanzar solo lo que falte, con los mismos repartos.
    - **Agente 1, la foto y la vuelta:** A2, A3, M2, M5, B3, B6, I4 e I5. Toca `internal/infra/gitsnap/**`, `internal/infra/sys/gitrun.go`, `domain.ValidRelPath` y las líneas ~31, ~33 y ~119 de `present/handoff.go`.
    - **Agente 2, el ciclo del traspaso:** A1, M1, M3, M4, B1, B2, B4, B5, I2 e I3. Toca `internal/app/handoff*.go`, `internal/infra/handoff/**`, `internal/tools/{claude,codex}/handoff.go`, el endurecimiento de `infra/remote`, `cmd/copysse/handoff*.go` y las líneas ~111 y ~136 de `present/handoff.go`.
    - **Cada agente** escribe de nuevo como pruebas de regresión las PoC de la auditoría que le tocan.
    - **Estado:** los dos agentes terminaron. Todos los hallazgos están corregidos y con pruebas de regresión. Está en marcha un tercer encargo de integración: `--history`, `WithFiles` y `Held` en la CLI y en `--json`, sshit, el puente y la app de escritorio, y `SERVIDOR.md` y `AUDITORIA_FASE3.md`.
    - **Integración hecha y `make test-full` en verde.** La revisión independiente dejó 4 parciales y 13 hallazgos nuevos (N-1…N-6 y B-1…B-7), que están al final de `AUDITORIA_FASE3.md`. Está en marcha una segunda ronda con dos agentes:
      - **gitsnap:** N-1, N-2, N-3, N-4, N-5, N-6, B-1, B-2 e I3;
      - **servidor:** B-3, B-4, B-5, B-6, B-7, B4 y la nota de M3.

      Después hacen falta otra revisión corta y `make test-full`.
    - **Después:**
      1. cablear en `app`, `cmd` y `--json` lo que deje pendiente el agente 1 (por ejemplo, `--history`);
      2. adaptar la app de escritorio a los campos y confirmaciones nuevos;
      3. hacer una revisión independiente;
      4. ejecutar `make test-full` una vez;
      5. hacer el commit.
- [ ] Fase 4, SSHorus ([SERVIDOR.md](SERVIDOR.md) §11).
- [ ] **Prueba real de la fase 3 en el VPS.**
  - Ya hay tmux 3.3a, instalado **sin root** en `~copysse/.local/bin` con `dnf download` y `rpm2cpio`.
  - Claude Code 2.1.332 ya está en `~copysse/.local/bin`; lo instaló el usuario.
  - **2026-11-26:** las tres rondas de la corrección de la auditoría están hechas (rondas 2 y 3 en `AUDITORIA_FASE3.md`) y `make test-full` pasa. Siguen sin commit, con 77 archivos. La prueba real se lanzó con un binario compilado en el scratchpad, proyectos de prueba y la cuenta 2.
  - **Resultado de la prueba real (2026-11-26):**
    - **Bien:**
      - `--install-copysse`;
      - el traspaso con git y con rsync, tmux y el agente arrancado;
      - la vuelta con `--keep-remote`, luego una normal con conflicto y Held;
      - `sensibles/ID` fuera de la rama;
      - `--history` y el `.env` que no viaja;
      - la limpieza (un grep de los ids no encuentra nada).
    - **Sin probar:** la llave y el agente trabajando de verdad, porque la cuenta 2 no tiene llave guardada. Hace falta `copysse auth token setup --account 2`, que tiene que ejecutar el usuario.
    - **Fallos, ya corregidos:**
      1. `back --stop` cierra el agente antes de confirmar;
      2. el texto de `busy` sale duplicado;
      3. falta la «y» en la confirmación de ida;
      4. la limpieza deja carpetas vacías y el socket de tmux;
      5. `changes` cuenta el `.env`, las marcas de conflicto llevan hashes y del commit con sensibles, y hay que decidir entre `held:[]` y omitempty.
  - Después: `server check --install-copysse` y el ciclo completo (git y rsync, status, attach, back y limpieza).
  - Idea para más adelante: `server check --install-tmux` sin root, en servidores con dnf o apt.
- [ ] **Guía de uso** (pedida el 2026-11-26), después de la prueba real: un `README.md` corto, `docs/GUIA_SERVIDOR.md` (chats, grupo y pasar el trabajo, con lo que necesita el servidor) y un escenario de la fase 3 en el diagrama.
- [x] **Instalado en el PC del usuario** (2026-11-27): la versión portable `v0.2.0-23-gf4a5eff` en `~/.local/opt/copysse`, con la CLI enlazada en `~/.local/bin/copysse` y el acceso en el menú (`install-menu.sh`). La CLI antigua se guardó como `~/.local/bin/copysse.old-20261114`. El rpm está en `dist/desktop/` por si prefiere el del sistema.
- [ ] `copysse account ls` no admite `--json` (incumple «CLI primero»).
- [x] Diagrama de arquitectura (2026-11-27): «Pasar el trabajo» ya está hecho, con 12 pasos reales; hay escenarios nuevos para «Traer el trabajo de vuelta» y «Un servidor hostil intenta colar archivos», y fichas para gitsnap, tmux y Traspasos.
- [x] Logo en el menú de Linux (2026-11-27): `install-menu.sh` instala todos los tamaños con `Icon=` absoluto y actualiza las cachés, hay un `uninstall-menu.sh` nuevo y `ProgramName` se fija antes de GTK para que coincida con `StartupWMClass`.
  - Hoy solo hay `~/.local/bin/copysse`, del 14-nov y anterior a la v0.2.0, y no hay app de escritorio.
  - Pasos: `make package-linux`, cambiar la CLI y la app con el rpm (el usuario ejecuta el `sudo dnf install`) o con el AppImage (sin root), y comprobar las cuentas y el servidor `vps`.

### Pruebas rápidas (pedido del usuario, 2026-11-25)

- [x] `make test` rápido para iterar: pasa de 1:12 y 2,2 GB a **9,4 s y 214 MB**, sin `-race`, con `-p 3` y con scrypt barato solo en las pruebas (ARQUITECTURA.md §4).
- [x] `make test-full` con `-race` y `test-ssh`, en 1:41: se ejecuta una vez antes del commit y en CI.
- [x] El candado de las pruebas SSH espera 1 s en lugar de 15 s.

### Idea del usuario: skills favoritas en el servidor (2026-11-26)

- [ ] Marcar skills (y otras extensiones) como **favoritas** en la CLI y en la app, sobre lo que ya hace `copysse ext`.
- [ ] Guardarlas **cifradas en el espacio personal del servidor** y reinstalarlas en cualquier PC o cuenta con una orden (`ext push` / `ext pull`, o `push --skills`). Mismo almacén, mismo cifrado y misma lista blanca de lo que puede viajar. Nunca secretos sin `--with-secrets`.
- [ ] Después de la fase 3. Primero la CLI con `--json`; después la app.

### Idea del usuario: gestionar las conversaciones (2026-11-27). Solo documentado; no hay que programarlo todavía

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

### Idea del usuario: ver todo lo que hay en el VPS (2026-11-27). Solo documentado

El usuario quiere ver, en un mismo sitio, **todo lo suyo que hay en el servidor**:
1. **Lo que está funcionando:** los traspasos vivos (el agente trabajando, parado, o que se quedó con `Kept`). Hoy solo lo enseña la tarjeta «En el servidor» de Inicio.
2. **Lo que subió:** las conversaciones guardadas en su espacio (y en sus grupos), con su título, herramienta, proyecto, autor y equipo de origen (`by`), revisión, tamaño y **fecha de subida**. Hoy está en «Conversaciones en tu servidor» y en `copysse pull --list`.

**Problema que vio:** subió una conversación y no la encontró.
- **Lo comprobado el 2026-11-27:** en el espacio `personal` del VPS solo hay **una** conversación subida: `fbad7203…`, «hola», de CLAUDE_COPY, con `status: up_to_date`, rev 1 y `by mael@fedora` (la de la prueba de la fase 1).
- **Cómo lo enseña hoy `pull --list`:** mezcla las conversaciones subidas con las locales que **no** están en el servidor (`status: local_only`, rev 0). Con 9 filas en las que solo 1 está de verdad allí, es fácil no encontrarla o creer que algo se subió cuando no.
- **Falta averiguar** qué conversación subió el usuario y cómo (app o CLI, a su espacio o a un grupo).

**Qué debería haber:**
- **Una vista «En tu servidor»** (en la app y en la CLI, p. ej. `copysse server show [--json]`) con dos bloques separados:
  - **Trabajando allí:** los traspasos, con su estado, proyecto, desde cuándo y las acciones engancharse, traer de vuelta o cerrar;
  - **Guardado allí:** solo lo que de verdad está en el servidor, agrupado por espacio (personal y cada grupo).
- **Para cada conversación guardada:**
  - la fecha de subida y la última actualización, quién la subió y desde qué equipo, la revisión, el tamaño cifrado y el proyecto;
  - acciones: traer, ver las versiones y **borrar del servidor**, que hoy no existe como orden propia.
- **`pull --list`:** filtros `--remote` (solo lo que está en el servidor) y `--local` (lo que falta subir), y que la app use el primero por defecto en «Guardado allí».
- **Lo que no se pudo subir** (error a medias o espacio lleno) tiene que verse como error, no desaparecer.
- **Relación con la gestión de conversaciones** (apartado anterior): es la misma tabla con una columna «dónde está» (aquí, en el servidor, en los dos, traspasada).

### Decisión pendiente: usar en el servidor un usuario normal que ya existe (2026-11-27)

El usuario prefiere conectar copysse a un usuario normal que ya tiene en el servidor, sin administrador.
- **Lo que ya funciona hoy:** la CLI lo hace con `server add NOMBRE usuario@host --identity LLAVE`. La app lo hace con «Ya creé el usuario de copysse», pero los textos dan a entender que tiene que ser un usuario dedicado.
- **Por qué se recomendó uno dedicado** (§14 de SERVIDOR.md, un requisito del 2026-11-25): en «pasar el trabajo», el agente corre como ese usuario y puede leer todo lo suyo (llaves ssh, otros proyectos, `.bashrc`). Si tiene sudo, puede hacerse root.
  - Para usarlo solo como almacén, el riesgo es bajo: allí no se ejecuta nada y todo va cifrado.
  - `server check` ya avisa como peligro si el usuario puede hacerse root.
- **Propuesta:** en la app, «Usar un usuario que ya tengo» como opción de primera clase, al lado de «Crear el usuario de copysse (necesita administrador)», con los textos cambiados. Al pasar el trabajo con un usuario que no es dedicado, mostrar un aviso claro («el agente podrá leer todo lo de este usuario»). Falta que el usuario lo confirme.

## 2. Próxima fase: servidor propio, opcional

Decisiones acordadas con el usuario. Antes de programar se escribe el diseño detallado en `docs/SERVIDOR.md` y el usuario lo revisa.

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
