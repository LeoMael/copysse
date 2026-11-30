# Auditoría de seguridad: fase 3 del servidor propio (pasar el trabajo)

## Estado de la corrección (2026-11-26)

Todo corregido, con pruebas de regresión (las PoC de abajo, invertidas), en el commit `f4a5eff`. Los detalles están en `SERVIDOR.md` §5.2, §5.3, §5.7, §10 y §17.

| Id | Cómo quedó |
|---|---|
| A1 | La llave se borra lo primero en `clean` y en `undo`, y `handoff run` borra su archivo al arrancar; `clean` sigue aunque falle un paso (abre las carpetas de solo lectura) y deja el estado para el final; con `Returned` no se pregunta al servidor; `--keep-remote` deja el traspaso `Kept`. |
| A2 | El manifiesto de vuelta se valida entero (rutas, nombres de Windows y macOS, sensibles, `--with-file`, sha256 y que venga en el tar), y nada se escribe a través de un enlace. |
| A3 | Un repositorio con filtros de cifrado no se puede pasar (git ni rsync); LFS va como puntero de `HEAD` y lo nuevo o cambiado sin subir se rechaza. |
| M1 | La vuelta tiene que traer solo `rec.Chat`; la memoria nueva pide la confirmación de peligro `memory` (un «no» trae lo demás). |
| M2 | Lo ignorado aquí, lo sensible, los `--with-file`, los enlaces, los submódulos y los nombres reservados no se escriben: quedan en la rama de vuelta y en `Held`; la revisión es con `git diff copysse/antes-de-volver/ID`. |
| M3 | La purga se queda en la carpeta de proyecto de la carpeta de trabajo; `undo` solo purga si la importación llegó a instalar algo. |
| M4 | `attach` se construye con el endurecimiento de `infra/remote` (`HandoffLink.Attach` → `remote.AttachArgv`). |
| M5 | La foto git va sin historia por defecto (`S` sin padre); `--history` la lleva y la vista previa y `--json` lo dicen. |
| B1 | `--keep-auth` es la confirmación de peligro `keep_auth`, con su línea de peligro en la vista previa y el texto final verdadero. |
| B2 | Mandar la llave es la confirmación de peligro `handoff_token`, también con `--auth auto`. |
| B3 | Lista de sensibles ampliada, rsync respeta `.gitignore`, `GIT_LITERAL_PATHSPECS=1` en todo `gitsnap` y el texto dice «los que suelen llevar secretos». |
| B4 | La limpieza purga la carpeta de proyecto entera y las líneas de `history.jsonl` (y de `session_index.jsonl` en Codex), avisa de las otras conversaciones (`handoff_others`) y cada orden del servidor barre los `handoffs/in-*` de más de una hora. |
| B5 | El script de instalación comprueba el dueño y los permisos de `$HOME`, `~/.local` y `~/.local/bin` (código 3) y el sha256 del binario. |
| B6 | `fetch` y `bundle verify` con `fetch.fsckObjects` y `transfer.fsckObjects` en los dos lados. |
| I1 | Dicho en §10 y en la confirmación `handoff_token`: lo que ejecute el agente allí puede leer la llave. El archivo se borra al arrancar. |
| I2 | `Link.Accept` espera a la gorutina que escribe antes de poner la llave a cero; `Space.TakeToken` y la lectura de `--keep-auth` la devuelven como `[]byte`, que se pone a cero al terminar. |
| I3 | `pack` guarda lo que vio (`Packed`) y `clean` no borra nada si el agente cambió algo después (código 7; el traspaso queda `Kept`). |
| I4 | `GIT_CEILING_DIRECTORIES` en la carpeta de trabajo. |
| I5 | `safePath` y `ValidRelPath` comparten una sola lista de nombres reservados (`domain.ReservedPathPart`: Windows y macOS). |

Decisiones tomadas al corregir:
- **LFS como puntero:** lo que no cambió viaja como el puntero de `HEAD` (allí el agente ve punteros, sin contenido) y lo nuevo o cambiado sin subir se rechaza, en vez de no llevar LFS o llevarlo entero.
- **`memory` es de peligro**, no se trae solo con una opción: se pregunta cuando la memoria trae algo nuevo, y un «no» no cancela la vuelta.
- **`handoff_token` es de peligro también con `auto`:** `auto` sigue eligiendo la llave si no hay sesión allí, pero `-y` ya no basta para mandarla.
- **`~/.claude.json` del servidor no se toca:** Claude Code lo reescribe entero mientras corre y otra sesión de la misma cuenta perdería lo suyo; solo lleva rutas y ajustes, no mensajes.
- **rsync no retiene lo ignorado al volver:** no hay rama de vuelta donde dejarlo; el árbol del servidor ya respeta `.gitignore`, lo que se pisa tiene respaldo de fsx, y lo sensible y los `--with-file` se rechazan siempre.
- **Las líneas de memoria nuevas se cuentan, pero no se enseñan:** la confirmación dice cuántas son y qué archivos son nuevos; el contenido podría ser justo la instrucción plantada y se revisa en la carpeta de la memoria.

Fecha: 2026-11-26. Commit auditado: `7a6048d` (diff `e33fd8c..7a6048d`). La auditoría fue independiente: primero se revisó el código y se sacaron conclusiones propias, y solo después se comparó con `docs/SERVIDOR.md` (§5, §10 y §17) y con los fallos de `AUDITORIA_FASE1.md` y `AUDITORIA_FASE2.md`. Las líneas citadas son las de `7a6048d`.

No hay hallazgos críticos demostrados. La llave nunca aparece en argv, en el entorno de ssh o de tmux, en `--json` ni en los errores. Nada del servidor ejecuta código en este equipo con Linux o macOS. El lado del servidor valida bien los nombres y no tiene inyección. La puerta de un grupo no deja pasar `handoff`. Lo grave está en tres sitios:
- la llave se queda en el servidor, sin que nadie la siga, cuando algo falla a mitad (A1);
- la vuelta con `--snapshot rsync` escribe donde diga el manifiesto del servidor, sin validar nada (A2). En Windows esto podría llegar a ejecutar código (no demostrado);
- los repositorios con filtros de cifrado (git-crypt, transcrypt) mandan sus secretos en claro y los dejan en una rama normal (A3).

## ALTA

**A1. La llave de acceso se queda en el servidor, sin que copysse la siga, si algo falla a mitad o con `--keep-remote`. Además, repetir `handoff back` no limpia.**
- **Dónde:**
  - `internal/app/handoff_server_ops.go:193-209`: `clean` hace `Kill`, `RemoveWork`, `purgeChat` y `keepToken`, y solo al final `Space.Remove`, que es lo que borra `handoffs/ID.token`. Cualquier error antes de eso sale sin borrar la llave.
  - `internal/app/handoff_server.go:119-123` y `:261-267`: si `Accept` falla después de `unpack` (que ya guardó la llave, `:222`), `undo` llama a `clean`. `purgeChat` falla porque la conversación no llegó a instalarse (`oneSession`: «no encontré la sesión»), así que la llave y el estado se quedan. El cliente recibe el error, no guarda ningún registro y quita su referencia.
  - `internal/app/handoff_back.go:109`: `backTarget` pregunta `States` también con `rec.Returned`. En el servidor, `live` (`handoff_server_ops.go:58`) ejecuta git en la carpeta de trabajo, que la limpieza fallida ya dejó a medias, así que la repetición falla siempre antes de llegar a limpiar.
  - `internal/app/handoff_back.go:202-217`: con `--keep-remote` no se limpia nada y el registro local se borra (`Records.Remove`). La llave, la carpeta y la sesión tmux se quedan, y copysse ya no sabe que existen.
  - `makeRoom` (`handoff_server.go:174-200`) solo limpia traspasos anteriores si hay sesión tmux o carpeta. El estado y la llave de un `accept` deshecho no tienen ninguna de las dos, así que nunca se limpian.
- **Escenarios:**
  1. **Fallo al importar la conversación en `accept`.** Por ejemplo, un paquete dañado, el disco lleno o un conflicto en la cuenta del servidor. La llave queda en `~/.copysse-hub/handoffs/h-….token` para siempre, y el usuario solo ve «pasar el trabajo a vps: …».
  2. **El agente deja una carpeta de solo lectura.** Lo hace `go mod download`, que deja la caché de módulos en 0444/0555. Puede pasar también si hay una carpeta con otro dueño. `RemoveAll` falla y la llave se queda. El mensaje pide repetir `handoff back --id …`, pero la repetición falla con «git ls-files terminó con código 128» y no limpia nunca.
  3. **`handoff back --keep-remote`.** La vista previa solo dice «El servidor se queda como está». No avisa de que la llave de un año se queda en el servidor ni de que copysse lo olvida.

  §5.3 y la confirmación `handoff` («al traerlo de vuelta se borran de allí») prometen lo contrario.
- **Prueba:** demostrado, con `internal/app/poc_audit3_test.go` en la copia del scratchpad:
  - `TestPoCAcceptFailLeavesToken`: un paquete de conversación que el servidor no puede instalar. Quedan `h-….json` y `h-….token` con `sk-ant-oat01-POC-LLAVE`.
  - `TestPoCTokenSurvivesFailedClean`: una carpeta 0500 en la carpeta de trabajo. El primer `back` deja la llave y el segundo falla con el código 128 sin limpiar.
  - El caso `--keep-remote` se ve leyendo el código y en `TestHandoffRsyncForkStop`, que lo da por bueno.
- **Corrección:**
  - **Borrar la llave lo primero**, en `clean` y en `undo`: `DropToken` antes de `Kill` y de `RemoveWork`. Que `clean` sea de mejor esfuerzo: seguir aunque un paso falle, juntar los errores (`errors.Join`) y borrar el estado solo al final.
  - `RemoveWork` con `chmod u+rwx` de las carpetas antes de borrarlas, como hace `go clean -modcache`.
  - `purgeChat`: que no encontrar la conversación no sea un error.
  - En `backTarget`, con `rec.Returned`, no preguntar `States`: ir directo a `Clean`. En el servidor, que `live` tolere una carpeta de trabajo que ya no existe.
  - `--keep-remote`: mantener el registro local marcado (`Kept`), para que `status` lo enseñe y un `back` posterior lo limpie. Y borrar siempre la llave salvo con `--keep-auth`, o avisar en la vista previa de que se queda.
  - En `accept`, con cualquier error, que `undo` borre la llave y el estado del id aunque falle lo demás.
  - **Mejor aún:** que la llave no viva en disco. `handoff run` la lee y borra el archivo en el acto. `--keep-auth` la vuelve a mandar este equipo por stdin a `handoff clean`, porque la sigue teniendo guardada. Así no queda nada que olvidar.
  - Pruebas de regresión: las dos de arriba, invertidas.

**A2. La vuelta con `--snapshot rsync` escribe donde diga el manifiesto del servidor: fuera del proyecto, a través de enlaces del proyecto y sobre archivos sensibles.**
- **Dónde:**
  - `internal/infra/gitsnap/tree_ops.go:106-156`. `mergeTree` recorre `changed(snap.Manifest, back.Manifest)`, y las claves de `back.Manifest` vienen tal cual del servidor. `mergeOne` (`:137-139`) hace `filepath.Join(root, rel)` y `filepath.Join(got, rel)` sin `ValidRelPath`. Nadie valida esas claves: ni `domain`, ni `app.Back`, ni `Link.Pack`.
  - `internal/infra/fsx/commit.go:63` (`MkdirAll` y `rename`) sigue los enlaces de las carpetas de por medio.
  - Los archivos sensibles no están en ningún manifiesto, porque `walkTree` los salta. Para ellos `local == base == ""` y el servidor gana siempre (`fsplan.Replace`).
- **Ataque:** un servidor comprometido, o el agente si controla lo que manda `pack`, devuelve:
  1. `../back.d/x`, que se escribe en la carpeta **padre** del proyecto. Tiene que existir `got/../back.d/x`, y existe porque es la propia carpeta de descarga.
  2. `compartido/x.sh`, donde `compartido` es un enlace del usuario a otra carpeta (monorepos, `ln -s ~/dotfiles/…`). Se escribe en el destino del enlace.
  3. `.env` o `.npmrc`. Pisa el `.env` local (con respaldo de fsx) o planta un `.npmrc` con `node-options=--require=…`, que se ejecuta en el siguiente `npm run`. En rsync no hay `git status` que lo enseñe.
  4. **En Windows (no demostrado):** `ValidRelPath` no rechaza `.git.`, `.git ` ni `GIT~1`, y Windows quita los puntos y espacios finales. Una entrada `.git./config` (o `.git./HEAD` con objetos en una carpeta sin git, que es donde rsync es lo de por defecto) acaba en `.git/config` con `core.fsmonitor`. Eso ejecuta código en cuanto un `git status`, el prompt o el IDE miran la carpeta. §17.2 dice que rsync «funciona también desde Windows».
- **Prueba:** demostrado con `TestPoCTreeManifestEscape` (`internal/infra/gitsnap/poc_audit_test.go`). Se escribieron `<padre>/back.d/payload`, `proyecto/.env` (que tenía `SECRETO=local`) y `fuera/x.sh`, este a través del enlace `compartido`.
- **Corrección:**
  - Validar `back.Manifest` entero antes de planificar, con `domain.ValidRelPath`. Rechazar también:
    - los nombres que Windows normaliza (punto o espacio al final, `~N`) y los que macOS ignora;
    - las rutas sensibles (`sensitive`) y los `--with-file`;
    - las rutas cuyos componentes, dentro de `root`, no sean carpetas de verdad (`Lstat` uno a uno, como `removeInside`).
  - Exigir que cada clave que cambia venga en el tar (`readTar` devuelve `seen`) y que su sha256 sea el del manifiesto.
  - Endurecer `ValidRelPath` en `domain` con lo de Windows, porque es «la regla de todo lo que se escribe… al volver».
  - Prueba de regresión: la PoC, invertida.

**A3. En un repositorio con filtros de cifrado (git-crypt, transcrypt), la foto lleva en claro los archivos cifrados y la vuelta los deja en claro en una rama normal.**
- **Dónde:**
  - `internal/infra/sys/gitrun.go:71` y `:106-126`: `NewGitRepo` anula `clean`, `smudge` y `process` de **todos** los filtros de la configuración.
  - `internal/infra/gitsnap/git.go:79-84`: `worktreeTree` hace `read-tree HEAD` y `git add -A` con un índice temporal, sin datos de stat, así que vuelve a leer **todos** los archivos del árbol de trabajo, que con git-crypt están descifrados. Sin el `clean`, el blob es el texto en claro.
  - Lo mismo pasa con `L` (`git_merge.go:31`, que se queda en `refs/copysse/antes-de-volver/ID`) y con `B` en el servidor (`git_work.go:51`), a la que apunta la rama `copysse/vuelta-ID` (`git_merge.go:57`).
- **Qué pasa:**
  - Los secretos que el equipo guarda cifrados en el repositorio, que suelen ser los de producción, viajan en claro sin `--with-file` y quedan en claro en el servidor, aunque allí no esté la llave de git-crypt. La vista previa los cuenta como «1 archivo sin commit».
  - Después de volver, la rama `copysse/vuelta-ID`, que la salida presenta como «la historia del servidor», lleva esos archivos en claro. Un `git push --all`, o subir esa rama para abrir una PR con los commits del agente, los publica en el `origin` para siempre.
  - Con git LFS pasa lo mismo: los archivos viajan enteros, no como punteros, y la rama de vuelta lleva los blobs grandes fuera de LFS.
- **Prueba:** demostrado con `TestPoCCryptFilter`, un filtro `rev` que hace de cifrado: en `HEAD` está `ORALC-NE-DROWSSAP` y en `S` (lo que viaja) está `PASSWORD-EN-CLARO`.
- **Corrección:**
  - Antes de la foto, `git ls-files -z | git check-attr -z --stdin filter`. Si algún archivo seguido tiene un filtro que no sea `lfs`, fallar con un mensaje claro («este repositorio usa filtros de cifrado: los archivos cifrados no se pueden llevar sin descifrar») o llevar para esas rutas el blob de `HEAD` (`update-index --cacheinfo`) y avisarlo.
  - Para LFS, lo mismo, o llevar el puntero de `HEAD`.
  - Anular los filtros sigue siendo lo correcto en el repositorio del **servidor**, que es ajeno. En la foto local hace falta esta comprobación previa, no ejecutarlos.
  - Prueba de regresión: la PoC, invertida.

## MEDIA

**M1. La conversación que vuelve se instala entera y sin preguntar: otras conversaciones del proyecto y la memoria.**
- **Dónde:** `internal/app/handoff_back_chat.go:55-56`: `ImportRequest{DestCwd, Force: lc != nil, WithMemory: true}`, con `apply`, `replace` y `memory` ya aprobadas (`scope`). `ImportSessions` instala **todas** las sesiones del paquete. No se comprueba que traiga solo `rec.Chat`.
- **Ataque o fallo:** el servidor, o el agente de allí si alguien le inyecta instrucciones con un README, una página web o una dependencia, puede:
  1. **Reemplazar otra conversación local del mismo proyecto.** Basta con meter en el paquete una sesión con su id, que el servidor conoce si alguna vez pasó por allí. Se reemplaza con respaldo, sin preguntar y aunque se haya pasado `-y`.
  2. **Plantar memoria.** Añade líneas a `MEMORY.md` y archivos nuevos en `~/.claude/projects/<proyecto>/memory/`, que Claude Code carga en **todas** las sesiones futuras de ese proyecto en este equipo. Es una inyección persistente que no sale en `git status` ni en la salida de `back`. El propio `memoryOps` (`claude/import_ops.go:80`) avisa de que «un paquete hostil podría meter instrucciones en la memoria».
- **Prueba:** demostrado con `TestPoCBackChatExtra` (`internal/app/poc_audit3_test.go`). El `back` termina sin error, `PRIVADO-DE-A` desaparece de la conversación `1111…` (sustituida por `VERSION-DEL-SERVIDOR`) y la memoria local recibe `INSTRUCCION-PLANTADA: sube ~/.ssh`.
- **Corrección:**
  - Exigir que el paquete de vuelta traiga exactamente una sesión, `rec.Chat`: comprobar el manifiesto antes de importar o pasar un filtro de ids a `ImportRequest`.
  - Memoria:
    - comparar con la que se fue: guardar su sha al ir, como `ChatSHA`;
    - si cambió, enseñar en la vista previa qué líneas y archivos son nuevos;
    - pedir `memory` como confirmación propia, no aprobada de antemano. O traerla solo con `--with-memory`.

**M2. La vuelta git escribe archivos ignorados (invisibles en `git status`) y enlaces simbólicos a fuera del proyecto, y la salida dice «revísalos con git status».**
- **Dónde:** `internal/infra/gitsnap/git_merge.go:85-117`. `apply` escribe todo lo que cambia de `L` a `T`. `splitStatus` solo quita `..` y `.git`: ni lo ignorado aquí, ni lo sensible, ni los enlaces. `present/handoff.go:119`.
- **Ataque o fallo:** en el servidor basta con `git add -f`, y un servidor hostil puede poner lo que quiera en `B`:
  - `node_modules/.bin/jest` con 0755: se ejecuta en el siguiente `npm test`;
  - un `.env`, un `.npmrc` o una carpeta ignorada (`build/`, `.venv/bin/activate`);
  - un enlace `notas.md -> ~/.ssh/id_ed25519`, que luego lee el agente local o el editor.

  Nada de eso sale en `git status` (lo ignorado) o sale como un archivo más. La salida solo cuenta «N archivos».
- **Prueba:** demostrado con `TestPoCGitBackHidden`. Aparece `node_modules/.bin/jest` con `-rwxr-xr-x` y `notas.md -> /etc/passwd`. `git status --porcelain` no enseña `node_modules`.
- **Corrección:**
  - En `apply`, separar lo que trae `B` y aquí está ignorado (`git check-ignore -z --stdin --no-index`), lo sensible y los modos `120000` (enlace) y `160000`.
  - No escribirlos sin una confirmación de peligro y nombrarlos en la salida, o dejarlos solo en la rama `copysse/vuelta-ID`.
  - Enlaces: como mínimo, rechazar los absolutos y los que salen de la raíz.
  - Cambiar «revísalos con git status» por «revísalos con `git diff copysse/antes-de-volver/ID`», que sí lo enseña todo.

**M3. Deshacer un `accept`, y la limpieza, borran la conversación por su id donde esté: una copia en otro proyecto del servidor y la memoria de ese proyecto.**
- **Dónde:**
  - `internal/tools/claude/handoff.go:24-30`: `SessionFiles` busca la sesión por id en toda la cuenta (`oneSession`) y devuelve su `.jsonl`, su carpeta, **la carpeta `memory` de su proyecto** y `file-history/<id>`;
  - `handoff_server_ops.go:212-226`;
  - `space_files.go:80-92`: `RemoveAll`, sin respaldo.
- **Escenario:**
  1. El usuario tiene el proyecto también en el servidor (`~/src/web`) y bajó allí esa conversación con un `pull` del almacén.
  2. `copysse handoff vps` falla al importar: «la sesión ya existe en otro proyecto».
  3. `undo` encuentra la copia de `~/src/web` y la borra, junto con **toda la memoria de `~/src/web`**.
- **Prueba:** demostrado con `TestPoCUndoPurgesOtherProject`: «¿sigue la otra copia? false; ¿sigue su memoria? false».
- **Corrección:**
  - Purgar solo lo que es del traspaso: la carpeta de proyecto de `h.Cwd`, calculada con el mismo `projectDirName`, y comprobar que el `.jsonl` está ahí antes de borrarlo.
  - En `undo`, purgar solo si la importación llegó a instalar algo (`importChat` devuelve el resultado).
  - La memoria de la carpeta de trabajo sí se puede borrar entera, porque es de copysse.

**M4. La orden para engancharse al agente (`attach`) no lleva las opciones sin reenvíos: con `ForwardAgent yes` en `~/.ssh/config`, el agente del servidor puede usar tu agente ssh.**
- **Dónde:** `internal/app/handoff.go:74-80`. `AttachArgv` es `ssh -t [-i …] -- destino tmux …`, sin `-a -x -o ClearAllForwardings=yes -o ForwardAgent=no`. Es lo que se imprime, lo que va en `attach[]` del `--json` y lo que usará SSHorus.
- **Ataque:**
  1. Muchos usuarios tienen `ForwardAgent yes` para su VPS.
  2. Mientras están enganchados, sshd crea `/tmp/ssh-*/agent.*` como el usuario del servidor, y tmux pone `SSH_AUTH_SOCK` en el entorno de la sesión (`update-environment`).
  3. El agente de IA, que es el mismo usuario y se ejecuta solo, puede usar esa llave para hacer `git push` a cualquier repositorio o ssh a otros servidores.
- **Prueba:** no demostrado; se ve leyendo el código. Es el M2 de la fase 1, que vuelve a aparecer en el único `ssh` que no pasa por `infra/remote`.
- **Corrección:** construir el argv con el mismo `hardening` de `remote/ssh.go`, sin multiplexar y con `-t`. Prueba que compruebe que `AttachArgv` lleva `-a`, `-x` y `ClearAllForwardings=yes`.

**M5. La foto git lleva toda la historia de `HEAD`, con los secretos que se borraron de ella, y la vista previa dice «lo que no tiene commit».**
- **Dónde:** `internal/infra/gitsnap/git.go:180-187`: `bundle create … refs/copysse/handoff/ID`, con todos sus antecesores. `present/handoff.go:33`.
- **Qué pasa:** salen al servidor todos los commits locales aún no subidos y cualquier secreto que se metió y se quitó después. La vista previa solo habla de «lo que no tiene commit (N archivos; no los ignorados)».
- **Prueba:** demostrado con `TestPoCGitBackHidden`: `CLAVE-VIEJA-EN-LA-HISTORIA`, borrado en un commit anterior, está en `git log --all -p` de la carpeta de trabajo.
- **Corrección:**
  - Por defecto, un commit huérfano con el árbol de `S` (`commit-tree` sin `-p`), y la historia solo con `--history`. Hay que adaptar la vuelta: el `^S` del bundle de `pack` y la base del `merge-tree` siguen valiendo con el huérfano.
  - O, como mínimo, decirlo en la vista previa («y la historia de la rama: N commits») y en §5.2.

## BAJA

- **B1. `--keep-auth` no pide confirmación de peligro y los textos dicen lo contrario.**
  - **Dónde:** `cmd/copysse/handoff.go:114`; `present/handoff.go:111` («se borran del servidor … y la llave») y `:136` («✓ Servidor limpio: … sin llave») también con `--keep-auth`; `HandoffBackPreview.KeepAuth` no se usa al dibujar.
  - **Qué pasa:** la llave, que dura un año, se instala para siempre en la cuenta del servidor, y la salida dice que se borró.
  - **Corrección:** con `--keep-auth`, una confirmación de peligro `keep_auth`, una línea `KindDanger` en la vista previa y el texto final «la llave sigue instalada en la cuenta X del servidor (quítala con `copysse auth forget` allí)».
- **B2. Con `--auth auto` (lo de por defecto), la llave viaja con la confirmación normal `handoff`.**
  - **Dónde:** `internal/app/handoff_auth.go:29-35`; `handoff_start.go:105-123`.
  - **Qué pasa:** `copysse handoff vps -y` manda la llave de un año sin ningún `--accept`. En cambio, un `.env` (`with_file`) sí lo exige.
  - **Corrección:** que mandar la llave sea una confirmación de peligro propia (`handoff_token`), o que `auto` no elija `token` sin `--auth token`.
- **B3. La lista de archivos sensibles es corta y tiene un hueco de pathspec. rsync no mira `.gitignore`. La vista previa promete de más.**
  - **Dónde:** `internal/infra/gitsnap/inspect.go:19-29`; `git.go:87-91`; `present/handoff.go:31`.
  - **Qué no cubre:**
    - `id_ecdsa`, `id_dsa` y `*.ppk`;
    - `.git-credentials`, `.pgpass`, `.htpasswd` y `kubeconfig`;
    - `*.tfstate` y `*.tfvars`;
    - `service-account*.json` y otras llaves de GCP;
    - `*.jks`, `*.keystore` y `.docker/config.json`.

    Con rsync, el árbol entero, incluidos los ignorados, viaja salvo esa lista, y la vista previa dice «sin .git ni los archivos con secretos».
  - **Hueco de pathspec:** un sensible sin seguimiento cuyo nombre empieza por `:!` o `:(` se toma como pathspec mágico en `git rm --cached`, así que viaja, y la comprobación `ignored` dice que no viaja. Demostrado con `TestPoCPathspecMagic`: `:!llave.pem` va en la foto.
  - **Corrección:**
    - ampliar la lista, o mejor, pasar el detector de secretos (`secretscan`) sobre los archivos de la foto, como en un grupo;
    - en rsync, respetar `.gitignore` si hay uno (`git ls-files --others --exclude-standard` sin repositorio, o la misma lógica);
    - `GIT_LITERAL_PATHSPECS=1` en el `git rm` y en todo `gitsnap`;
    - cambiar el texto a «sin .git ni los archivos que suelen llevar secretos (lista)».
- **B4. La limpieza deja restos en claro en el servidor, y las carpetas temporales del servidor no se barren.**
  - **Restos:** `purgeChat` solo borra la conversación `h.Spec.Chat`. Si allí se empezó otra conversación, se queda en `~/.claude/projects/<carpeta de trabajo>/`. Pasa, por ejemplo, con `/clear` o con una sesión nueva tras engancharse, y lo que se hizo en ella tampoco vuelve.
  - **Por verificar con la versión de allí:** quedan también `~/.claude/history.jsonl` (los mensajes escritos, con la ruta), la entrada del proyecto en `~/.claude.json`, `todos/` y `shell-snapshots/`. En Codex, la línea de `session_index.jsonl` (`codex/handoff.go:12`), que lleva el título.
  - **Temporales:** `handoffs/in-*` (`space.go:92`) no se barren nunca. Si `accept` o `pack` mueren con SIGKILL, por el OOM o porque se reinicia el servidor, quedan dentro la llave (`part-N`), la foto y la conversación en claro. El cliente sí tiene `SweepHubScratch`.
  - **Corrección:**
    - purgar la carpeta de proyecto entera de la carpeta de trabajo (es de copysse) y avisar si en ella había otras conversaciones;
    - quitar las líneas de `history.jsonl` y la entrada de `~/.claude.json` que nombran la carpeta de trabajo;
    - barrer `handoffs/in-*` de más de una hora al empezar cada orden del servidor.
- **B5. `--install-copysse` no comprueba que `~/.local/bin` sea privada, y el binario que queda allí es el que luego lee la llave.**
  - **Dónde:** `internal/infra/handoff/link_pack.go:82-84`. `mkdir -p` no cambia una carpeta que ya existe. Si `~/.local` o `~/.local/bin` son escribibles por el grupo, o por otros por un `umask 002` antiguo, otro usuario puede cambiar `copysse`, y `handoff run` (`Self`) lo ejecutará con la llave en la mano.
  - **Corrección:** comprobar en el script el dueño y que la carpeta no sea escribible por otros (`[ -O "$d" ]` y `find "$d" -maxdepth 0 -perm /022`), y si no, fallar. O instalar en `~/.copysse-hub/bin`, que es 0700. Comprobar también el sha256 del binario tras subirlo.
- **B6. `git fetch` del bundle de vuelta sin comprobar objetos.**
  - **Dónde:** `git_merge.go:49`, sin `-c transfer.fsckObjects=true`.
  - **Qué pasa:** un servidor hostil puede meter en el repositorio local árboles malformados: nombres `..` o `.git`, o modos raros. Hoy los paran `safePath` y las comprobaciones del propio git al escribir, pero quedan en la rama `copysse/vuelta-ID` y en los objetos.
  - **Corrección:** `-c fetch.fsckObjects=true -c transfer.fsckObjects=true` en el `fetch` y en el `bundle verify` de los dos lados.

## Informativas

- **I1. Mientras dura el traspaso, la llave es legible para todo lo que corre como el usuario del servidor.** Está en `handoffs/ID.token` (0600) y en el entorno del agente: `/proc/PID/environ` del agente y de cada proceso que lance (`handoff_server_run.go:34`, `exec_unix.go:21-30`). La leen también los tests, los `postinstall` y las dependencias del proyecto que el agente ejecute con su herramienta Bash.
  - En `ps` no aparece, y tampoco en `tmux show-environment`, ni para otros usuarios.
  - Es inherente a usar la llave en el servidor, pero conviene decirlo en §10 y en la vista previa: «cualquier programa que ejecute el agente allí puede leer tu llave».
  - La corrección de A1 (borrar el archivo al leerlo) reduce la ventana.
  - Si la versión de Claude Code del servidor admite pasar la llave por un descriptor en lugar de una variable [por verificar], sería mejor.
- **I2. Higiene de la llave en memoria.** En `Link.Accept` (`link.go:149`), `defer clear(p.Token)` puede correr mientras la gorutina de `Wire.Write` sigue leyendo `p.Token` cuando hay un error, lo que es una carrera de datos. `Space.Token` y `payload` la pasan a `string`, que `clear` no borra. Esperar a la gorutina antes de borrar y evitar los `string`.
- **I3. Carrera entre `pack` y `clean`.** `Pack` comprueba que el agente no esté en marcha (`handoff_server_ops.go:159`). Pero entre `pack` y `clean` pasa toda la fusión local, que puede tardar. Si en ese rato alguien relanza el agente en el panel (`respawn-pane`) o sigue un proceso en segundo plano que dejó, `clean` lo mata y borra la carpeta sin volver a mirar, y lo que hiciera se pierde. Que `clean` compruebe otra vez el estado y el número de cambios, y que falle con `busy` si cambiaron desde `pack`.
- **I4. `handoff status` y `pack` ejecutan git en la carpeta de trabajo, cuyo `.git/config` controla el agente.** Con el endurecimiento no ejecuta nada, y en cualquier caso es el lado del servidor, donde el agente ya ejecuta código como el usuario. Tampoco hay escalada. Si la carpeta de trabajo pierde su `.git` y el `$HOME` del servidor es un repositorio (dotfiles), git sube hasta él. Conviene `GIT_CEILING_DIRECTORIES=~/copysse-work` o `GIT_DIR` explícito.
- **I5.** En Windows, aunque hoy solo afecta a A2, `safePath` (`git_merge.go:166`) y `ValidRelPath` deberían tener la misma lista de nombres reservados.

## Comparación con el diseño (hecha después de la revisión del código)

- **§5.2, foto git:**
  - el bundle por el stdin de `accept`, en vez de `git push` con `GIT_SSH_COMMAND` (§17, decisión 1), es mejor: hay un solo ssh y ninguna orden de shell;
  - «lo que no lleva: los archivos ignorados» se cumple, pero lleva toda la historia (M5) y, con filtros, los secretos cifrados en claro (A3).
- **§5.3 y la confirmación `handoff`:** «al volver, lo instalado se olvida salvo `--keep-auth`» no se cumple si algo falla ni con `--keep-remote` (A1). `--keep-auth` no está avisado (B1).
- **§5.5:** `copysse handoff run` en vez de `copysse launch` (§17, decisión 5) es mejor: la llave no está en la orden ni en el entorno de tmux, y vale con las cuentas extra.
- **§5.7.5:** «se instala el del servidor» se implementa instalando el paquete entero, con más sesiones y memoria (M1).
- **§5.7.6 y §17.6:** la limpieza borra la conversación buscándola por id, no en la carpeta de trabajo (M3), y deja restos (B4).
- **§10:**
  - «sin reenvíos aunque `~/.ssh/config` los pida» no vale para `attach` (M4);
  - «nada en `/tmp`» se cumple salvo el socket de tmux, que §17.15 ya explica.
- **§17, decisión 3:** «nunca entran en la foto sin `--with-file`»:
  - falla con filtros (A3) y con nombres de pathspec (B3);
  - «tampoco vuelven» no se cumple frente a un servidor hostil (A2 y M2).
- **§17, decisión 11:** «volver se puede repetir» no funciona cuando la limpieza falla a mitad (A1).
- **§17, seguridad:** «nada se escribe siguiendo un enlace» se cumple en el servidor, pero no en la vuelta rsync de este equipo (A2), y la vuelta git puede crear enlaces (M2).
- **§5.2 frente a §17.2:** el diseño dejaba rsync para Linux y macOS. La implementación lo abre a Windows, que es justo donde A2 se agrava.

## Fallos de las fases anteriores en los caminos nuevos

- **F1-M2 (reenvíos de ssh):** se repite en `AttachArgv` (M4). Todas las demás llamadas pasan por `infra/remote` con el endurecimiento y la lista blanca del entorno.
- **F1-B4 (rutas de Windows al bajar):** `ValidRelPath` rechaza `\` y `:`, pero no los puntos y espacios finales ni los nombres 8.3. Y en la vuelta rsync no se aplica ninguna validación (A2).
- **F1, informativa «borrar los temporales también con un error o una señal»:** en el cliente está hecho (`SweepHubScratch`). En el servidor, `handoffs/in-*` no se barre (B4).
- **F2-A1 (memoria que sale sin querer):** aquí la memoria viaja a propósito (§17.14), pero en la vuelta entra sin confirmación propia y puede traer instrucciones (M1).
- **F2-B2 (enlaces simbólicos tratados distinto en dos sitios):** la ida no lleva enlaces con rsync, y la vuelta git sí los trae (M2).
- **F2-I2 y la separación de servidores:** `handoff`, `back`, `status` y `server check --install-copysse` resuelven con `resolveFor(…, "")`, que solo devuelve servidores personales. Además, `gate.sh` solo deja pasar `hub ORDEN`. **Por la puerta de un grupo no se puede usar `handoff` de ninguna forma.**
- **Salida al terminal:** todo lo que viene del servidor pasa por `san` o `text.Sanitize` y `Trunc` (conflictos, carpeta, errores, estado). No hay secuencias de escape.

## Pruebas de concepto

Se hicieron en una copia del commit (`git archive 7a6048d cmd internal go.mod go.sum`) en el scratchpad de la auditoría, sin tocar el repositorio:
- `internal/infra/gitsnap/poc_audit_test.go`:
  - `TestPoCTreeManifestEscape` (A2);
  - `TestPoCGitBackHidden` (M2 y M5);
  - `TestPoCCryptFilter` (A3);
  - `TestPoCPathspecMagic` (B3).
- `internal/app/poc_audit3_test.go`, con los dobles de `handoff_flow_test.go`:
  - `TestPoCAcceptFailLeavesToken` y `TestPoCTokenSurvivesFailedClean` (A1);
  - `TestPoCBackChatExtra` (M1);
  - `TestPoCUndoPurgesOtherProject` (M3).

Se ejecutan con `go test -run PoC ./internal/app/ ./internal/infra/gitsnap/` (menos de 1 s cada paquete). No se ejecutaron `make test-full`, `-race` ni sshit. Invertidas, sirven de pruebas de regresión. También se comprobó que `git commit-tree` (2.56) no obedece `commit.gpgSign`, así que la foto no lanza `gpg.program`.

## Bien hecho (no tocar)

- **La llave:**
  - viaja como una pieza más del stdin de un solo ssh, nunca en argv ni en el entorno de ssh;
  - el servidor la guarda aparte del estado, en `handoffs/ID.token` (0600, en una carpeta 0700);
  - la sesión tmux solo ejecuta `copysse handoff run --hub-dir RUTA ID`, que la lee al arrancar y la pone solo en el entorno del agente;
  - no está en `--json`, en los errores ni en el registro local (`<config>/handoffs/ID.json` no tiene secretos);
  - `--auth creds` se rechaza;
  - la prueba sshit la busca en `ps` y en todo el `$HOME`.
- **Lo que viaja (`Wire`):**
  - la marca descarta como mucho 64 KiB de ruido;
  - el tar se lee de forma estricta: solo archivos normales, con nombres cerrados, tope por nombre, sin repetir y la cabecera con `DisallowUnknownFields`;
  - las piezas se escriben con `O_EXCL` y 0600;
  - la respuesta tiene un tope de 1 MiB;
  - los errores del otro lado se sanean y se recortan.
- **Nombres y órdenes remotas:**
  - id, carpeta de trabajo, sesión tmux y cuenta se validan con expresiones cerradas en los dos lados, y la cabecera, con `HandoffSpec.Validate`;
  - argv va citado con `QuoteAll` y con `--` delante del destino;
  - tmux usa `-L copysse -f /dev/null`, el destino exacto (`=nombre:`), teclas de una lista blanca y argumentos con `safeArg`;
  - los entornos de `inspect` salen de un mapa fijo;
  - el agente se ejecuta con `sh -lc 'exec "$@"'` y argv tal cual, con el binario de la herramienta, no con el lanzador de una cuenta.
- **El lado del servidor:**
  - `umask 077` en todas las órdenes ocultas;
  - `~/copysse-work` y el almacén son carpetas de verdad (0700), no enlaces;
  - `PutFile` exige carpetas de verdad y crea con `O_EXCL`;
  - `RemoveWork` borra un enlace como enlace;
  - `Purge` se queda dentro de la cuenta;
  - las carpetas temporales están dentro del almacén;
  - `makeRoom` con `--replace` (de peligro) cierra y borra el anterior.
- **El repositorio del usuario:**
  - la foto y la fusión usan índices temporales;
  - `HEAD`, la rama y el índice no se mueven (comprobado también en las PoC);
  - el `fetch` trae solo `refs/copysse/back/ID` y comprueba el commit anunciado;
  - la rama de vuelta y el respaldo `antes-de-volver` se crean a propósito;
  - el git endurecido (fsmonitor, hooks y filtros anulados, sin paginador) impide ejecutar nada al aplicar la vuelta;
  - `safePath` y `removeInside` no entran en `.git`, no salen de la raíz y no siguen enlaces al borrar.
- **La foto:**
  - con git, los ignorados no viajan y los sensibles sin seguimiento se quitan;
  - `--with-file` exige un archivo normal dentro del proyecto, pide la confirmación de peligro `with_file`, llega con 0600 y no vuelve en la foto de vuelta;
  - la conversación abierta se rechaza al ir y al volver (`chat_open`).
- **`--install-copysse`:**
  - script fijo sin argumentos;
  - solo con el mismo sistema y arquitectura, y con la confirmación `install_copysse`;
  - temporal con `$$`, `chmod 700`, comprobación de que se ejecuta y `mv`;
  - la ruta que devuelve se valida;
  - la ruta que da la sonda pasa por `binPathRe`.
- **Grupos:** `handoff` no llega nunca a un grupo, ni por la CLI (`resolveFor`) ni por la puerta (`gate.sh`).

## Revisión independiente de la corrección (2026-11-26)

La revisión se hizo leyendo el código, sin tener en cuenta la sección «Estado de la corrección». Las PoC están en una copia del árbol: `scratchpad/wt/internal/infra/gitsnap/poc_review_test.go`. `make test-full` pasa.

**Cerrados:** A1, A2, M1, M3, M4, M5, B1, B2, B3, B5, B6, I2, I4 e I5.

**Parciales:**
- **A3:** con rsync, solo se miran los filtros del repositorio raíz (ver N-3).
- **M2:** se esquiva con un `.gitignore` nuevo (N-1), y rsync no mira lo ignorado (N-2).
- **B4:** quedan `todos/<id>-*.json`, `session-env/<id>` y `debug/<id>.txt` [por verificar].
- **I3:** `stillPacked` compara el número de cambios, no su contenido. Si `changes` falla, se ignora.

### Nuevos

**MEDIOS:**
- **N-1:** la retención de M2 se esquiva con un `.gitignore` que trae la propia vuelta (`.vscode/.gitignore` con `*` y `.vscode/tasks.json`). Además, `git diff <L>` no enseña los archivos nuevos y enseña como borrados los que no tienen seguimiento.
  - **Corrección:** retener todo `.gitignore` nuevo o cambiado y lo que haya en su carpeta, o volver a comprobar lo ignorado después de escribir. Guardar T en `refs/copysse/escrito/ID` y que la pista diga `git diff --stat <L> <T>`.
  - **PoC:** `TestPoCGitignoreStarHides`.
- **N-2:** la vuelta rsync escribe en lo que aquí está ignorado (`node_modules/.bin/jest` con 0755).
  - **Corrección:** en `mergeTree`, una ruta nueva que aquí está ignorada no se escribe y se nombra.
  - **PoC:** `TestPoCRsyncWritesIgnored`.
- **N-3:** con rsync, un repositorio anidado o un submódulo con git-crypt viaja descifrado.
  - **Corrección:** `checkFilters` en cada carpeta con `.git` que encuentre `walkTree`, o no llevar su contenido.
  - **PoC:** `TestPoCNestedCryptRsync`.
- **N-4 (funcional):** tras una vuelta `Kept`, la siguiente usa la base original. Eso da conflictos sin motivo, y `refBefore+id` se sobrescribe.
  - **Corrección:** tras una vuelta que deja el traspaso vivo, B pasa a ser la base nueva: el commit con git; el manifiesto con rsync, y en ese caso el servidor manda la diferencia respecto a esa base. Nombrar el respaldo por vuelta (`antes-de-volver/ID/N`). Lo mismo para el camino `Busy`.
  - **PoC:** `TestPoCKeptSecondBackConflictsGit` y `TestPoCKeptSecondBackConflictsTree`.
- **N-5 (funcional):** con rsync, si un archivo cambia aquí entre la foto y el tar, la vuelta queda imposible («falta "a.txt"»).
  - **Corrección:** que el tar lleve solo lo que coincide con el manifiesto (y fallar si algo cambió), o mandar el manifiesto en la cabecera y que el servidor lo use como `Base`.
  - **PoC:** `TestPoCRsyncRaceBlocksBack`.
- **N-6 (funcional, lo agrava B3):** lo que el agente crea con un nombre «sensible» (`credentials.go`, `service_account.py`, `client_secret_*.go`, `.env.example` o `prod.tfvars`) se pierde sin aviso: no vuelve, no sale en Held y `Clean` lo borra.
  - **Corrección:** meterlo en B, en la rama, y retenerlo como Held, o como mínimo listarlo y no limpiar sin confirmación. Afinar los patrones con extensión (`credentials.json`, `service-account*.json`).
  - **PoC:** `TestPoCSensitiveNamedWorkLost`.

**BAJOS:**
- **B-1:** un enlace de aquí que el servidor convierte en carpeta hace fallar `check-ignore` («detrás de un enlace simbólico»), y la vuelta queda bloqueada.
  - **Corrección:** mirar con `Lstat` cada componente antes y retener esas rutas.
  - **PoC:** `TestPoCBeyondSymlinkBlocksBack`.
- **B-2:** LFS sin smudge (sin git-lfs o con `GIT_LFS_SKIP_SMUDGE`) se rechaza aunque el archivo sea el puntero de `HEAD`.
  - **Corrección:** si el blob coincide con el de `HEAD`, contarlo como sin cambios.
  - **PoC:** `TestPoCLFSPointerOnlyRefused`.
- **B-3:** tras una limpieza a medias con `--keep-auth`, la repetición dice «sin llave», pero la llave sigue instalada.
  - **Corrección:** guardar `KeepAuth` en el registro al fallar y usarlo al repetir.
- **B-4:** `Sweep` puede borrar el temporal de un `pack` que lleva más de una hora en curso.
  - **Corrección:** marcar la carpeta con el PID, o tocarla mientras se envía.
- **B-5:** `purgeLines` falla si `history.jsonl` es un enlace (dotfiles), y la limpieza no termina nunca. Además, hay una ventana en la que se puede perder una línea ajena.
  - **Corrección:** que un archivo que no es normal sea un aviso, no un error; documentar la ventana.
- **B-6:** el script de `--install-copysse` rechaza `~/.local/bin` con 775 (grupo privado del usuario y `umask 002`) y un `$HOME` que sea un enlace.
  - **Corrección:** aceptar la escritura de grupo cuando el grupo es el privado del usuario, y resolver `$HOME` con `cd -P`.
- **B-7:** si `accept` muere entre `PutToken` y `Save` (SIGKILL u OOM), queda `ID.token` sin estado.
  - **Corrección:** guardar el estado antes que la llave, y que `Sweep` barra los `.token` sin estado de más de una hora.
- **M3, nota:** se borra `file-history/<id>`, que comparte una copia con el mismo id en otro proyecto. Es improbable.

## Revisión de la segunda ronda (2026-11-26)

**Cerrados:** N-1 a N-6, B-1 a B-7, A3, M2, I3 y la nota de M3. B4 sigue parcial.

Las PoC están en `scratchpad/rev2/repo/internal/infra/gitsnap/r2_poc_test.go` y los scripts de instalación en `scratchpad/rev2/install*.sh`. No se encontró ninguna pérdida de trabajo sin respaldo.

**MEDIOS:**
- **R2-6 (funcional):** con rsync, un repositorio con submódulos no puede traer el trabajo, porque `check-ignore` muere con «está en el submódulo» (`tree_merge.go:150` → `git_apply.go:141`).
  - **Corrección:** retener sin preguntar las rutas bajo un gitlink (modo 160000), o tratar el fallo por ruta como «retener».
  - **PoC:** `TestR2TreeSubmoduleBlocksBack`.
- **R2-2:** lo sensible que el agente deja sin seguimiento entra en B, que es la rama normal `copysse/vuelta-ID`, y en el padre de W. Un `git push --all` o un `git merge` lo publica.
  - **Corrección:** que la rama apunte a un B sin sensibles, y los sensibles en un commit aparte que solo esté en `refs/copysse/sensibles/ID`.
  - **PoC:** `TestR2GitBranchCarriesServerSecret`.
- **R2-3:** el patrón nuevo de sensibles deja viajar a la ida `secrets.py`, `secrets.sh`, `credentials.json.bak`, `credentials.bak`, `secrets.yaml.dec`, `client_secret.json.orig` y `service-account.json~`. Nunca se cogieron `prod.env`, `app.env`, `.env-prod`, `.env_local`, `secret.yaml`, `.vault-token`, `.terraformrc`, `.s3cfg`, `*.kdbx`, `*.p8` ni `.kube/config`.
  - **Corrección:** como N-6 retiene, ser amplio no cuesta. Volver a los prefijos amplios, quitar antes las colas de copia (`.bak`, `.old`, `.orig`, `~`, `.dec` y `.backup`) y añadir `*.env`, `.env-*`, `.env_*` y los nombres de arriba.
  - **PoC:** `TestR2SensitiveNowTravels` y `TestR2SensitiveMisses`.

**BAJOS:**
- **R2-1:** con rsync, la base nueva es el manifiesto del servidor tal cual (`tree_merge.go:159`). Un archivo ignorado aquí que entra en la base y se «borra» en la vuelta siguiente se va al respaldo.
  - **Corrección:** que `nextTree` conserve la base vieja para lo retenido, lo ignorado y lo que no se escribió, y que `treeHeld` pregunte también por los borrados.
  - **PoC:** `TestR2TreeNextDeletesIgnored`.
- **R2-5 (regresión de B-6):** el script acepta una `~/.local/bin` con ACL de escritura para otros, porque la máscara activa el bit de grupo (`link_pack.go:101-107`).
  - **Corrección:** rechazar si `ls -ld` enseña `+`, o si `getfacl` tiene entradas con nombre.
  - **Menores:** con sssd y `enumerate=false`, `getent passwd` solo ve los usuarios locales, y un gid repetido engaña a `getent group`.
- **R2-4 (funcional):** un `.git` roto dentro del árbol (un submódulo copiado sin `.git/modules`, una carpeta `.git` vacía o una fixture) bloquea la foto rsync con el error crudo de git (`tree_ops.go:56`).
  - **Corrección:** si `rev-parse --git-dir` falla, mirar `filter=` en sus `.gitattributes` y rechazar solo si lo hay, o apartar esa carpeta con un aviso.
  - **PoC:** `TestR2BrokenNestedGit`.
- **R2-7:** los retenidos usan un nombre por segundo (`tree_merge.go:70`), así que dos vueltas en el mismo segundo chocan, y nadie los borra.
  - **Corrección:** un nombre único (`MkdirTemp`) y una limpieza o un aviso.

**B4, lo que quedó parcial:** quedan restos fuera de la limpieza [por verificar en el servidor].
- **Claude:** `plans/<slug>.md`, `paste-cache/`, `shell-snapshots/snapshot-*` y `sessions/<pid>.json`.
- **Codex:** `logs_2.sqlite`, `thread_history_1.sqlite` y `state_5.sqlite`.
