# Revisión independiente v0.4.0 (bloque C y su puente)

2026-12-01. Código revisado: copia del árbol de trabajo (dev-0.4.0, 07c1f38 + sin commit). Durante la revisión otros lo confirmaron como 00b641d; en lo copiado solo cambió después `desktop/frontend/src/screens/send/WhatSection.tsx` (y compilados).

**Resultado: 0 altos, 1 medio, 14 bajos.** Nada roto ni inyección. Recomiendo no publicar sin M1, B1 y D1.

## Medio

### M1. Al traer, una entrega sin frase se acepta sin que nadie lo pida (degradación)
`internal/app/hub_account_pull.go:81` (`deliveryPass`), `:99` (`pickDelivery`), `:53` (`accountConfirmations(pv, …)`; `no_delivery_passphrase` solo con `AuthHubPush`, hub_account.go:63); `cmd/copysse/hub.go:78`; `internal/desktop/bindings_hub.go:107` (`req.NoPassphrase` no llega al caso de uso).
- **Escenario:** la frase de entrega es la segunda cerradura frente a quien robó la llave del espacio. Ese atacante no puede abrir una `d-…`, pero sí borrarla (o subir otra más reciente) y dejar una `dn-…` con SU cuenta; `From` es declarado. La víctima hace `pull --account` (la más reciente) y se instala sin pedir frase: en v0.3.1 fallaba. Sus conversaciones irían con la cuenta del atacante. Con `--accept account_share` en un guion es silencioso y `--passphrase-stdin` se ignora. En la app sale «sin frase», pero no hay confirmación propia ni el puente rechaza que se escribiera una frase.
- **PoC:** `poc/internal/app/poc_b_test.go` `TestPocDowngrade`: A sube `d-784cbbd4` con frase, E la cambia, B (con la frase correcta) instala `dn-9fd96737` con err=nil.
- **Corrección:** `AccountPullRequest.NoPassphrase`; sin él, una `dn-` elegida es un error que lo explica (`pull --account --no-delivery-passphrase`), y `pickDelivery` sin id no la elige; en la app, que el puente lo pase y que un desacuerdo sea error. O confirmación de peligro propia al traer («no se puede comprobar que sea tu cuenta»), no solo `account_share`.

## Bajos

### B1 (baja-media). La guarda de «traspasada» falla hacia abierto si el estado del traspaso no se lee
`internal/infra/handoff/space_files.go:94` (`List` salta lo que `Load` no puede leer: dañado o con un campo de otra versión, `decodeStrict`); lo usan `chats_state.go` `handoffs` y `handoff list`.
- **Escenario:** estado con un campo nuevo (servidor vuelto a una versión anterior, o dos copysse allí) o dañado: el traspaso desaparece de `server sessions`, su conversación se puede mandar a la papelera y su agente sale como proceso suelto parable con SIGTERM. Contradice «si algo no se puede saber, no se mueve nada». Recuperable 30 días.
- **PoC:** `p6.sh`: con el estado bueno, `chat_handed_off`; con `"campo_de_v050":1`, `session rm --dry-run` lo da por bueno. (Además la guarda mira solo el `hub-dir` por defecto: `c.d.Here.List("")`; un servidor registrado con `--hub-dir` propio no queda cubierto allí. Sin PoC.)
- **Corrección:** que `List` devuelva los ilegibles (id + error), que `removable` se niegue y que `handoff list` los enseñe con `live_error`.

### B2. Parar «por conversación» puede parar otra
`internal/tools/claude/chats_open.go:57` (da el pid si CUALQUIER claude vivo lo tiene) + `internal/app/servers_sessions_stop.go:138` (`stopChat`) y `:157` (`findProc`).
- **Escenario:** un `sessions/<pid>.json` viejo (kill -9, reinicio) en la cuenta A y un claude de la cuenta B con ese pid reutilizado. Salen las dos como abiertas con el mismo pid e inicio; parar la vieja señala al proceso de B y la confirmación nombra la conversación equivocada.
- **PoC:** `p3.sh` (real, dos cuentas, mismo pid en las dos filas) y `TestPocSamePid` (la pregunta dice «VIEJA (no abierta)»).
- **Corrección:** comparar el inicio del archivo (`startedAt`/`procStart`, si lo trae) con el del proceso, o exigir que el proceso sea de esa cuenta; y en `stopTarget`, si dos conversaciones dicen el mismo pid, negarse o enseñarlas todas.

### B3. Si falla `handoff list`, el agente de un traspaso propio se para como suelto
`servers_sessions_stop.go:101` (`stopTarget`) y `:173` (`checkProc`): con `res.HandoffsErr != nil` solo se mira `SessionsErr`; los traspasos quedan en «missing» y `handoffOf` no los ve. `StopProc` del servidor tampoco mira traspasos.
- **PoC:** `TestPocHandoffsErr` (para el pid 90, cuya carpeta es la del traspaso; con `list` bien, se rechaza). Sigue haciendo falta `server_stop`, pero el texto dice «no lo arrancó copysse».
- **Corrección:** para procesos y conversaciones, devolver `HandoffsErr`; y que `StopProc` rechace un proceso cuya carpeta sea la de un traspaso en marcha.

### B4. La misma conversación en dos cuentas del servidor no se puede borrar ni parar por id
`servers_sessions_find.go:65` (`findChat`): ni el id completo ni `HERRAMIENTA:ID` la distinguen, y el error sugiere justo eso. En la app, `Ref` es `herramienta:id`: falla siempre. **PoC:** `TestPocTwoAccounts`. **Corrección:** `herramienta:cuenta:id` (o `--account`) y usarlo en `Ref`.

### B5. «Es de verdad esa herramienta» se decide por argv[0]
`internal/infra/sys/agents.go` `RunsCommand`: `exec -a claude sleep` (exe `/usr/bin/sleep`) sale como Claude y se puede parar (PoC `p3.sh`; la propia sshit lo aprovecha). El filtro `notAgent` mira solo `Argv[1]`: `node …/cli.js mcp serve` cuenta como agente (sin PoC). Es siempre del mismo usuario y tras confirmación de peligro con pid, inicio y carpeta. **Corrección:** comparar también `Exe` cuando se sepa (o no afirmarlo) y mirar el argumento tras el script.

### B6. Sin salida: sin auditar pero «al día»
`handoff_copysse.go` `needsUpload` / `servers_install.go:27`: un copysse sin correcciones que declara la misma versión o mayor se rechaza bien, con la pista «--install-copysse», que nunca lo cambia (State current/newer). **PoC:** `TestPocDeadEnd`. Falla hacia seguro. **Corrección:** si `!audited`, subir igualmente con su confirmación.

### B7. `handoff list` corta en 200 por el lado malo y no lo dice
`handoff_server_sessions.go:23`: orden por id (fecha) y `list[:200]`: se pierden los más nuevos, sin `truncated`. **PoC:** 205 estados (h4): devuelve 1000…1199. Con eso, `removable` de este equipo deja de verlos (el servidor sí los ve). **Corrección:** los más recientes primero y marcar el corte (también en `Link.There`).

### B8. `server account rm` puede dejar el objeto
`hub_account_rm.go:91`: borra `X` y luego `X.taken`; si otro equipo devuelve la entrega (`untake`, sin candado) entre las dos, `X` queda huérfano hasta su caducidad. También si la orden muere entre HEAD y `drop` (o se pierde la respuesta): se dice «borrada». Ya no está en el índice y sigue cifrada. **PoC:** por pasos con `hub.sh` (queda `X`). **Corrección:** `Drop: X.taken, X, X.taken`, y al mirar tras la respuesta perdida repetir el `drop`.

### B9. `installScript`: casos raros y restos
`internal/infra/handoff/link_pack.go:114-141`. Probado con /bin/sh:
- `copysse.prev` es una carpeta: `mv` mete la copia dentro, la vuelta falla y queda **el binario malo** (código 6).
- `copysse` es un enlace a una carpeta: `mv -f` deja `copysse.new.PID` y `copysse.prev.PID` dentro de esa carpeta y sale código 5 «se dejó el que había».
- Un corte brusco (kill -9, reinicio) deja `copysse.new.PID`/`copysse.prev.PID`, que nadie limpia; `version` sin tiempo máximo (un binario colgado cuelga la orden). Sin PoC.
- `copysse_upload.go:43`: `HasSuffix("/.local/bin/copysse")` acepta `/opt/x/.local/bin/copysse`: se sube a $HOME y no cambia el que se usa. Sin PoC.
**Corrección:** negarse si `$p` es carpeta o `$c` enlace a carpeta; borrar `copysse.new.*` viejos propios; comparar con el $HOME del servidor.

### B10. «Nunca cambia uno más nuevo» no se cumple con versiones que no entiende
`servers_version.go`: `v0.5.0+meta`, `v0.5.0-nightly`, `v0.4.0-9-g…` frente a `v0.4.0-3-g…` son `unknown` y se suben encima (pregunta normal, que dice la versión). **PoC:** `TestPocVer`. **Corrección:** si la base es mayor, tratarlo como más nuevo aunque el sufijo no se entienda.

### B11. La app puede cambiar de entrega sola
`desktop/frontend/src/screens/receiveAccount/useServerReceive.ts:38`: si la elegida deja de estar pendiente al recargar, pasa a `pendingList[0]` (quizá una sin frase, ver M1); `gone` solo avisa si venía pedida. Sin PoC. **Corrección:** sin elección cuando desaparece la elegida.

### B12. Leer no siempre anota la revisión vista
`servers_show.go:253` (`locateIn`) ya no guarda el estado con un acierto: si hay varios (error de uso) o `ShowChat` falla (objeto malo), `MaxRev` no sube y se pierde una protección contra el retroceso del índice que v0.3.1 sí tenía en `--versions`. Sin PoC. **Corrección:** `saveState` también ahí.

### B13. Los alias genéricos amplían lo «mío» en un grupo
`infra/device/store.go` `fresh` mete el nombre de red sin filtrar (`fedora`, `localhost…`). Como v0.3.1 ya comparaba nombre+equipo y sigue exigiéndose que la última versión la subiera este equipo (`SyncBase.Mine`), solo afecta a quien usa el MISMO nombre en el grupo. `device rename` permite además declararse cualquier nombre. No da permiso por sí solo. Sin PoC. **Corrección:** no admitir `noName` como alias; usar el id del equipo en lo nuevo.

### B14. `device.json`
El candado viejo se borra sin comprobar que sigue siendo el mismo (`store.go` `lock`): dos a la vez podrían entrar; en 200 rondas con 8 procesos no se perdió ningún alias. Con el archivo dañado se usa el nombre de red **sin aviso** (los alias se pierden: falla hacia preguntar de más); `copysse device` sí lo dice. Corrección: avisar una vez.

### D1. Documentación de seguridad sin actualizar
`docs/SERVIDOR.md` no tiene nada de la v0.4.0 (§5.4, §10, §13.2, §13.4, §14, §17, §18): §13.2 sigue diciendo doble cifrado «en cada subida y en cada bajada». Tampoco GUIA_SERVIDOR ni DESKTOP_BRIDGE. API_v0.4.0.md lo reconoce.

### Informativo
- `forgetDelivery` (igual en v0.3.1): si B choca con una que A tiene apartada, la marca caducada; si A falla y la devuelve, ya no se puede instalar. Solo denegación.
- Un Codex con varias conversaciones en un proceso: parar una las corta todas; el texto no lo dice.
- `attach -t NOMBRE` de tmux casa por prefijo (igual en v0.3.1); `-t =NOMBRE` es exacto.
- `device.json` puede quedar en el usuario del servidor tras un traspaso.

## Comprobado y bien
- **Parar:** pid 0, 1, negativo y enorme rechazados; pidfd cogido antes de mirar; herramienta, uid y hora (±2 s) otra vez en el servidor; otra hora u otra herramienta = `process_changed`; el de otro usuario ni se lista ni se para; nunca SIGKILL (el terco da `busy`, 7). `--accept server_stop` exige `@inicio`; `-y` no lo salta. Un servidor hostil no puede convertir `server_stop` en `handoff_stop` sin un traspaso propio con mismo id y tmux, y entonces actúa sobre el propio.
- **Inyección:** todo lo que va a ssh pasa por QuoteAll y validación (id, tmux, cuenta, UUID, herramienta, números); `$(…)` y `;` en refs, sin efecto (sshit). Textos del servidor saneados y con topes en CLI, JSON y puente; `binPathRe` para la ruta.
- **Entrega sin frase:** id `dn-` en índice autenticado, sello y HMAC separados por prefijo del MAC del índice; `d-` como `dn-` y al revés fallan con `ErrIntegrity`; v0.3.1 de verdad falla sin consumirla y al escribir el índice conserva el id (sshit con su binario); nunca a un grupo; caducidad, un uso y `keep_no_passphrase`. Dos equipos a la vez: 60/60 con un solo ganador (`take`).
- **La frase sigue ENCENDIDA por defecto** en CLI (`noPass` false), puente (`NoPassphrase` false exige frase válida; frase y «sin frase» a la vez = error) y app (`EMPTY_SEND.phrase: true`).
- **Versiones:** rc, -dirty, -N-g, dev, vacía y sufijos raros nunca salen «al día» ni pasan el mínimo. El mínimo v0.3.1 no se elude con la versión declarada: un binario de 7a6048d que dice v0.3.1 se rechaza (sshit); se vuelve a inspeccionar tras instalar.
- **Actualizar:** sha256, dos arranques, copia y vuelta atrás (incluido enlace a archivo); sin previo, se quita.
- **device.json:** vacío, nulo, binario, alias no texto, enlace y enlace roto: error sin pisarlo; alias con `@` o bidi descartados; 16 a la vez, una sola identidad; los alias solo salen de estado local.
- **Grupos:** `hub.sh`, `gate.sh` y `unframe` sin cambios; sesiones y entregas rechazan servidores de grupo (`resolveFor`, `Gate`); `server chat show --team` usa solo lo que ya había (leer índice y objetos).
- **Temporales:** `server chat show` usa 0700 y borra con defer en todos los caminos (leído; sshit `content`).
- **Estado v0.3.1:** consentimiento, bases y miembros se reconocen; nada nuevo se decodifica estricto en hubstate.

## Pruebas ejecutadas
- `go test -race` de internal/app/..., infra/{hub,handoff,remote,device,hubstate}, desktop: **todo ok** (`race.log`).
- `sshit` dos veces: sin `.git` (157 s, ok, se saltan los binarios antiguos) y con un clon para v0.3.1 y 7a6048d: **TestServer y sus 19 subpruebas ok**, ninguna saltada (130 s, `sshit.log`).
- **No probado:** Windows y macOS, ventana real de Wails, pruebas del frontend, miembro hostil de grupo con red real, núcleo sin pidfd.

## Incidencia mía
Un script mío creó por error (variable vacía) `22222222-1b2c-4d3e-8f40-5a6b7c8d9e0f/` sin seguimiento en el repositorio real (un archivo de prueba de 130 bytes). Comprobado que era mío y quitado; no entró en ningún commit. Los PoC con HOME temporal listaron procesos `claude` reales del usuario (pid y carpeta; ninguno recibió señal).

## ¿Bloquea?
Ningún hallazgo alto. Antes de publicar: **M1** (pocas líneas), **B1** y **D1**. Conviene B2, B3 y B4. El resto puede ir después.
