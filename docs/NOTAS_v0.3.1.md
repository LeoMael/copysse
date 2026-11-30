# copysse 0.3.1

copysse puede usar ahora **tu propio servidor SSH**, si quieres: guardar conversaciones cifradas, compartirlas con un grupo y dejar que el agente siga trabajando allí. Cómo se usa: `docs/GUIA_SERVIDOR.md`. Detalle técnico: `docs/SERVIDOR.md`. Revisión de seguridad: `docs/AUDITORIA_v0.3.0.md`.

**Nada está firmado.** Windows dirá «editor desconocido» y, en macOS, la primera vez hay que abrir con clic derecho → Abrir. Las versiones de Windows y macOS no se han probado en equipos reales. Comprueba `SHA256SUMS`.

## Tu propio servidor (opcional)

- **Conversaciones en tu servidor** (`push`, `pull`): cifradas antes de salir de tu equipo, con 5 versiones de cada una. Si la sigues en dos equipos, una pasa a ser una copia aparte. Claude Code y Codex; Antigravity, experimental.
- **Grupos** (`team`): cada grupo en su propio usuario del servidor, y cada persona con su llave y su cuenta. La conversación de otra persona se sigue como rama.
- **Pasar el trabajo** (`handoff`, `handoff status`, `handoff back`): el agente sigue en tu servidor, en tmux, y después vuelven los cambios y la conversación, con marcas de conflicto si los dos lados tocaron lo mismo.
- **Llevar la sesión de una cuenta** (`push --account`, `pull --account`): doble cifrado, un solo uso y caducidad.
- **Usuario dedicado** (`server setup`), sin contraseña ni sudo, **o uno que ya tienes** (`server add`), sin administrador.
- **Ver y borrar lo que hay allí**: `server show`, `server show --versions ID`, `server chat rm` y `pull --list --remote` / `--local`.
- `server check` (con `--install-copysse`), `server ls`, `server rm` y `server key`.

Todas con `--json` estable (`v:1`) y códigos de salida propios (0 a 8 y 130).

## También

- **`session export --share`**: un archivo para otra persona. Tapa lo que copysse reconoce, no lleva memoria ni checkpoints y cuenta los posibles secretos. `session export` gana además `--json` y `--accept`.
- **`account ls --json`**, sin ninguna llave ni credencial. **`account help`** y **`session help`**.
- **App:** pantallas Mi servidor, En tu servidor, Conversaciones en tu servidor, Grupo y Pasar el trabajo; «En el servidor» en Inicio; «Por mi servidor» al llevar o traer una cuenta; y «Es para otra persona» al llevar conversaciones.
- **ssh más estricto:** cada conexión de copysse (también `auth send`) va sin reenvíos y con un entorno limpio. Las credenciales de la URL del remoto git se quitan de todo paquete.
- **Importar:** se reescribe también `workingDirectory` del registro `environment` de Claude Code.
- **Linux:** logo en el menú en todos los tamaños y `uninstall-menu.sh`.

## Compartir: qué se tapa y qué no

En un grupo y con `--share` se tapa **lo que copysse reconoce**: las instrucciones del agente, la memoria y los datos de tu cuenta que la herramienta añade a los registros, las lecturas y ediciones de CLAUDE.md, AGENTS.md y MEMORY.md, y los cuerpos de las habilidades. Las líneas ilegibles se quitan. La cabecera del paquete va sin el nombre de tu equipo ni tu carpeta personal, y los títulos, sin posibles secretos.

**Viaja tal cual:** lo que escribas o pegues, la salida de los comandos y de las búsquedas, lo que el agente cite, las órdenes de los hooks, las rutas (con tu usuario) y un `SKILL.md` que el agente lea. Los posibles secretos se cuentan y se avisan, pero no se tapan en la conversación.

> **Nota de seguridad.** Si usaste grupos con una compilación de desarrollo anterior, lo compartido pudo llevar más de lo prometido: ediciones y lecturas de CLAUDE.md, AGENTS.md y MEMORY.md, habilidades, identificadores de organización o instrucciones de Codex. Lo ya compartido no cambia. La 0.2.0 no tenía grupos.

> **Para quien reciba el archivo.** Los paquetes de `--share` y los de un grupo van sin el nombre del equipo ni la carpeta personal. Un copysse antiguo los importa, pero dice «Paquete de  (linux)» y no traduce la carpeta personal: hay que darle la del proyecto con `copysse session import ARCHIVO --cwd CARPETA`. Con esta versión no hace falta.

## Cambios que afectan a scripts

Frente a la 0.2.0:
- **`auth send`** ya no reenvía el agente ssh ni hereda variables con SECRET, TOKEN, PASSWORD o ACCESS_KEY, aunque tu `~/.ssh/config` lo pida.
- **`account ls` y `session export`** con una opción mala dan el código 2 (antes 1).

Frente a una compilación de desarrollo anterior, si ya usabas el servidor:
- **`handoff` con un usuario que no es dedicado** pide además la confirmación normal `handoff_shared_user`. Con `-y` no hay que hacer nada; con `--json --accept handoff` y sin `-y`, da el código 3 hasta que se añade: `--accept handoff,handoff_shared_user`. Cuenta como no dedicado lo que no lleve la marca de `server setup`: un usuario normal, una cuenta de LDAP o de macOS y las que creó la primera versión (se marcan con `server setup --adopt`). `--json` lo dice en `preview.handoff.shared_user`.
- **El número de versión** (`rev`, `n`) identifica, pero ya no cuenta: la primera de una conversación no es la 1. Cuántas hay lo dice `versions`.
- **`push --json`, `pull` y los demás** dan un sobre de error (`code:"usage"`) también con una opción mala.
- **`pull --list --json`**: campos nuevos (`author`, `pushed_at`, `versions`, `stored_size` y, con filtro, `only`).
- **Códigos de error nuevos** (salida 1): `chat_changed`, `chat_handed_off` y `not_mine`. **Estados nuevos:** `unknown` y `not_anywhere`.
- **Lo tapado** dice «[omitido al compartir]» (antes, «[omitido al compartir con el grupo]», que sigue en lo ya compartido).

Para `server chat rm` en un script: primero `--dry-run --json`, y después cada `preview.stored[].ref` (`HERRAMIENTA:ID@N`) con `--accept server_chat_rm`. Sin el `@N`, código 2; si la conversación cambió entretanto, `chat_changed` y no se borra nada.

## Límites conocidos

- **Actualiza copysse en todos tus equipos, y en los de todo el grupo.** Dos compilaciones de desarrollo anteriores pueden pisarse una versión entre sí. La 0.2.0 no tenía servidor y no le afecta.
- **Un `push` sin ids vuelve a subir** lo que borraste del servidor si sigue en ese equipo o en otro.
- `server chat rm` solo ve los traspasos de este equipo. No hay papelera, ni se puede borrar o bajar una versión suelta. El título, el proyecto, el autor y los tamaños de lo borrado siguen en el servidor, cifrados, hasta 10 revisiones más.
- En la app, «Borrar del servidor…» sale también en las conversaciones de otras personas de un grupo (al pulsarlo, se rechaza).
- Con un usuario que no es dedicado, el agente de un traspaso puede leer todo lo de ese usuario. Mientras dura un traspaso, el código, la conversación y la llave están en claro en el servidor.
- El autor en un grupo es declarado, no una firma. Un miembro puede vaciar el índice del grupo, y quien sale conserva la frase.
- `handoff back --stop` solo con Claude Code. Los submódulos no viajan y los archivos de git LFS van como puntero.
- `server add` no activa `enable-linger`.

## Probado y sin probar

Probado: las pruebas automáticas, el servidor en un contenedor (16 de 16) y, en un servidor real, conversaciones, grupo y pasar el trabajo sin llave.

Sin probar:
- pasar el trabajo con la **llave de acceso** en un servidor real;
- `server show`, `server chat rm` y un usuario que ya existe, en un servidor real (las dos primeras, sí en el contenedor);
- reanudar con la cuenta de **otra persona** un chat con razonamiento, en Claude Code y en Codex;
- `--fork-session` con `--session-id`, y cerrar Codex con `--stop`;
- Antigravity entre cuentas;
- **Windows y macOS reales.**
