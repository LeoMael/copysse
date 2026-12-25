# Servidor propio: chats, grupo y pasar el trabajo

Documento normativo, complemento de `ARQUITECTURA.md` (mismas reglas medibles de §4). Desarrolla las decisiones de `HOJA_DE_RUTA.md` §2, que no se reabren aquí.
Fecha: 2026-11-24. Versiones vistas en este equipo: claude 2.1.332, codex-cli 0.172.0, agy 1.5.16.
Etiquetas: **[DOC]** documentación o `--help` oficial; **[LOCAL]** observado aquí; **[?]** sin verificar, con su prueba en §11.

**Vocabulario.** En copysse "equipo" ya significa *ordenador* ("Entre equipos", "este equipo"). Por eso el modo equipo se llama **grupo** en la app y en este documento; en la CLI sigue siendo `team`.

## 1. Objetivo y no-objetivos

**Objetivo.** Con un servidor SSH propio, que es opcional:
1. **Chats en tu servidor:** subir y bajar conversaciones cifradas para no perder el contexto entre equipos.
2. **Grupo:** pasarse chats entre personas, cada una con su cuenta, sin pisarse.
3. **Pasar el trabajo:** dejar que el agente siga en el servidor (código, chat y, si hace falta, la cuenta) y traerlo de vuelta con los cambios.

**No-objetivos (no se diseñan ni se aceptan como petición en esta fase):**
- Una nube de copysse o cuentas de copysse. El servidor es del usuario y solo se habla con él por SSH.
- Un chat centralizado o en tiempo real. El servidor guarda paquetes y nada más: no ejecuta agentes para el almacén ni mezcla conversaciones.
- Migrar un proceso a mitad de una respuesta. Solo se pasa en un **punto de corte**, con el agente cerrado (§5.1).
- Un demonio en el servidor. Todo son órdenes `ssh` cortas. El almacén no necesita copysse en el servidor; pasar el trabajo sí (§5.4).
- Instalar runtimes en el servidor. copysse dice qué falta y no instala nada salvo, si se le pide, su propio binario.

## 2. Modelo de datos en el servidor

### 2.1 Carpetas

```
~/.copysse-hub/                      0700; todo lo de dentro 0600/0700 (umask 077 en cada orden remota)
  hub.json                           {"format":1,"created_at":…}; sin secretos
  spaces/<espacio>/                  "personal", "personal-copysse-extensions" (las skills, §19.4) o el nombre del grupo ([a-z0-9-]{1,32})
    space.json                       {"format":1,"kind":"personal|team","name","recipient":"age1…","created_at"}
    key.age                          identidad del espacio, cifrada con la frase de paso (age scrypt)
    HEAD                             "<rev> <sha256 de index/<rev>.age>"; se reemplaza con mv (atómico)
    index/<rev>.age                  índice cifrado e inmutable; se guardan los 10 últimos
    objects/<sha256>.age             paquete .copysse cifrado; el nombre es el sha256 del cifrado (inmutable)
    tmp/                             subidas a medias (se borran tras 1 h)
    lock/owner                       candado de escritura (mkdir); "equipo pid unix-time operación"
  repos/<proyecto>-<h6>.git          repositorio desnudo de un traspaso (§5)
  handoffs/<id>.json                 estado de un traspaso (sin secretos)
~/copysse-work/<proyecto>-<h6>/      carpeta de trabajo del traspaso; 0700
```

`<h6>` son los 6 primeros caracteres hexadecimales del sha256 del remoto git normalizado, o de la ruta raíz si no hay remoto. Así, dos proyectos que se llaman igual no chocan.

### 2.2 Cifrado: el servidor nunca descifra

- Cada espacio tiene una **identidad age X25519** (`filippo.io/age`, ya en el proyecto). Los objetos y el índice se cifran con un solo destinatario, el `recipient` del espacio.
- La identidad viaja **envuelta con la frase de paso del espacio** en `key.age`, con scrypt 2^20. Es más que el 2^18 de `SecretVault` porque `key.age` está en el servidor y él podría probar frases sin límite. Solo se abre una vez por equipo.
  - **Fortaleza de las frases del servidor** (la del espacio y la de entrega; auditoría B8 y R9): al menos 12 caracteres, al menos 8 distintos, y letras mezcladas con números, símbolos o espacios (`secret/strength.go`). Antes se quitan las palabras comunes de una lista corta embebida (password, contraseña, qwerty, 123456, admin, copysse… y el nombre del usuario local), también escritas en leet como «p4ssw0rd», y lo que queda tiene que seguir cumpliendo la regla. Lo comprueban la CLI y la app.
  - El primer equipo crea el espacio.
  - Los demás, al conectarse, escriben la frase una vez y guardan la identidad en `<config>/hub/<servidor>/<espacio>.key` (0600, con `secretwrite`).
  - La frase no se guarda nunca.
- Así el servidor ve nombres opacos, tamaños y horas, y nada más: ni títulos, ni proyectos, ni autores.
- Se descarta scrypt por objeto: age no permite combinarlo con otros destinatarios y cada operación costaría un segundo.

### 2.3 Índice (dentro de `index/<rev>.age`)

```json
{"format":1,"rev":18,"space":"personal",
 "chats":{"claude:7f3c…":{"tool":"claude","id":"7f3c…","title":"Arreglar el login",
   "project":{"name":"copysse","remote":"github.com/leo/copysse","subdir":"cmd/copysse"},
   "author":{"name":"mael","device":"fedora-pc"},"parent":null,
   "revs":[{"n":4,"object":"9be1…","size":812345,"log_size":3456789,"log_sha":"c0a4…",
            "by":{"name":"mael","device":"fedora-pc"},"pushed_at":"2026-11-24T18:02:11Z",
            "tool_version":"2.1.332","with_memory":false}]}},
 "members":[{"name":"mael","device":"fedora-pc","joined_at":"…"}]}
```

- La clave es `<herramienta>:<id>`.
- `n` identifica la versión, no las cuenta: crece de una en una, pero la primera de un chat toma la `rev` del índice en la que entra (§18.3). Lo mismo es `born`, opcional.
- `log_size` y `log_sha` son el tamaño y el sha256 del **registro principal** de la conversación en esa versión: el `.jsonl` de Claude o el rollout de Codex. Los dos solo crecen.
- `project.remote` va sin credenciales (`user:token@` se quita) y no hay rutas absolutas.
- `author` es quien creó el chat; `by` es quien subió cada versión. Se guardan 5 versiones por chat y los objetos que ya no salen en los 10 últimos índices se borran al confirmar (§2.5).

### 2.4 Versiones y detección de cambios

El estado local (`<config>/hub/<servidor>/<espacio>.state.json`, 0600) guarda, por chat, la **base**: la última versión sincronizada, con su `log_size` y su `log_sha`.

Al comparar se miran tres cosas:
- **L**, el registro local. *Extiende* la base si sus primeros `log_size` bytes tienen el sha `log_sha`.
- **B**, la base.
- **H**, la última versión del servidor.

| Local | Servidor | Resultado |
|---|---|---|
| = B | = B | al día |
| extiende B | = B | `push` sube una versión nueva (avance rápido) |
| = B | H > B | `pull` instala H (avance rápido, con respaldo de fsx) |
| extiende B, o no la extiende | H > B | **se separaron**: lo local pasa a ser una **rama** (§4.2) y se instala H en el id original |
| no está | — | `pull` lo instala como nuevo |
| — | no está | `push` lo sube como nuevo |

No hace falta mirar las fechas: la prueba de prefijo es exacta y barata, porque solo se lee el registro principal.

### 2.5 Leer y escribir sin pisarse

- **Leer no bloquea.** Una sola llamada `ssh` devuelve `HEAD` y el índice al que apunta. Ese índice es inmutable, así que lo que se lee siempre es coherente.
- **Escribir:**
  1. Se sube el tar con los objetos nuevos, el índice nuevo y la lista de objetos que sobran, en **una sola llamada `ssh`**. Primero va a `tmp/<aleatorio>`.
  2. Después se toma el candado con `mkdir lock` (atómico en POSIX). Si está ocupado, se reintenta durante 15 s; si sigue ocupado, sale con el código 7.
  3. Con el candado, se comprueba que `HEAD` siga en la `rev` leída (compare-and-swap). Si cambió, `ErrHubStale`: se suelta el candado, se vuelve a leer, se recalcula la tabla de §2.4 y se reintenta como mucho 3 veces.
  4. Si sigue en esa `rev`, se mueven los objetos, se escribe `index/<rev+1>.age`, se hace `mv HEAD.tmp HEAD`, se borran los objetos que sobran (solo nombres `^[0-9a-f]{64}\.age$`) y se suelta el candado.
- **Candado abandonado:** si `lock/owner` tiene más de 120 s, se da por abandonado. Con el candado solo se hacen `mv`, así que nunca dura tanto.
- **Índice más antiguo:** el cliente recuerda la `rev` más alta que vio. Si el servidor devuelve una menor, es un error de integridad (código 8).
- **Límite frente a un servidor malicioso (auditoría B3):** el MAC del índice impide que el servidor **invente o cambie** contenido, pero no que **lo esconda o lo devuelva antiguo** ante un equipo que nunca vio la `rev` nueva. La detección de vuelta atrás solo protege a cada equipo frente a lo que ya vio. Un servidor comprometido puede, por tanto, devolver un índice antiguo a un equipo nuevo, o no borrar lo que se le pide borrar. La confidencialidad no depende de esto, porque el servidor nunca tiene las llaves.
- **Órdenes remotas:** son un único script POSIX `sh` embebido (`//go:embed hub.sh`), que se ejecuta como `sh -c '<script>' hub <orden> <args>`.
  - Los argumentos están validados (`rev` numérica, sha hexadecimal, nombres de espacio) y se citan con `remoteQuote`.
  - Los datos van **solo por stdin o stdout**.
  - En el servidor no se instala nada y el script no puede quedarse desfasado.
  - Necesita `sh`, `mkdir`, `mv`, `rm`, `cat`, `tar`, `df` y `date`.

## 3. Chat sin cuenta

**Modelo.** `domain.ChatRef{Tool, ID, Project, Title, Author}` no tiene cuenta. La cuenta solo aparece al instalar: `pull` elige la cuenta local de destino con el `AccountResolver` de siempre (`--account`, y si no, la principal), e `ImportSessions` ya recibe un `Target`. En el servidor un chat no pertenece a ninguna cuenta.

| Herramienta | Dónde vive el chat | Reanudar con otra cuenta | Rama (§4.2) |
|---|---|---|---|
| Claude Code | `<Home>/projects/<cwd codificado>/<id>.jsonl` y la carpeta `<id>/` [LOCAL] | Sí: son archivos locales y `claude --resume <id>` no comprueba la cuenta [DOC/LOCAL, acordado]. Cada línea lleva el `accountUuid` de quien la escribió, que se conserva; las nuevas llevan el de la cuenta nueva. Queda por probar que los bloques de razonamiento firmados de otra cuenta se acepten (**E7**) [?] | Nativa: `claude --resume <id> --fork-session` [DOC]. Sin conexión: copia con `sessionId` nuevo |
| Codex | `$CODEX_HOME/sessions/AAAA/MM/DD/rollout-…-<id>.jsonl` y su línea de `session_index.jsonl`; el SQLite lo reconstruye Codex [LOCAL] | Sí para los archivos [LOCAL, acordado]. Riesgo: los elementos `reasoning` con `encrypted_content` pueden estar ligados a la cuenta y que el servidor los rechace (**E8**) [?] | Nativa: `codex fork <id>` [DOC, `codex fork --help`]. Sin conexión: rollout nuevo con `session_meta.payload.id` nuevo |
| Antigravity | `conversations/<id>.db` (+`-wal`), `brain/<id>/` y `annotations/` [LOCAL] | **[?]** La CLI consulta al servidor que la conversación existe [DOC], así que probablemente esté ligada a la cuenta de Google | No se sabe |
| OpenCode | export e import nativos | Fuera de esta fase | — |

- **Mitigación de E7 y E8.** Si una prueba falla, el adaptador declara la transformación `DropForeignReasoning`: quitar el razonamiento cifrado o firmado de turnos ya cerrados, nunca el texto. Se aplica con `pathmap.JSONL` al importar en otra cuenta, con aviso. No se activa sin la prueba.
- **Plan para Antigravity (E4b).** En el VPS, con dos cuentas aisladas (`--gemini_dir`):
  1. Exportar de la cuenta A, importar en la B y lanzar `agy --conversation <id>`.
  2. Lo mismo con la cuenta A en otro equipo.
  3. Anotar si abre, si el servidor la rechaza y con qué mensaje.

  Hasta entonces, `push` acepta chats de agy con el aviso `WarnExperimental`, `pull` avisa de "solo con la misma cuenta de Google" y `handoff` no admite agy.

## 4. Grupo (`team`)

### 4.1 Autor y acceso

- Un grupo es un espacio con `kind: team` en un servidor al que todos los miembros entran por SSH, cada uno con su usuario o con uno compartido.
- La frase del grupo da la identidad del espacio: quien la tiene lee todo el grupo.
- `author` y `by` son nombre y equipo **declarados**, no una firma. Sirven para no pisarse, no para autenticar. El control de acceso real es SSH.

### 4.2 Bifurcar en vez de pisar

Una rama solo se crea cuando dos líneas se separaron (§2.4). La primera subida avanza la línea; la segunda se convierte en rama:

1. **Rama sin conexión, al subir o bajar (siempre disponible).** El adaptador implementa `SessionForker.PlanFork(acc, id, newID)` y devuelve un `fsplan.Plan`:
   - en Claude, un `Put` del `.jsonl` y de su carpeta con `Transform: pathmap.JSONL([["sessionId"]], idMapper)`;
   - en Codex, un rollout con el nombre y el `session_meta.payload.id` nuevos, más la línea de `session_index` con `AppendMissingLines`.

   `newID` es un UUID v4 de `internal/ids`. Lo ejecuta el `Installer`: nada se escribe fuera de `fsx` y el original no se toca. En el índice entra como chat nuevo, con `parent: {id, rev}` y el título "<título> · rama de <nombre>".
2. **Rama nativa, al retomar un chat ajeno.** `pull` de un chat cuyo último `by` no soy yo muestra como orden para continuar la del puerto `ForkResumer.ForkArgs` (`claude --resume <id> --fork-session`, `codex fork <id>`), no la de reanudar.
   - La herramienta elige el id nuevo. copysse lo descubre en el siguiente `push` como chat nuevo del mismo proyecto.
   - El `parent` se rellena si la herramienta lo anota y, si no, queda vacío.
   - Probar si `--fork-session` acepta además `--session-id <uuid>` (**E9**) [?]. Si lo acepta, copysse fija el id.

### 4.3 Privacidad

- **Consentimiento una vez por grupo.** Lo pide `team join` y `team init`, con una confirmación de peligro `domain.ConfirmTeamShare`: "Las personas del grupo podrán leer las conversaciones completas, incluidas las salidas de comandos y los archivos que el agente leyó". Se guarda en el estado local. Sin él, `push --team` falla.
- **Vista previa en cada subida al grupo** (`present.HubPushPreview`):
  - por chat: título, proyecto, tamaño, fecha y primer mensaje recortado;
  - **posibles secretos**: líneas que casan con los detectores de `infra/secretscan` (`sk-ant-`, `sk-`, `ghp_`, `AKIA`, `-----BEGIN`, `xox[bp]-`, asignaciones `*_TOKEN=`/`*_KEY=` y lecturas de `.env`), solo con el recuento y el tipo, nunca el valor;
  - que el chat lleva rutas de este equipo, con tu usuario;
  - qué se tapa, por tipo y con su recuento (`team_scrub`).
- **Lo que copysse tapa** en un grupo, y en un archivo con `session export --share`, es **lo que reconoce** (la lista completa, en §18.4): las instrucciones del agente, la memoria y los datos de la cuenta que la herramienta añade a los registros, y las lecturas y ediciones de CLAUDE.md, AGENTS.md y MEMORY.md. La carpeta `memory/` del proyecto no va. Con `--with-memory` y la confirmación de peligro `team_memory` viajan las instrucciones y la memoria; los datos de la cuenta se siguen tapando. Nunca van credenciales ni extensiones.
- **Lo que viaja tal cual** (§18.4): lo que escribas o pegues, la salida de los comandos, lo que el agente cite y las rutas. Los posibles secretos se cuentan y se avisan, pero **no se tapan**, salvo en los títulos y los primeros mensajes.
- **El manifiesto** va sin el nombre de este equipo, sin la carpeta personal y sin la cuenta. Sí lleva la carpeta del proyecto. Quién subió cada versión (`by`, nombre y equipo declarados) va en el índice del grupo.
- El espacio personal sigue la misma regla que `session export` sin `--share`: va todo, cifrado para ti.
- **Nota de seguridad (H3 de la revisión de la v0.3.0):** las compilaciones anteriores a la v0.3.0 tapaban menos de lo que prometían (§18.4). Lo que ya se compartió con un grupo sigue como se subió: quien lo bajó lo conserva, y en el servidor quedan sus versiones hasta que 5 nuevas las desplazan o se borra la conversación (`server chat rm`).

## 5. Pasar el trabajo (handoff)

### 5.1 Secuencia

1. **Punto de corte.** Si el chat está abierto (`Session.Running`, en Claude `sessions/<pid>.json`), se rechaza: "Cierra Claude Code en este equipo cuando termine su respuesta". La exportación ya corta una última línea a medias (`CutPartialLine`). Se anotan `log_size` y `log_sha` como base del chat.
2. **Comprobación del entorno remoto** (§5.4). Un error bloquea; un aviso se muestra y se sigue.
3. **Foto del proyecto** (§5.2): el commit temporal `S`, enviado al repositorio desnudo del servidor.
4. **Chat:** el `.copysse` del chat va por stdin de `ssh` a `copysse handoff accept`, una orden oculta que corre en el servidor. Allí se importa con `--cwd ~/copysse-work/<proyecto>-<h6>/<subdir>` en la cuenta `--remote-account`; las rutas se reescriben como siempre, también de Windows a Linux. Con la memoria del proyecto, porque es la misma persona.
5. **Cuenta, opcional** (§5.3).
6. **Arranque en tmux** (§5.5).
7. **Estado local** en `<config>/handoffs.json`: id `h-AAAAMMDD-HHMM-xxxx`, servidor, proyecto, herramienta, chat, `S`, la base del chat, la sesión tmux y lo que se instaló. Ese chat sale como "en el servidor" en `session list` y en la app.

### 5.2 Foto del proyecto: git por defecto

**Decisión:** un commit temporal enviado con `git push` **al servidor, nunca al `origin`**. La alternativa es `--snapshot rsync`, solo para carpetas sin git o cuando se quiere llevar todo.

- **Cómo:**
  1. Se usa un índice temporal (`GIT_INDEX_FILE` en un temporal), `git add -A` (incluye los archivos sin seguimiento que no están ignorados), `write-tree` y `commit-tree`. No se tocan ni el índice ni la rama del usuario.
     - **Sin historia por defecto** (auditoría M5 de la fase 3): `S` es un commit **sin padre** con el árbol de ahora. Así no viajan los commits locales sin subir ni lo que se borró de la historia (un secreto que se metió y se quitó). La vuelta no cambia: el bundle de vuelta es `B ^S` y `S` sigue siendo la base de la fusión.
     - **`--history`** (solo con git) lleva también la historia de la rama: `commit-tree -p HEAD`. La vista previa lo dice («la historia de la rama y lo que no tiene commit…» frente a «el estado actual sin historia…») y `--json` lo marca con `history` (en `data` y en `preview.handoff`).
  2. ~~`git push <destino>:.copysse-hub/repos/<proyecto>-<h6>.git S:refs/copysse/handoff/<id>`~~. Se cambió por un git bundle dentro del stdin de `handoff accept` (§17, decisión 1).
  3. En el servidor, `copysse handoff accept` crea `~/copysse-work/<proyecto>-<h6>` desde el bundle (con `fetch.fsckObjects`) y deja la rama `copysse/handoff` en `S`.
- **Por qué git:**
  1. Lleva lo que no tiene commit sin arrastrar `node_modules`, entornos virtuales ni binarios de otra plataforma, que en el servidor hay que instalar de todos modos.
  2. Funciona en Windows, que no trae rsync.
  3. Al volver da una **base exacta** (`S`) para una fusión a tres bandas real.
  4. No ensucia el remoto compartido ni la historia del usuario.
- **Lo que no lleva:**
  - Los archivos ignorados.
  - Los que suelen llevar secretos, aunque no estén ignorados (lista en §17, decisión 3, ampliada con las auditorías B3 y R2-3): `.env`, `.env.*`, `.env-*`, `.env_*`, `*.env`, `.envrc`, `.npmrc`, `.netrc`, `.pypirc`, `.git-credentials`, `.pgpass`, `.htpasswd`, `kubeconfig`, `.kube/config`, `.docker/config.json`, `.vault-token`, `.terraformrc`, `.s3cfg`, las llaves (`*.pem`, `*.key`, `*.p12`, `*.pfx`, `*.ppk`, `*.p8`, `*.jks`, `*.keystore`, `*.kdbx`, `id_rsa*`, `id_ed25519*`, `id_ecdsa*`, `id_dsa*`), las credenciales de nube (`credentials*`, `secrets*`, `secret.*`, `service-account*`, `service_account*`, `client_secret*` y `application_default_credentials*`) y el estado de Terraform (`*.tfstate`, `*.tfvars`). Antes se quitan del nombre las colas de una copia o un descifrado (`.bak`, `.old`, `.orig`, `~`, `.dec` y `.backup`): `credentials.json.bak` y `service-account.json~` también cuentan. Desde la segunda ronda de la revisión (R2-3), el código con esos nombres (`credentials.go`, `secrets.py`) también cuenta: como lo que crea el agente con ellos se retiene al volver (N-6), ser amplio no cuesta.
  - Todo eso solo va con `--with-file RUTA` (repetible), con la confirmación de peligro `with_file`. Un `--with-file` **no entra en la foto**: viaja aparte dentro del mismo stdin, se escribe allí con 0600 y **nunca vuelve** (la foto guarda la lista en `Snapshot.WithFiles` y la vuelta no los escribe nunca, también si el agente les hace commit). Se borra al volver.
  - Los submódulos se avisan y no se llevan.
  - Las rutas que git tomaría como pathspec mágico (`:!x`, `:(…)`) no se cuelan: todo `gitsnap` va con `GIT_LITERAL_PATHSPECS=1`.
- **git LFS:** un archivo de LFS sin cambios viaja como el **puntero** de `HEAD` (el oid y el tamaño coinciden), así que allí el agente ve el puntero, no el contenido: en el servidor no hay de dónde bajarlo. Uno **nuevo o cambiado** sin subir hace fallar la foto («haz commit de él con git lfs antes»): viajaría entero, fuera de LFS, y volvería así en la rama de vuelta. Sin el smudge (sin git-lfs o con `GIT_LFS_SKIP_SMUDGE`), el archivo es el propio puntero de `HEAD`, y eso tampoco es un cambio (B-2 de la revisión). La comprobación `lfs` lo avisa.
- **Filtros de cifrado:** un repositorio con un filtro de git que no sea `lfs` (git-crypt, transcrypt…) **no se puede pasar** (auditoría A3): sin el filtro, `git add` leería los archivos descifrados y viajarían en claro. Lo mismo con `--snapshot rsync`, que mira además **cada carpeta con `.git` del árbol** (un repositorio anidado o un submódulo, N-3 de la revisión): si uno cifra, la foto falla y el error nombra la carpeta. Un `.git` que git no puede leer (un submódulo copiado sin su `.git/modules`, una carpeta `.git` vacía o una fixture) ya no bloquea la foto con el error de git (R2-4): se miran sus `.gitattributes` y su `.git/info/attributes`, y solo falla si piden un filtro que no es `lfs`. El git del servidor sigue con todos los filtros anulados, porque allí el repositorio es ajeno.
- **rsync:** lleva el árbol entero salvo `.git`, lo ignorado (respeta `.gitignore`: el del repositorio o, sin git, los `.gitignore` del árbol; sin git instalado, no se filtra) y los que suelen llevar secretos, con un manifiesto de sha256 por archivo para poder volver (§5.7). Cada archivo lleva en su cabecera del tar (registro PAX `COPYSSE.sha256`) el sha256 del manifiesto, y el servidor lo toma como base aunque el archivo cambiara aquí entre la foto y el tar (N-5 de la revisión): así la vuelta no se queda imposible («falta … en la vuelta»); lo que se borró entretanto no viaja. Los archivos de LFS viajan enteros (en el árbol no hay punteros). No usa rsync (§17, decisión 2).

### 5.3 La cuenta en el servidor

`--auth auto|none|token|creds`, con `auto` por defecto:

- **auto:**
  - si la cuenta remota ya tiene sesión (`copysse auth status --json` allí), `none`;
  - si aquí hay una llave guardada, `token`;
  - si no, pregunta (`domain.ChoiceHandoffAuth`), con la recomendada marcada.
- **Opciones, en este orden:**
  1. **Llave de acceso (recomendada):** dura un año, no rota y no deja fuera a nadie. Se autoriza una vez en el navegador de este equipo.
  2. **Copiar mi sesión:** sin navegador, pero con el aviso `WarnCredsShared` reforzado: "mientras dure, uno de los dos equipos puede quedarse fuera".
  3. **"Iniciaré sesión yo allí".**
- Se envía con el `Auth.Send` que ya existe (carga por stdin). Al volver, lo instalado se olvida (`auth forget` remoto), salvo con `--keep-auth`.
- **Cómo quedó (fase 3 y su auditoría):**
  - Solo viaja la llave de acceso (§17, decisión 4). Mandarla es una **confirmación de peligro propia, `handoff_token`**, también cuando la elige `auto` (auditoría B2): `-y` no basta, hace falta `--accept handoff_token`. El aviso dice que mientras dure **cualquier programa que ejecute el agente allí (pruebas, dependencias) puede leerla** (I1).
  - La llave no se instala en la cuenta del servidor: llega a `handoffs/ID.token` (0600) y **`handoff run` la lee y borra el archivo al arrancar el agente** (auditoría A1). Desde ahí solo está en el entorno del agente: nunca en el disco, en la orden ni en el entorno de tmux. Si el agente se vuelve a lanzar en el panel, ya no la tiene (el error lo explica).
  - **`--keep-auth`** es otra confirmación de peligro, **`keep_auth`** (B1): la llave dura un año y quien entre en esa cuenta puede usarla. Como en el servidor ya no queda copia, este equipo, que la sigue guardando, la **reenvía por stdin a `handoff clean --keep-auth`**, que la instala en la cuenta de allí como `auth token install`. La vista previa lo marca como peligro y el resultado dice que sigue instalada y cómo quitarla (`copysse auth forget` allí; en la app, «quítala de esa cuenta en el servidor»). No vale con `--keep-remote` ni si no viajó ninguna llave.

### 5.4 Comprobación previa (`server check`; `handoff` la ejecuta siempre)

Devuelve `[]app.DoctorCheck` (`CheckOK`, `CheckWarn`, `CheckFail`), el mismo tipo que Diagnóstico:

| Id | Qué mira | Nivel si falla |
|---|---|---|
| `ssh` | conecta con `BatchMode=yes` (sin pedir nada) | fallo, código 5 |
| `os` | `uname -sm`: Linux o macOS | fallo |
| `copysse` | versión remota frente a la de aquí (§19.1): `missing`, `current`, `newer`, `outdated` o `unknown`. Falta, es más antiguo o no se sabe: `--install-copysse` sube el binario propio cuando coinciden SO y arquitectura y, si no, da el enlace de la versión publicada. Uno más nuevo no se toca | en `server check`, aviso (`copysse_outdated` si es más antiguo o no se sabe). En `handoff`, fallo si falta o si no lleva las correcciones de la auditoría (§17) |
| `tmux` | `tmux -V` ≥ 2.0 | fallo |
| `git` | remoto ≥ 2.20 y local ≥ 2.40 (`merge-tree --merge-base`; §17, decisión 9) | fallo |
| `agent` | `$SHELL -lc '<herramienta> --version'` (el PATH de una shell de login) y la misma versión menor que aquí | fallo si falta; aviso si es más antigua |
| `account` | sesión de `--remote-account` en el servidor | aviso (§5.3 lo resuelve) |
| `runtime.*` | según el proyecto: `package.json`/`.nvmrc` → node, `go.mod` → go, `pyproject.toml`/`requirements.txt` → python3, `Cargo.toml` → cargo, `Gemfile` → ruby; se compara la versión mayor | aviso |
| `space` | `df -Pk ~` ≥ máx(2 × tamaño de la foto + el chat, 1 GiB) | fallo |
| `ignored` | `.env*` u otros ignorados conocidos que no se envían | aviso |
| `busy` | ya existe la sesión tmux o la carpeta de trabajo de ese proyecto | fallo, código 7 (salvo `--replace`) |
| `perms` | `~/.copysse-hub` y la carpeta de trabajo con 0700 | aviso con arreglo (`chmod`) |
| `sudo` | el usuario del servidor puede hacerse root (uid 0, sudo, doas o un grupo equivalente; §14) | aviso de **peligro** |

`server check` y `handoff` devuelven además el estado de un vistazo (v0.4.0): `copysse {installed, path, version, here, outdated, state}`, `user {name, dedicated, can_root}`, `agents {}`, `tmux`, `git` y `free`. `outdated` es `null` si no se puede saber. También van con las comprobaciones de un código 6, si se llegó a preguntar al servidor.

Que el usuario no sea dedicado **no es una comprobación**: no bloquea ni sale en la lista. Sale en la vista previa del traspaso como el aviso `handoff_shared_user`, con su confirmación normal (§14, «Un usuario que ya existe»).

### 5.5 Arranque en tmux

- **Socket propio:** `tmux -L copysse -f /dev/null`. No toca la configuración ni las sesiones del usuario, ni las de SSHorus.
- **Nombre estable:** `copysse-<herramienta>-<proyecto>-<h6>`, saneado con `SafeFileBase`, de 48 caracteres como mucho. El mismo proyecto da siempre el mismo nombre.
- **Orden:** `new-session -d -s <nombre> -c <carpeta> -x 200 -y 50 -- <copysse> launch <comando> -- <ResumeArgs sin argv[0]>`.
  - `copysse launch` reutiliza el lanzador: carpeta de la cuenta y llave leída al arrancar.
  - Después se ejecuta `set-option remain-on-exit on` para poder ver el código de salida.
- **Para engancharse:** `ssh -t <destino> tmux -L copysse attach -t <nombre>`. Va en el JSON (`attach`). Lleva el mismo endurecimiento que el resto de ssh (`-a -x -o ClearAllForwardings=yes -o ForwardAgent=no…`) y sin multiplexar (auditoría M4): con `ForwardAgent yes` en `~/.ssh/config`, el agente del servidor podría usar tu agente ssh mientras estás enganchado.

### 5.6 Estado

`handoff status` hace una sola llamada `ssh` y devuelve:
- `state`: `running` si el agente está vivo en el panel, `stopped` si el panel terminó (con `exit_code`) o `missing` si no hay sesión;
- `last_activity` (`#{window_activity}`);
- `changes`: archivos distintos de `S`, según `git status --porcelain` en la carpeta de trabajo;
- el tamaño del chat y `attach`.

### 5.7 Traer de vuelta

1. Si `state = running`, se rechaza. Con `--stop` se espera a que el panel lleve 20 s sin actividad y se envían las teclas de `AgentQuitter.QuitKeys()`: en Claude `C-c C-c` [LOCAL]; en Codex, por verificar (**E10**) [?]. **Solo después de confirmar:** la vista previa (código 3) dice que el agente sigue trabajando y se cerrará (`preview.handoff.stop`), pero no le manda nada (la prueba en el VPS encontró que ya lo cerraba).
2. En el servidor, `copysse handoff pack <id>` crea `B`, un commit temporal de la carpeta de trabajo sobre su `HEAD` (con los commits que hiciera el agente encima de `S`), lo publica en `refs/copysse/back/<id>` y saca el `.copysse` del chat por stdout.
3. Aquí, `git fetch` de ese ref, y la rama local `copysse/vuelta-<id>` apunta a `B` para conservar la historia, pero sin lo sensible que el agente dejó sin commit: eso queda solo en `refs/copysse/sensibles/<id>` (R2-2 de la revisión; abajo).
4. **Fusión sin perder nada:**
   1. `L` es un commit temporal del árbol actual y se guarda como `refs/copysse/antes-de-volver/<id>/<n>` (respaldo de la vuelta `n`).
   2. `git merge-tree --write-tree --merge-base=S L B` da el árbol `T` y la lista de conflictos. Si el traspaso siguió tras una vuelta anterior (`Kept`), la base no es `S` sino la `B` de esa vuelta (N-4 de la revisión). `B` es la de la rama, **sin lo sensible sin commit** (R2-2): eso no se escribiría nunca, así que no entra en la fusión (no da conflictos falsos con un `.env` de aquí que nunca viajó) y se nombra en `Held` si el servidor lo trae distinto de aquí. Lo escrito no cambia: lo sensible se retenía igual.
   3. Se escribe `T` en el árbol de trabajo (añadidos, cambios y borrados respecto a `L`) **sin mover `HEAD` ni el índice**. Los cambios quedan sin commit, para que el usuario los revise. Lo que se escribió de verdad queda en el commit `W` (`refs/copysse/escrito/<id>/<n>`, con `L` y `B` como padres): `git diff --stat copysse/antes-de-volver/<id>/<n> copysse/escrito/<id>/<n>` lo enseña todo, también los archivos nuevos.
   4. Los conflictos quedan con marcas en sus archivos y se listan; salida con el código 4. Las marcas dicen `<<<<<<< aquí` y `>>>>>>> servidor (handoff ID)` (y `||||||| base` con `merge.conflictStyle=diff3`): `merge-tree` pone los hashes de los commits temporales y copysse los cambia en los archivos en conflicto (`gitsnap/git_labels.go`).
   5. Con rsync se hace lo mismo archivo por archivo con el manifiesto: si un archivo cambió en los dos lados, se queda el local y la versión del servidor se guarda como `<archivo>.servidor`.
5. **Chat:** si el local sigue igual que la base, se instala el del servidor con `Force` (respaldo de fsx). Si cambió aquí también, el local pasa a ser una rama (§4.2) y el del servidor ocupa el id original.
6. **Limpieza remota por defecto:** se cierra la sesión tmux y se borran la carpeta de trabajo, el repositorio desnudo, los `--with-file` y la cuenta instalada. `--keep-remote` y `--keep-auth` lo evitan.

**Cómo quedó la vuelta tras la auditoría de la fase 3:**
- **Lo que no se escribe aquí (git, M2, y N-1, N-6 y B-1 de la revisión):** lo que trae `B` y aquí está ignorado (`git check-ignore`) o tiene por medio algo que aquí no es una carpeta (un enlace: antes bloqueaba la vuelta), **los `.gitignore`** (uno nuevo con `*` escondería de `git status` lo que se escribe a su lado; sin escribirlos, las reglas de aquí no cambian y lo escrito se ve), lo que suele llevar secretos, los `--with-file`, los enlaces simbólicos (modo `120000`, también los de aquí que el servidor cambia o borra), los submódulos (`160000`) y los nombres que Windows o macOS normalizan **no se escriben** en el árbol de trabajo: se quedan solo en la rama `copysse/vuelta-<id>` (lo sensible sin commit, solo en `refs/copysse/sensibles/<id>`) y se nombran en `Held` (`data.held[]` en `--json`; «No se escribieron aquí…» en el texto). La revisión es con `git diff --stat copysse/antes-de-volver/<id>/<n> copysse/escrito/<id>/<n>` (`data.backup_ref` y `data.written_ref`; en la app, sin `--stat`), que enseña también lo nuevo; `git diff <L>` no lo enseñaba y `git status` no enseña lo ignorado. El `fetch` y el `bundle verify` van con `fsckObjects`.
- **Lo que el agente crea con un nombre sensible (N-6 de la revisión) se retiene, no se pierde:** `handoff pack` ya no lo deja fuera (solo los `--with-file`, que ya están aquí): con git va en `B` y se nombra en `Held`; con rsync, va a la carpeta de retenidos. Se eligió retener frente a «listar y no limpiar sin confirmación» porque así el trabajo nunca se pierde en silencio, nada nuevo hay que confirmar y no se escribe en el árbol de trabajo.
- **La rama de vuelta no lleva secretos (R2-2 de la segunda ronda):** aquí, cada archivo sensible que cambia de `B` a su primer padre (lo que el agente dejó sin commit) se devuelve a como estaba en él, en un commit con los mismos padres que `B`. La rama `copysse/vuelta-<id>`, `refs/copysse/back/<id>`, el padre de `W` y la base de la próxima vuelta apuntan a ese commit; `B` entero queda solo en `refs/copysse/sensibles/<id>` (`data.sensitive_ref`), fuera de `refs/heads`, así que un `git push --all` o un `git merge` de la rama no lo publican. El texto lo nombra: «…solo están en la rama …, y los que suelen llevar secretos, solo en refs/copysse/sensibles/<id>». Lo que el agente hizo commit es su historia y sigue en la rama. **Un archivo ya seguido aquí** (en `HEAD` o en la base `S`) **no cuenta como sensible al volver**, tampoco en `Held`: ya viajó en la foto y está en la historia, así que retenerlo no protege nada y solo esconde trabajo; el cambio del agente a `internal/auth/credentials.go` seguido se escribe y va en la rama, y un `credentials.json` nuevo se retiene. Con rsync no hay «seguido»: lo sensible se retiene siempre. Se hace aquí y no en `pack`: no cambia lo que viaja y vale con cualquier copysse del servidor.
- **rsync (A2, y N-2 y N-6 de la revisión):** antes de planificar se valida el manifiesto de vuelta entero: cada clave es una ruta válida (también contra los nombres que normalizan Windows y macOS: punto o espacio al final, `GIT~1`, caracteres invisibles), no es un `--with-file` y cada archivo que cambia viene en el tar con el sha256 anunciado. Lo que no se puede escribir sin riesgo **se retiene**, como con git: lo nuevo, cambiado o borrado allí que aquí está ignorado (`node_modules/.bin/jest`) o dentro de un submódulo de aquí, los `.gitignore`, lo sensible y lo que pasaría por un enlace (antes, esto último bloqueaba la vuelta, y un submódulo hacía morir `check-ignore`: R2-6) no se escriben ni se borran en el proyecto; se nombran en `Held` y lo del servidor se copia, con 0600 y sin ejecución, a una carpeta de copysse fuera del proyecto (`<estado>/retenidos/<id>-<fecha>-<aleatorio>`, `data.held_dir`; un nombre único, para que dos vueltas en el mismo segundo no choquen, R2-7). Nadie la borra por el usuario: el texto lo dice («bórrala cuando los hayas revisado»). La base de la próxima vuelta es el manifiesto del servidor salvo en lo retenido, que sigue con la base de antes (R2-1): si no, un archivo ignorado aquí que el servidor anunciara igual entraría en la base y, «borrado» en la vuelta siguiente, se apartaría al respaldo. Lo que se pisa tiene respaldo de fsx.
- **Solo la conversación del traspaso (M1):** el paquete de vuelta tiene que traer exactamente `rec.Chat`; si trae otra, no se trae nada (`integrity`).
- **La memoria, aparte (M1):** al ir se guarda el sha de la memoria del proyecto (`MemorySHA`). Si al volver trae líneas o archivos nuevos, se pide la **confirmación de peligro `memory`** con cuántas líneas y qué archivos son nuevos (las líneas se cuentan pero no se enseñan). Un «no» trae todo lo demás sin la memoria (`data.memory: "skipped"`); sin cambios, `unchanged`; aceptada, `installed`.
- **El servidor que se queda (A1):** con `--keep-remote`, el traspaso **sigue guardado aquí como `Kept`**: `handoff status` lo enseña («ya lo trajiste, pero el servidor se quedó como estaba») y otro `handoff back` trae lo nuevo y lo limpia. Lo mismo si el agente siguió trabajando allí después de empaquetar (I3): `clean` compara con lo que vio `pack` (`Packed`) y, si algo cambió, no borra nada (código 7). Desde la revisión, `Packed` guarda la **huella del contenido** (con git, el árbol de la carpeta de trabajo; con rsync, el sha256 del manifiesto ordenado) y no solo cuántos archivos cambiaron, y si no se puede calcular, `clean` también es `busy`: sin carpeta de trabajo no hay nada que perder.
- **La vuelta siguiente parte de lo traído (N-4 de la revisión):** tras una vuelta que deja el traspaso vivo (`--keep-remote` o el camino `busy`), la foto guardada aquí (`HandoffRecord.Snapshot`) pasa a ser la de esa vuelta: con git, `B` (que sigue en el repositorio como padre de `W`); con rsync, su manifiesto. Así lo ya traído que el servidor sigue cambiando no da conflictos falsos. Con rsync, el servidor guarda las rutas que ya mandó distintas de su base (`Sent`) y las manda siempre: la base de aquí puede ser la de cualquier vuelta anterior (si una vuelta falló aquí, no se movió), y así el tar lleva lo que cambia respecto a cualquiera de ellas. Cada vuelta tiene su respaldo (`antes-de-volver/<id>/<n>`) y su `W`: ya no se pisan.
- **Limpieza (A1, M3, B4):** `clean` borra **la llave lo primero** y sigue aunque falle un paso (la carpeta de solo lectura que deja `go mod download` se abre antes de borrarla); el estado se borra solo al final, así que repetir `handoff back` termina la limpieza (con `Returned` ya no pregunta nada al servidor). La purga de la conversación se queda **dentro de la carpeta de trabajo**: su carpeta de proyecto entera en la cuenta (las conversaciones, la memoria y los checkpoints), las líneas de `history.jsonl` de esa carpeta y, en Codex, las de `session_index.jsonl`; nunca una copia de la conversación en otro proyecto del servidor. Si allí había otras conversaciones (tras `/clear`), se avisa (`handoff_others`): se borran con ella y no vuelven. `~/.claude.json` no se toca (§17, decisión 16). **Sin carpetas vacías** (prueba en el VPS): mirar el servidor (`inspect`, `state`) ya no crea `~/copysse-work` ni `<almacén>/handoffs`; la limpieza quita con `rmdir` (nunca borra lo que tengan dentro) `~/copysse-work` si queda vacía y la carpeta que contenía una carpeta borrada por la purga (`~/.claude/projects`, `file-history/`…), no la de un archivo suelto (`sessions/`); y, sin sesiones en `-L copysse`, el socket de tmux (tmux lo deja al cerrarse). `<almacén>/handoffs/` se queda: es parte del almacén, como `spaces/`, y quitarla mientras empieza el traspaso de otro proyecto le haría fallar. Los respaldos de fsx de la cuenta (`~/.local/state/copysse/backups/`) también: son de esa cuenta, no del traspaso.

```mermaid
sequenceDiagram
  participant U as Usuario (este equipo)
  participant C as copysse local
  participant S as Servidor (ssh)
  U->>C: copysse handoff vps
  C->>C: punto de corte (chat cerrado, base del registro)
  C->>S: server check (una llamada ssh, BatchMode)
  S-->>C: comprobaciones (DoctorCheck[])
  C->>U: vista previa y confirmación (y --with-file si hay)
  C->>C: commit temporal S (índice temporal)
  C->>S: git push S → repos/<p>.git refs/copysse/handoff/<id>
  C->>S: ssh copysse handoff accept < paquete del chat (+ archivos)
  S->>S: clonar en ~/copysse-work, importar el chat (--cwd)
  C->>S: auth send (llave), si hace falta
  S->>S: tmux -L copysse new-session copysse-<h>-<p> … --resume <id>
  C->>C: handoffs.json (en el servidor)
  Note over U,S: … el agente trabaja; status y attach por SSHorus …
  U->>C: copysse handoff back
  C->>S: ssh copysse handoff pack <id> (commit B + chat por stdout)
  C->>S: git fetch refs/copysse/back/<id>
  C->>C: merge-tree S/L/B → árbol de trabajo; conflictos → código 4
  C->>C: importar el chat (o rama si también cambió aquí)
  C->>S: limpieza (tmux, carpeta, repositorio, cuenta)
```

## 6. Puertos y paquetes nuevos

```go
package app // ports_hub.go, ports_handoff.go

type ServerRepo interface { // infra/serverrepo: servers.json en sys.ConfigDir(), 0600
    ListServers(ctx context.Context) ([]domain.Server, error)
    SaveServer(ctx context.Context, s domain.Server) error
    RemoveServer(ctx context.Context, name string) error
}
type RemoteExec interface { // infra/remote: el ÚNICO sitio que lanza ssh
    Exec(ctx context.Context, s domain.Server, argv []string, in io.Reader, out io.Writer) (exit int, err error)
}
type HubReader interface { // infra/hub
    Head(ctx context.Context, s domain.Server, space string) (domain.HubHead, []byte, error) // índice cifrado
    Fetch(ctx context.Context, s domain.Server, space string, objs []string, put func(obj string, r io.Reader) error) error
}
type HubWriter interface {
    Commit(ctx context.Context, s domain.Server, space string, c HubCommit) (rev int, err error) // ErrHubStale, ErrHubLocked
}
type HubAdmin interface {
    Spaces(ctx context.Context, s domain.Server) ([]domain.SpaceInfo, error)
    InitSpace(ctx context.Context, s domain.Server, info domain.SpaceInfo, wrappedKey []byte) error
    SpaceKey(ctx context.Context, s domain.Server, space string) (wrapped []byte, err error)
}
type SpaceCipher interface { // infra/secret (age X25519)
    NewSpaceKey() (identity, recipient string, err error)
    Seal(recipient string, src io.Reader, dst io.Writer) error
    Open(identity string, src io.Reader, dst io.Writer) error
}
type HubState interface { // infra/hubstate: estado (§2.4), llaves 0600 y consentimiento
    Load(ctx context.Context, server, space string) (domain.SyncState, error)
    Save(ctx context.Context, server, space string, st domain.SyncState) error
}
// Opcionales del adaptador (app.As):
type SessionLogger interface{ SessionLog(ctx context.Context, acc domain.Account, id string) (string, error) }
type SessionForker interface{ PlanFork(ctx context.Context, acc domain.Account, id, newID string) (*ForkPlan, error) }
type ForkResumer interface{ ForkArgs(acc domain.Account, id string) (argv, env []string) }
type AgentQuitter interface{ QuitKeys() []string }
// Traspaso:
type Snapshotter interface { // infra/gitsnap (git o rsync)
    Snapshot(ctx context.Context, root string) (domain.Snapshot, error)
    Push(ctx context.Context, root string, snap domain.Snapshot, dst GitRemote) error
    FetchBack(ctx context.Context, root string, src GitRemote, ref string) (string, error)
    Merge3(ctx context.Context, root, base, ours, theirs string) (domain.MergeResult, error)
}
type RemoteProbe interface { // infra/remote, una sola llamada ssh
    Probe(ctx context.Context, s domain.Server, req ProbeRequest) ([]DoctorCheck, error)
}
```

**Casos de uso:**
- `app.Servers`: `Add`, `List`, `Remove` y `Check`.
- `app.Hub`: `Push`, `Pull` y `List`. La tabla de §2.4 está en `hub_sync.go`, que es pura y sin E/S.
- `app.Team`: `Init`, `Join` y `List`.
- `app.Handoff`: `Start`, `Status`, `Back`, y `Accept` y `Pack` para el lado remoto.

Se construyen con `NewX(deps)`, que devuelve `ErrMisconfig` si falta algo, y reciben el `Confirmer` por llamada (§6.3). Los tipos puros van en `domain/hub.go` y `domain/handoff.go`.

**Lo que se reutiliza, sin copiar nada:**
- **Empaquetar e importar:** `Sessions.ExportSessions` e `ImportSessions`, con `--cwd`, `pathmap`, respaldo y rollback. Un objeto del almacén es exactamente un `.copysse` cifrado.
- **Escribir:** solo `Installer`/`fsx`, también las ramas sin conexión (`PlanFork` devuelve `fsplan`).
- **ssh:** `infra/remote` sale de `transport.SSH`, y `Send` y `Receive` pasan a usarlo. `remoteQuote` y el `--` delante del destino siguen en un único sitio. Fuera de Windows usa `ControlMaster=auto`, `ControlPersist=60` y `ControlPath` en la carpeta de ejecución de copysse; en Windows, sin multiplexar.
- **Cifrado:** `SecretVault` envuelve la identidad con la frase de paso; `secretwrite` escribe las llaves locales.
- **Varios:** git endurecido y `Runner` de `infra/sys`; `launcher` para arrancar en tmux; `present` para todo el texto.

**Archivos:**
- `internal/infra/{remote,hub,hubstate,serverrepo,gitsnap,secretscan}`;
- `internal/app/{servers,hub_*,team,handoff_*}.go`;
- `internal/present/{hub,handoff,team}*.go`;
- `internal/present/jsonv1/`: los tipos JSON estables y su codificador, sin lógica;
- `cmd/copysse/{server,hub,team,handoff}.go`, finos;
- `internal/desktop/bindings_hub.go`.

`archcheck` cubre los paquetes nuevos y `contracttest` añade los contratos de `SessionForker` (ida y vuelta: la rama abre con el id nuevo y el original no cambia) y `SessionLogger`.

## 7. CLI primero

**Reglas comunes:**
- `--json` imprime **un solo objeto** en stdout y nunca pregunta. Implica `BatchMode=yes` y que no hay terminal. También si falla por una opción mala: el sobre de error (`code:"usage"`) y el código 2. Lo cumplen las órdenes del servidor, `account ls` y `session export`; en estas dos, antes era solo texto y código 1.
- `-y` acepta las confirmaciones normales (`session_rm`, `ext_push`, `handoff`, `handoff_shared_user`, `handoff_back`, `install_copysse`, `fix_perms`, `create_key`…). Las de peligro (`team_share`, `with_file`, `creds_shared`, `replace`, `server_chat_rm`, `unverified_delivery`, `server_stop`, `runs_code`…) necesitan `--accept ID[,ID]` en cualquier modo, para que SSHorus las enseñe antes; `-y` y una tubería nunca las aceptan. En `ext` pueden contestarse también en una terminal de verdad. `--accept` vale también para las normales, pero hay que nombrarlas **todas**: desde la v0.3.0, con un usuario que no es dedicado, `handoff --json --accept handoff` sin `-y` da el código 3 hasta que lleva también `handoff_shared_user`.
- Cada elección tiene su opción; en `--json` sin ella se toma la recomendada y se informa en `chosen`.
- La frase de paso se pide en la terminal o, con `--passphrase-stdin`, se lee de la entrada estándar.
- El servidor es `--server NOMBRE`: si se omite, se usa el único configurado o el marcado por defecto.

```json
{"v":1,"ok":true,"cmd":"push","data":{…},"warnings":[{"code":"creds_shared","text":"…"}]}
{"v":1,"ok":false,"cmd":"push","error":{"code":"needs_confirmation","text":"…"},"preview":{…},"confirm":[{"id":"team_share","danger":true,"text":"…"}]}
```

| Código | Significa |
|---|---|
| 0 | hecho (las ramas automáticas salen como aviso `forked`) |
| 1 | error general |
| 2 | uso incorrecto (opciones) |
| 3 | falta confirmación: el JSON trae `preview` y `confirm` |
| 4 | hecho, pero con conflictos que resolver a mano (`handoff back`) |
| 5 | no se pudo conectar (ssh 255, huella del servidor o autenticación) |
| 6 | entorno remoto incompleto (comprobaciones con fallo) |
| 7 | servidor ocupado (candado) o traspaso ya en marcha |
| 8 | integridad (sha, descifrado o índice más antiguo) |
| 130 | cancelado |

**`copysse server add NOMBRE DESTINO [--hub-dir RUTA] [--bin RUTA] [--default] [--passphrase-stdin] [--json]`.** `DESTINO` es `usuario@host` o un alias de `~/.ssh/config`. Comprueba, crea el almacén si no existe y crea o abre el espacio personal.
```json
{"v":1,"ok":true,"cmd":"server add","data":{"name":"vps","target":"leo@vps.example","default":true,"space":"personal","created":false}}
```
**`copysse server ls [--json]`**
```json
{"v":1,"ok":true,"cmd":"server ls","data":{"servers":[{"name":"vps","target":"leo@vps.example","default":true,"spaces":["personal","acme"]}]}}
```
**`copysse server show [--server S] [--team EQUIPO] [--versions ID] [--json]`** y **`copysse server chat rm ID[@VERSIÓN]... [--server S] [--team EQUIPO] [--dry-run] [-y] [--accept server_chat_rm] [--json]`** (§18).
```json
{"v":1,"ok":true,"cmd":"server show","data":{"server":"vps","target":"ana@vps.example","working":{"handoffs":[]},"stored":[{"server":"vps","space":"personal","team":false,"rev":19,"size":812345,"chats":[{"tool":"claude","id":"7f3c…","title":"Arreglar el login","project":{…},"author":"ana@pc","by":"ana@pc","parent":null,"rev":14,"ref":"claude:7f3c…@14","versions":5,"size":812345,"stored_size":3456789,"pushed_at":"2026-11-29T18:02:11Z","status":"up_to_date","local_account":"default"}]}]}}
{"v":1,"ok":true,"cmd":"server chat rm","data":{"server":"vps","space":"personal","team":false,"rev":20,"removed":[{…,"status":"local_only"}],"freed":3456789}}
```
**`copysse account ls [-t H] [--json]`** y **`copysse session export … [--share] [-y] [--accept IDS] [--json]`** (§18).

**Órdenes de la v0.4.0** (sus datos, en §19 y en [API_v0.4.0.md](API_v0.4.0.md)):
```
copysse server sessions [--all] [--server S] [--json]
copysse server session attach ID [--print] | stop ID [--accept server_stop] | rm ID [--dry-run]
copysse server account ls | rm ID [--dry-run]
copysse server chat show ID[@N] [--team EQUIPO] [--from N] [--limit N]
copysse push --account --no-delivery-passphrase …   ·   copysse pull --account --delivery ID --no-delivery-passphrase …
copysse ext push | pull | remote ls|show|rm …
copysse device | device rename NOMBRE
```
**`copysse server rm NOMBRE [--purge] [-y] [--json]`.** Con `--purge` borra también `~/.copysse-hub` del servidor (conversaciones, cuentas y skills; la pregunta las nombra), con confirmación de peligro.
```json
{"v":1,"ok":true,"cmd":"server rm","data":{"name":"vps","purged":false,"local_keys_removed":2}}
```
**`copysse server check NOMBRE [--project DIR] [-t H] [--remote-account C] [--install-copysse] [--json]`**
```json
{"v":1,"ok":false,"cmd":"server check","error":{"code":"env_incomplete","text":"falta tmux en el servidor"},"data":{"copysse":{"installed":true,"path":"/home/copysse/.local/bin/copysse","version":"v0.3.1","here":"v0.4.0","outdated":true,"state":"outdated"},"user":{"name":"copysse","dedicated":true,"can_root":false},"checks":[{"id":"tmux","level":"fail","text":"tmux no está instalado","fix":"sudo apt install tmux"},{"id":"runtime.node","level":"warn","text":"node 18 allí, 22 aquí"}]}}
```
**`copysse push [ID...] [--all] [--project DIR] [--team EQUIPO] [-t H] [--account C] [--with-memory] [--dry-run] [-y] [--accept IDS] [--json]`.** Sin ID sube los chats del proyecto que cambiaron desde la última sincronización; `--all`, los de todos los proyectos.
```json
{"v":1,"ok":true,"cmd":"push","data":{"server":"vps","space":"personal","rev":19,"pushed":[{"tool":"claude","id":"7f3c…","title":"Arreglar el login","rev":5,"size":812345}],"forked":[],"unchanged":3}}
```
**`copysse pull [ID...] [--list [--remote | --local]] [--from AUTOR] [--team EQUIPO] [--project DIR] [--cwd DIR] [-t H] [--account C] [--dry-run] [-y] [--json]`.** Por defecto, los chats del proyecto actual. El proyecto se reconoce por el remoto git o, si no hay, por el nombre, y la carpeta es la raíz local más `subdir`. `--list` no descarga nada; `--remote` y `--local` (§18) solo van con él, y no juntos.
```json
{"v":1,"ok":true,"cmd":"pull","data":{"installed":[{"tool":"codex","id":"0193…","account":"default","by":"ana@ana-mbp","resume":["codex","fork","0193…"]}],"forked":[{"id":"7f3c…","new_id":"a1b2…","reason":"diverged"}]}}
```
**`copysse handoff SERVIDOR [ID] [--project DIR] [-t H] [--account C] [--remote-account C] [--auth auto|none|token|creds] [--snapshot git|rsync] [--with-file RUTA]... [--replace] [--dry-run] [-y] [--accept IDS] [--json]`.** Sin ID, el chat más reciente del proyecto.
```json
{"v":1,"ok":true,"cmd":"handoff","data":{"id":"h-20261124-1830-9f2e","server":"vps","tool":"claude","chat":"7f3c…","snapshot":"3c9d1e0","workdir":"~/copysse-work/copysse-4be2a1","tmux":"copysse-claude-copysse-4be2a1","attach":["ssh","-t","--","vps","tmux","-L","copysse","attach","-t","copysse-claude-copysse-4be2a1"],"auth":"token"}}
```
**`copysse handoff status [SERVIDOR] [--project DIR | --all] [--json]`**
```json
{"v":1,"ok":true,"cmd":"handoff status","data":{"handoffs":[{"id":"h-20261124-1830-9f2e","project":"copysse","state":"running","last_activity":"2026-11-24T19:41:02Z","changes":5,"chat_size":4012334,"attach":["ssh","-t","--","vps","tmux","-L","copysse","attach","-t","copysse-claude-copysse-4be2a1"]}]}}
```
**`copysse handoff back [SERVIDOR] [--project DIR] [--stop] [--keep-remote] [--keep-auth] [-y] [--json]`**
```json
{"v":1,"ok":false,"cmd":"handoff back","error":{"code":"conflicts","text":"2 archivos con conflictos"},"data":{"applied":7,"conflicts":["cmd/copysse/cli.go","go.sum"],"branch":"copysse/vuelta-h-20261124-1830-9f2e","backup_ref":"refs/copysse/antes-de-volver/h-20261124-1830-9f2e","chat":"replaced","cleaned":true,"held":[]}}
```
Los ejemplos de `handoff` son los del diseño: lo que sale de verdad (`--history`, `history`, `held`, `kept`, `keep_auth`, `memory` y el `attach` con el endurecimiento de ssh) está en §17.
**`copysse team init EQUIPO [--server S] [--name TU_NOMBRE] [--passphrase-stdin] [--accept team_share] [--json]`**
```json
{"v":1,"ok":true,"cmd":"team init","data":{"team":"acme","server":"vps","member":{"name":"mael","device":"fedora-pc"}}}
```
**`copysse team join EQUIPO [--server S] [--name TU_NOMBRE] [--passphrase-stdin] [--accept team_share] [--json]`**
```json
{"v":1,"ok":true,"cmd":"team join","data":{"team":"acme","server":"vps","members":3,"chats":12}}
```
**`copysse team ls [--server S] [--json]`**
```json
{"v":1,"ok":true,"cmd":"team ls","data":{"teams":[{"team":"acme","server":"vps","members":["mael","ana","luis"],"chats":12,"consent":true}]}}
```

## 8. App de escritorio

> **v0.4.0:** lo de abajo es el diseño de las fases 1 a 3. Desde la v0.4.0 todo eso está en el menú **Servidor** (pestañas Sesiones, Conversaciones, Skills, Cuentas, Estado y Grupos), en Inicio y en Llevar y Traer. Lo vigente: [UX_DESKTOP.md](UX_DESKTOP.md).

Nuevo grupo en la barra lateral, **"Tu servidor"**, con las pantallas siguientes. Siguen los principios de UX_DESKTOP.md: palabras del usuario, apartados numerados, un botón que dice lo que hace y un panel "Qué pasará después".

- **Mi servidor:** tarjetas de servidores y "Conectar un servidor". Apartados:
  1. "Dónde está": `usuario@equipo` o el nombre de `~/.ssh/config`.
  2. "Comprobación": se hace sola, con la lista al estilo de Diagnóstico.
  3. "Frase de tu espacio": dos veces si es nuevo, una si ya existe, con "No se guarda: la necesitarás en cada equipo nuevo".

  Botón: "Conectar servidor".
- **Conversaciones en tu servidor:** una lista con insignias en palabras del usuario: "Solo aquí", "Solo en el servidor", "Más nueva aquí", "Más nueva en el servidor", "Al día" y "Se separaron: se guardará como copia aparte". La barra de acciones lleva "Subir 3" y "Bajar 2", y el selector "Dónde: Mi espacio · Grupo acme". Nunca se dice "fork" ni "rev".
- **Pasar el trabajo al servidor:**
  1. Proyecto y conversación. Si está "abierta ahora", sale desactivada con "Ciérrala cuando termine su respuesta".
  2. Servidor, con la comprobación automática. Lo que falla dice qué instalar allí.
  3. Tu cuenta allí: "Ya tiene sesión" · "Llave de acceso (recomendado)" · "Copiar mi sesión (uno de los dos puede quedarse fuera)" · "Iniciaré sesión yo".
  4. Qué se lleva: "Tu código, con N cambios sin guardar en git", "La conversación «…»" y "No se lleva: .env — Añadir…", esto último con confirmación de peligro.

  Botón: "Pasar el trabajo al servidor". Éxito: "El trabajo sigue en vps", con "Abrir en SSHorus" (si está instalado) o "Copiar comando para verlo".
- **Inicio** gana la tarjeta "En el servidor": proyecto, herramienta, "en marcha desde hace 2 h · 5 archivos cambiados", y "Traer de vuelta".
- **Traer de vuelta:** un diálogo con "Lo que va a pasar": "Se traen 7 cambios y la conversación. Lo que cambiaste aquí se conserva; si los dos tocasteis lo mismo, lo marcamos para que elijas". Con conflictos, el éxito los lista con "Abrir carpeta".
- **Grupo:** "Crear grupo" o "Unirme a un grupo" (servidor, nombre, frase y tu nombre). La primera vez sale el consentimiento de peligro con "Entiendo el riesgo". Después, los miembros y cuántas conversaciones hay.

**Puente** (DESKTOP_BRIDGE.md):
- `Servers()`, `HubList(server, space)`, `TeamList()` y `HandoffStatus()`;
- `StartServerUse` (antes `StartServerAdd`), `StartServerCheck`, `StartPush`, `StartPull`, `StartHandoff`, `StartHandoffBack`, `StartTeamInit` y `StartTeamJoin`, con la frase de paso en un campo de contraseña;
- un evento nuevo, `op:progress {opId, step, total, text}`, para los pasos del traspaso.

Los DTO salen de los mismos tipos que `jsonv1`.

## 9. Integración con SSHorus

- **Qué consume** (siempre `--json` y comprobando `v == 1`):
  - `copysse version --json`, que hay que añadir;
  - `server ls`;
  - `server check --project`;
  - `handoff` en dos fases: sin `-y`, que da código 3 con `preview` y `confirm`; SSHorus lo muestra y repite con `-y --accept …`;
  - `handoff status --all`;
  - `handoff back`.
- **Cómo encuentra el servidor:** casa `server ls[].target` con su alias de `~/.ssh/config` o con `usuario@host:puerto`. Si copysse no lo tiene, ofrece "Conectar con copysse" (`server add … --passphrase-stdin`).
- **Botón "Pasar este proyecto al servidor"**, en la pestaña local de un asistente (SSHorus sabe la carpeta y la herramienta):
  1. Si el asistente sigue abierto, ofrece "Cerrar al terminar y pasar", que escribe `/exit` en su propia pestaña.
  2. Llama a `handoff`.
  3. Abre una pestaña del servidor enganchada con el `attach` del JSON.
- **En esa pestaña:** "Traer de vuelta" llama a `handoff back` y muestra los conflictos.
- **Cambio en SSHorus:** su tmux usa el socket `-L sshorus`, con nombres `sshorus-<id>`. Hace falta un modo "enganchar sesión externa" que acepte **solo** `-L copysse` y nombres `^copysse-[a-z0-9-]{1,48}$`.
- **Reparto:** SSHorus no lee los archivos de copysse ni los de las herramientas. copysse lleva el estado; SSHorus conecta y muestra.

## 10. Seguridad y riesgos

- **Rotación del refresh token.** Con "Copiar mi sesión", la misma sesión está en dos sitios y la primera renovación deja fuera al otro.
  - Por eso el traspaso recomienda la llave de acceso.
  - Al volver se olvida lo instalado.
  - Mis cuentas ya marca "sesión cerrada" y Diagnóstico da la pista para volver a copiarla.
- **Secretos en los chats.** Las conversaciones contienen salidas de comandos y archivos leídos.
  - En el almacén van siempre cifradas.
  - En el grupo, con la vista previa de §4.3.
  - Durante un traspaso, el código, el chat y la cuenta están **en claro en el servidor**, porque el agente corre allí. El servidor tiene que ser de confianza: un usuario propio, el disco cifrado si se puede, y la limpieza por defecto al volver.
  - **En un archivo:** `session export` para tus equipos lleva los registros tal cual. Con `--share` (§18.4) pasa por los mismos filtros que un grupo. Los dos tapan lo que reconocen, no todo.
- **Usuario que no es dedicado (§14).** Como almacén, el riesgo es bajo: allí no se ejecuta nada y todo va cifrado. Al pasar el trabajo, el agente corre como ese usuario y **puede leer todo lo suyo** (llaves ssh, otros proyectos, archivos de la shell). Se avisa y se confirma aparte (`handoff_shared_user`, normal); que pueda hacerse root sigue siendo un aviso de peligro distinto.
- **Borrar del servidor (§18.3)** es irreversible y lo ejecuta el servidor. El título, el proyecto, el autor y los tamaños de lo borrado siguen, cifrados, en los 10 últimos índices. Como con las entregas de cuenta (§13.3), uno comprometido puede quedarse con una copia de los objetos cifrados, que no puede abrir.
- **Entrega de cuenta sin frase (v0.4.0, §19.2).** Quien entre en uno de tus equipos conectados, o robe la llave de tu espacio, y tenga acceso al servidor puede abrirla mientras no caduque, y también **dejar una suya** en su lugar. Por eso al traerla hay que nombrarla por su id y confirmar `unverified_delivery`: lo que dice de quién es y cuándo se subió no se puede comprobar. El servidor solo sigue sin poder abrirla.
- **Skills en el servidor (v0.4.0, §19.4).** Son código: solo van al espacio personal, instalar lo que ejecuta se confirma siempre viéndolo, y una carpeta que es un plugin no se instala sin `--allow-plugin` (EXTENSIONES.md §6). El buscador de secretos reconoce patrones; no es una garantía.
- **Parar procesos del servidor (v0.4.0, §19.3).** Solo del mismo usuario, nombrados con su hora de inicio y comprobados otra vez allí; SIGTERM, nunca SIGKILL. Ante la duda (no se sabe qué traspasos hay, dos conversaciones dicen el mismo pid), no se para nada.
- **`.env`:** nunca sale por defecto. Con `--with-file` se pide una confirmación de peligro, se escribe con 0600 y se borra al volver.
- **La llave durante un traspaso (auditoría I1 de la fase 3).** Mientras dura, la llave está en el entorno del agente, y **todo lo que ejecute el agente allí puede leerla**: los tests, los `postinstall`, las dependencias del proyecto (`/proc/PID/environ` del agente y de sus hijos, que son el mismo usuario). No aparece en `ps`, en `tmux show-environment` ni para otros usuarios. Es inherente a usar la llave en el servidor; por eso mandarla es de peligro (`handoff_token`) y el aviso lo dice. Para acotarlo, `handoff run` borra su archivo al arrancar (§5.3): no queda en el disco.
- **El copysse del servidor** (`--install-copysse`, auditoría B5) lee la llave: el script de instalación es fijo, comprueba que `$HOME`, `~/.local` y `~/.local/bin` son carpetas de verdad del usuario que nadie más puede escribir (si no, código 3: «arréglalo con chmod go-w allí») y que el **sha256** de lo que llegó es el del binario de aquí (si no, `integrity`), y solo entonces lo pone en su sitio con `mv`.
  - `$HOME` se resuelve con `cd -P`, así que puede ser un enlace (p. ej. a `/data/yo`); `~/.local` y `~/.local/bin` no (revisión B-6).
  - **Ninguna de las tres puede tener una ACL** (revisión R2-5): con una ACL, los bits de grupo de `ls -l` son la máscara y no dicen quién escribe. Se rechaza si `ls -ld` enseña el `+` o, si hay `getfacl` (un `ls` de busybox no lo enseña), si tiene alguna entrada con nombre (`user:X:` o `group:X:`, también las `default:`). El aviso dice «arréglalo con `chmod go-w` y `setfacl -b` allí».
  - La escritura de grupo vale solo con el **grupo privado** del usuario (`umask 002` en las distribuciones con un grupo por usuario), y solo si se puede asegurar: el grupo de la carpeta es su grupo principal, se llama como él, es el **único** grupo con ese gid y no tiene miembros (`getent group`, enumerado), y no es el principal de nadie más (`getent passwd`, donde además tiene que salir el propio usuario).
    - Las listas tienen que estar enteras: en `/etc/nsswitch.conf`, `passwd` y `group` (e `initgroups`, si está) solo pueden usar `files`, `systemd` o `altfiles`. `sss` vale solo si sssd no corre (sin `/var/lib/sss/pipes/nss`): con `enumerate = false`, `getent` no lista lo de sssd y podría esconder a otro usuario con ese grupo. LDAP, NIS, winbind o una línea que no se entiende no valen. Sin `nsswitch.conf` (musl), cuentan los archivos.
    - Sin `getent`, o ante cualquier duda, no vale: el arreglo es `chmod g-w`. La escritura de otros y una carpeta de otro dueño no valen nunca.
- **Temporales del servidor (B4):** las carpetas `handoffs/in-*` (de un `accept` o un `pack`) se borran al terminar. Si la orden murió (SIGKILL, OOM, reinicio), la siguiente orden del servidor las barre: dentro podían quedar la llave, la foto y la conversación en claro. Desde la v0.4.0 llevan una marca y un candado que su proceso tiene cogido (`infra/scratch`), así que se barren en cuanto queda libre; las de una versión anterior, sin marca, cuando llevan una hora sin cambios y tienen la forma exacta (`in-accept-CIFRAS`, `in-ID-CIFRAS`, 0700, sin enlaces). Lo demás se deja.
  - Mientras la orden vive, además toca su carpeta cada 5 minutos, para que no se la lleve el barrido de un copysse anterior, que solo mira la antigüedad (revisión B-4).
  - `accept` guarda el estado antes que la llave (`handoffs/ID.json` y después `ID.token`). Y el barrido borra también las llaves sin estado de más de una hora, las de un `accept` que murió entre las dos (revisión B-7).
- **Permisos en el servidor:** `umask 077` en cada orden, 0700 en las carpetas y 0600 en los archivos. `server check` los revisa y ofrece `chmod`. Nada en `/tmp`.
- **SSH:** se usa el `ssh` del sistema, con su `known_hosts`. Nunca se pasa `StrictHostKeyChecking=no`. Con `--json`, `BatchMode=yes`: si haría falta preguntar algo, sale con el código 5 y la pista.
  - **Sin reenvíos** aunque `~/.ssh/config` los pida (auditoría M2): cada `ssh` lleva `-a -x -o ClearAllForwardings=yes -o ForwardAgent=no -o ForwardX11=no -o Tunnel=no -o PermitLocalCommand=no`, `ConnectTimeout=10` y `ServerAliveInterval=15`/`ServerAliveCountMax=3`. Así un servidor caído da error en unos segundos en vez de quedarse en «Comprobando…».
  - `remote.Exec` nunca multiplexa (`ControlMaster=no`, `ControlPath=none`); la conexión de administrador de `server setup` va siempre por ahí. Solo las órdenes del almacén, ya como `copysse@HOST`, usan `ExecShared` con `ControlPersist`.
  - El entorno del `ssh` hijo sale de una **lista blanca** (`remote/env.go`), no de una lista negra. `auth send` lleva las mismas opciones.
  - Para los ProxyCommand de nube o con proxy pasan `HTTP(S)_PROXY`, `NO_PROXY` y `ALL_PROXY` (en mayúsculas y en minúsculas) y los prefijos `AWS_` y `CLOUDSDK_`. **Nunca** pasa un nombre que contenga SECRET, TOKEN, PASSWORD o ACCESS_KEY: las llaves de AWS del entorno son también las de Claude Code con Bedrock, y con un `SendEnv` llegarían al servidor. Quien use AWS SSM o gcloud IAP debe tener las llaves en un perfil o en `credential_process` (aws-vault), no en el entorno.
- **Inyección:** el script remoto es fijo, los argumentos están validados y citados, los datos van solo por stdin y hay `--` delante del destino.
- **Integridad:**
  - los objetos se verifican por sha256 antes de descifrarlos;
  - age autentica el contenido;
  - el paquete revalida sus sha256 al extraer;
  - un índice con una `rev` menor que la vista es un error (código 8).
- **Grupo:** la llave es compartida y no hay permisos por chat. Quien sale del grupo conserva la frase (pregunta 3). El autor es declarado.
- **Repositorio:** la foto nunca va al `origin` ni toca la rama ni el índice del usuario. Antes de volver se guarda una referencia de respaldo.

## 11. Plan de implementación por fases

**Prueba de base (`make test-ssh`, etiqueta `sshit`):**
- un contenedor `lscr.io/linuxserver/openssh-server`, como en SSHorus, con `tmux` y `git` instalados;
- `claude` y `codex` **falsos** en el PATH remoto, que anotan su argv y escriben un `.jsonl` o un rollout;
- dos HOME locales que simulan dos equipos;
- sin contenedor, los tests se saltan con un mensaje.

Cada fase termina con `make lint-strict` en verde, cobertura ≥ 80 % en `app` e `infra`, revisión de arquitectura y la prueba real en el VPS (con SSHorus por MCP).

**Fase 1, servidor y chats personales (CLI y después app; 2-3 h).** `infra/remote` (con `transport.SSH` migrado), `serverrepo`, `hub`, `hubstate`, X25519 en `secret`, `server add|ls|rm|check`, `push` y `pull` (con `--list`), `jsonv1` y los códigos de salida. En la app, Mi servidor y Conversaciones en tu servidor.
- **Aceptación:**
  - subir en A, bajar en B y reanudar con el `claude` falso;
  - dos subidas a la vez desde A y B: una avanza y la otra queda como rama, sin perder líneas;
  - `grep` del título y del proyecto en `~/.copysse-hub` no encuentra nada;
  - permisos 0700 y 0600;
  - matar el proceso a mitad de la confirmación deja `HEAD` coherente;
  - un `HEAD` más antiguo da el código 8;
  - con el candado ocupado más de 15 s, el código 7;
  - Vitest de las dos pantallas.
- **VPS:** subir desde este equipo y bajar desde Windows (rutas reescritas).

**Fase 2, chat sin cuenta y grupo (2-3 h).** `SessionForker` y `ForkResumer` en Claude y Codex, `team init|join|ls`, consentimiento, `secretscan` y la vista previa. En la app, la pantalla Grupo.
- **Aceptación:**
  - contrato de rama: el id nuevo abre y el original no cambia;
  - `pull` de un chat ajeno da la orden de rama;
  - sin consentimiento, `push --team` falla;
  - la memoria no sale sin `--with-memory`;
  - los detectores encuentran los secretos de las fixtures sin mostrarlos.
- **Pruebas reales:**
  - **E7:** Claude, reanudar con otra cuenta un chat con razonamiento;
  - **E8:** Codex, lo mismo con `encrypted_content`;
  - **E9:** `--fork-session` junto con `--session-id`;
  - **E4b:** agy (§3).

**Fase 3, pasar el trabajo (3-4 h).** `gitsnap` (git y rsync), `RemoteProbe`, `handoff`, `status` y `back`, `handoff accept|pack` en remoto y `AgentQuitter`. En la app, el asistente, la tarjeta de Inicio y Traer de vuelta.
- **Aceptación en el contenedor:**
  - la foto lleva los archivos sin seguimiento y no los ignorados;
  - el índice y la rama locales no cambian;
  - la sesión tmux tiene el nombre estable y el `claude` falso recibe `--resume <id>` en la carpeta de trabajo;
  - cambios en los dos lados dan el código 4 con las marcas, y el respaldo `antes-de-volver` existe;
  - la limpieza deja el servidor sin carpeta, sin repositorio y sin cuenta;
  - un chat abierto aquí se rechaza;
  - los `--with-file` llegan con 0600.
- **Prueba real E10:** `--stop` con Codex.
- **VPS:** traspaso real con Claude y una llave de acceso, verlo con SSHorus y traerlo de vuelta.

**Fase 4, SSHorus (1-2 h, en su repositorio).** `copysse version --json`, el modo de enganche externo, los tres botones y las pruebas con un `copysse` falso que devuelve los JSON de §7.
- **Aceptación:** el flujo de dos fases muestra la vista previa y las confirmaciones de peligro antes de `--accept`.

## 12. Preguntas abiertas

1. **¿La identidad del espacio, envuelta con una frase de paso en el servidor (§2.2)?** La alternativa son llaves por dispositivo, con aprobación desde otro equipo. *Recomendación:* la frase de paso. Reutiliza `SecretVault`, añadir un equipo es escribirla una vez y el servidor solo podría atacarla sin conexión contra scrypt con 12 caracteres o más.
2. **¿Limpiar el servidor por defecto al traer de vuelta** (carpeta, repositorio y cuenta)? *Recomendación:* sí. Menos tiempo con el código y la cuenta expuestos. Se pierde la ventaja de que el siguiente traspaso suba solo lo nuevo; `--keep-remote` la conserva.
3. **¿Quitar a alguien de un grupo en esta fase?** Hace falta una llave nueva, volver a cifrar todo y repartir la frase nueva. *Recomendación:* no. Por ahora, documentarlo: "crea un grupo nuevo y sube allí". La rotación queda para cuando haya un grupo real.
4. **Si E7 o E8 fallan, ¿quitar el razonamiento cifrado o firmado al reanudar con otra cuenta?** *Recomendación:* sí, automático y con aviso. Solo en turnos cerrados y solo al importar en una cuenta distinta de la que lo escribió. El texto de la conversación no se toca.
5. **¿Que `server check --install-copysse` suba el propio binario al servidor (`~/.local/bin/copysse`)?** *Recomendación:* sí, con confirmación y solo cuando coinciden SO y arquitectura; si no, dar el enlace de la versión publicada. Sin copysse en el servidor no hay traspaso, y pedir que lo instalen a mano rompe el flujo de un solo botón.

## 13. Decisiones del usuario (2026-11-25)

Las cinco preguntas de §12 se aceptan con la recomendación: frase de paso, limpieza por defecto al volver, sin quitar miembros en esta fase, quitar el razonamiento cifrado con aviso si E7/E8 fallan, y `--install-copysse` con confirmación.

El usuario pide además **compartir la sesión (la cuenta) por el servidor**, no solo los chats, con la seguridad como prioridad. Normas de esta función, que entra en la **fase 1**:

1. **Almacén aparte.** Las credenciales van en `credenciales/` del espacio personal. Nunca se mezclan con los chats y **nunca van a un grupo**: `push --account --team` es un error de uso.
2. **Doble cifrado, por defecto.** (Hasta la v0.3.1, obligatorio. El usuario lo hizo **opcional y encendido por defecto** el 2026-11-30: ver el cambio abajo.) El paquete de la cuenta (el `SecretPayload` actual) se cifra con la identidad del espacio **y además** con una frase de paso de entrega que se pide en cada subida y en cada bajada. Esa frase no se guarda en ningún sitio, ni en el llavero: así, si alguien obtiene la frase del espacio, sigue sin poder sacar las cuentas.
   - **Cambio de la v0.4.0.** `push --account --no-delivery-passphrase` sube la entrega cifrada solo con la llave del espacio, con su confirmación de peligro (`no_delivery_passphrase`; con `--keep`, también `keep_no_passphrase`) que dice lo que se pierde. Lo demás no cambia: caduca, es de un solo uso, nunca va a un grupo, y los archivos `.copysse-auth` siguen llevando frase siempre.
   - **Al bajarla hay que pedirla así** (`pull --account --delivery ID --no-delivery-passphrase`), con la confirmación de peligro `unverified_delivery`. Una entrega sin frase **nunca se elige sola**: si entre lo pendiente hay alguna, sin id es un error de uso que las nombra. Que lleve o no frase tiene que ser lo que se pidió, en los dos sentidos. Si no, quien robara la llave del espacio podría cambiar tu entrega con frase por una suya sin frase (degradación; AUDITORIA_v0.4.0.md, M1 del servidor). Detalle, en §19.2.
3. **Un solo uso y caducidad.** Por defecto la entrega se borra del servidor en cuanto se instala bien en otro equipo (`pull --account` la consume) y caduca a las 24 h (`--ttl` entre 1 h y 7 d). Cada orden contra el servidor borra antes lo caducado. `--keep` la deja para varios equipos, con una confirmación de peligro aparte.
   - **Solo con un servidor honesto (auditoría B3).** El borrado tras el uso y el borrado por caducidad los ejecuta el servidor. Uno comprometido puede guardar una copia del archivo cifrado, aunque sin las dos frases no la puede abrir. Por eso se recomiendan TTL cortos y, en Claude, la llave de acceso (`claude setup-token`), que se puede revocar sin tocar la cuenta. La caducidad sí la comprueba también el cliente contra `ExpiresAt`, que va autenticado, así que una entrega caducada no se instala aunque el servidor no la haya borrado.
4. **Confirmación de peligro** al subir y al bajar, que explica: "quien tenga el servidor y las dos frases puede usar tu cuenta" (sin frase de entrega, lo que se pierde) y lo de la rotación del refresh token.
5. **Llave de acceso recomendada.** Para Claude, la recomendación es `claude setup-token` (oficial y no rota). Si se sube "Copiar mi sesión", se avisa de que uno de los dos equipos se quedará fuera en la próxima renovación. Codex mantiene la semántica de *mover*.
6. **Registro de entregas** dentro del índice cifrado: equipo de origen, equipo que la consumió y fecha. `copysse server account ls` (o `server ls --accounts`) lo muestra y `server account rm ID` borra una entrega. Nunca incluye valores secretos.
7. **Los secretos nunca pasan por argv ni por el entorno de procesos hijos**, ni aparecen en `--json`, en los registros ni en los mensajes de error. Se escriben con el escritor único `secretwrite` (0600/ACL). Los buffers se ponen a cero tras usarlos donde Go lo permite.
8. **Pruebas obligatorias:**
   - `grep` de un token de prueba en el servidor, en los registros y en la salida `--json` no encuentra nada;
   - la entrega consumida desaparece;
   - la entrega caducada no se puede bajar y se borra;
   - una frase de entrega incorrecta no revela nada;
   - una entrega sin frase no se instala sin id, sin la opción o sin `unverified_delivery`; una con frase no se abre como si no la llevara, ni al revés;
   - `--team` con cuenta falla.

## 14. Usuario dedicado en el servidor

Requisito del usuario (2026-11-25): en el servidor, copysse trabaja con un **usuario Unix dedicado**, nunca con el usuario personal ni con el administrador.

**Cambio del 2026-11-29:** un usuario normal **que ya existe** es una opción de primera clase, con el mismo nivel que el dedicado (abajo, «Un usuario que ya existe»). El dedicado sigue siendo lo recomendado para pasar el trabajo, y root y el administrador siguen sin ser buena idea.

**`copysse server setup ADMIN@HOST [--user copysse] [--name NOMBRE] [--key RUTA] [--hub-dir RUTA] [--default] [--passphrase-stdin] [-y] [--accept IDS] [--json]`**

1. **Llave local.** Usa `--key`, o `~/.ssh/copysse_ed25519`, o la primera de las de ssh por defecto (`id_ed25519`, `id_ecdsa`, `id_rsa`…). Si no hay ninguna, ofrece crear `~/.ssh/copysse_ed25519` (ed25519, `ssh-keygen`), con la confirmación normal `create_key`. El comentario de la llave pública se sustituye por `copysse`: viaja como argumento y no debe llevar nada del usuario.
2. **Una sola conexión como administrador** para saber cómo hacerse root (`setup sudomode`: `root`, `nopasswd`, `password` o `none`; con `--json`, con `BatchMode`).
3. **Vista previa y confirmación de peligro `server_setup`**, que solo se acepta con `--accept server_setup`. La vista previa muestra la orden como root (`ssh -- ADMIN@HOST sudo -S -p '' sh -c '<script>' setup provision copysse .copysse-hub '<llave>' 0|1 '<script del usuario>'`; el `0|1` es `--adopt`).
4. **Contraseña de sudo:** se pide en la terminal o, con `--passphrase-stdin`, es la primera línea de la entrada estándar (la segunda, la frase del espacio). Viaja **solo por la entrada estándar de ssh** a `sudo -S -p ''`: nunca en argv ni en el entorno. SSHorus puede dársela igual, por stdin.
5. **Root solo toca la cuenta, nunca su contenido** (auditoría A1; `internal/infra/hub/setup.sh`, embebido; argumentos validados en Go y otra vez en el script):
   - crea el usuario (`useradd -m` o `adduser -D`) con `/bin/bash` o `/bin/sh` y GECOS `copysse`, que marca las cuentas creadas por copysse;
   - le deja la contraseña en `*`: no se puede entrar con contraseña, y la llave sí funciona (con `!`, algunos sshd sin PAM rechazan también la llave);
   - lo saca de los grupos que equivalen a root (`sudo`, `wheel`, `admin`, `root`, `docker`, `lxd`, `incus`, `incus-admin`, `libvirt`, `libvirtd`, `disk`, `microk8s`, `kmem`, `shadow` y `staff`; `server check` no cuenta `staff` en macOS, donde lo tienen todos los usuarios) y comprueba con `LC_ALL=C sudo -n -l -U` y con las reglas de doas (`/etc/doas.conf`, `/etc/doas.d/*.conf`) que no pueda hacerse root. La comprobación de sudo **falla de forma segura**: solo cuenta como «sin sudo» la respuesta explícita «not allowed» o «may not run sudo». Un sudoers roto, o LDAP o SSSD caídos, dan «privilegiada»;
   - si después de quitarle los grupos todavía puede hacerse root (por su grupo principal o por una regla de sudo o de doas que la nombra), para con el código 34, antes de tocar la contraseña. El servidor no se registra;
   - `loginctl enable-linger` si existe (para que tmux sobreviva en la fase 3); si no puede, avisa.
   - **Lo de dentro del home lo hace el propio usuario** con `setup_user.sh` (embebido), lanzado con `runuser -u`, o con `setpriv` de util-linux (el de busybox no cambia de usuario), o con `su -s /bin/sh`; sin ninguno, código 32. La carpeta, el almacén y la llave le llegan por stdin, y su salida no llega al administrador: root lee como mucho 64 bytes, y el código de salida le llega por un archivo propio. Tiene un tope de 60 s (`timeout -s KILL`, si está disponible), así que otro proceso del usuario no puede colgarlo ni llenarle la memoria (código 35). Un candado `~/.copysse-setup.lock`, con un temporal `authorized_keys.tmp.$$`, impide que dos preparaciones a la vez pierdan una llave (código 36). Deja el home, `~/.ssh` y el almacén en 0700 exacto (sin el setgid que pone `adduser -D`) y `authorized_keys` en 0600. La línea es `restrict,pty <llave> copysse` (hace falta OpenSSH 7.2 o posterior): se quitan las líneas antiguas con la misma llave y se conservan las demás. Ese script tampoco sigue enlaces (código 25).
   - Después, root **comprueba sin seguir enlaces y sin escribir** (`find -maxdepth 0 -type -user -perm` y `[ -L ]`) el tipo, el dueño y los permisos de cada parte (códigos 25 y 26).
   - Es **idempotente** sobre una cuenta marcada: le quita los grupos secundarios de administración, le bloquea la contraseña y revisa la llave, y lo dice.
   - La prueba `internal/sshit/setup_race_test.go` hace de atacante: el usuario alterna `.copysse-hub`, `.ssh` y `authorized_keys` entre «no existe» y un enlace a una carpeta o archivo de root mientras root repite la preparación 300 veces. El canario de root sigue intacto, y con `--hub-dir a/b` y `~/a` enlace también.
6. **Registra el servidor** como `copysse@HOST` con esa llave (`Server.Identity`, que se pasa a ssh con `-i` e `IdentitiesOnly=yes`) mediante `server add`, que comprueba que la llave entra y crea o abre el espacio personal. Si ya estaba registrado con el mismo destino, no hace nada más.
7. **Resumen** (también en `--json`): usuario creado o no, llave añadida, contraseña bloqueada, sudo, linger, carpeta y si se registró.

A partir de ahí `push`, `pull`, las cuentas y, después, `handoff` usan `copysse@HOST`. `server add` sigue existiendo para servidores ya preparados y para un usuario que ya existe.

**Un usuario que ya existe (v0.3.0).** `copysse server add NOMBRE usuario@host [--identity LLAVE]` (en la app, «Usar un usuario que ya tengo», `StartServerUse`) entra con un usuario normal, sin administrador. En el servidor solo crea la carpeta del almacén; no cambia nada más.
- **Como almacén** no hay avisos por no ser dedicado. `server check` sigue marcando como peligro que pueda hacerse root.
- **Al pasar el trabajo** (`app/handoff_shared.go`), si no consta como dedicado, la vista previa lleva `SharedUser` (`preview.handoff.shared_user: true` en `--json`, que solo sale si es cierto) y el aviso `handoff_shared_user`, y se pide **aparte** la confirmación del mismo id. Es **normal** (`-y` o `--accept handoff_shared_user`), no de peligro: el usuario lo eligió, y el sudo ya se avisa como peligro.
- **Cómo se sabe que es dedicado:** la sonda (`hub probe`) imprime `dedicated=1` solo si en `/etc/passwd` la cuenta con ese nombre **y** ese uid tiene el GECOS exacto `copysse`, la marca que pone root en `server setup` (al crearla o al adoptarla). Es `ServerFacts.Dedicated`. El nombre del usuario no cuenta.
- **Si no se sabe, cuenta como no dedicado:** una cuenta de LDAP o de macOS, que no está en `/etc/passwd`, o una de la primera versión de la fase 1 sin adoptar.
- **No es una garantía:** un usuario puede ponerse esa marca él mismo (`chfn`). Solo le quitaría el aviso a él; las comprobaciones de seguridad no la miran para dar permiso.
- **`setup --user X` sobre una cuenta ajena** (código 29) ahora dice, además de cómo adoptarla, cómo usarla tal cual (`server add`).
- **Sin `enable-linger`:** `server add` no toca la cuenta. Si el servidor cierra los procesos al desconectarse, tmux no sobrevive hasta que el administrador lo active.
- Los grupos no cambian: un grupo siempre vive en `copysse-<grupo>`.

**Cuentas que ya existen** (auditoría M1). `--user X` nunca «repara» una cuenta que no es de copysse:
- **Nunca valen**, ni con `--adopt`:
  - root o un uid fuera de `UID_MIN`–`UID_MAX` de `/etc/login.defs`, por defecto 1000–60000 (código 27);
  - el propio administrador, por `SUDO_USER` o porque coincide con el `usuario@` del destino (28);
  - una cuenta con contraseña, también `!hash` (30);
  - una cuenta que puede hacerse root por grupo, sudo o doas (31).
- **La marca no exime de nada.** Un usuario puede ponerse el GECOS `copysse` él mismo con `chfn`, así que una cuenta marcada **con contraseña** también da 30. Una cuenta de copysse nunca la tiene.
- **Cuenta ajena y limpia:** sin `--adopt`, solo se informa (29) y no se toca nada. Con `--adopt` (confirmación de peligro `adopt_user`, que solo vale con `--accept`), se marca con GECOS `copysse` **al final**, cuando todo lo demás ha salido bien (33 si falla). Si algo falla antes, la cuenta queda sin marcar.
- **`--json`:** `foreign_user` y `unsafe_user` (también para el 34), los dos con salida 1, y el campo `user_adopted`. El mensaje dice cómo adoptarla desde la terminal y cómo usarla sin adoptarla; la app de escritorio enseña solo lo segundo («Usar un usuario que ya tengo»).
- **Migración:** las cuentas que creó la primera versión de la fase 1 (`15c0bc4`) no llevan la marca, así que hay que adoptarlas una vez con `--adopt`.

**`server check`** comprueba además que el usuario del servidor no pueda hacerse root: uid 0, los grupos de la lista anterior, `sudo -n -l` con privilegios o doas (`doas -n true`, `doas -C`). Si puede, sale un **aviso de peligro** (`"danger":true`), porque un agente que corra allí podría usarlo. Límite conocido: un sudo que pide contraseña no se distingue de «sin sudo» sin la contraseña; un usuario sin contraseña, como el dedicado, nunca podría usarlo.

**Lo que se ve de ese usuario (v0.4.0).** `server check` y la pestaña Estado dicen si es dedicado y si puede hacerse root, y qué copysse tiene. `server sessions` enseña los traspasos, las conversaciones y los `claude` o `codex` abiertos **de ese mismo usuario**; con uno que no es dedicado, también los que abriste tú a mano. Nunca los de otros, y nunca en el servidor de un grupo (§19.3).

**Grupos (hechos en la fase 2, §16).** Un usuario dedicado por grupo, `copysse-<grupo>`, con la llave de cada miembro en su `authorized_keys` limitada con `restrict,command="sh -c '<hub.sh>' hub \"$SSH_ORIGINAL_COMMAND\"…"` (el script del almacén se instala allí y la orden original se valida dentro): un miembro solo puede usar el almacén del grupo, sin shell, sin reenvíos y sin pty. Añadir o quitar un miembro es añadir o quitar su línea (con el mismo `server setup`, en modo grupo). La frase del grupo sigue siendo la que da la identidad del espacio (§4).

## 15. Estado de la fase 1 (2026-11-25)

Hecho: backend, CLI y app de escritorio (Mi servidor, Conversaciones en tu servidor, «Por mi servidor» en Llevar mi cuenta y «Desde mi servidor» en Traer mi cuenta; UX_DESKTOP.md y DESKTOP_BRIDGE.md, «Ampliación: servidor propio»), sobre esta API (`app.Servers`, `app.Hub`, `present`, `present/jsonv1`).

**Órdenes:** `server setup|add|ls [--accounts]|rm [--purge]|check`, `push` y `pull` (con `--list`, `--dry-run`, `--all`, `--from`, `--cwd`), `push --account` y `pull --account`. Todas con `--json` (un solo objeto `v:1`), `-y`, `--accept` y los códigos de §7 (0, 1, 2, 3, 5, 6, 7, 8 y 130; el 4 llega con `handoff back`).

**Paquetes:**
- `internal/infra/remote` (ssh: el único que lo lanza; `transport.SSH` lo usa, también para `auth send`, con las mismas opciones de §10), `infra/hub` (`hub.sh`, `setup.sh`, cliente, objetos locales), `infra/hubstate` (llaves, estado y medida de registros), `infra/serverrepo` y `sys.Projects`;
- `secret.Space` (X25519 y envoltura scrypt) y `secret.Passphrases`;
- en `app`: `Servers` (`servers*.go`), `Hub` (`hub*.go`) y `ConfirmGate`; puertos en `ports_hub.go` y `ports_setup.go`;
- en los adaptadores: `SessionLogger` y `SessionForker` de Claude y Codex;
- `present/hub.go`, `present/servers.go` y `present/jsonv1`;
- en `cmd/copysse`: `server.go`, `hub.go` y `hub_run.go`;
- pruebas: `internal/sshit` (`make test-ssh`) y pruebas con un ssh falso en `make test`.

**Decisiones que cambian el diseño:**
- **Índice autenticado.** age con destinatario X25519 no autentica a quien cifra, y el destinatario es público (`space.json`): el propio servidor podría fabricar un índice y objetos que se descifrarían bien. Dentro de `index/<rev>.age` va el índice con un HMAC-SHA256 cuya llave sale de la identidad del espacio (HKDF-SHA256 sobre sus 32 bytes, no sobre el texto bech32: `secret/space_mac.go`); el índice fija el sha256 de cada objeto y de cada entrega. Además, el índice lleva su `rev` y su espacio, que tienen que coincidir con HEAD: así no se puede reutilizar un índice viejo con otro número.
- **La base se mide en este equipo** (§2.4): al instalar se reescriben las rutas, así que la prueba «extiende la base» se hace con los bytes locales. Con eso, «extiende» y «se reescribió» llevan a lo mismo, y basta comparar tamaño y sha256 (`LogStatter.LogStat(path)`, sin prefijo). Un chat que está en los dos lados sin base local se da por igual si los bytes coinciden con los que subió el servidor; si no, se separaron.
- **Ramas desde la fase 1.** Lo exige la aceptación (dos subidas a la vez). `SessionForker` ya está en Claude y Codex. La rama se crea **antes** de confirmar: copia con id nuevo, instalación de H en el id original (con respaldo) y estado guardado; después se sube como chat nuevo con `parent`. Si la subida falla, el siguiente `push` sube la rama sin crear otra.
- **Objetos que sobran:** se borran los que el índice nuevo ya no nombra (las versiones más allá de las 5 de cada chat), no los que faltan en los 10 últimos índices. Nadie baja versiones antiguas, solo la última.
- **Puertos:** `RemoteExec` está definido donde se consume (`infra/hub.Exec`), no en `app`. `RemoteProbe` es `HubProber` y devuelve hechos (`ServerFacts`); los niveles los decide `app`. `Fetch` deja los objetos ya verificados en una carpeta, en lugar de un callback. Hay además `HubCreds`, `ObjectFiles`, `SpaceKeys`, `Passphrases`, `ProjectProber`, `LocalSSHKeys` y `ServerProvisioner`.
- **Formato de las órdenes remotas:** cada respuesta empieza tras la marca `@@copysse-hub-1@@`, para descartar lo que imprima un `.bashrc` ruidoso. `fetch` devuelve `"<sha> <tamaño>"` y los bytes (sin tar), y `commit` sube un tar plano (nombres validados al crearlo y al moverlos). `init` recibe la llave envuelta por stdin y el destinatario como argumento. Las órdenes necesitan una shell de login de la familia sh (sh, bash, zsh o fish): con csh no funcionan.
- **Candado:** además de los 120 s, un candado sin `owner` durante 5 s se da por abandonado (quien lo crea escribe el dueño enseguida). La espera de 15 s es `hub.Client.LockWait`. En sshit es de 1 s: se fija al compilar con `-ldflags -X …/compose.lockWait`, nunca con una opción ni con el entorno.
  - El dueño se escribe con `set -C` (noclobber) y se comprueba en el acto.
  - Un candado abandonado se aparta con `mv lock lock.stale.$$` y solo se borra si su dueño es el mismo abandonado que se vio; si es uno nuevo, vuelve a su sitio (auditoría B2).
  - Antes de escribir el índice y HEAD se comprueba que el candado sigue siendo propio (`held`), y `unlock` solo borra el candado propio.
- **Entregas de cuenta:** `credenciales/<caducidad unix>-<sha256>.age`. El servidor solo sabe la caducidad por el nombre, y cada orden borra antes lo caducado y las subidas a medias de más de 1 h. `pull --account` **aparta** la entrega con un `mv` atómico antes de bajarla, así que solo un equipo puede tomarla; si algo falla (frase incorrecta, instalación cancelada), vuelve a su sitio, y al instalarla bien se borra. Una entrega que el servidor ya borró se marca como caducada en el registro.
- **Sello de la entrega** (auditoría B5): la capa interna, la que se abre con la frase de entrega, lleva `{format, delivery:{id, expires_at}, payload}`. Al bajarla se exige que el id, la caducidad, la herramienta y el modo coincidan con los del índice: el servidor no puede cambiar una entrega por otra ni alargar su vida. Una frase de entrega igual a la del espacio se rechaza: se comprueba abriendo `key.age` con ella, lo que cuesta un scrypt 2^20 en cada `push --account`.
- **Objetos con tamaño** (auditoría B1): `FetchObjects` recibe el nombre y el tamaño que da el índice. Exige ese tamaño exacto (más de 0 y como mucho 4 GiB) y un total de como mucho 16 GiB.
- **Destino de un proyecto** (auditoría B4): la subcarpeta que viene del índice se rechaza si lleva `\`, `:`, NUL o `..`, si es absoluta o si es un nombre reservado de Windows (`filepath.IsLocal`). Después se comprueba con `filepath.Rel`. El error es de integridad y sugiere `--cwd`.
- **Paquetes en claro:** cada uno va en su propia carpeta temporal, que se borra en cuanto se cifra o se instala, también si hay un error o con Ctrl+C (código 130), SIGHUP o SIGQUIT. La CLI ignora SIGPIPE, y la app de escritorio se cierra limpia con SIGTERM o SIGHUP. Para lo que no se puede capturar (SIGKILL, un corte de luz), cada carpeta lleva dentro una marca y un candado que su proceso tiene cogido (`infra/scratch`): la CLI y la app barren al arrancar las `copysse-hub-*`, `copysse-import-*`, `copysse-ext-*` y `copysse-ignorados-*` del usuario que llevan la marca y cuyo candado quedó libre, sin esperar. Una carpeta que solo se parece (`copysse-ext-mi-copia`) no se toca: sin marca solo se barren, como en la v0.3.1, las `copysse-hub-CIFRAS` (0700, sin enlaces dentro) si nada ha cambiado en una hora. Sin seguir enlaces. Con `nohup`, SIGHUP no corta nada.
- **Subcarpeta que no vale en un `pull`:** ese chat se salta con un aviso (`skipped` y `chat_skipped` en `--json`; en la app, en el resultado) y los demás se instalan. Para bajarlo: `copysse pull ID --cwd CARPETA`.
- **Capacidad `hub`:** `domain.Capabilities.Hub` dice qué herramientas pueden llevar conversaciones al servidor: hoy Claude Code y Codex. Con otra, la CLI dice «no están disponibles para X (sí para …)» (código 2) y la app no la ofrece.
- **Modo de la entrega:** por defecto, la llave de acceso si la cuenta tiene una guardada y, si no, «Copiar mi sesión» (con `creds_shared`, de peligro). `--mode` lo fuerza.
- **`--account` en push y pull:** sin valor (al final o antes de otra opción) significa «llevar la cuenta» (§13). Con valor sigue eligiendo la cuenta local (§7). Para llevar la sesión de una cuenta que no es la principal se usa `--share-account --account NOMBRE`.
- **Confirmaciones:** las de peligro **solo** se aceptan con `--accept`, en cualquier modo, también en la terminal (§7 literal). Las normales se aceptan con `-y` o en la terminal. Con `--json` y sin `-y`, código 3. `ConfirmGate` reúne todas las que faltan y las devuelve juntas.
- **`server check`, en esta fase:** lo imprescindible para el almacén (ssh, sistema, órdenes, espacio libre de al menos 100 MiB) es un fallo, y sale con el código 6. Lo que solo necesita pasar el trabajo (tmux, git, copysse y los agentes allí, o menos de 1 GiB libre) es un aviso. Si `perms` falla, ofrece `chmod -R go-rwx` con `fix_perms`.
- **Ruta del almacén** (auditoría B6): se limpia con `path.Clean` antes de validarla. Nunca va en `/tmp`, `/var/tmp`, `/dev/shm`, `/run/shm`, `/private/tmp` ni `/private/var/tmp`, nunca lleva `..` y nunca es `~`, `.`, `/` ni `~usuario/…`. Las comparaciones no distinguen mayúsculas (macOS). Nunca es ni está dentro de una carpeta de llaves o de agentes (`.ssh`, `.gnupg`, `.password-store`, `.aws`, `.kube`, `.docker`, `.claude`, `.codex`). Tampoco puede ser una carpeta de configuración (`.config`, `.local`, `.local/share`, `.local/state`, `.cache`), aunque sí ir dentro de una: `~/.config/copysse-hub` vale (auditoría R10). `hub.sh` y `setup.sh` rechazan además `~/.ssh` por el texto y por la ruta real. Además, `hub.sh` rechaza (código 10) un almacén que sea el home, una carpeta que lo contenga o la raíz, también a través de un enlace (`pwd -P`). `server rm --purge` solo borra una carpeta que tenga `hub.json`.

**Huecos de seguridad cerrados:**
- índice falsificable por el servidor (MAC);
- índice viejo reutilizado con otro número (`rev` dentro del índice);
- `ssh` heredaba del entorno variables con secretos (`CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_*`, `OPENAI_API_KEY`, `GITHUB_TOKEN`…), que con un `SendEnv` llegarían al servidor: ahora nunca las hereda;
- una misma entrega bajada por dos equipos a la vez (mv atómico);
- root siguiendo enlaces simbólicos al preparar el usuario;
- `purge` de una carpeta que no es un almacén;
- comentarios de llave con texto del usuario en argv;
- permisos `drwx------.` (SELinux) leídos como abiertos.

Los textos en claro (cargas, llaves, entregas) se ponen a cero tras usarlos donde Go lo permite: no se puede con las frases de paso, que son `string`, como en `SecretVault`.

**Pruebas:**
- `make test-ssh` (contenedor `lscr.io/linuxserver/openssh-server` con un segundo sshd como root, porque el de la imagen solo deja entrar a su usuario; tmux y git con apk; claude falso) cubre:
  - `setup`: el usuario creado no tiene contraseña (`*`) ni sudo, la llave entra y la operación es idempotente;
  - `check`, con aviso de peligro si el usuario tiene sudo, `chmod` y `purge`;
  - subir en A, bajar en B (con las rutas reescritas) y reanudar con el claude falso;
  - `grep` del título, el proyecto, el remoto y el token en el servidor, sin resultados;
  - 0700 y 0600, y nada en `/tmp`;
  - dos subidas a la vez: una rama y ninguna línea perdida;
  - matar la subida en 5 momentos deja HEAD coherente;
  - un HEAD antiguo da el código 8;
  - el candado ocupado más que la espera (1 s en sshit) da el código 7;
  - la carrera del atacante contra `setup` (`setup_race`), las cuentas que ya existen (`setup_accounts`: root, daemon, el administrador, ajena, `--adopt`, con contraseña, en docker, marcada con contraseña o con una adopción a medias, sudoers que la nombra y grupo principal docker) y los límites del script del usuario (`setup_limits`: salida sin fin, tubería abierta, proceso colgado, sudoers roto y dos preparaciones a la vez);
  - las cuentas (§13.8): sin `--accept`, código 3; `--team`, código 2; una frase incorrecta da el código 8, no revela nada y la entrega vuelve a su sitio; la consumida desaparece; la caducada se borra y no se baja; `--keep` vale para dos bajadas; el token no aparece en el servidor, en argv ni en el entorno de ssh, en ninguna salida `--json` ni en el estado local.
- En `make test`, las mismas rutas con un ssh falso (sh local), además de un índice falsificado, objetos e índices cambiados, la tabla de §2.4 y `server setup` con dobles.

**Pendiente:**
- `server check --install-copysse` (fase 3, con el traspaso);
- `runtime.*`, `account`, `busy` e `ignored` de §5.4 (fase 3);
- grupos (fase 2: el diseño del usuario por grupo está en §14);
- `secretscan` y la vista previa del grupo (fase 2);
- `ForkResumer` y las pruebas E7–E10;
- `copysse version --json` (fase 4);
- en la app de escritorio: grupos, pasar el trabajo y la ruta de destino al traer una conversación nueva (hoy, la del paquete, confirmada);
- la prueba real en el VPS y desde Windows;
- Codex se prueba con dobles (`PlanFork`, `SessionLog`), no con el contenedor.

## 16. Estado de la fase 2 (2026-11-26)

Hecho en el motor y en la CLI (commit `a84cbc8`) y en la app (`863fbfd`). La auditoría independiente (`AUDITORIA_FASE2.md`) está corregida; el resumen de las correcciones va al final de esta sección.

**Órdenes** (todas con `--json` `v:1` y los códigos de §7):
- `team init|join EQUIPO [--server S] [--name TU_NOMBRE] [--passphrase-stdin] [--accept team_share]` → `{team, server, member:{name,device}, created, members, chats}`.
  - El consentimiento es la confirmación de peligro `team_share`, que solo vale con `--accept`, y queda guardado en el estado local.
  - `join` no vuelve a pedir la frase si este equipo ya tiene la llave del grupo.
- `team ls [--server S]` → `{teams:[{team, server, joined, members[], chats, consent}]}`.
- `push --team` / `pull --team` (y `pull --list --team`):
  - La vista previa añade `team`, `with_memory` y `warnings` (`team_share`, `secrets`, `experimental`).
  - Cada chat lleva `modified`, `first_message` y `secrets:[{kind,count}]`, nunca el valor.
  - `pull` marca `installed[].fork: true`, con `resume` = la orden de rama.
  - Sin consentimiento, `push --team` da `no_consent` (código 1). `push --account --team` sigue dando el código 2.
- `server setup ADMIN@HOST --team EQUIPO [--member N] [--member-key RUTA.pub] [--remove-member N]` → además `team`, `member`, `member_removed`, `members` y `dropped_keys`.
- `server add NOMBRE copysse-EQUIPO@HOST --team EQUIPO`, para que se registren los demás miembros. `server ls` muestra `team`.
- Confirmaciones nuevas, todas de peligro: `team_new` (chats que nunca se compartieron), `team_memory` (`--with-memory`) y `experimental` (bajar chats de agy). Error nuevo: `exists`.

**Usuario del grupo** (`copysse-<grupo>`, con el mismo patrón que A1):
- **Root** solo gestiona la cuenta (useradd, usermod, gpasswd, `/bin/sh`) y, al quitar un miembro, corta sus sesiones con `pkill -u`. Sin ese corte, comprobado, el miembro quitado seguía entrando por una conexión multiplexada viva. Después comprueba sin seguir enlaces.
- **El propio usuario** (`setup_team.sh`) instala `~/.copysse-gate/{gate.sh,hub.sh}` (0600) y reescribe `authorized_keys`.
- Cada miembro tiene una línea `restrict,command="/bin/sh .copysse-gate/gate.sh <grupo> .copysse-hub" <llave> copysse:<miembro>`. Cualquier otra línea se quita (`dropped_keys`).
- **La puerta** rechaza un `SSH_ORIGINAL_COMMAND` con caracteres fuera de `[a-z0-9 ._-]` (con `LC_ALL=C` y sin evaluar nada) y solo deja pasar las órdenes del almacén de su grupo, cada argumento con su forma. Nunca `purge`, las entregas de cuenta ni otro espacio. sftp y scp también fallan.
- La puerta llama a su copia de `hub.sh` con `env -i`, y `hub.sh` lo vuelve a validar todo en modo puerta.
- Las subidas llegan en piezas con cabecera fija, en lugar de un tar que podría traer enlaces, y tienen que dejar al menos 1 GiB libre.
- **Lo que queda, inherente a una llave compartida:** un miembro puede reescribir o vaciar el índice del grupo, y quien sale conserva la frase; rotar la llave queda para más adelante (§12.3). El disco solo se protege con una cuota del sistema para `copysse-<grupo>`.

**Decisiones que se apartan del diseño:**
1. **Un grupo vive siempre en su propio usuario** `copysse-<grupo>`, nunca en el usuario personal (§4.1 admitía uno compartido). El nombre del grupo tiene como mucho 24 caracteres.
2. **El título y el primer mensaje se tapan** con `[posible secreto]` en la vista previa si llevan un secreto. §4.3 pedía mostrar el primer mensaje.
3. **`team_new`, de peligro:** sin ids, `push --team` subiría chats que nunca se compartieron.
4. **«Ajeno» = otro `by` (nombre y equipo):** la misma persona desde otro equipo también recibe la orden de rama.
5. **Sin consentimiento, código 1 (`no_consent`)**, no 3.
6. **agy, experimental y bajo petición:** solo entra en `push` o `--list` con `-t`, bajarlo pide `--accept experimental`, y como agy no tiene `SessionForker`, un chat de agy que se separó da error.

**Pruebas:**
- `contracttest.TestFork`, con Claude y Codex y dos mutantes.
- `TestTeamFlow`: sin consentimiento; sin memoria ni `CLAUDE.md` en el paquete descifrado; orden de rama.
- `TestContinueHints`, y `secretscan`: `TestScanFindsWithoutValues` y `TestRedact`.
- `infra/hub/team_test.go`: los rechazos de la puerta y las piezas.
- `sshit/team_test.go`:
  - dos miembros: uno sube y el otro baja y ve la orden de rama;
  - fallan las órdenes arbitrarias, la pty, `-W`, `-N -R` y sftp;
  - quitar a un miembro le corta el acceso.

**Pendiente:**
- Pruebas reales E7, E8, E9 y E4b. `DropForeignReasoning` y el puerto `ReasoningDropper` solo están declarados, y nada los llama.
- `codex fork`, que solo se ha probado con dobles.
- macOS como servidor de grupo, porque la preparación necesita useradd o adduser.
- Al actualizar copysse, la puerta se actualiza repitiendo `server setup --team`.

**Correcciones de la auditoría de la fase 2** (el detalle está en `AUDITORIA_FASE2.md`):
- **Lo que se tapa al compartir con el grupo** (A1, el ALTO): el puerto `app.ShareScrubber` (`tools/claude/share.go`, `tools/codex/share.go`) usa una lista blanca de tipos de registro.
  - En Claude se tapan las instrucciones, la memoria y los system-reminder, y se quitan el email, `accountUuid` y `organizationUuid`.
  - En Codex se tapan el AGENTS.md y los mensajes `developer`, y se quitan `base_instructions` y `creator_*`.
  - Desde la v0.3.0 se tapa más (§18.4), y las líneas ilegibles se quitan.
  - Lo que se tapa queda como «[omitido al compartir]» (antes de la v0.3.0, «[omitido al compartir con el grupo]»; §18.4); la línea no se borra y la cadena `parentUuid` sigue intacta.
  - Con `--with-memory` y `team_memory` sí viaja.
  - La vista previa dice qué se tapó en cada chat (`team_scrub`) y quiénes lo leerán, también quien entre después.
  - **Pendiente (E7/E8 en el VPS):** comprobar que `claude --resume` abre un chat filtrado. El binario 2.1.332 trata un registro sin `accountUuid` como «sin dueño».
- **M1:** `text.StripRemoteCredentials` quita las credenciales del remoto en todo manifiesto, también en el personal. El detector mira además el manifiesto.
- **M2:** una conversación sin base aquí cuenta siempre como nueva (`team_new`). Si su id ya está en el grupo, sale el aviso `team_id_clash`.
- **M3:**
  - reserva de disco bajo candado, sumando las subidas en curso (código 19);
  - tope por grupo con `--max-store`, de 10 GiB por defecto (código 20);
  - `push` borra los objetos huérfanos de más de 1 h (`hub objects`);
  - `setup --team` recomienda poner una cuota.
  - La subida en tar del modo personal no tiene reserva.
- **Preparación del grupo:**
  - se aparta `authorized_keys2`;
  - en cada preparación se quitan linger, crontab y sesiones;
  - `/bin/sh` es obligatoria (37) y `sshd -T` avisa;
  - `--adopt` no va con `--team`;
  - cambiar la llave de un miembro también corta sus sesiones;
  - quitar a un miembro lo quita del índice;
  - `--list-members` enseña los nombres de las llaves.
- **Detector:** tapa también la cola de un secreto que el recorte dejó cortado, tapa todos los títulos del grupo y no sube nada si el paquete tiene más secretos que la vista previa.
- **Otros cambios:**
  - «Propio» lo decide el estado de este equipo (`SyncBase.Mine`), no el autor declarado: sustituye a la decisión 4.
  - `pull` avisa con `foreign_chat` de que una conversación ajena trae las instrucciones de otra persona.
  - `server add --team` exige `copysse-<grupo>@` y `gate=1`.
  - La sonda que pasa por la puerta ya no usa sudo.
  - Para subir agy a un grupo hay que confirmar `experimental`.
- **Órdenes nuevas:**
  - `team repair EQUIPO --accept team_repair`, para un índice estropeado; nunca baja `MaxRev`;
  - `server key [--create]`, que muestra o crea tu llave pública para unirte a un grupo;
  - `setup --team --list-members`;
  - `team ls` con un `error` para cada grupo que no responde.
- **En la app:** «Ver sus llaves…», «Mostrar mi llave pública» y «Salir…» de un grupo. Este último nunca borra el almacén.
- **Pendiente:**
  - `--max-store` en la app;
  - neutralizar al importar las instrucciones ajenas (ahora solo se quitan al subir y se avisa al bajar);
  - las versiones ya subidas sin filtrar salen del índice solo cuando las desplazan 5 nuevas.
- **§14:** root lee hasta 128 bytes del script del usuario, y 16 KiB con `--list-members`.

## 17. Estado de la fase 3 (2026-11-26)

Hecho en el motor y en la CLI: `gitsnap` (git y rsync), la comprobación previa, `handoff`, `handoff status`, `handoff back`, las órdenes del servidor y `AgentQuitter`. La app de escritorio también: el asistente «Pasar el trabajo al servidor», la tarjeta «En el servidor» de Inicio y Traer de vuelta (DESKTOP_BRIDGE.md, «Ampliación: servidor propio, fase 3»; UX_DESKTOP.md).

**Órdenes** (todas con `--json` `v:1` y los códigos de §7):
- `handoff SERVIDOR [ID] [--project DIR] [-t H] [--account C] [--remote-account C] [--auth auto|none|token] [--snapshot git|rsync] [--history] [--with-file RUTA]... [--replace] [--install-copysse] [--dry-run] [-y] [--accept IDS]` → `{id, server, tool, chat, snapshot (S), history, workdir, tmux, attach[], auth}` (`history` solo si es cierto). Con `--dry-run`, `{…, dry_run:true, preview}`. Sin confirmar, código 3 con `preview.kind:"handoff"` y `preview.handoff:{project, tool, chat, title, snapshot, history, changes, files[], ignored[], auth, remote_account, workdir, tmux, checks[]}` (`ignored`: lo que no viaja, ignorado o con nombre de secreto y sin `--with-file`; como `files`, solo si hay; `changes`: los archivos sin commit que viajan, sin el `.env` y demás sensibles sin seguimiento que se quedan, igual que con rsync). Con una comprobación que falla (código 6; 7 si solo falla `busy`), `data:{checks[], fixed, ignored[]}`.
- `handoff status [SERVIDOR] [--project DIR | --all]` → `{handoffs:[{id, server, project, tool, chat, state, exit_code, started_at, last_activity, changes, chat_size, attach[], error, kept}]}`. Sin `--project`, todos.
- `handoff back [SERVIDOR] [--id ID] [--project DIR] [--stop] [--keep-remote] [--keep-auth] [-y] [--accept IDS]` → `{id, applied, conflicts[], branch, backup_ref, chat (replaced|forked|installed), fork_id, cleaned, kept, keep_auth, memory (unchanged|installed|skipped), held[], written_ref, held_dir, sensitive_ref}` (`conflicts` y `held` salen siempre, `[]` si no hay nada, como las demás listas de resultados del contrato v1; `backup_ref` es `refs/copysse/antes-de-volver/ID/N`; `written_ref`, con git, `refs/copysse/escrito/ID/N`; `held_dir`, con rsync, la carpeta de lo retenido; `sensitive_ref`, con git, `refs/copysse/sensibles/ID`, donde está lo sensible que la rama no lleva; los tres últimos solo si los hay) y los avisos en `warnings` (`handoff_others` y `handoff_skipped`); con conflictos, `ok:false`, `error.code:"conflicts"`, código 4 y los mismos `data`. Vista previa: `preview.kind:"handoff_back"`, con `preview.handoff.keep_auth`, `kept`, `stop` (con `--stop` y el agente en marcha: se cerrará al confirmar) y, si la memoria trae algo nuevo, `memory:{dir, lines, files[]}`.
- `server check [NOMBRE] --install-copysse` → además `installed` (dónde quedó copysse).
- **Desde la v0.4.0:** `handoff` exige en el servidor un copysse **v0.3.1 o posterior** (con las correcciones de la auditoría), mirando cómo se porta y no solo lo que declara; `--install-copysse` también pone al día uno más antiguo; y hay órdenes ocultas nuevas. Todo, en §19.1.
- Confirmaciones: `handoff`, `handoff_back` e `install_copysse` son normales (`-y`); `handoff_token`, `with_file` y `replace` (al ir) y `keep_auth` y `memory` (al volver) son de peligro (solo `--accept`). Un «no» a `memory` no cancela: vuelve todo lo demás sin la memoria.
- Errores nuevos: `chat_open` (código 1: la conversación está abierta aquí), `conflicts` (4). Un traspaso del mismo proyecto que sigue allí, o un agente en marcha al volver, es `busy` (7), con su propio texto (`app.BusyError`): sin el de un almacén ocupado («…con otra subida…») delante, también si lo manda un copysse anterior del servidor.
- **Órdenes del servidor** (ocultas; las llama el copysse de este equipo por ssh): `handoff accept|inspect|state|quit|clean|pack|run --hub-dir H …`. Lo que escriben empieza por la marca `@@copysse-handoff-1@@` (lo de antes, un `.bashrc` ruidoso, se descarta) y después va un solo sobre `--json` o, en `pack`, el tar de la vuelta. Dejan la máscara en 077. `handoff clean` responde `{others, skipped[]}` (`skipped`, solo si hay algo, desde la revisión B-5; un copysse anterior lo ignora).

**Paquetes:**
- `domain/handoff*.go`: ids (`h-AAAAMMDD-HHMM-xxxx`), nombres estables y validados de la carpeta de trabajo (`<proyecto>-<h6>`) y de la sesión tmux (`copysse-<herramienta>-<proyecto>-<h6>`, 48 caracteres como mucho, `^copysse-[a-z0-9-]{1,40}$`), `ValidRelPath` y la cabecera `HandoffSpec`, que se valida en los dos lados;
- `infra/gitsnap`: la foto y la vuelta, con el git endurecido de `sys.GitRepo` (nuevo, sobre `gitrun.go`);
- `infra/handoff`: `Wire` (lo que viaja), `Link` (este equipo), `Space`, `Tmux`, `Exec` y `Runtimes` (el servidor) y `Records` (los traspasos de aquí);
- en `app`: `Handoff` (`handoff_*.go`), `HandoffServer` (`handoff_server*.go`), `CopysseUpload` y los puertos de `ports_handoff.go`;
- en los adaptadores: `AgentQuitter` (Claude: `C-c C-c`) y `SessionPurger` (Claude y Codex);
- `present/handoff.go`, `present/jsonv1/handoff.go` y `cmd/copysse/handoff*.go`.

**Decisiones que se apartan del diseño** (lo más seguro, salvo que se diga):
1. **Sin `git push` por ssh ni repositorio desnudo.** La foto viaja como git bundle dentro de la entrada estándar de `handoff accept`, junto con la conversación, los `--with-file` y la llave: un solo ssh, sin `GIT_SSH_COMMAND` (una orden de shell) y con los datos solo por stdin. La vuelta es otro bundle (`refs/copysse/back/ID ^S`) por la salida de `handoff pack`. En el servidor no hay `repos/`: la carpeta de trabajo es un repositorio propio que se borra al volver.
2. **`--snapshot rsync` no usa rsync:** es un tar del árbol (sin `.git`) con manifiesto de sha256 por el mismo stdin. No hace falta rsync en ningún lado y funciona también desde Windows. Solo viajan archivos normales: los enlaces simbólicos no.
3. **Los archivos que suelen llevar secretos** (la lista de §5.2, ampliada con las auditorías B3 y R2-3: `.env*` y `*.env`, `.envrc`, `.npmrc`, `.netrc`, `.pypirc`, `.git-credentials`, `.pgpass`, `.htpasswd`, `kubeconfig`, `.kube/config`, `.docker/config.json`, `.vault-token`, `.terraformrc`, `.s3cfg`, las llaves, las credenciales de nube, `secrets*` y el estado de Terraform, también con la cola de una copia) **nunca entran en la foto sin `--with-file`**, tampoco sin seguimiento y sin ignorar (git) ni con rsync. Tampoco se escriben al volver, aunque el servidor los mande: se retienen (git: en `refs/copysse/sensibles/ID`, nunca en la rama de vuelta; rsync: en la carpeta de retenidos; los dos, en `Held`). La revisión había dejado las credenciales de nube y `secrets` solo con una extensión de datos; la segunda ronda (R2-3) vuelve a los prefijos amplios (§5.2). La comprobación `ignored` los nombra. Los `--with-file` tampoco entran en la foto y nunca vuelven.
4. **Solo viaja la llave de acceso.** `--auth creds` es un error de uso: «Copiar mi sesión» dejaría la sesión entera en claro en el servidor y a uno de los dos equipos fuera al renovarla. `auto` = nada si la cuenta de allí tiene sesión; si no, la llave si aquí hay una guardada; si no, nada, con el aviso `handoff_login`. No hay elección interactiva (`ChoiceHandoffAuth`).
5. **La llave no se instala en la cuenta del servidor:** llega a `handoffs/ID.token` (0600, aparte del estado). La sesión tmux ejecuta `copysse handoff run ID` (no `copysse launch`), que la lee, **borra el archivo en el acto** y la pone solo en el entorno del agente: nunca está en el disco, en la orden ni en el entorno de tmux, y vale también con las cuentas extra. `--keep-auth` (confirmación `keep_auth`) la reenvía este equipo por stdin a `handoff clean --keep-auth`, que la instala en la cuenta del servidor (como `auth token install`).
6. **La limpieza borra también la conversación del servidor**, que estaba en claro, pero solo lo de la carpeta de trabajo (`SessionPurger`, auditoría M3): su carpeta de proyecto entera en la cuenta (conversaciones, memoria y checkpoints) y sus líneas de `history.jsonl` (en Codex, también de `session_index.jsonl`). Nunca una copia de la conversación en otro proyecto. Las otras conversaciones de esa carpeta se avisan (`handoff_others`). §5.7.6 no la nombraba.
   - **Restos por id** (revisión, B4): en Claude, de cada conversación de la carpeta de trabajo, `file-history/<id>`, `todos/<id>-*.json`, `session-env/<id>`, `debug/<id>.txt` y sus planes, `plans/<slug>.md` (el `slug` de las líneas de su `.jsonl`; y `plans/<slug>-agent-*.md`, los de sus subagentes, por verificar); en Codex, `shell_snapshots/<id>.*.sh`, `generated_images/<id>/` (las imágenes que generó) y `tui-thread-reference-capabilities/<id>` (una marca vacía). Si el mismo id está también en otra carpeta de proyecto (Claude) o tiene un rollout en otra carpeta (Codex), sus restos se dejan: son de las dos.
   - **Más restos de Claude** (B4, lo que quedaba): lo pegado que Claude guarda aparte por su contenido (`paste-cache/<hash>.txt`), si solo lo nombran las líneas de `history.jsonl` de la carpeta de trabajo (`pastedContents.*.contentHash`); el mismo texto pegado en otro proyecto, o nombrado por una línea que no se entiende, se queda. Y `sessions/<pid>.json` (con sus `sessions/<pid>.*.key`) de los procesos **ya terminados** abiertos en la carpeta de trabajo o con una de sus conversaciones; con el proceso vivo no se toca (es el agente todavía, o el pid ya es de otro).
   - **Lo que queda, a sabiendas:**
     - Claude: `shell-snapshots/snapshot-<shell>-<hora>-<azar>.sh`. Van por proceso, con la hora de arranque, y nada (ni el `.jsonl`, ni `sessions/`, ni `debug/`) los une a una conversación. Llevan las funciones, los alias y el `PATH` de la shell de la cuenta del servidor, no la conversación ni la llave.
     - Codex: sus bases sqlite (`logs_2.sqlite`, `thread_history_1.sqlite`, `state_5.sqlite`, y también `goals_1`, `memories_1` y `queue_1`), que pueden llevar trozos de la conversación y registros. copysse no reescribe la base de otro programa (se rompería con Codex abierto o con un cambio de esquema). Quedan en la cuenta del servidor hasta que se borre la cuenta o se quiten a mano con Codex cerrado (si Codex las rehace sin perder nada está por verificar).
   - **Sin seguir enlaces:** la limpieza no pasa por una carpeta que sea un enlace. Un registro que no es un archivo normal (un `history.jsonl` enlazado desde unos dotfiles) no se toca, y la limpieza termina igual. Lo que no se tocó va en `skipped` de `handoff clean` y, en la vuelta, en el aviso `handoff_skipped` (revisión B-5).
   - **Ventana de carrera en `history.jsonl`:** solo se reescribe si no cambió mientras se leía, pero entre la última comprobación y el `rename` otra sesión de la misma cuenta puede añadir una línea, y esa línea se pierde. Claude y Codex no respetan ningún candado que la cierre. Dura lo que tarda escribir el archivo, y lo que se perdería es una línea del historial de lo escrito, no una conversación.
7. **`--install-copysse` pide la confirmación normal `install_copysse`** y está también en `handoff`, no solo en `server check`. Con `--dry-run` no sube nada. Se arregló la sonda del almacén: preguntaba `copysse --version`, que no existe, así que nunca veía copysse; ahora usa `copysse version` y busca también `~/.local/bin/copysse` (`path.copysse`).
8. **Dos llamadas ssh para comprobar:** la sonda del almacén y `handoff inspect` (cuenta, sesión, ocupado y entornos), multiplexadas.
9. **git local ≥ 2.40**, no 2.38: hace falta `merge-tree --merge-base`.
10. **Estado local:** un `<config>/handoffs/ID.json` (0600) por traspaso, no un `handoffs.json`.
11. **Volver se puede repetir:** si la limpieza del servidor falla, el traspaso queda marcado `returned` y el siguiente `handoff back` solo limpia, sin preguntar nada al servidor (la carpeta de trabajo puede estar a medio borrar). La limpieza borra la llave lo primero, sigue aunque falle un paso y deja el estado para el final. Con `--keep-remote`, o si el agente siguió trabajando después de empaquetar, queda `kept`: el siguiente `handoff back` trae lo nuevo y limpia.
    - Si la vuelta llevaba `--keep-auth`, el traspaso guarda `keep_auth` (en `<config>/handoffs/ID.json`): la llave pudo quedar ya instalada allí. La repetición la vuelve a dejar aunque no lleve `--keep-auth`, no pide otra vez `keep_auth` (ya se aceptó) y dice que sigue instalada (`keep_auth:true`). Cuando el agente siguió trabajando (`kept`), allí no se borró nada ni se instaló la llave, así que `keep_auth` se olvida (revisión B-3).
12. **`--stop` solo con `AgentQuitter`:** Claude (`C-c C-c`, cuando el panel lleva 20 s sin actividad). Codex no lo implementa hasta probarlo (E10): `handoff back --stop` dice que lo cierres tú. Las teclas van **después de confirmar**: antes, ninguna orden (`back`, `back --keep-remote`, `handoff`, `--replace`) cambia nada en el servidor; solo mira (`state`, `inspect`, que ya no crean carpetas) o, con su propia confirmación, sube copysse (`install_copysse`). La vuelta deja en el servidor, al empaquetar, lo que vio (`Packed`, `Sent`), antes de la confirmación de `memory`: es la huella para no borrar trabajo nuevo, no trabajo.
13. **`chat_open`** (código 1) para la conversación abierta aquí, al ir y al volver.
14. La conversación se lleva y se trae con su memoria del proyecto (es la misma persona, §5.1).
15. El socket de tmux es el de siempre de `-L copysse` (`/tmp/tmux-UID/copysse`, que tmux crea con 0700): no lleva datos. tmux no lo borra al cerrarse, así que, al cerrar la última sesión, copysse lo borra si nadie escucha en él (§5.7, limpieza).

**Decisiones de la corrección de la auditoría** ([AUDITORIA_FASE3.md](AUDITORIA_FASE3.md), 2026-11-26):

16. **`~/.claude.json` del servidor no se toca** al limpiar: Claude Code lo reescribe entero mientras corre y otra sesión de la misma cuenta perdería lo suyo. Solo lleva la ruta de la carpeta de trabajo y ajustes, no mensajes.
17. **La foto git va sin historia por defecto** (`S` sin padre); `--history` la lleva (M5).
18. **git LFS como puntero:** lo que no cambió viaja como el puntero de `HEAD`; lo nuevo o cambiado sin subir se rechaza (A3). Los filtros de cifrado se rechazan siempre.
19. **Mandar la llave es de peligro** (`handoff_token`), también cuando la elige `auto` (B2).
20. **La memoria que vuelve es de peligro** (`memory`) y un «no» trae lo demás (M1). Sus líneas nuevas se cuentan, pero no se enseñan: podrían ser justo las instrucciones plantadas, y la vista previa no es el sitio para leerlas; están en la carpeta de la memoria para revisarlas.
21. ~~**rsync no retiene lo ignorado al volver.**~~ Desde la revisión, sí (decisión 23).

**Decisiones de la revisión independiente de la corrección** (AUDITORIA_FASE3.md, «Revisión independiente…»):

22. **Los `.gitignore` que trae la vuelta se retienen** (N-1), en vez de retener toda su carpeta (un cambio del `.gitignore` raíz retendría todo) o volver a mirar lo ignorado después de escribir: sin escribirlos, las reglas de aquí no cambian y todo lo escrito sale en `git status`. Cada vuelta deja `W` (`refs/copysse/escrito/ID/N`) y la pista es `git diff --stat L W`.
23. **rsync retiene como git** (N-2, N-6 y B-1): lo ignorado aquí, los `.gitignore`, lo sensible y lo que pasaría por un enlace van a `<estado>/retenidos/<id>-<fecha>-<aleatorio>` (0600, fuera del proyecto) y a `Held`. No hay rama donde dejarlo, pero el trabajo del agente no se puede perder en silencio.
24. **Lo sensible que crea el agente vuelve y se retiene** (N-6), en vez de listarlo y no limpiar sin confirmación: así nunca se pierde, no hace falta otra confirmación y no se escribe en el árbol de trabajo. El servidor solo deja fuera los `--with-file`.
25. **La base avanza con cada vuelta que deja el traspaso vivo** (N-4): `HandoffRecord.Snapshot` pasa a ser `MergeResult.Next` (git: `B`, guardado como padre de `W`; rsync: el manifiesto de vuelta), también por el camino `busy`. Con rsync, el servidor no sabe qué base tiene este equipo (una vuelta pudo fallar aquí), así que manda siempre lo que difiere de su base y lo que ya mandó alguna vuelta (`Sent`): es lo que hace falta respecto a cualquiera de ellas. El respaldo es por vuelta (`antes-de-volver/ID/N`); uno sin número de una versión anterior pasa a ser el 0.
26. **El tar de ida anuncia el sha256 del manifiesto** (N-5) en lugar de fallar si un archivo cambió entre la foto y el tar: el servidor usa ese sha como base y lo cambiado se trata como un cambio de los dos lados (si coincide con lo de aquí, no se toca).
27. **La limpieza compara la huella del contenido** (I3) y es `busy` si no la puede calcular.

**Decisiones de la segunda ronda de la revisión** (AUDITORIA_FASE3.md, «Revisión de la segunda ronda»):

28. **Lo sensible sin commit, fuera de la rama** (R2-2): la rama de vuelta apunta a `B` sin esos archivos y `B` entero queda en `refs/copysse/sensibles/ID` (`sensitive_ref`). Se separa aquí, al traer la vuelta, y no en el servidor: el formato de la vuelta no cambia.
29. **Prefijos amplios para los sensibles** (R2-3), sin las colas de copia: `credentials.go` o `secrets.py` sin seguimiento ya no viajan sin `--with-file` y, al volver, se retienen. Con git, uno ya seguido aquí (`HEAD` o `S`) viaja y vuelve como cualquier otro.
30. **rsync con submódulos** (R2-6): lo de dentro de un submódulo de aquí se retiene sin preguntar a `check-ignore`. **Un `.git` roto** dentro del árbol (R2-4) solo rechaza la foto si sus atributos piden un filtro de cifrado.
31. **La base de rsync conserva lo retenido** (R2-1), y los borrados del servidor también se retienen si aquí están ignorados, en un submódulo o detrás de un enlace.
32. **La carpeta de retenidos tiene un nombre único** (R2-7), con un sufijo aleatorio; no se crea al planificar y no se borra sola: el texto pide borrarla tras revisarla.

**Seguridad.** Mientras dure un traspaso, el código, la conversación y la llave están en claro en el servidor (§10): un usuario propio sin sudo y la limpieza por defecto. Además:
- todo lo que llega se valida otra vez allí: la cabecera (`HandoffSpec.Validate`), los nombres de las piezas y sus topes, los commits y las rutas relativas;
- nada se escribe siguiendo un enlace: `PutFile` exige carpetas de verdad y crea con `O_EXCL`; el tar del árbol solo trae archivos normales; borrar al volver nunca sigue un enlace;
- la orden de tmux es solo `copysse handoff run --hub-dir RUTA ID`, por argv y con caracteres seguros, y el agente se ejecuta con `sh -lc 'exec "$@"'` (argv tal cual);
- las piezas en claro viven en carpetas privadas (aquí, la temporal de copysse; allí, dentro del almacén) que se borran al terminar;
- la llave nunca va en argv, en el entorno de ssh ni de tmux, ni en `--json`; la prueba sshit lo busca en el estado, en `ps` y, al volver, en todo el `$HOME` del servidor;
- mientras dura, lo que ejecute el agente allí puede leer la llave de su entorno (§10, I1): por eso mandarla es de peligro;
- la orden para engancharse (`attach`) lleva el mismo endurecimiento de ssh que el resto (sin reenvíos);
- el git de la carpeta de trabajo no sube más allá de `~/copysse-work` (`GIT_CEILING_DIRECTORIES`) y la vuelta trae los objetos con `fsckObjects`;
- `--install-copysse` comprueba el sha256 y los permisos de `~/.local/bin` (§10), y las carpetas `handoffs/in-*` que deja una orden muerta las barre la siguiente (§10).

**Pruebas de la aceptación (§11, fase 3):**

| Criterio | Prueba |
|---|---|
| La foto lleva los archivos sin seguimiento y no los ignorados | `gitsnap.TestGitRoundTrip`; sshit `handoff` (`testHandoffServer`) |
| El índice y la rama locales no cambian | `TestGitRoundTrip`; sshit `handoff` (`gitState` antes, durante y después) |
| Sesión tmux estable y el claude falso recibe `--resume <id>` en la carpeta de trabajo | sshit `handoff` (nombre exacto y `agent.log`); `app.TestHandoffFlow` (argv de tmux y de `handoff run`); `handoff.TestTmuxReal` |
| Cambios en los dos lados dan el código 4 con marcas, y el respaldo `antes-de-volver` existe | sshit `handoff` (`testHandoffBack`); `TestGitRoundTrip`; `TestHandoffFlow`; con rsync, `TestTreeRoundTrip` (`.servidor`) |
| La limpieza deja el servidor sin carpeta, sin repositorio y sin cuenta | sshit `handoff` (sin carpeta, sin sesión, sin llave y sin conversación); `TestHandoffFlow` |
| Un chat abierto aquí se rechaza | sshit `handoff` (`testHandoffOpenChat`); `app.TestHandoffRefusals` |
| Los `--with-file` llegan con 0600 | sshit `handoff`; `TestHandoffFlow`; `handoff.TestSpace` |

También: `TestHandoffRsyncForkStop` (rsync, `--stop`, rama de la conversación y `--keep-remote`), `TestHandoffChecks` (fallos de §5.4 y `--install-copysse`), `TestInstallCopysse`, `TestWireRoundTrip`, `TestLink*`, `TestHandoffUsage` y `TestHandoffServerSide`. En sshit, el binario se compila sin cgo, para que `--install-copysse` lo suba al contenedor (Alpine), y con `--stop` a 1 s (`-ldflags -X …/compose.quitIdle`).

Pruebas de regresión de la auditoría (AUDITORIA_FASE3.md, las PoC invertidas): en `app`, `TestAcceptFailLeavesNoToken`, `TestFailedCleanDropsTokenAndRepeats`, `TestBackOnlyTheChat`, `TestBackMemoryAsks`, `TestUndoKeepsOtherProject`, `TestKeepRemoteThenBack`, `TestCleanBusyAfterPack`, `TestHandoffAttachHardened`, `TestKeepAuthDanger`, `TestWithFileGoesButNeverReturns` y `TestHistoryOnlyWithGit`; en `gitsnap`, `TestTreeManifestEscape`, `TestTreeGitignore`, `TestGitBackHidden`, `TestHoldSubmodules`, `TestGitHistory`, `TestGitBackFsck`, `TestCryptFilter`, `TestLFSPointer`, `TestPathspecMagic`, `TestWorkCeiling`, `TestSensitiveNames` y `TestSafePathReserved`, y de la revisión, `TestGitignoreHeld` (N-1), `TestTreeHeld` (N-2, N-6 y B-1 con rsync), `TestNestedCryptTree` (N-3), `TestKeptSecondBackGit`, `TestKeptSecondBackTree` y `TestNextBackLegacy` (N-4), `TestTreeRaceTakeWrite` (N-5), `TestSensitiveWorkRetained` (N-6), `TestBeyondSymlinkHeld` (B-1), `TestLFSPointerNoSmudge` (B-2) y `TestWorkPrint` (I3), y en `app`, `TestKeptBackRebases` y `TestCleanBusySameCount`; en `present`, `TestHandoffBackReviewText` (también R2-2 y R2-7); en `infra/handoff`, `TestRemoveWorkReadOnly`, `TestPurgeLines`, `TestSweep` y `TestInstallScript`;
de la revisión independiente, en `app`, `TestKeepAuthRepeat` (B-3), `TestCleanLinkedHistoryWarns` (B-5), `TestAcceptStateBeforeToken` (B-7) y `TestCleanLeftoversByID` (B4 y la nota de M3); en `infra/handoff`, `TestSweepKeepsLiveScratch` (B-4), `TestPurgeLinkedHistory` (B-5), `TestPurgeMatchNoLinks` (B4), `TestInstallScriptPrivateGroup` y `TestInstallScriptHomeLink` (B-6, con `sh` de verdad), `TestInstallScriptACL` (R2-5, con `ls` y `getfacl` falsos y `setfacl` de verdad si se puede) y `TestSweepOrphanToken` (B-7); en los adaptadores, `claude.TestSessionPurgeLeftovers`, `claude.TestSessionPurgePlansPastesPids` y `codex.TestSessionPurgeShellSnapshots` (B4); en `remote`, `TestAttachArgv`; en `domain`, `TestValidRelPath`; en `present`, `TestHandoffKeepAuthAndMemoryText` y `TestHandoffHeldAndHistoryText`; en el puente, `TestHandoffBackDangers` y `TestHandoffKeptAndNotCleaned`;
de la segunda ronda, en `gitsnap`, `TestTreeNextKeepsHeldBase`, `TestTreeDeleteIgnoredHeld` y `TestGitNextKeepsIgnored` (R2-1), `TestGitBranchWithoutSecrets`, `TestSensitiveWorkRetained` y `TestTrackedSensitiveWritten` (R2-2), `TestSensitiveNames` y `TestSensitiveNotInSnapshot` (R2-3), `TestBrokenNestedGit` (R2-4), `TestTreeSubmoduleHeld` (R2-6) y `TestHeldDirUnique` (R2-7). La prueba sshit pasa ahora `--accept with_file,handoff_token`.
De la prueba real en el VPS: en `app`, `TestBackStopPreviewDoesNothing` (la vista previa de `--stop` no cierra el agente), `TestBackBusyText` y `TestHandoffAskEnumerates`; en `gitsnap`, `TestDirtyCountsWhatTravels`, `TestConflictLabels`, `TestMergeWithoutSecrets` y `TestRelabelMarkers`; en `infra/handoff`, `TestCleanLeavesNoEmptyDirs`, `TestRemoveStaleSocket`, `TestTmuxKillLastLeavesNoSocket` y, en `TestLink`, el texto de `busy`; en `present`, `TestHandoffBackStopPreview` y `TestHandoffBackStopJSON`.

**Pendiente:**
- E10 (`--stop` con Codex) y la prueba real en el VPS **con llave** (sin llave, hecha el 2026-11-26: HOJA_DE_RUTA.md);
- ~~marcar la conversación como «en el servidor» en `session list`~~: hecho en la v0.4.0 (`state: handed_off` y `hub`);
- los submódulos solo se avisan, y los archivos de LFS van como puntero (allí no se baja su contenido).

## 18. Estado de la v0.3.0 (2026-11-30)

> Lo que cambia la v0.4.0 va marcado aquí y explicado en §19.

Hecho en el motor, la CLI y la app, después de la fase 3: ver y borrar lo que hay en el servidor, usar un usuario que ya existe (§14), un archivo para otra persona y `account ls --json`. Pasó dos revisiones independientes, corregidas ([AUDITORIA_v0.3.0.md](AUDITORIA_v0.3.0.md)). Para la app, [DESKTOP_BRIDGE.md](DESKTOP_BRIDGE.md) («Ampliación: un usuario que ya tienes…» y «Ampliación: lo que hay en tu servidor») y [UX_DESKTOP.md](UX_DESKTOP.md).

### 18.1 `pull --list --remote` y `--local`

- `--remote`: solo lo que está de verdad en el servidor. `--local`: solo lo que falta subir (lo que solo está aquí, lo más nuevo aquí y lo que se separó). Sin ninguno, las dos cosas mezcladas, como antes.
- Van solo con `--list` y no juntos (código 2). Siguen limitados al proyecto actual, salvo con `--all` o con ids.
- `--json`: `data.only` es `"remote"` o `"local"` (sin filtro, no sale). Cada conversación que está en el servidor lleva además `author`, `pushed_at`, `versions` y `stored_size`. El texto añade «subida el … por …».

### 18.2 `server show`

Solo lee: en el servidor no cambia nada (`app.ServerContent.Show`, `servers_show.go`). No depende del proyecto ni de la cuenta.
- **«Trabajando allí»** (`data.working`): `handoff status --all` de ese servidor, con los traspasos **de este equipo**, también los `kept`.
- **Cuentas y skills subidas** (`data.accounts` y `data.skills`, v0.4.0): las entregas de cuenta y las skills de tu espacio personal. Solo con servidor personal, cada bloque con su `error`.
- **«Guardado allí»** (`data.stored[]`): un bloque por espacio, el personal y el de cada grupo registrado aquí, con las conversaciones (la subida más tarde, primero) y lo que ocupan todas sus versiones cifradas. Cada una lleva su estado respecto a este equipo, que se busca en la cuenta principal y, si no está ahí, en las demás (`local_account`). Si no se pudo comparar en todas, `status:"unknown"` y `note`. Desde la v0.4.0 llevan también `can_read`, `can_remove` y `keep` (por qué no se puede borrar desde este equipo).
- **Versiones:** la interfaz dice «N versiones», las que se guardan (`versions`). `rev` identifica la última y `ref` es `herramienta:id@rev`; `rev` no empieza en 1 y no cuenta nada.
- **Cada bloque falla por su cuenta:** sin red, sin la llave o sin haberse unido al grupo, lleva `error {code, text}` y los demás se enseñan igual, con código 0. Lo que no se pudo leer nunca desaparece.
- **Qué servidores:** con `--team`, solo ese grupo; si `--server` es el de un grupo, solo él; si no, el personal (el nombrado, el único o el de por defecto) y todos los grupos. Sin servidor personal, solo los grupos (`server:""` y sin «Trabajando allí»).
- **`--versions ID`:** las versiones guardadas, la última primero: `n`, `pushed_at`, `by`, `size`, `tool_version` y `with_memory`. El texto enseña `n` como «n.º». Si la conversación está en varios espacios, es un error de uso que pide `--team` o `--server`. `pull` baja siempre la última; con `server chat show ID@N` se lee otra sin instalarla (v0.4.0, §19.5).
- **ID:** entero, por su principio (8 caracteres o más) o `herramienta:id`. Ambiguo o inexistente, código 2. En `server chat rm`, además con `@versión`.

### 18.3 `server chat rm` y las versiones

Borra del servidor conversaciones con **todas** sus versiones; nunca las de este equipo (`servers_chat_rm*.go`, `servers_chat_ref.go`).

**Dos pasos, atados a lo que se vio (H5).** `--accept server_chat_rm` solo vale si **cada** id lleva su versión, `ID@REV`; si no, es un error de uso (código 2) que dice las referencias de ahora.
```
copysse server chat rm 7f3c0a12 --dry-run --json     # preview.stored[].ref = "claude:7f3c…@14"
copysse server chat rm claude:7f3c…@14 --accept server_chat_rm --json
```
Sin `--accept`, código 3, con la vista previa y las referencias; `-y` no basta. Si la conversación ya no está en esa versión, o ya no está, `chat_changed` y no se borra nada. La app no usa `@rev`: enseña y pregunta en el mismo proceso, que ya ata el borrado a lo enseñado.

1. **Se rechaza** si:
   - tiene un traspaso **de este equipo**, en cualquier servidor, también si se trajo y se quedó (`chat_handed_off`, código 1);
   - en un grupo, no es **solo** de este miembro (`not_mine`, código 1). Hace falta que el autor y todas las versiones digan ser suyas (lo declarado solo quita permiso, nunca lo da) **y** que la última la subiera este equipo según su propio estado (`SyncBase.Mine`).
2. **Vista previa** (`preview.kind:"server_chat_rm"`, `stored[]` y `freed`) con sus avisos: `only_copy` (no está en este equipo; de peligro), `server_newer` (allí hay partes que aquí faltan) y `not_compared` (no se pudo comparar: no se sabe).
3. **Confirmación de peligro `server_chat_rm`.**
4. **Se confirma el índice sin ellas** con la misma comprobación que `push` (candado y `HEAD` en la `rev` leída). Los objetos se borran después de publicar el índice y solo los que ningún otro chat nombra. Si otro equipo escribió a la vez, se relee y se reintenta (3 veces como mucho). Si cambió **alguna de las elegidas**, no se borra nada (`chat_changed`, código 1).
5. **Si se pierde la respuesta** (B4), se relee el índice: si ya no está ninguna, es un éxito; si no, «**no se sabe si se borró**», con el código del fallo (5 si fue la conexión, 130 si se canceló). Si al volver a mirar seguían todas, se dice, pero aún podría borrarse (lo que ya llegó puede estar esperando el candado): hay que volver a mirar en un momento (R1). Cancelar a medias dice lo mismo, también en la app (`ErrRemovalUnknown`, R2).
6. **Aquí** se olvida lo último sincronizado: la que sigue en este equipo pasa a `local_only` («Solo aquí»), la que no está, a `not_anywhere`, y la que no se pudo comparar queda en `unknown`. Si no se pudo anotar en este equipo, se avisa con `state_not_saved`: se borró igual y se arregla solo al volver a mirar. En el espacio personal se recuerda de qué conversación era rama, para la próxima subida. En un grupo no: volver a compartirla se pregunta como la primera vez (`team_new`).

Resultado: `{server, space, team, rev, removed[], freed, dry_run?, preview?}` y `warnings`.

**Cómo se numeran las versiones (H1).**
- Un chat que entra en el índice, también al volver a subirlo tras borrarlo, numera su primera versión desde `head.Rev + 1`; después, de una en una. Así una línea nueva **nunca repite** un número que otro equipo recuerde, aunque ese equipo lleve un copysse anterior.
- La base local guarda además el **objeto** de la versión (`SyncBase.Object`). Si el índice tiene ese número con otro objeto, es otra línea y la base no vale. Las bases de un copysse anterior, sin objeto, lo reciben la primera vez que se comprueba que valen.
- `born` es la `rev` en la que el chat entró. Solo decide cuando la versión de la base ya no se guarda o la base no tiene objeto (`HubChat.Continues`, `dropStaleBases`).
- Sin base, lo distinto **se separa**: nunca se pisa nada.

**Validaciones del índice** (`checkIndex`), además del MAC: los números de versión crecen y no pasan de la `rev` del índice más un margen (`MaxRevAhead`, 1024), los tamaños no son negativos, y un **`born` negativo o mayor que la `rev` del índice se ignora** (H2: si no, un miembro podía hacer que otro perdiera su base en cada lectura y creara ramas sin fin). Un id repetido en un mismo `push` sube una sola versión.

**Dos equipos a la vez:**
- A la borra y B la tenía: en B sigue entera y sale «Solo aquí»;
- B la estaba **subiendo** (una versión nueva): su subida falla con `chat_changed` y no la resucita (`goneSince`);
- B la estaba **bajando**: si falta un objeto, se relee el índice; si la conversación cambió o no está, `chat_changed`, y si no, es integridad (código 8).

**Límites conocidos:**
- **Un `push` sin ids la vuelve a subir**, desde este equipo o desde otro que la tenga. No hay lista de «no subir», ni se avisa de que se había borrado.
- **Versiones antiguas de copysse:** la v0.2.0 publicada no tiene servidor, así que solo afecta a compilaciones intermedias de `master`. **Dos de ellas, entre sí, pueden pisarse** (numeran desde 1 y no miran el objeto). Con una nueva en medio, lo distinto se separa; un equipo sin cambios propios ve la línea nueva como «más nueva en el servidor» y `pull` la instala encima, con respaldo. Hay que actualizar todos los equipos, y los de todo el grupo.
- **Los metadatos de lo borrado** (título, proyecto, autor y tamaños) siguen, cifrados, en los índices anteriores: hasta 10 revisiones (B5). Los lee quien tenga la frase y acceso al almacén.
- **Los traspasos de otros equipos no cuentan aquí:** el rechazo mira solo los de este (`<config>/handoffs`); los de cualquiera se ven con `server sessions` (v0.4.0). El traspaso no usa el almacén, así que borrarla no lo rompe.
- **No borra lo que ya salió:** quien la bajó la conserva.
- **Solo si el servidor es honesto:** uno comprometido puede guardar los objetos cifrados, o devolver un índice antiguo a un equipo nuevo (§2.5).
- **En un grupo no es un control de acceso:** un miembro con otro programa y la llave del grupo puede reescribir el índice (§16). La comprobación evita borrar por error lo de otra persona.
- **En el servidor no hay papelera** para lo guardado, ni borrado de una sola versión. La papelera de la v0.4.0 es la de **este equipo** (`session rm`) y la del usuario del servidor para sus conversaciones en claro (`server session rm`); nada de eso devuelve lo borrado con `server chat rm`.

### 18.4 Lo que se tapa al compartir: `session export --share` y los grupos

`--share` crea un archivo **para otra persona** (`sessions_share_file.go`). Sin `--share`, el archivo es para tus equipos y lleva los registros tal cual, como siempre (el plan lo recuerda). Los filtros son los mismos que hacia un grupo (`ShareScrubber`; `tools/claude/share*.go`, `tools/codex/share*.go`) y tapan **lo que reconocen**; no prometen más.

**Se tapa**, con «[omitido al compartir]» (`domain.ShareMarker`). El texto anterior, «[omitido al compartir con el grupo]», sigue en lo ya compartido; `domain.IsShareMarker` reconoce los dos y no los vuelve a tapar ni a contar:

| Qué | Claude Code | Codex |
|---|---|---|
| Instrucciones y memoria que la herramienta añade | adjuntos `instructions`, `claude_md` y de memoria; recordatorios con «Contents of …md» o las habilidades abiertas | AGENTS.md, también en una compactación; `user_instructions` y `developer_instructions` en cualquier registro; los mensajes `developer` que no escribe Codex mismo, también en `replacement_history` |
| Cuerpos de habilidades y órdenes | los que abre la herramienta `Skill`, los de `/orden` y los adjuntos de `.claude*/{skills,commands,agents,output-styles}/*.md` | mensajes `<skill>` |
| Lecturas y ediciones de archivos de instrucciones o memoria (`domain.IsPersonalPath`: CLAUDE.md, CLAUDE.local.md, AGENTS*.md, MEMORY.md y las carpetas de memoria y reglas de las herramientas) | adjuntos, lo que el agente lee y edita con sus herramientas de archivos, y sus resultados. La ruta se queda | los parches (`apply_patch`), también al renombrar (`Move to`), hasta la siguiente cabecera al principio de una línea, y `changes` |
| Datos de la cuenta, siempre, también con `--with-memory` | email, cuenta y organización, fuera del mensaje y de la salida de las herramientas; el apartado `userEmail` de los recordatorios (el resto de su línea y la siguiente que no esté en blanco) | `creator_*`, cuenta, organización y email de la cabecera y de cada turno; las credenciales del remoto git |
| Contexto que no es de la conversación | adjuntos y tipos de registro que no están en la lista blanca | `base_instructions` y los tipos que no están en la lista blanca |

- **Un recordatorio se tapa hasta su cierre** si detrás hay otro y cada uno tiene exactamente un cierre: lo que escribas entre los dos viaja. Ante la duda (uno sin cierre, uno citado dentro de otro), se tapa hasta el último cierre del texto o hasta el final, aunque quede dentro algo tuyo (R4).
- **Las líneas ilegibles se quitan** (cortadas, o que no son un objeto JSON): la herramienta no las lee y no se puede saber qué llevan. Se cuentan en `hidden.invalid`. Ningún registro legible se quita: la cadena `parentUuid` sigue intacta.
- **De la carpeta hermana de Claude** solo van `subagents/` y `tool-results/`; lo demás (`session-memory`…) se deja y se avisa (`not_included`).
- **Los títulos y primeros mensajes van sin posibles secretos**, en el manifiesto, en los registros de título y en el índice de Codex; en un grupo, también en el índice del espacio (y al volver a subir se tapa el que dejó un copysse anterior).
- **El manifiesto va sin el nombre de este equipo ni la carpeta personal**: al importar sale «otro equipo», y la carpeta personal se deduce por la forma de la ruta (`/home/…`, `/Users/…`, `C:\Users\…`). Un copysse anterior lo abre, pero no la deduce: hay que importarlo con `--cwd` (R6).
- **Memoria y checkpoints:** con `--share` no van aunque se pidan (`not_included`). En un grupo, la memoria y las instrucciones van solo con `--with-memory` y `team_memory`.

**Viaja tal cual:**
- lo que escribas o pegues en el chat;
- la salida de los comandos del agente (también `cat CLAUDE.md`) y de las búsquedas (Grep y Glob);
- lo que el agente cite o resuma en sus respuestas, aunque salga de tus instrucciones;
- las órdenes de los hooks que queden en los registros que viajan;
- las rutas, con tu usuario y la carpeta del proyecto;
- un `SKILL.md` que el agente lea con Read;
- los demás archivos que leyó o editó.

**Posibles secretos:** se cuentan por tipo, nunca el valor, y **no se tapan** en la conversación. Después de escribir el archivo se vuelve a contar **por tipo** (`SecretsGrew`): si hay más de alguno que en la vista previa, se avisa (el archivo ya está creado). Un `push` a un grupo en ese caso no sube nada.

**Vista previa** de `--share`, antes de escribir: lo que se tapa, los posibles secretos y qué podrá leer quien lo reciba (avisos `share`, `share_scrub` y `secrets`). Si la herramienta no tiene filtro (`unchecked`), confirmación de peligro `experimental`.

**`--json`:** `data` y `preview.export` (`preview.kind:"export"`) = `{path, size, tool, account, chats[], with_memory, with_checkpoints, share, hidden {memory, identity, other, invalid}, unchecked, secrets[]}`. Sin confirmar, código 3 con `create` (normal).

**Nota de seguridad (H3).** Antes de la v0.3.0, los grupos tapaban menos de lo que decía la vista previa: pudieron viajar, entre otros, ediciones y lecturas de CLAUDE.md, AGENTS.md y MEMORY.md, cuerpos de habilidades, identificadores de organización y las instrucciones `developer` de los turnos de Codex. Solo afecta a lo compartido con compilaciones de `master`, porque la v0.2.0 publicada no tiene grupos. Lo ya compartido no cambia (§4.3).

### 18.5 `account ls --json` y errores de opciones

- `{accounts:[{tool, name, number?, main, active, email?, email_source?, mode?, state, method?, format_only?, home, command, sessions}]}`, con `state` = `logged_in`, `logged_out`, `session_closed`, `no_home`, `unknown` o `no_status`, y `sessions: -1` si no se pudieron contar. Nunca lleva un token ni una credencial. `ls` y `list` son lo mismo.
- `account usage [--live] --json` (2026-12-14): `{accounts:[{tool, name, number?, main, command, state, live, can_probe, read_at?, plan?, windows:[{kind, scope?, minutes?, used_percent, left_percent, resets_at?, renewed}], error?}]}`, con `state` = `ok`, `no_data`, `unsupported`, `live` (Antigravity: se pregunta con `--live`) o `error`, y `kind` = `5h`, `week` u `other`. Sin `--live` solo lee lo que cada herramienta dejó en disco (puede ir atrasado); con `--live` pregunta lo real a las que tienen `can_probe` (Claude Code, Codex y Antigravity), sin gastar turnos (DESKTOP_BRIDGE.md, «Ampliación: límites de uso de cada cuenta»).
- **Una opción mala** en `account ls` o `session export` da el código 2 (antes 1) y, con `--json`, el sobre de error (`code:"usage"`). Las órdenes del servidor (`server`, `push`, `pull`, `team` y `handoff`), igual: ya daban el código 2 y ahora dan también el sobre.
- `copysse account help` y `copysse session help` existen, y `copysse help` nombra todas las acciones de `server` y de `team`.

### 18.6 Pistas de la CLI

Los errores que nombran órdenes u opciones son `HintError`: la terminal enseña la orden y la app, la pantalla (`StepServers` → «Servidor», `StepTeams` → «Servidor → Grupos», `StepPickChat` → «elige otra conversación»). `TestNoBareCLIErrors` (`clihints_scan_test.go`) recorre `app`, `domain`, `infra/hub`, `infra/hubstate` e `infra/serverrepo` y falla si aparece uno nuevo sin pista. **Quedan 14** admitidos, en pantallas que no son del servidor o que el puente ya reescribe: `accounts_add.go` (4), `accounts_remove.go` (1), `auth_import.go` (3), `ext_transfer.go` (1), `handoff_auth.go` (1), `handoff_plan.go` (1), `import_dest.go` (1) y `team.go` (2). La lista solo puede bajar.

Adoptar una cuenta ajena (§14) sigue siendo solo de la terminal, pero la app ya no enseña la orden: propone otro usuario o «Usar un usuario que ya tengo».

### 18.7 Errores, avisos y confirmaciones nuevos

| Id | Qué es |
|---|---|
| `chat_changed`, `chat_handed_off`, `not_mine` | errores (código 1) de §18.3 |
| `server_chat_rm` | confirmación de **peligro** |
| `handoff_shared_user` | aviso y confirmación **normal** (§14) |
| `only_copy` (de peligro), `server_newer`, `not_compared`, `state_not_saved` | avisos de borrar |
| `share`, `share_scrub` | avisos de `--share` |
| `not_anywhere`, `unknown` | estados nuevos de una conversación; `not_anywhere`, solo al borrarla |

### 18.8 Pruebas

- **Ver y borrar:** en `app`, `TestServerShow`, `TestServerShowPartial`, `TestServerChatRemove` (y `…Rejects`, `…OtherDevice`, `…Unseen`, `…Races`, `…Team`, `…Pinned`, `…ConfirmBinds`, `…Lost`, `…Canceled`, `…Unknown` y `…StateNotSaved`), `TestWithoutChats`, `TestOneStored` y `TestMine`; en `present` y `jsonv1`, `TestServerShowLines`, `TestChatRemoveLines` y `TestServerShowJSON`; en `cmd`, `TestServerShowCommands`; en el puente, `TestServerShow`, `TestServerChatVersions`, `TestStartChatRemove`, `TestStartChatRemoveRefused` y `TestStartChatRemoveUnknown`.
- **Versiones:** `TestMixedVersions`, `TestMixedRemoveWarns`, `TestLegacyState`, `TestHostileBorn`, `TestPushRepeatedID`, `TestDropStaleBases` y, en `domain`, `TestContinues`.
- **Compartir:** en los adaptadores, `TestShareLeaks`, `TestShareKeepsConversation`, `TestShareTitles`, `TestShareSidecar`, `TestShareReminders` (Claude Code) y `TestSharePatches` (Codex); en `domain`, `TestIsPersonalPath` y `TestSecretsGrew`; en `app`, `TestExportShare` (y `…Unchecked` y `…Recheck`), `TestExportOwnUnchanged`, `TestTeamShareTexts` y `TestTeamTitleHealed`; `TestFilterRecords`, `TestFilterLinesDrops`, `TestExportPlanShare`, `TestSessionExport` y `TestSessionExportShare`; en el puente, `TestExportShareBridge`.
- **Usuario que ya existe:** `TestHandoffSharedUser`, `TestServerCheckSharedUser`, `TestProbeDedicated` y `TestStartServerUse`.
- **CLI:** `TestAccountList`, `TestAccountListJSON`, `TestHubBadOptionsJSON`, `TestHelpActions`, `TestHelpSubcommands`, `TestCLIHints`, `TestCLIHintErrors` y `TestNoBareCLIErrors`.
- **Contenedor (`sshit`):** 16 de 16 subpruebas, con `content` (subir, `server show`, `--versions`, `rm` en dos pasos, el objeto desaparece, la local sigue y el otro equipo deja de verla).

**Pendiente:** probar `server show`, `server chat rm` y un usuario que ya existe en un servidor real; un archivo `--share` abierto por otra persona (con E7).

## 19. Estado de la v0.4.0 (2026-12-01)

Motor, CLI y app: qué copysse hay en el servidor y ponerlo al día, entregas de cuenta sin frase, lo que hay abierto allí, skills en tu espacio, leer una conversación guardada y el nombre fijo del equipo. Diseño: [DISENO_v0.4.0.md](DISENO_v0.4.0.md). API y JSON: [API_v0.4.0.md](API_v0.4.0.md). Revisiones: [AUDITORIA_v0.4.0.md](AUDITORIA_v0.4.0.md). Lo que no toca al servidor (conversaciones y papelera de este equipo), en ARQUITECTURA.md §8 y UX_DESKTOP.md.

### 19.1 El copysse del servidor

- **Estado** (`servers_version.go`): `missing`, `current`, `newer`, `outdated` o `unknown`. Solo se ordena lo que se entiende (`v1.2.3`, sus previas y las compilaciones posteriores de git, también las de después de una previa); una de desarrollo, `-dirty` o con un sufijo raro nunca sale «al día». Lo que **parece** más nuevo cuenta como más nuevo: nunca se sube nada encima.
- **`--install-copysse`** (`install_copysse`, normal) sube este binario si falta, es más antiguo o no se puede saber, y solo a `~/.local/bin/copysse`, si el que se usa allí es ese. Antes lo ejecuta en el servidor; deja el anterior en `copysse.prev` y lo devuelve si el nuevo no arranca en su sitio (`copysse version`, 20 s como mucho). No sigue un `copysse` o `copysse.prev` que sean carpetas (códigos 7 y 8 del script).
- **Uno que dice ser igual o más nuevo, pero no se porta como tal** (le faltan las correcciones de la auditoría de la fase 3) se puede cambiar con la confirmación **de peligro** `reinstall_copysse`, en `handoff --install-copysse` y en `server check --install-copysse`.
- **Pasar el trabajo exige v0.3.1 o posterior** (`domain.MinHandoffVersion`). La versión declarada no basta: vale si `handoff inspect` dice la capacidad `audit3` (va compilada) o si declara v0.3.1 o más y **además** rechaza una llave vacía en `handoff clean --keep-auth`, como el código corregido. Protege de un copysse antiguo, no de un servidor hostil. Uno con las correcciones pero más antiguo que el de aquí es un aviso.
- **Capacidades** (`features` de `handoff inspect`): `audit3`, `from` (entiende de qué equipo viene un traspaso) y `sessions`. El origen (`nombre@equipo`, declarado) solo viaja si el servidor dice `from`: un copysse anterior rechazaría la cabecera.

### 19.2 Entrega de cuenta sin frase

- **Subir:** `push --account --no-delivery-passphrase` (`no_delivery_passphrase`, de peligro; con `--keep`, además `keep_no_passphrase`); una frase por `--passphrase-stdin` no se usa. En la app, la casilla de la frase está **encendida por defecto**.
- **Formato:** que va sin frase lo dice el **id** (`dn-…`; con frase, `d-…`), no un campo: un copysse v0.3.1 borra del índice los campos que no conoce. El id va en el índice autenticado y en el sello; lo de dentro lleva además un HMAC con la llave del espacio, con su propio prefijo. Una `d-` abierta como `dn-`, o al revés, es `integrity`.
- **Bajar:** solo con `--delivery ID --no-delivery-passphrase` y la confirmación **de peligro** `unverified_delivery`, que dice de quién dice ser, cuándo se subió y que no se puede comprobar. Sin id, si entre lo pendiente hay **cualquier** `dn-`, es un error de uso que las nombra, aunque la más reciente lleve frase. También lo son `--no-delivery-passphrase` junto a `--passphrase-stdin`, pedir una `dn-` sin la opción y la opción con una `d-`.
- **v0.3.1** no la entiende: falla sin consumirla, y al escribir el índice conserva su id (comprobado con su binario).
- **`server account ls`** enseña las entregas y **`server account rm ID`** (`server_account_rm`, normal) borra su archivo cifrado y su línea del registro. La cuenta de cada equipo no se toca. Si se pierde la respuesta, se vuelve a mirar antes de decir nada.

### 19.3 Lo que hay abierto en el servidor

`server sessions [--all]` se lo pregunta al copysse de allí (`handoff list` y `session list --all --all-accounts --open --json`, con topes: 8 MiB, 2000 conversaciones y 200 traspasos). Solo lee, solo el usuario con el que entra copysse y nunca por la puerta de un grupo.

- **Traspasos,** los pasara el equipo que los pasara: `from` es declarado y `here` dice si fue este (solo entonces se trae de vuelta desde aquí). Los más nuevos primero, y `truncated` si no cupieron todos; los de este equipo que no quepan se preguntan aparte. Uno cuyo estado **no se puede leer** sale como `unreadable`, y nada suyo se borra ni se para.
- **Conversaciones** abiertas (con `--all`, también las cerradas), con su `ref` `HERRAMIENTA:CUENTA:ID`: la misma puede estar en dos cuentas.
- **Procesos** `claude` o `codex` sin copysse, con su `ref` `HERRAMIENTA:PID@INICIO`. Lo que solo lleva el nombre (`exec -a claude …`) o es un auxiliar (`mcp`…) se ve, pero sin referencia.
- **Sin copysse allí o con uno antiguo**, `missing: no_copysse | old_copysse` y cómo ponerlo al día. Lo que no se pudo mirar lleva su error (`handoffs_error`, `sessions_error`) y lo demás llega igual.

**`server session attach ID`** entra en el tmux de un traspaso (`--print` solo da la orden). **`server session stop ID`:**
- un traspaso de este equipo se cierra como con `handoff back --stop` (`handoff_stop`, normal); el de otro equipo, una conversación o un proceso suelto son **de peligro** (`server_stop`). Un `--accept server_stop` sobre un proceso exige la referencia con su hora de inicio (si no, código 2);
- el servidor coge el proceso antes de mirarlo (pidfd en Linux) y comprueba otra vez usuario, herramienta (por el ejecutable de verdad) e inicio (±2 s). Si no es el mismo, `process_changed`. Se le manda SIGTERM y se esperan 15 s; si no termina, código 7. **Nunca SIGKILL**;
- si no se sabe qué traspasos hay, si dos conversaciones dicen el mismo pid o si el proceso trabaja en la carpeta de un traspaso, **no se para nada**.

**`server session rm ID`** (`server_session_rm`, normal) manda una conversación a la papelera de allí (30 días). Ni las abiertas ni las traspasadas; un traspaso ilegible también bloquea.

### 19.4 Skills en tu espacio

`ext push`, `ext pull`, `ext remote ls|show|rm` y `server show` (EXTENSIONES.md §13). Lo que importa del servidor:

- **Espacio aparte**, `personal-copysse-extensions` (27 caracteres: un grupo tiene 24 como mucho, así que ninguno puede llamarse igual), con la llave del personal y con índice, HEAD, candado, MAC y limpieza propios. Motivo: un copysse v0.3.1 descarta del índice lo que no conoce y borra por huérfanos los objetos que no nombra; con un campo en el índice personal se perderían las skills (`TestExtOldClientSafe`).
- Lo crea el primer `ext push`. Su `key.age` es un texto de relleno. Si desaparece y este equipo ya lo había visto, es `integrity`. Lo cambian o lo leen solo quienes tienen la llave del espacio personal; `server rm --purge` también lo borra, y lo dice.
- Va igual que con las conversaciones: cifrado y autenticado, 5 versiones, dos equipos a la vez sin pisarse, y al borrar, la referencia con su versión (`TIPO:NOMBRE@N`, `server_ext_rm` de peligro).
- **Nunca a un grupo** (código 2): allí serían código de otra persona.
- `ext remote show` y `pull` descifran en una carpeta temporal 0700 que se borra siempre.

### 19.5 Leer una conversación guardada

`server chat show ID[@N] [--team EQUIPO] [--from N] [--limit N]` la baja entera, la descifra en una carpeta temporal 0700 que se borra siempre y da una página de mensajes, como `session show`. No instala nada. Claude Code y Codex; con otra herramienta, `unsupported`. Anota la revisión del índice que vio (`MaxRev`), como cualquier lectura: protege del retroceso. El texto del chat va tal cual en `--json` (a propósito) y saneado en la terminal y en la app.

### 19.6 El nombre de este equipo

- `<config>/device.json` (0600): un nombre y un id aleatorio, creados la primera vez. Es lo que se declara al subir, en un grupo y en el manifiesto de los paquetes (con `--share`, sigue sin ir). `copysse device [--json]` y `device rename NOMBRE`.
- **Alias:** los nombres anteriores quedan apuntados aquí (32 como mucho) para reconocer «lo mío»; nunca salen de lo que diga un servidor y **no dan permiso para nada**: borrar en un grupo sigue exigiendo que la última versión la subiera este equipo (`SyncBase.Mine`).
- Un nombre de red de fábrica (`fedora`, `localhost`, `DESKTOP-…`) lo puede tener otro equipo: uno nuevo se llama `fedora-1a2b` (con un trozo de su id), y el de fábrica no entra como alias, ni al renombrar, salvo que conste en el estado de aquí. Solo en el espacio personal cuenta como este equipo, para no repetirse en su lista de miembros. Los nombres ya guardados no cambian.
- Un archivo dañado no se pisa: se usa el nombre de red y se avisa (`device_unreadable`).

### 19.7 Compatibilidad

- Con un copysse **v0.3.1** en otro equipo: no ve ni toca las skills, rechaza una entrega sin frase sin consumirla y todo lo suyo sigue igual. Con uno anterior no hay nada que cambiar (la 0.2.0 no tiene servidor).
- Con **v0.3.1 en el servidor**: pasar el trabajo funciona; `server sessions` dice `old_copysse`. Volver el servidor a v0.3.1 con traspasos nuevos en marcha da su estado por dañado.
- **Windows y macOS solo se compilan**; en macOS no hay pidfd, así que la ventana al parar un proceso es mínima, pero existe.

### 19.8 Errores, avisos y confirmaciones nuevos

| Id | Qué es |
|---|---|
| `no_delivery_passphrase`, `keep_no_passphrase`, `unverified_delivery`, `server_stop`, `server_ext_rm`, `reinstall_copysse`, `trash_empty`, `runs_code`, `ext_plugin`, `with_secrets` | confirmaciones **de peligro** |
| `handoff_stop`, `server_session_rm`, `server_account_rm`, `session_rm`, `ext_rm`, `ext_push`, `ext_pull` | confirmaciones **normales** |
| `process_changed`, `trash_conflict`, `trash_missing`, `unsupported`, `ext_not_found`, `no_extensions`, `ext_changed`, `ext_not_yours` | errores (código 1) |
| `busy` | también «otra orden está usando la papelera» (código 7) |
| `copysse_outdated`, `device_unreadable`, `server_copy_kept`, `left_behind`, `trash_held`, `ext_kept`, `ext_skipped`, `ext_other_scope`, `ext_plugin` | avisos |

### 19.9 Pruebas

- Contenedor (`sshit`): 19 de 19, también con los binarios de v0.3.1 y `7a6048d`, y con la carpeta temporal vacía tras SIGKILL, TERM, HUP, INT y QUIT.
- En `app`, `TestServerSessions*`, `TestServerSessionRm`, `TestHubFlowRemoveDelivery`, `TestExtOldClientSafe`, `TestExtServerTampering`, `TestExtHostileIndex`, `TestExtRaces` y `TestExtLostReply`; las PoC de las revisiones, invertidas, quedan como pruebas de regresión.

**Sin probar:** nada de esto en el VPS real; Windows y macOS; NFS; un miembro hostil de grupo con red real. **Pendiente:** usar en el servidor una conversación ya subida (v0.5.0, DISENO_v0.4.0.md §8), traer una conversación suelta de allí y leer la que está abierta en el servidor.

## 20. Estado de la v0.5.0 (2026-12-24)

Motor, CLI y app: conectar como cualquier cliente ssh, workspaces, lo suelto, el resumen, usar en el servidor lo guardado y abrir un workspace en otro equipo con un código. Diseño: [DISENO_v0.5.0.md](DISENO_v0.5.0.md). Formatos, firmas y JSON: [API_v0.5.0.md](API_v0.5.0.md), que manda si algo de aquí no coincide.

### 20.1 Qué cambia de lo anterior

- **§10, la huella:** copysse sigue sin aceptarla por ti, pero ahora la enseña y la acepta la persona, en la terminal o en la app (confirmación de peligro `host_key`, que ni `-y` ni `--accept` dan por buena). Con `--json`, código 5 y `--host-key`. Una cambiada, nunca.
- **§10, la contraseña:** se puede entrar con ella. La pide ssh a copysse por `SSH_ASKPASS` y un socket local 0700 con un token de un solo proceso; nunca va en argv, en el entorno, en `--json` ni a disco. Solo se contesta la pregunta del destino final (ni a un salto ni a un segundo factor). Con la frase de una llave no se admite teclado interactivo, para que el servidor no la imite.
- **§2, el almacén:** `spaces/<nombre>` admite espacios `workspace`, con frase o **sin cifrar** (`index/<rev>.json`, `objects/<sha256>.copysse`), y `loose/` guarda lo suelto. `personal` y sus skills no se mueven: una v0.3.1 o v0.4 en otro equipo los sigue usando.
- **`hub.sh`:** órdenes nuevas `wsls`, `wsnew`, `wsrm`, `pairput`, `pairtake` y `pairback`. La puerta de un grupo no las lleva. Los scripts viajan sin comentarios ni sangría y `fetch` pide de 100 en 100 objetos, para caber en la línea de órdenes de Windows (`TestFitsWindows`). Antes, preparar un grupo desde Windows no cabía.

### 20.2 Usar en el servidor (`server run`)

El servidor no puede abrir el workspace, así que no arranca él lo guardado: **este equipo** lo baja, lo abre en una carpeta temporal 0700 y lo manda como un traspaso normal (§5), con su proyecto o en una carpeta vacía. La cuenta de este equipo no se toca y la conversación no se instala aquí. El registro del traspaso apunta de dónde salió (`origin`) y `handoff back` guarda allí la versión nueva; si no se puede, es un aviso, porque el trabajo ya está aquí.

### 20.3 Abrir en otro equipo y recuperar

- **`space pair`** envuelve la llave del workspace con un código de 60 bits (scrypt 2^20, como `key.age`). Está en el servidor 10 minutos como mucho, con su reloj; se toma con `mv` (una vez) y, si el código no era, se devuelve. Nunca en un grupo. Sin PAKE: decisión P4.
- **`--recovery-code`** genera la frase (130 bits). Se escribe con `WriteNew` (0600, sin pisar) **antes** de crear nada.
- El código de emparejar es la única cosa secreta que cruza el puente de la app (`op:done.secretCode`): se enseña una vez, no se guarda ni se registra. El de recuperación no lo cruza.

### 20.4 Protección contra la degradación

Un workspace que este equipo vio con frase y ahora dice ir sin cifrar es `space_downgrade` (código 8) y no se usa. Uno sin cifrar visto por primera vez pide `plain_space` antes de subir nada; al bajar de él, `plain_unverified`. Las cuentas van siempre cifradas.

### 20.5 Revisión y pruebas

- La lista de [API_v0.5.0.md](API_v0.5.0.md) §6, punto por punto contra el código. Corregido: el límite de la línea de órdenes en Windows y el teclado interactivo cuando se ofrecen a la vez contraseña y frase de llave.
- Contenedor (`sshit`), con un sshd de verdad: contraseña, huella nueva, `install-key`, workspaces entre dos equipos, código de un solo uso, un servidor que quita el cifrado, lo suelto y `server run` ida y vuelta. Toda la batería con `-race`.

- VPS real (2026-12-24, con una configuración aparte y un chat inventado): conectar con llave, workspace con frase, subir y bajar, código de un solo uso, lo suelto y `server run` con el Claude de allí, ida, vuelta y limpieza. Sin sesión iniciada allí, su trabajo se simuló. «personal» quedó idéntico.

**Sin probar:** contraseña, huella nueva e `install-key` en el VPS; el agente trabajando allí con sesión; Windows y macOS (el askpass y sus permisos solo están compilados). **Pendiente:** la parte de SSHorus (§9) y juntar las skills de `personal` en su workspace (P5).
