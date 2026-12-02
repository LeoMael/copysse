# Revisión de seguridad: v0.4.0

Fecha: 2026-12-01. Es un resumen. Los informes completos, con archivo, línea y prueba de concepto de cada hallazgo, están en [revisiones-v0.4.0/](revisiones-v0.4.0/). El diseño resultante, en [SERVIDOR.md](SERVIDOR.md) §19, [EXTENSIONES.md](EXTENSIONES.md) §6, §12 y §13, y [ARQUITECTURA.md](ARQUITECTURA.md) §8.

**Qué se revisó:** todo lo añadido desde la v0.3.1 en la rama `dev-0.4.0` (bloques A a D): conversaciones y papelera, skills, servidor, cuentas sin frase, nombre del equipo y la app.

| Revisión | Alcance | Resultado |
|---|---|---|
| [Conversaciones y skills](revisiones-v0.4.0/conversaciones-y-skills.md) | bloques A y B y su puente, sobre `00b641d` | 3 altos (A1-A3), 9 medios (M1-M9), 13 bajos (B1-B13) |
| [Servidor y cuentas](revisiones-v0.4.0/servidor-y-cuentas.md) | bloque C y su puente | 0 altos, 1 medio (M1), 14 bajos (B1-B14), 1 de documentación (D1) |
| [Segunda revisión](revisiones-v0.4.0/segunda-revision.md) | las correcciones de las dos | 0 altos, 0 pérdidas de datos; 10 nuevos, de media a baja (N1-N10) |
| Fugas y consumo | memoria, procesos, descriptores y temporales, en Go y en la app | corregido (abajo) |
| [Revisión final](#revisión-final) | lo posterior a la segunda revisión | 0 altos, 1 medio, 9 bajos (F1-F10) |

**Cómo:** independientes, sin tocar el repositorio ni un servidor real; con carpetas personales temporales, binarios de verdad (el nuevo, `00b641d`, v0.3.1 y `7a6048d`), procesos reales matados con SIGKILL y el contenedor de `sshit`. Cada arreglo lleva su prueba de regresión; en las dos primeras revisiones, casi todas se comprobaron deshaciendo el arreglo (mutaciones).

## Conversaciones y skills

| Id | Hallazgo | Cómo quedó |
|---|---|---|
| A1 · alta | Una skill podía ser un plugin de Claude Code (`.claude-plugin/`…): sus hooks y MCP arrancan al abrir la siguiente sesión, sin usarla, y se instalaba sin decirlo | **Corregido.** No se instala en ninguna herramienta (`cause: plugin`) salvo con `--allow-plugin` y la confirmación de peligro `ext_plugin`, que dice qué y cuándo se ejecuta. Manda el contenido, no lo que diga el índice. `push` y `export` lo marcan (EXTENSIONES.md §6). Afinado en N2 |
| A2 · alta | Órdenes en línea y encabezados que Claude ejecuta y copysse no veía (saltos de línea, `` ```! `` en cualquier sitio, `---` con espacios raros, `<<`, `...`, `#!` sin bit, `agents/openai.yaml`) | **Corregido.** Un solo analizador (`extkit`) para inventario, planes y vista previa; ante la duda, ejecuta. Probado con unas 45 variantes. Afinado en N7 |
| A3 · alta | Dos copysse a la vez podían perder el registro de una conversación de la papelera | **Corregido.** Candado entre procesos (`infra/lockfile`) en las dos papeleras, entradas ocultas (`.new-`, `.del-`) y nunca se borra una entrada con contenido. Tres procesos a la vez y casi 2000 SIGKILL, en un disco y entre dos: ni un archivo perdido |
| M1 · media | `-y` aceptaba `runs_code` y `with_secrets` en `ext copy`, `import` y `export` | **Corregido.** Siempre `ConfirmGate`: lo de peligro, solo con `--accept` o en una terminal de verdad. **Cambia para scripts** |
| M2 · media | Morir a mitad de un borrado entre discos dejaba la conversación irrecuperable y la caducidad la borraba | **Corregido.** Copia a un nombre temporal con fsync; las entradas dicen `state`, `missing` y `conflicts`, lo incompleto no caduca (`trash_held`) y `restore --partial` lo devuelve sin pisar |
| M3 · media | Un agente con una orden de más de 64 KiB no existía para el guardián; `FilesKnown` no se miraba; rutas con espacios en macOS | **Corregido.** Se lee entera; si no se puede saber qué archivos tiene un agente, no se mueve nada suyo |
| M4 · media | Un reloj adelantado o un manifiesto sin fecha vaciaban la papelera al mirarla | **Corregido.** Mirar nunca borra; fecha más tardía de tres; sin fecha no caduca; 24 h de gracia desde que se vio caducada |
| M5 · media | Los subagentes de Codex se movían sin mirar sus traspasos ni decirlo | **Corregido.** Se comprueban y salen en la vista previa (`subagents[]`); uno de otra carpeta no se arrastra |
| M6 · media | `prune` movía algo usado después de la vista previa | **Corregido.** Se mide otra vez antes de mover: `prune` la deja (`chat_changed`), `rm` rechaza. Coste corregido en N1 |
| M7 · media | La misma skill en la cuenta y en el equipo: no se podía elegir y una se perdía en silencio | **Corregido.** `Scope` en la identidad y `--scope`; por tipo se avisa (`ext_other_scope`) |
| M8 · media | `ext import` no dejaba ver el contenido antes de instalar | **Corregido.** `ext inspect` y, en la app, «Ver» antes de instalar |
| M9 · media | El filtro de secretos de `ext push` era más estrecho que el de los traspasos | **Corregido.** Una sola lista de nombres (`infra/secretname`) y detectores nuevos. Afinado en N3 |
| B1-B3 | El tope de 8 pistas escondía lo grave; se recortaba antes de tapar; `description` sin tapar | **Corregido** |
| B4, B5 | Texto «copia aparte» falso para skills; `removable` no coincidía con lo que acepta `rm` | **Corregido** |
| B6, B7 | Un borrado a medias se restauraba como bueno; restaurar podía pisar un archivo aparecido en medio | **Corregido.** `.del-`, hash al restaurar (una dañada, solo con `--damaged`) y sin pisar |
| B8 | Un manifiesto de papelera manipulado restauraba cualquier ruta de la cuenta | **Corregido.** `OwnsPath` por herramienta, y no se borra lo que no se nombra |
| B9, B10 | Deshacer cambiaba las fechas; la pregunta de `purge` no nombraba las skills | **Corregido** |
| B11 | Una línea añadida a `history.jsonl` o `session_index.jsonl` entre la última comprobación y el `rename` se pierde | **Límite declarado:** Claude y Codex no respetan ningún candado que lo cierre (como en SERVIDOR.md §17) |
| B12 | `text.Sanitize` deja caracteres invisibles (U+200B…), que permiten nombres que parecen otros | **No se cambia:** es de todo el programa y son normales en árabe y hebreo |
| B13 | `ext pull` aceptaba `runs_code` con `-y` (decisión del diseño) | **Cambiado:** también es de peligro |

## Servidor, cuentas y equipo

| Id | Hallazgo | Cómo quedó |
|---|---|---|
| M1 · media | Al traer una cuenta, una entrega sin frase se aceptaba sin pedirla: quien robara la llave del espacio podía cambiar la tuya, con frase, por una suya sin frase | **Corregido.** Solo por su id, con `--no-delivery-passphrase` y la confirmación de peligro `unverified_delivery`; nunca se elige sola y un desacuerdo es un error, también en la app (SERVIDOR.md §19.2) |
| B1 | Si el estado de un traspaso no se podía leer, su conversación se podía borrar y su agente, parar | **Corregido.** Sale como `unreadable` y bloquea lo suyo |
| B2, B3 | Parar «por conversación» podía parar otra (pid reutilizado); sin la lista de traspasos se paraba un agente propio | **Corregido.** Se compara el inicio; con dos conversaciones del mismo pid, o sin saber qué traspasos hay, no se para nada; `StopProc` los mira también en el servidor |
| B4 | La misma conversación en dos cuentas del servidor no se podía nombrar | **Corregido.** `HERRAMIENTA:CUENTA:ID` |
| B5 | «Es esa herramienta» se decidía por el nombre del proceso | **Corregido** para parar: se mira el ejecutable y se filtran los auxiliares (`mcp`…). Un `exec -a claude node …` sigue contando |
| B6 | Un copysse del servidor sin las correcciones, pero que dice ser igual o más nuevo, no se podía cambiar | **Corregido.** Confirmación de peligro `reinstall_copysse` |
| B7, B8 | La lista de traspasos se cortaba por los más nuevos; `server account rm` podía dejar el objeto | **Corregido.** Los más nuevos primero y `truncated`; se borra otra vez si se perdió la respuesta |
| B9 | Casos raros al instalar copysse allí (carpetas, restos, un binario que se cuelga) | **Corregido.** Códigos 7 y 8, barrido de restos y 20 s para `version` |
| B10 | «Nunca cambia uno más nuevo» no se cumplía con versiones que no entiende | **Corregido.** Lo que parece más nuevo cuenta como tal. Y entre previas, N9 |
| B11 | La app cambiaba de entrega sola si la elegida desaparecía | **Corregido.** Se dice y no se pasa a otra |
| B12 | Leer no siempre anotaba la revisión vista del índice | **Corregido.** Se anota al abrir el espacio |
| B13 | Un nombre de red genérico (`fedora`) entraba como alias y ampliaba «lo mío» en un grupo | **Corregido** en dos pasos (ver N4) |
| B14 | `device.json`: candado con una ventana y, dañado, sin aviso | **Corregido.** `infra/lockfile` y el aviso `device_unreadable` |
| D1 | La documentación de seguridad no decía nada de la v0.4.0 | **Hecho** (2026-12-01): SERVIDOR.md, GUIA_SERVIDOR.md, EXTENSIONES.md, DESKTOP_BRIDGE.md, API_v0.4.0.md, UX_DESKTOP.md y ARQUITECTURA.md |

**Quedó como límite** (informativo): una entrega que otro equipo tiene apartada se puede marcar como caducada (solo denegación, igual que en la v0.3.1); un Codex con varias conversaciones en un proceso no se puede parar desde aquí; `device.json` puede quedar en el usuario del servidor tras un traspaso.

## Segunda revisión

Sobre las correcciones, en una copia de las 10:31 del 2026-12-01: no incluía el trabajo de fugas ni el cambio de `ext pull`. Dio por cerrados A1-A3, M1-M9, M1 del servidor y los bajos, salvo B13 del servidor (N4) y B12, y encontró:

| Id | Hallazgo | Cómo quedó |
|---|---|---|
| N1 · media | `session prune` pasó a ser cuadrático (100 conversaciones de 2 MB: de 5,6 a 25,3 s) | **Corregido.** Se mide el grupo en una llamada; solo si falla, se parte por la mitad para encontrar cuál |
| N2 · baja-media | Skills normales contaban como plugin por un `hooks.json` o un `.mcp.json` de ejemplo, con un texto falso | **Corregido.** Plugin = carpeta de manifiesto a cualquier nivel o esos nombres en la raíz; más abajo son una pista normal. El texto distingue lo que Claude carga solo de lo que no |
| N3 · baja-media | Skills de documentación fuera por su nombre (`references/secrets.md`) o por ejemplos (`your-api-key`); `ext export --all -y` las omitía sin que se notara | **Corregido.** De la documentación y del código decide el contenido; los ejemplos evidentes no cuentan; export dice «El paquete NO está completo» y `--with-files` incluye lo que se nombre. Las listas de los traspasos no cambian |
| N4 · baja | B13 seguía abierto: el nombre de fábrica entraba como nombre y, al renombrar, como alias | **Corregido.** Un equipo nuevo con nombre de fábrica se llama `fedora-1a2b`; uno de fábrica no queda como alias salvo que conste en el estado de aquí. Los `device.json` ya creados no cambian |
| N5 · baja | Una restauración cortada al final dejaba un aviso para siempre | **Corregido.** Las entradas sin manifiesto y sin archivos se quitan; las que no se pueden leer se listan aparte (`broken`) y `trash empty` las borra, con su confirmación |
| N6 · baja | Copias a medias entre discos que nadie recogía | **Corregido** en las dos papeleras |
| N7 · baja | Un `description` con «: » sin comillas, o un `.md` que empieza por `---`, pedía `runs_code` | **Corregido** si el encabezado se entiende como lo entiende Claude Code; ante una ambigüedad real, sigue contando |
| N8 · baja | La papelera solo caducaba al usar `rm` o `prune`, y la app decía que se borraba sola | **Corregido.** La app barre al abrirse lo ya caducado, con las mismas salvaguardas, y el texto dice lo que pasa |
| N9 · baja | Entre previas (`rc1` aquí, `rc2` allí) se subía encima | **Corregido.** Se ordenan por clase (alpha, beta, rc) y número |
| N10 · baja | Sueltos: un proceso que termina al mirarlo bloqueaba `rm`; deshacer entre discos cambiaba fechas; faltaba el remedio de un traspaso ilegible; la app no podía devolver una skill dañada; el estado local se escribía sin candado | **Corregido** (ver el detalle abajo) |
| `ext pull` | `runs_code` con `-y` (B13 de skills) | **Corregido.** De peligro, en la CLI, el puente y la app |

**N10, uno a uno:** un proceso que termina al mirarlo (o zombi) ya no bloquea; las carpetas conservan su fecha al deshacer entre discos; un traspaso con el estado ilegible dice la ruta del archivo y qué hacer con él; la app puede devolver una skill dañada («Recuperar»); el estado local del almacén se guarda con candado y fusionando (`HubState.Update`); se miran también `SKILL.json` y `SKILL.toml` y, como pista, `.claude/settings*.json` y `.vscode/tasks.json`.

Además, `account add --copy skills` avisa de las skills que son plugins (sin bloquear: son cuentas propias).

**Comprobado tras corregir:** la prueba de concepto de N1 pasó de 25,3 a 3,5 s con 100 conversaciones; 276 y 588 muertes con SIGKILL entre dos discos, sin pérdidas ni restos; y, de 62 skills oficiales, ninguna cuenta como plugin y una se aparta por posibles secretos en su contenido. En N1-N10 no se deshizo cada arreglo para ver fallar su prueba: vale lo que mostraron las pruebas de concepto.

**Quedó como está:** un `hooks:` a principio de línea dentro de un bloque de texto del encabezado, y las anclas y alias de YAML, siguen pidiendo `runs_code`; al limpiar, saber si otra cuenta tiene la conversación sigue siendo una búsqueda por cada una.

## Fugas y consumo

El usuario pidió cero fugas de memoria, procesos, descriptores y temporales. Encontrado y corregido, cada cosa con su prueba:

- **Temporales con datos descifrados** tras un SIGKILL: se quedaban una hora (también en el servidor, con la llave y el chat dentro de `handoffs/in-*`). Ahora llevan un candado y los barre el siguiente arranque (`infra/scratch`). Con las demás señales y salidas ya se limpiaban.
- **Restos `.copysse-stage-*`** junto al destino de una instalación cortada: antes no se barrían nunca.
- **`hub.Commit`** volvía con una gorutina leyendo archivos; **`handoff` (pack)** con una respuesta rota esperaba al servidor hasta 30 minutos.
- **Cancelar** mataba solo al programa hijo y no a sus hijos. Ahora, el árbol (salvo ssh).
- **App:** los maestros ssh quedaban 60 s vivos al cerrar; no se esperaba a las lecturas; una pregunta sin respuesta dejaba la operación viva para siempre (ahora, 30 minutos); un pánico en una operación cerraba la app; la caché de consultas no borraba nunca; al salir de una pantalla su operación seguía.
- **Cierre solo de la app a los ~80 s:** dos causas silenciosas corregidas (un stderr ya cerrado la mataba con SIGPIPE; SIGHUP la cerraba incluso con `nohup`, sin decir nada). No se sabe cuál fue, ni se puede descartar un cierre del usuario.

**Medido** con 150 registros (767 MB) generados:

| | Antes | Después |
|---|---|---|
| Pico de heap de Go al listar | 105 MB | 15 MB |
| RSS máximo del motor, sin ventana | 133 MB | 39 MB |
| Heap vivo tras listar | 17 MB | 2 MB |
| Memoria pedida en total | 1264 MB | 510 MB |

**La app de verdad, 10 minutos** (33 ciclos, 165 operaciones, 99 preguntas, 0 errores de JavaScript):

| Momento | Go: RSS / anónima | Hilos | Descriptores | WebKit: RSS / PSS |
|---|---|---|---|---|
| 5 s | 255 / 80 MB | 66 | 47 | 353 / 208 MB |
| 305 s | 258 / 84 MB | 63 | 44 | 579 / 424 MB |
| 635 s | 269 / 97 MB | 63 | 46 | 609 / 443 MB |

Los ~255 MB de Go son casi todos bibliotecas de GTK y WebKit (unos 175 MB compartibles); el heap de Go son pocos MB. Lo anónimo oscila entre 76 y 98 MB sin crecer en línea recta; WebKit se queda en meseta tras el arranque. Al cerrar: 0 procesos, 0 temporales y 0 sockets de ssh.

**Sin comprobar ahí:** Windows y macOS; la multiplexación real de ssh al cerrar; las importaciones y los paquetes compartidos con filtro, que siguen cargando el archivo entero; y una exportación cortada con SIGKILL, que deja a medias el `.copysse` en la ruta elegida.

## Compatibilidad comprobada

Con binarios reales:
- **`00b641d`** (la compilación de desarrollo instalada) → la nueva: nombre del equipo, favoritas, papeleras, bases y estado local valen, y las papeleras se restauran en los dos sentidos. Único roce: aquella no puede `device rename` en los 10 s siguientes a uno de la nueva.
- **v0.3.1:** con el índice, el nombre del equipo, las papeleras y el estado nuevos, todo lo suyo funciona; no ve ni toca las skills y rechaza una entrega sin frase sin consumirla. Con él en el servidor, cubierto por `sshit`.
- Las listas de nombres sensibles de los traspasos no perdieron ninguno frente a v0.3.1.

## Incidencias de las revisiones

- La primera prueba de A1 lanzó Claude Code (carpeta personal temporal, sin red ni sesión) y el hook de prueba creó un archivo vacío en la carpeta temporal del sistema; se borró.
- Un guion creó por error una carpeta con un archivo de prueba en el repositorio; se quitó y no entró en ningún commit.
- Unas pruebas con carpeta personal temporal listaron procesos `claude` reales del usuario (pid y carpeta); ninguno recibió señal. No se leyó ninguna credencial ni se conectó con el servidor real.

## Sin comprobar

Windows y macOS reales; NFS de verdad; la ventana real de Wails en todos los flujos; un miembro hostil de grupo con red real; un núcleo sin pidfd; el lector de chats de Codex con registros de verdad (sale de los formatos conocidos); y todo lo del servidor en el VPS real.

## Revisión final

Sobre el árbol de las 11:33 del 2026-12-01 (lo posterior a la segunda revisión). 0 altos, 1 medio y 9 bajos; nada bloqueaba publicar. Cada arreglo lleva su prueba, pero no de todos se vio la prueba fallar sin él: en F5, F8 (son arreglos de las propias pruebas) y F9 (`extFail`, el código 2 en las órdenes de `ext`) no todos los casos se vieron fallar antes de arreglarlos; F10 no se toca.

| Id | Hallazgo | Cómo quedó |
|---|---|---|
| F1 · media | El barrido al arrancar borraba carpetas del usuario que solo se parecían a las de copysse (`/tmp/copysse-ext-mi-copia`, tras una hora sin cambios) | **Corregido.** Cada carpeta nueva lleva una marca con su nombre. Solo se barre con el prefijo y las cifras de `os.MkdirTemp`, de este usuario, con la marca, sin nada ajeno dentro y con el candado libre (en un disco sin candados, 24 h). Sin marca, solo `copysse-hub-CIFRAS` (lo que ya hacía v0.3.1) y, en el almacén del servidor, `handoffs/in-*-CIFRAS`: 0700, sin enlaces y una hora sin cambios. Lo mismo para `.copysse-stage-*`. Repetida la prueba de concepto con el binario: no se toca nada del usuario |
| F2 · baja | `.env.sh`, `id_rsa.py` y contraseñas en `secrets.sh` salían sin aviso | **Corregido.** `.env*` e `id_rsa*`, `id_ed25519*`… cuentan siempre por su nombre, y en la documentación y el código con nombre de secretos se miran más formas (`password = "…"`, `DB_PASS=…`, `Bearer …`, `postgres://u:p@h`). Las listas de los traspasos no cambian |
| F3 · baja | Un token con unas equis o `-your-` dentro, o `example-` y letras al azar, pasaba por ejemplo | **Corregido.** El relleno tiene que ser la mayor parte y el valor, corto; las palabras que no son de relleno, también |
| F4 · baja | Una compilación de después de una previa (`v0.4.0-rc2-3-gabc`) salía `unknown` frente a `rc1` | **Corregido**, también con mayúsculas, `-dirty` y números largos |
| F5 · baja | Con un nombre de fábrica y sin grupo, lo declarado por v0.3.1 no se reconocía como propio | **Corregido** solo en el espacio personal, donde no hay otra persona; en un grupo sigue sin contar (N4) |
| F6 · baja | Al cancelar se mataba por pid, que en microsegundos podía ser de otro | **Corregido.** El programa, con `os.Process` (pidfd en Linux); si ya se recogió, no se mata nada. Los descendientes siguen siendo por pid |
| F7 · baja | Al cerrar, la app esperaba sin tope a una operación protegida colgada | **Corregido.** Un minuto como mucho, y se dice por la salida de errores |
| F8 · pruebas | Fallos con `nohup`, dos `Wait` a la vez y con una carpeta temporal de nombre largo | **Corregido** |
| F9 · baja | `ext export` con un uso incorrecto salía con código 1 sin `--json` | **Corregido.** Código 2, también en las demás órdenes de `ext` |
| F10 | Una imagen sin seguir en la raíz del repositorio | **No se toca:** cuidado con `git add -A` |

**También, de repasar la documentación:** la ayuda de `session` dice que lo caducado se borra además al abrir la app; la de `handoff`, qué versión exige y qué hace `--install-copysse`; `push --account --no-delivery-passphrase --passphrase-stdin` da error de uso, como `pull`; y la ayuda de `ext` y la app ya no hablan de los MCP y los plugins como si se vieran o se copiaran.

**Límites:** un SIGKILL entre crear la carpeta y ponerle la marca deja una carpeta vacía que nadie barre; lo que dejaron tras un SIGKILL las versiones sin marca, si no es una `copysse-hub-CIFRAS` sin candado, hay que borrarlo a mano.

**No probado:** Windows y macOS de verdad (solo `go vet`); un disco sin candados real (se simula quitando el candado); la ventana de Wails al cerrarse con una operación colgada; un pid reutilizado de verdad; `sshit` tras estos cambios, y vitest completo.
