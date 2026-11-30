# Auditoría de seguridad: fase 2 del servidor propio (grupos)

Fecha: 2026-11-26. Commit auditado: `a84cbc8` (diff `b0f9f32..a84cbc8`). La auditoría fue independiente: primero se revisó el código y se sacaron conclusiones propias, y solo después se comparó con `docs/SERVIDOR.md` (§3, §4, §14, §15 y §16) y con los fallos de `AUDITORIA_FASE1.md`.
**Estado (2026-11-26): todos los hallazgos CORREGIDOS (A1, M1-M3, B1-B5) y las informativas I1-I7 atendidas**; el detalle, al final («Correcciones»). Las líneas citadas en los hallazgos son las de `a84cbc8`.

No hay hallazgos críticos. Un miembro malicioso no ejecuta órdenes, no sale del almacén de su grupo, no toca `gate.sh`, `hub.sh` ni `authorized_keys`, no lee las entregas de cuenta y pierde el acceso al quitarlo, también con una conexión viva. `server setup --team` no repite el TOCTOU de A1: root no escribe nada en la carpeta del usuario. Ninguna cuenta llega a un grupo por ningún camino. Lo grave está en lo que sale hacia el grupo sin querer.

## ALTA

**A1. La memoria del proyecto, el `CLAUDE.md` personal y el `AGENTS.md` salen al grupo sin `--with-memory` ni `team_memory`, y la vista previa dice lo contrario.**
- **Dónde:**
  - `internal/tools/claude/export_extras.go:47-48` y `internal/tools/codex/export.go:46` copian el registro tal cual (`.jsonl` o rollout);
  - `internal/app/hub_push_team.go:43` solo pide `team_memory` si se pasó `--with-memory`;
  - `internal/present/hub.go:104-105` afirma «No va la memoria del proyecto (…), ni tus instrucciones globales del agente»;
  - `internal/app/team_flow_test.go:109` solo comprueba que no hay **archivos** `claude/memory` ni `CLAUDE.md` en el paquete.
- **Qué pasa:** los agentes guardan ese contenido **dentro** del propio registro de la conversación. Se comprobó en los registros reales de este equipo, contando sin leer el contenido:
  - **Claude Code** (la versión instalada aquí): registros `"type":"attachment"` con `attachment.type:"instructions"`. Llevan el texto de `~/.claude/CLAUDE.md` (53 de los últimos 60 registros) y el `MEMORY.md` de la memoria automática del proyecto (6 de 7 en este proyecto). Además lleva `session_context.userEmail` (el email de la cuenta), `session-owner` y `credential_org` (`accountUuid` y `organizationUuid`), `gitStatus` y `api-request-blob` (cuerpos de la petición al modelo).
  - **Codex**: un `response_item` de rol `user` con «`# AGENTS.md instructions for <carpeta>`», que lleva el `AGENTS.md` del proyecto y el de `$CODEX_HOME` si existe (3 de 14 rollouts aquí). `session_meta` lleva además `creator_user_id`, `creator_account_id` y `git.repository_url`.
- **Ataque o fallo:** no hace falta atacante. Cada `push --team` entrega a todas las personas del grupo, para siempre, las instrucciones personales, la memoria privada del proyecto y el email. La confirmación de peligro `team_memory` existe para impedir eso, y aquí no salta. Lo que se ve en pantalla le dice al usuario que nada de eso sale. El consentimiento `team_share` habla de «los archivos que el agente leyó», pero el agente nunca lee estos: el agente los inyecta él solo.
- **Prueba:** demostrado. `TestPoCLeakEmbedded` está en la copia del scratchpad, fuera del repo. Añade un registro `attachment/instructions` como los de Claude Code y sube sin `--with-memory`, solo con `--accept team_new`. El `.jsonl` descifrado que recibe el grupo lleva `MEMORIA-PRIVADA-DEL-PROYECTO` e `INSTRUCCIONES-PERSONALES-GLOBALES`, y la vista previa impresa dice «No va la memoria del proyecto…».
- **Corrección:**
  - Al exportar hacia un grupo, aplicar una transformación del registro, del estilo `pathmap.JSONL`. Debe conservar cada línea, para no romper la cadena `uuid`/`parentUuid`, y sustituir el contenido por «[omitido al compartir con el grupo]» en:
    - Claude: `attachment` de tipo `instructions`, de memoria (`nested_memory` o equivalentes) y `session_context`; también `api-request-blob` y los `<system-reminder>` con «Contents of …CLAUDE.md / MEMORY.md» de versiones antiguas;
    - Codex: el mensaje «`# AGENTS.md instructions for`» o `<user_instructions>`, y `session_meta.instructions`.
  - Con `--with-memory` y `team_memory`, que viajen. Como estos formatos cambian, conviene una **lista blanca** de los tipos de registro que pueden ir a un grupo, con aviso cuando aparezca un tipo desconocido.
  - Que la vista previa diga lo que se omitió.
  - Ampliar `TestTeamFlow` con registros reales de las dos herramientas y buscar el texto, no solo los nombres de archivo.

## MEDIA

**M1. El remoto git con credenciales va en claro en el manifiesto del paquete a todo el grupo, y el detector de secretos no lo mira.**
- **Dónde:**
  - `internal/infra/sys/gitinfo.go:28` (`git remote get-url origin`, tal cual);
  - `internal/infra/bundle/translate.go:47` (pasa a `manifest.json`);
  - `internal/app/hub_push_team.go:104-112` (`scanChat` solo recorre `plan.Entries`; el manifiesto no es una entrada).
- **Ataque o fallo:** con un remoto como `https://x-access-token:ghp_…@github.com/org/repo.git`, que es habitual con tokens de GitLab o GitHub y en devcontainers, cada `push --team` entrega el token a todo el grupo. La vista previa dice `secrets: []`. El índice no tiene el problema, porque `NormalizeRemote` quita las credenciales, pero el paquete sí.
- **Prueba:** demostrado (`TestPoCLeakEmbedded`): `manifest.json` lleva `ghp_POCx…` y la vista previa cuenta 0 posibles secretos.
- **Corrección:**
  - quitar el `userinfo` del remoto antes de escribir el manifiesto (`url.Parse` y `u.User = nil`; con la sintaxis `usuario@host:ruta` no hay secreto);
  - que `ScanExport` pase también al detector los campos de texto del manifiesto (remoto, títulos y primer mensaje);
  - prueba de regresión.

**M2. Un miembro se salta `team_new` y saca al grupo una conversación privada de otro miembro (si conoce su id).**
- **Dónde:**
  - `internal/app/hub_push_team.go:52-63`: `newToTeam` solo cuenta las conversaciones `SyncLocalOnly`;
  - `internal/app/hub_sync.go:35-41`: un chat local sin base que también está en el índice con otros bytes queda `SyncDiverged`;
  - `internal/app/hub_push.go:130-136`: lo divergido se separa en una rama y se sube.
- **Ataque:**
  1. Mallory, miembro, conoce el id X de una conversación que Ana nunca compartió, por ejemplo porque Ana le pasó antes un `session export`, pegó un `claude --resume X` o compartió pantalla.
  2. Mallory sube al grupo un chat cualquiera con ese id.
  3. Ana hace `push --team` sin ids y con `-y`, que es lo que `team_new` debía impedir.
  4. X sale como `diverged`: no cuenta como nueva, así que no se pide `team_new`. Su conversación privada se copia a una rama y se sube al grupo.
  5. Además, sin ningún `pull` ni confirmación de instalar, en su id X queda la versión de Mallory.
- **Prueba:** demostrado (`TestPoCTeamNewBypass`): con solo `-y` y el consentimiento `team_share`, el paquete del grupo lleva `PRIVADO-DE-ANA` y el X local de Ana tiene el contenido de Mallory. Sin `-y`, la vista previa sí enseña la línea «Se separaron».
- **Corrección:**
  - en un grupo, contar como nueva toda conversación sin base en este espacio (`b == nil`), sea cual sea su estado;
  - mejor aún, no separar ni subir sola una conversación sin base que choca con un id que ya está en el índice: saltarla con un aviso («otra persona subió una conversación con el mismo id que una tuya») y no instalar nunca la versión ajena durante un `push`.

**M3. La reserva de «1 GiB libre» se salta con subidas en paralelo, y lo subido se queda para siempre: un miembro llena el disco del servidor entero.**
- **Dónde:**
  - `internal/infra/hub/hub.sh:289` y `:309-312`: `room()` mira `df` antes de escribir cada pieza, sin contar las demás subidas en marcha;
  - `hub.sh:314-322`: `move` pasa al almacén **todos** los objetos subidos, los nombre o no el índice;
  - `internal/app/hub_index.go:131-140`: los clientes solo borran los objetos que nombraba el índice anterior, así que los que nunca nombró ninguno no se borran nunca.
- **Ataque:**
  1. Un miembro abre N conexiones.
  2. En cada una manda primero la pieza `index.age` y la cabecera de un objeto de 4 GiB, así que todas pasan `room()` a la vez, y después manda los datos.
  3. Con una base cada una, todas confirman.
  4. El disco, que suele ser `/` o `/home` y lo comparte todo el servidor, se llena por debajo de la reserva, hasta 0.
  5. Con objetos que ningún índice nombra, el espacio no vuelve aunque se quite al miembro.

  §16 admite que el disco «solo se protege con una cuota del sistema», pero `server setup --team` ni la pone ni avisa de ella, y afirma que las subidas «tienen que dejar al menos 1 GiB libre».
- **Prueba:** demostrado con un `df` falso (`poc-disk/run.sh`; la lógica de `room()`, no un disco real). Con una reserva de 1 GiB y 10 MiB de margen:
  - en secuencia, la segunda subida de 8 MiB falla (código 15);
  - en paralelo, las dos confirman (código 0) y quedan 16 MiB en `objects/`: la reserva queda invadida en 6 MiB.
- **Corrección:**
  - hacer la comprobación y la reserva bajo un candado corto del almacén, sumando lo declarado por las subidas en curso (un archivo `tmp/<subida>/size`);
  - poner un tope del almacén (`max_bytes` en `hub.json`, que elija el administrador en `setup --team`) medido con `du`;
  - añadir una orden `hub objects` (nombre y fecha) para que `push` borre los objetos que el índice no nombra y tienen más de 1 h;
  - avisar en `setup --team` de que el almacén comparte disco con el resto del servidor y de cómo poner una cuota.

## BAJA

- **B1. Una cuenta que ya existía conserva accesos que `setup --team` no limpia.**
  - **Dónde:** `setup_team.sh:76-98` solo reescribe `~/.ssh/authorized_keys`, y `setup.sh:278` hace `usermod -s /bin/sh … || true`.
  - **Qué pasa:** OpenSSH, por defecto, lee también `~/.ssh/authorized_keys2`. Comprobado con `sshd -T` en OpenSSH 10.3p1, y es lo que queda en Debian y Ubuntu, que dejan `AuthorizedKeysFile` comentado. Una línea sin limitar en ese archivo da una shell como `copysse-<grupo>`, que puede reescribir la puerta.
  - **Quién puede dejarla:** solo alguien que ya tuvo shell con esa cuenta: una cuenta adoptada (`--adopt`), una creada antes en modo personal (`--user copysse-acme`, marcada con GECOS `copysse` y reparada sin `--adopt`, `setup.sh:159-169`) o una carpeta reutilizada. Lo mismo pasa con su `crontab`, sus unidades de systemd de usuario con linger (`setup.sh:320` no lo desactiva), sus procesos vivos (`pkill` solo con `--remove-member`) y su shell, si `usermod` falla: con bash, sshd hace que lea `~/.bashrc`.
  - **Configuración de sshd:** también rodean la puerta `AuthorizedKeysCommand`, `TrustedUserCAKeys` con principales o `PermitUserEnvironment` en el sshd del administrador.
  - **Prueba:** no demostrado.
  - **Corrección:**
    - en `setup_team.sh`, apartar `authorized_keys2`, o salir con 25 si existe;
    - como root, con una cuenta de grupo que ya existía: rechazar `--adopt` con `--team`, `loginctl disable-linger`, `crontab -r -u`, `pkill -u` en cada preparación y comprobar que la shell es `/bin/sh` (si no, error);
    - comprobar con `sshd -T -C user=copysse-<grupo>,host=x,addr=127.0.0.1` que `authorizedkeysfile` es solo `.ssh/authorized_keys` y avisar de lo demás.
- **B2. Huecos del detector de secretos y de la vista previa.**
  - **Corte antes de tapar:** el primer mensaje se recorta a 200 runas **antes** de taparlo (`claude/prompt.go:67-80`, `codex/rolloutlines.go:127`). Un token partido por el corte ya no casa y sale casi entero en el `title` de `--json` (`hub_push_team.go:81`; el texto lo recorta a 60). Demostrado (`TestPoCRedactAfterTrunc`): se ven `ghp_` y 28 de sus 36 caracteres, y los últimos 6 son una suma de control.
  - **Títulos sin tapar:** no se tapan los títulos de `Behind` en la vista previa del grupo (`hub_preview.go:69`) ni los del índice en `pull --list --team`.
  - **Lo que se mira no es lo que se sube:** el detector mira una lectura y la subida es otra (`hub_push_team.go:83` frente a `hub_objects.go:44`), así que lo que escriba el agente entretanto, con la sesión abierta, sale sin contar.
  - **Enlaces simbólicos:** una entrada de primer nivel que sea un enlace simbólico se sube (`bundle/write.go:70-80` la sigue) pero no se mira (`secretscan/scan.go:54-67`).
  - **Corrección:**
    - tapar sobre el texto completo, o tapar desde la pista (`sk-`, `ghp_`, `AKIA`…) hasta el final si el texto está recortado;
    - tapar todos los títulos en las vistas de un grupo;
    - contar sobre el paquete en claro que se va a cifrar, en `prepare`, y parar si sale más que en la vista previa;
    - tratar igual los enlaces en los dos sitios.
- **B3. Cambiar la llave de un miembro no corta sus sesiones vivas.**
  - **Dónde:** `setup.sh:286-296` solo corta con `rm`, y `setup_team.sh:84` y `:92-94` dan `removed=0` al añadir.
  - **Qué pasa:** si a alguien le roban el portátil y el administrador cambia su llave con `--member alice --member-key nueva.pub`, la conexión multiplexada de la llave vieja sigue viva.
  - **Mensaje:** además, `present/team.go:143` dice «se cortaron las sesiones abiertas» también cuando `Uncut`.
  - **Corrección:** cortar también cuando `add` sustituye la línea de esa etiqueta, y que el mensaje dependa de `Uncut`.
- **B4. Un miembro deja el grupo inservible sin forma de arreglarlo desde copysse.**
  - **Índice basura:** si confirma un `index.age` cualquiera, con su sha correcto, todos reciben el error de integridad (`app/hub.go:113-134`). Nadie puede volver a subir, porque `open` falla antes, y hay que arreglarlo a mano en el servidor.
  - **Herramienta no admitida:** un chat del índice con una herramienta válida pero que este equipo no admite (por ejemplo `opencode`) aborta todo el `pull` de su proyecto (`hub_pull.go:173`), y un grupo roto hace fallar todo `team ls`.
  - **Diseño:** §16 admite que se pueda reescribir o vaciar el índice, pero no que no haya forma de recuperarlo.
  - **Corrección:**
    - `team repair`, con una confirmación de peligro, que confirme un índice nuevo encima de un HEAD ilegible sin bajar `MaxRev`;
    - en `pull`, saltar los chats de herramientas no admitidas con un aviso;
    - errores por grupo en `team ls`.
- **B5. El autor declarado decide si un chat es «ajeno».**
  - **Dónde:** `hub_pull_team.go:31-34` y `byAuthor` (`hub_pull.go:245`).
  - **Qué pasa:** un miembro con la llave del grupo puede poner como `by` el nombre y el equipo de la víctima. Entonces el `pull` de la víctima trata el chat fabricado como propio: le da la orden de reanudar, no la de rama, y le muestra «de <ella misma>». `--from` tampoco autentica. §4.1 dice que el autor es declarado, pero la salida lo presenta como un hecho.
  - **Corrección:**
    - decidir «propio» por lo que sabe este equipo: la última versión la subió este equipo según su estado, con su `rev` y su sha;
    - añadir «(declarado)» junto al autor;
    - documentar que `--from` no es autenticación.

## Informativas

- **I1. Seguir el chat de otra persona es ejecutar tu agente con lo que esa persona escribió.** El historial puede ser falso, y lleva sus instrucciones: `attachment/instructions` en Claude, y `session_meta.base_instructions`, el prompt de sistema completo, en Codex. Si Codex lo reutiliza al hacer `fork`, un rollout fabricado cambia el comportamiento del agente. Avisar en el `pull` de un chat ajeno y valorar neutralizar `base_instructions` y las instrucciones ajenas al importar.
- **I2.** `server add --team` (`app/servers.go:77-102`) no comprueba que el destino sea `copysse-<grupo>@…`, ni que la sonda diga `gate=1` (`hub.sh:142` lo imprime y nadie lo mira). Hoy registrar el usuario personal como grupo falla de forma segura porque no existe la orden `hub`, pero eso depende de que no haya un binario `hub` en su PATH, como la CLI hub de GitHub. Exigir las dos cosas.
- **I3.** `probe` por la puerta ejecuta `sudo -n -l` como el usuario del grupo (`hub.sh:150` y `:161-166`), lo que puede dejar entradas «NOT in sudoers» en el registro de root, y un miembro puede repetirlo a voluntad. En modo puerta sobra, porque lo comprueba root al preparar.
- **I4.** agy al grupo: el chat es una base SQLite binaria donde el detector de texto apenas sirve, y subirla solo da un aviso (`-t agy`), no una confirmación de peligro. Al bajarla, agy abre una base que fabricó otra persona.
- **I5.** `gate.sh:31` no rechaza `.ssh` ni `.copysse-gate` como almacén, mientras que `setup.sh:85` sí. Hoy no tiene efecto, porque `hub.sh` nunca escribe esos nombres, pero conviene la misma lista en los tres sitios.
- **I6.** §14 dice que root lee «como mucho 64 bytes» del script del usuario, y `setup.sh` usa `USER_OUTPUT=128`.
- **I7.** El consentimiento es una vez por grupo. Quien entra después lee todo lo anterior, y la vista previa de `push` no enseña quiénes son hoy los miembros: convendría mostrarlo.

## Comparación con el diseño (hecha después de la revisión del código)

- **§14, diseño de grupos:** proponía `command="sh -c '<hub.sh>' hub \"$SSH_ORIGINAL_COMMAND\""`. La implementación es mejor: una puerta instalada que no evalúa nada, `env -i` y la revalidación en `hub.sh`.
- **§4.1:** admitía un usuario compartido; la implementación lo impide (§16, decisión 1). Correcto.
- **§4.3:** «nunca `CLAUDE.md` ni `AGENTS.md` de usuario» y «la memoria solo con `--with-memory`» no se cumplen para el contenido (A1). La vista previa por chat sí está hecha, con el título y el primer mensaje tapados (B2 tiene los huecos).
- **§16:**
  - «tienen que dejar al menos 1 GiB libre» no se cumple con subidas en paralelo (M3);
  - «cualquier otra línea se quita» solo vale para `authorized_keys` (B1);
  - «quitar un miembro corta sus sesiones» vale para `--remove-member`, no para cambiarle la llave (B3);
  - lo que §16 admite (reescribir o vaciar el índice, que quien sale conserve la frase, la cuota del sistema, el autor declarado) está bien descrito, salvo que dejar el grupo inservible no tiene arreglo (B4) y que la salida presenta el autor como autenticado (B5).

## Fallos de la fase 1 en los caminos nuevos

- **A1 (TOCTOU de root):** no se repite. En `setup team` root solo hace `useradd`, `usermod`, `gpasswd` y `pkill`, lee sin seguir enlaces (`find -maxdepth 0`, `[ -L ]`) y deja la puerta y `authorized_keys` al propio usuario. `pkill -KILL -u` usa el nombre ya validado (`copysse-<grupo>`) y mata también el `sshd` sin privilegios de cada conexión. La prueba sshit con ControlMaster lo confirma.
- **M1 (reparar cuentas ajenas):** el camino de grupo reutiliza `classify`. Lo nuevo es que una cuenta que ya existía conserva accesos fuera de `authorized_keys` (B1).
- **M2 (reenvíos):** en el servidor, `restrict` los quita todos; en el cliente sigue el endurecimiento de la fase 1, y `ControlPath` lleva `%C`, que incluye el usuario remoto, así que el grupo y el usuario personal nunca comparten conexión maestra.
- **B1 (tamaños):** las piezas tienen tope por nombre y como mucho 10 000 por subida; la descarga sigue exigiendo el tamaño del índice. Queda M3.
- **B4 (rutas al bajar):** en un grupo se aplican las mismas validaciones de la subcarpeta, y el destino que decide el paquete sigue pidiendo `dest_cwd`, de peligro. En `pull` nunca se instalan la memoria ni los checkpoints.
- **B6 y R10 (carpeta del almacén):** cubiertas en `setup.sh`, con la reserva I5.
- **R1 y R5 (límites del script del usuario, dos preparaciones a la vez):** se reutilizan con `setup_team.sh`: tope de salida y de tiempo, código por archivo, candado y temporal con `$$`.
- **Salida sin secretos:** la del detector se cumple, salvo los recortes de B2.

## Pruebas de concepto

Se hicieron en una copia del commit (`git archive a84cbc8`) en el scratchpad de la auditoría, sin tocar el repositorio:
- `internal/app/poc_audit_test.go`, con `TestPoCLeakEmbedded` (A1 y M1) y `TestPoCTeamNewBypass` (M2). Usan los dobles de `team_flow_test.go`. Se ejecutan con `go test -run TestPoC ./internal/app/`.
- `internal/infra/secretscan/poc_audit_test.go`, con `TestPoCRedactAfterTrunc` (B2).
- `poc-disk/run.sh` (M3): `hub.sh` en modo puerta, con un `df` falso que descuenta lo que ocupa la carpeta.
- Comprobación de `sshd -T` en la imagen de sshit (B1): `authorizedkeysfile .ssh/authorized_keys .ssh/authorized_keys2`.
- Recuento, sin leer contenido, de los tipos de registro de Claude Code y Codex en este equipo (A1).

No se ejecutaron `make test-full` ni `-race`. Las tres primeras sirven de pruebas de regresión una vez invertidas.

## Bien hecho (no tocar)

- **La puerta (`gate.sh`):**
  - lista blanca de bytes `[a-z0-9 ._-]` con `LC_ALL=C` y sin rangos;
  - `set -f`, sin `eval`, y partición solo por espacios;
  - número y forma de cada argumento por orden, y el espacio igual al grupo;
  - `hub.sh` propio (archivo normal, no enlace) con `env -i`, `HOME` y `PATH` fijos;
  - nunca `purge`, `take`, `untake` ni `tar`.

  Resistió todo lo probado: inyección, pty, `-W`, `-N -R`, sftp, scp, rsync y git.
- **`hub.sh` en modo puerta:**
  - revalida todo (`COPYSSE_GATE`);
  - las piezas tienen una cabecera fija leída con `head -c`, nombres cerrados (`index.age`, `drop`, `objects/<sha256>.age`), archivos nuevos en una carpeta nueva, tope por nombre y por número, y ningún enlace posible;
  - `drop` y `move` validan cada nombre.
- **Preparación:**
  - root no escribe dentro de la carpeta y comprueba sin seguir enlaces;
  - `setup_team.sh` deja en `authorized_keys` solo las líneas de la puerta, quita la misma llave con otro nombre y escribe con temporal y `mv`;
  - la puerta y `hub.sh` quedan en 0600, en una carpeta 0700;
  - el comentario de la llave se cambia por `copysse`;
  - quitar un miembro corta sus conexiones vivas.
- **Cuentas nunca a un grupo, en cuatro capas:**
  - CLI y app (`checkAccountRequest`, `resolveFor` y `wrongKind`);
  - `Commit` rechaza entregas hacia un servidor de grupo;
  - la puerta rechaza `take` y `untake`;
  - las piezas rechazan `credenciales/`.

  Además, el usuario de un grupo registrado como personal no pasa la puerta.
- **Separación de servidores:** `resolveFor` separa el servidor personal de los de grupo, y `server rm --purge` de un grupo se rechaza.
- **Consentimientos:** `team_share`, `team_new` y `team_memory` son de peligro (solo con `--accept`), y el consentimiento se guarda en el estado local y `push` lo exige.
- **Detector de secretos:** `secretscan` nunca devuelve ni registra el valor; los errores solo llevan rutas, y `--json` solo `kind` y `count`.
- **Orden de rama:** cada argumento va citado (`QuoteSh` y `QuotePS`) y los ids están validados como UUID en el índice y en el manifiesto, así que no se puede inyectar nada en la orden que el usuario copia.
- **Índice:** el índice autenticado (MAC, `rev` y espacio) y `MaxRev` siguen valiendo en los grupos.
- **Cliente:** `teamCallArgv` valida en el cliente los mismos caracteres que la puerta.

## Correcciones (2026-11-26)

Todo en el commit `73af337`. `make test-full` (con `-race` y `test-ssh`), `make lint-strict` (0 violaciones) y, en `desktop/frontend`, `npm test`, `typecheck` y `lint`, en verde. Las pruebas de concepto de la auditoría están en el repo, invertidas: pasan porque el ataque falla.

| Hallazgo | Estado | Corrección | Prueba |
|---|---|---|---|
| A1 | Cerrado | Puerto `app.ShareScrubber` (`ports_share.go`), implementado en `tools/claude/share.go` y `tools/codex/share.go`: una lista blanca de tipos de registro y de adjunto. El contenido de lo demás se cambia por «[omitido al compartir con el grupo]» sin quitar la línea, así que la cadena `uuid`/`parentUuid` sigue entera. Claude: se tapan `instructions`, `nested_memory`, los `<system-reminder>` antiguos con CLAUDE.md o MEMORY.md y el contexto que añade la herramienta (`session_context`, `prompt_snapshot`, `api-request-blob`…). Se quitan `userEmail`, `accountUuid` y `organizationUuid`. Codex: se tapan el AGENTS.md y los mensajes `developer` de la persona; de `session_meta` se quitan `base_instructions`, `creator_*` y las credenciales del remoto. El filtro va en `ExportEntry.Filter`, lo aplican igual el escritor del paquete y el detector, en cada subida a un grupo (también la de un chat que ya estaba). Con `--with-memory` y `team_memory`, las instrucciones y la memoria viajan. La vista previa (CLI y app) dice por chat qué se tapó. | `TestAuditLeakEmbedded` (descifra el paquete: ni CLAUDE.md, ni MEMORY.md, ni el email, ni la organización, ni el token; cadena intacta); `TestShareFilter` (Claude y Codex); `TestPushPreviewScrub`; Vitest de `HubChatsTeam` |
| M1 | Cerrado | `text.StripRemoteCredentials` en `sys.Git` y en `Sessions.manifest`: ningún manifiesto, tampoco el personal, lleva usuario, contraseña o token. `ScanExport` y `ScanBundle` pasan al detector el texto del manifiesto (remoto, carpetas, títulos y primeros mensajes). | `TestAuditLeakEmbedded`, `TestStripRemoteCredentials` |
| M2 | Cerrado | `newToTeam`: en un grupo cuenta como nueva toda conversación sin base aquí, aunque su id ya esté en el índice, y pide `team_new`. `clashWarnings` avisa: «ya hay una conversación con este id que no subiste tú». | `TestAuditTeamNewBypass` (sin `team_new` no sale nada y la X de B no cambia); `TestPushAsksTeamNew` |
| M3 | Cerrado | `hub.sh`: reserva bajo `reserve.lock`, sumando lo que declaran las subidas en curso (código 19). Tope del almacén con `setup --team --max-store` (10 GiB por defecto; código 20). `hub objects` y `push` borran los huérfanos de más de 1 h. `setup --team` avisa de la cuota y de cómo ponerla. | `TestDiskReserveParallel` (la PoC del `df` falso), `TestStoreCap`, `TestTeamPushDropsOrphans`, sshit `testTeamStoreCap` |
| B1 | Cerrado | `setup_team.sh` aparta `authorized_keys2`. `--adopt` no va con `--team`. En cada preparación: `disable-linger`, `crontab -r` y `pkill -u`, la shell tiene que ser `/bin/sh` (código 37) y `sshd -T` avisa de otros `AuthorizedKeysFile`, `AuthorizedKeysCommand`, CA o `PermitUserEnvironment`. | `TestTeamUserCleanup`, `TestSetupTeamStoreAndCleanup`, sshit `testTeamKeys2` (el sshd de la imagen no lee `authorized_keys2`: solo se comprueba que se aparta) |
| B2 | Cerrado | `Redact` también tapa un posible secreto cortado al final del texto. En un grupo se tapan todos los títulos: `Behind`, `pull`, `pull --list` y los resultados. `exportChat` cuenta los posibles secretos del paquete en claro antes de cifrarlo y no sube si hay más que en la vista previa. El detector sigue un enlace de primer nivel igual que el escritor. | `TestRedactAfterTrunc` (la PoC invertida); `TestTeamFlow` |
| B3 | Cerrado | Cambiar la llave de un miembro (`replaced=1`) también corta sus sesiones. El mensaje depende de `Uncut`. | `TestTeamSetupCutMessage`, sshit `testTeamKeyChange` |
| B4 | Cerrado | `team repair EQUIPO --accept team_repair` (de peligro) confirma un índice vacío encima de uno ilegible, sin bajar `MaxRev`. `pull` se salta, con aviso, los chats de herramientas que este equipo no admite. `team ls` da un error por grupo (`error`), no uno general. | `TestTeamRepair`, `TestTeamListPartial` |
| B5 | Cerrado | «Propio» lo decide el estado de este equipo (`SyncBase.Mine` y la misma revisión), no el autor del índice. La salida dice «(declarado)». La ayuda dice que `--from` no autentica. | `TestContinueHints` |
| I1 | Hecho | `pull` de un grupo avisa (`foreign_chat`) de que una conversación ajena trae lo que escribió otra persona y sus instrucciones. Al subir, Codex ya no lleva `base_instructions`. No se neutraliza al importar: todo el historial lo escribe quien sube, y quitarlo exigiría transformar en la importación de cada herramienta. | `TestTeamFlow` (`testForeignPull`) |
| I2 | Hecho | `server add --team` exige `copysse-<grupo>@…` y que la sonda diga `gate=1`. | `TestAddTeamChecks` |
| I3 | Hecho | Por la puerta, `probe` no ejecuta sudo ni doas. | `TestObjectsAndProbeGate` |
| I4 | Hecho | Subir a un grupo una conversación que copysse no sabe revisar (agy) pide la confirmación de peligro `experimental`, y la vista previa dice que viaja tal cual. | `pushAsks` |
| I5 | Hecho | La misma lista de nombres prohibidos para el almacén (`.ssh` y `.copysse-gate`) en `setup.sh`, `setup_team.sh`, `gate.sh` y `hub.sh`. | `TestGateStoreNames` |
| I6 | Hecho | `USER_OUTPUT` sigue en 128 porque la salida del grupo no cabe en 64. `--list-members` tiene su propio tope de 16 KiB. Falta corregir §14 de `SERVIDOR.md`. | — |
| I7 | Hecho | La vista previa de `push` al grupo dice quiénes son hoy los miembros y que quien entre después también lo leerá. | `TestTeamPushPreview`, `TestPushPreviewScrub` |

**`accountUuid`.** Se quita, no se sustituye por uno neutro. El binario de Claude Code 2.1.332 trata un `session-owner` sin `accountUuid` como «sin dueño» y reanuda con el dueño actual (`restoredWithNoOwner`): es el estado de las sesiones anteriores a ese registro. Un uuid falso sería un dueño ajeno con el que se podría comparar. Esto no se ha probado sin conexión con `claude --resume`. La prueba E7 del VPS tiene que confirmar que se reanuda un chat filtrado: sin `session-owner` ni adjuntos de contexto y con los tipos de registro desconocidos tapados. Lo mismo vale para Codex sin `base_instructions` ni `creator_*` (E8).

**Límites.** Las versiones de un chat que ya se subieron sin filtrar siguen en el índice hasta que las desplazan las nuevas (`KeepChatRevs` = 5). El campo `Mine` solo existe en lo que se sube a partir de ahora: un chat propio subido antes se ve como ajeno y recibe la orden de rama.
