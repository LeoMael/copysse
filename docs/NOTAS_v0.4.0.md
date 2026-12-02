# copysse 0.4.0

Todo en un sitio: **ver, leer, limpiar, llevar y traer** tus conversaciones, tus skills y tus cuentas, en este equipo y en tu servidor. Cómo se usa el servidor: `docs/GUIA_SERVIDOR.md`. Detalle técnico: `docs/SERVIDOR.md` §19 y `docs/EXTENSIONES.md`. Revisión de seguridad: `docs/AUDITORIA_v0.4.0.md`.

**Nada está firmado.** Windows dirá «editor desconocido» y, en macOS, la primera vez hay que abrir con clic derecho → Abrir. Las versiones de Windows y macOS no se han probado en equipos reales. Comprueba `SHA256SUMS`.

**Actualiza copysse en todos tus equipos, en los de todo el grupo y en el servidor** (`copysse server check NOMBRE --install-copysse`).

## Lo nuevo

- **Menú de seis:** Inicio · Gestión · Llevar · Traer · Servidor · Este equipo (antes, catorce entradas que se repetían). No se pierde ninguna acción.
- **Gestión → Conversaciones:** las de todas las herramientas y cuentas, con su último uso, lo que ocupan y su estado (abierta ahora, trabajando en el servidor, al día, solo aquí…). **Leer el chat** (Claude Code y Codex), continuar, enviar, y borrar a una **papelera de 30 días** que se puede restaurar (lo caducado se borra al limpiar otra vez o al abrir la app). «Limpiar las que no uso», por antigüedad. Nunca se borran las abiertas, las traspasadas ni la memoria del proyecto.
- **Gestión → Skills** (y comandos, agentes y reglas de Claude Code, Codex y Antigravity): ver su contenido y qué ejecutan, comparar cuentas, copiar, favoritas, borrar a la papelera, y guardarlas o abrirlas en un archivo. Antes de instalar las de un archivo se ve qué trae.
- **Skills en tu servidor:** subirlas cifradas a tu espacio y ponerlas en cualquier equipo o cuenta.
- **Servidor → Sesiones:** lo que trabaja allí, lo pasara el equipo que lo pasara, y los `claude` y `codex` abiertos sin copysse; entrar, parar y mandar a la papelera de allí. **Estado:** qué copysse, herramientas y usuario hay, con «Actualizar».
- **Leer una conversación guardada** sin instalarla, también una versión anterior.
- **Cuentas subidas:** verlas, bajarlas y quitarlas. La **frase de entrega es ahora opcional y viene ENCENDIDA**: si la apagas, se dice lo que se pierde y, al traerla, hay que confirmar que es la tuya.
- **Nombre de equipo fijo:** ya no cambia con la red. Los de antes quedan como alias. Un nombre de fábrica (`fedora`) lleva detrás un trozo propio en los equipos nuevos.
- **Varias cosas a la vez:** en Llevar se marcan conversaciones, skills y cuenta, y van con un solo botón.

En la CLI: `session list|info|show|rm|prune|trash`, `ext show|inspect|rm|trash|fav|push|pull|remote`, `server sessions|session|account|chat show`, `device`, y `--json` en todo `ext`.

- **Cada cuenta se nombra por su comando** (`claude`, `claude2`, `codex2`…) con el correo al lado: dos cuentas con el mismo correo ya no se confunden.
- **Ajustes:** tema Sistema, Claro u Oscuro; tamaño del texto; densidad; y Acerca de.
- **La ventana se adapta a su tamaño:** del portátil pequeño a pantallas 4K, con el detalle de una conversación o skill al lado de la lista en pantallas anchas.

## Consumo y fugas

Con 150 conversaciones (767 MB), listar usa **15 MB** de memoria de Go como mucho (antes, 105), y el motor sin ventana, 39 MB (antes, 133). La app abierta 10 minutos con operaciones seguidas: de 255 a 269 MB en su proceso, casi todos bibliotecas de GTK y WebKit, y WebKit se estabiliza tras el arranque. Al cerrarla no queda nada: ni procesos, ni temporales, ni conexiones.

Corregido, entre otras cosas:
- carpetas temporales con contenido descifrado que quedaban hasta una hora tras matar el proceso (aquí y en el servidor): ahora las barre el siguiente arranque;
- programas hijos que seguían vivos al cancelar, y conexiones ssh abiertas un minuto tras cerrar la app;
- operaciones de la app que esperaban para siempre una respuesta (ahora, 30 minutos) y memoria del lector de chats que no se soltaba;
- dos formas de que la app se cerrara sola sin decir nada.

## Cambios que afectan a scripts

Frente a la 0.3.1:
- **`-y` ya no acepta lo peligroso en `ext copy`, `ext import` y `ext export`**, tampoco sin `--json` ni por una tubería: `runs_code`, `ext_plugin` y `with_secrets` piden `--accept` (o contestar en una terminal). Sin eso, código 3. Más cosas cuentan ahora como código (órdenes en línea, permisos del encabezado, scripts sin permiso de ejecución, archivos de tipo desconocido).
- **Una skill que es también un plugin no se instala** sin `--allow-plugin` y `--accept ext_plugin`: ejecutaría código al abrir una sesión, sin usarla.
- **`ext export` deja fuera lo que lleva posibles secretos** en sus archivos y lo avisa («El paquete NO está completo»; `omitted` en `--json`), con código 0. Se incluye con `--with-secrets` o, nombrándolo, con `--with-files`; las dos piden `--accept with_secrets`.
- **Si la misma skill está en la cuenta y en el equipo**, por nombre hay que decir `--scope account|machine`.
- **`ext`** con una opción mala o un uso incorrecto da el código 2 (antes 1).
- **`pull --account`:** si hay alguna entrega sin frase pendiente (id `dn-…`), hay que decir cuál con `--delivery`. Una `dn-` pide además `--no-delivery-passphrase` y `--accept unverified_delivery`.
- **`handoff` exige copysse 0.3.1 o posterior en el servidor** (código 6 si no), comprobando cómo se comporta. `--install-copysse` ahora también actualiza uno antiguo; uno que dice ser más nuevo y no lo es pide `--accept reinstall_copysse`.
- **`server check --json`** gana `copysse {installed, path, version, here, outdated, state}`, `user`, `agents`, `tmux`, `git` y `free`. Un copysse antiguo es un aviso, no un fallo.
- **`server show --json`** gana `accounts` y `skills`, y cada conversación, `can_read`, `can_remove` y `keep`.
- **`session list`** enseña ahora el último uso y el tamaño total, y una línea de total. Tiene `--json`, `--open`, `--sort` y `--older-than`.
- **`server rm --purge`** borra también las skills subidas (lo dice).
- **Confirmaciones nuevas.** De peligro: `no_delivery_passphrase`, `keep_no_passphrase`, `unverified_delivery`, `server_stop`, `server_ext_rm`, `reinstall_copysse`, `trash_empty`, `ext_plugin`. Normales: `session_rm`, `ext_rm`, `ext_push`, `ext_pull`, `handoff_stop`, `server_session_rm`, `server_account_rm`.
- **Errores nuevos** (salida 1): `process_changed`, `trash_conflict`, `trash_missing`, `unsupported`, `ext_not_found`, `no_extensions`, `ext_changed`, `ext_not_yours`. `busy` (salida 7) vale también para la papelera ocupada por otra orden.

## Límites conocidos

- **Mezclar versiones:** un copysse 0.3.1 no ve ni toca las skills y no puede instalar una cuenta sin frase (no la gasta). Volver el servidor a la 0.3.1 con traspasos nuevos en marcha da su estado por dañado.
- **Antigravity y OpenCode:** sus conversaciones solo se listan. Las skills de OpenCode no se leen. Los MCP y los plugins todavía no se ven, no se copian y no van al servidor.
- **Claude Code:** al borrar una conversación no se mueven sus líneas de `history.jsonl`, ni `tasks/` ni `image-cache/`.
- **Codex:** un proceso con varias conversaciones abiertas no se puede parar desde copysse. En Windows, con un Codex abierto no se borra ninguna conversación suya.
- **Cuenta sin frase de entrega:** quien entre en uno de tus equipos conectados, o robe la llave de tu espacio, y llegue al servidor puede usarla mientras no caduque. Nada prueba quién la dejó.
- **El buscador de secretos reconoce patrones:** no es una garantía.
- Parar un agente del servidor le pide que termine; nunca lo mata. Una conversación **abierta** en el servidor no se puede leer ni traer suelta desde aquí.
- En sistemas de archivos sin candados (algún NFS), la papelera da error y no mueve nada.
- Lo demás de la 0.3.1 sigue igual (grupos, `--share`, traspasos): `docs/NOTAS_v0.3.1.md`.

## Probado y sin probar

Probado: las pruebas automáticas (con detección de carreras), el servidor en un contenedor (19 de 19, también con los binarios de la 0.3.1), dos revisiones de seguridad independientes y una tercera sobre las correcciones, y casi dos mil muertes a mitad de un borrado o una restauración sin perder un archivo.

Sin probar:
- **Windows y macOS reales**;
- lo nuevo del servidor en un servidor real;
- pasar el trabajo con la **llave de acceso** en un servidor real;
- el lector de chats de **Codex** con conversaciones de verdad (sale de los formatos conocidos);
- lo que copysse hace con **OpenCode** más allá de listar;
- NFS, y reanudar con la cuenta de otra persona un chat con razonamiento.
